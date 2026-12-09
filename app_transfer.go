package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bson-desk/internal/transfer"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type fileTransfers struct {
	mu         sync.Mutex
	cancel     context.CancelFunc
	prepared   *preparedImport
	tool       *preparedTool
	script     *preparedScript
	scriptStep *pendingScriptStep
}

type preparedImport struct {
	id          string
	path        string
	target      transfer.Target
	profileTime string
	preview     transfer.ImportPreview
}

type ImportFilePreview struct {
	ID       string          `json:"id"`
	Filename string          `json:"filename"`
	Format   transfer.Format `json:"format"`
	Total    int64           `json:"total"`
	Sample   []string        `json:"sample"`
	Phrase   string          `json:"phrase"`
}

type TransferOutcome struct {
	Progress  transfer.Progress `json:"progress"`
	Filename  string            `json:"filename"`
	Canceled  bool              `json:"canceled"`
	Committed bool              `json:"committed"`
	Error     string            `json:"error"`
}

const fileTransferEvent = "file-transfer-progress"

func (a *App) PreviewImportFile(target transfer.Target) (*ImportFilePreview, error) {
	if a.ctx == nil {
		return nil, errors.New("file picker requires the desktop application")
	}
	profileTime := a.activeProfileTime(target.ConnectionID)
	if profileTime == "" {
		return nil, errors.New("connect to the import target first")
	}
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return nil, err
	}
	defer finish()
	a.transfers.mu.Lock()
	a.transfers.prepared = nil
	a.transfers.mu.Unlock()

	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose a MongoDB Extended JSON file",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON / Extended JSON", Pattern: "*.json;*.jsonl;*.ndjson;*.ejson"},
		},
	})
	if err != nil || path == "" {
		return nil, redactAppError(err)
	}
	preview, err := transfer.NewService(a.connections).PreflightImport(ctx, target, path)
	if err != nil {
		return nil, redactAppError(err)
	}
	record := &preparedImport{id: uuid.NewString(), path: path, target: target, profileTime: profileTime, preview: preview}
	a.transfers.mu.Lock()
	defer a.transfers.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	a.transfers.prepared = record
	return &ImportFilePreview{
		ID: record.id, Filename: filepath.Base(path), Format: preview.Format,
		Total: preview.Total, Sample: preview.Sample, Phrase: importPhrase(target),
	}, nil
}

func (a *App) ImportFile(id, phrase string, options transfer.ImportOptions) (TransferOutcome, error) {
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return TransferOutcome{}, err
	}
	defer finish()
	a.transfers.mu.Lock()
	record := a.transfers.prepared
	if record == nil || id != record.id || phrase != importPhrase(record.target) {
		a.transfers.mu.Unlock()
		return TransferOutcome{}, errors.New("import confirmation does not match this preview")
	}
	a.transfers.prepared = nil
	a.transfers.mu.Unlock()

	if activeTime := a.activeProfileTime(record.target.ConnectionID); activeTime == "" || activeTime != record.profileTime {
		return TransferOutcome{}, errors.New("target connection changed; preview the file again")
	}
	result, err := transfer.NewService(a.connections).Import(ctx, record.target, record.path, record.preview, options, a.transferProgress())
	outcome := TransferOutcome{Progress: result.Progress, Filename: filepath.Base(record.path), Canceled: result.Canceled}
	if err != nil && !outcome.Canceled {
		outcome.Error = redactAppError(err).Error()
	}
	return outcome, nil
}

func (a *App) ExportFile(target transfer.Target, options transfer.ExportOptions) (*TransferOutcome, error) {
	if a.ctx == nil {
		return nil, errors.New("file picker requires the desktop application")
	}
	profileTime := a.activeProfileTime(target.ConnectionID)
	if profileTime == "" {
		return nil, errors.New("connect to the export source first")
	}
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return nil, err
	}
	defer finish()
	suffix := ".json"
	if options.Format == transfer.FormatNDJSON {
		suffix = ".jsonl"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "Save MongoDB Extended JSON", DefaultFilename: filenameForExport(target.Collection, suffix),
		Filters: []runtime.FileFilter{{DisplayName: "Extended JSON", Pattern: "*" + suffix}},
	})
	if err != nil || path == "" {
		return nil, redactAppError(err)
	}
	if activeTime := a.activeProfileTime(target.ConnectionID); activeTime == "" || activeTime != profileTime {
		return nil, errors.New("source connection changed; start the export again")
	}
	result, err := transfer.NewService(a.connections).Export(ctx, target, path, options, a.transferProgress())
	outcome := TransferOutcome{
		Progress: result.Progress, Filename: filepath.Base(path),
		Canceled: result.Canceled, Committed: result.Committed,
	}
	if err != nil && !outcome.Canceled {
		outcome.Error = redactAppError(err).Error()
	}
	return &outcome, nil
}

func (a *App) CancelFileTransfer() {
	a.transfers.mu.Lock()
	defer a.transfers.mu.Unlock()
	if a.transfers.cancel != nil {
		a.transfers.cancel()
	}
	a.transfers.prepared = nil
	a.transfers.tool = nil
	a.transfers.script = nil
	a.transfers.scriptStep = nil
}

func filenameForExport(name, suffix string) string {
	return strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_").Replace(name) + suffix
}

func (a *App) beginFileTransfer() (context.Context, func(), error) {
	a.transfers.mu.Lock()
	defer a.transfers.mu.Unlock()
	if a.transfers.cancel != nil {
		return nil, nil, errors.New("a file transfer is already running")
	}
	ctx, cancel := context.WithCancel(a.operationContext())
	a.transfers.cancel = cancel
	return ctx, func() {
		a.transfers.mu.Lock()
		defer a.transfers.mu.Unlock()
		cancel()
		a.transfers.cancel = nil
	}, nil
}

func (a *App) activeProfileTime(id string) string {
	if !a.IsConnected(id) {
		return ""
	}
	for _, profile := range a.connections.ListConnections() {
		if profile.ID == id {
			return profile.UpdatedAt
		}
	}
	return ""
}

func (a *App) transferProgress() func(transfer.Progress) {
	var last time.Time
	return func(progress transfer.Progress) {
		if a.ctx != nil && time.Since(last) >= 100*time.Millisecond {
			runtime.EventsEmit(a.ctx, fileTransferEvent, progress)
			last = time.Now()
		}
	}
}

func importPhrase(target transfer.Target) string {
	return "IMPORT " + target.Database + "." + target.Collection
}
