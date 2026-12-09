package main

import (
	"errors"
	"path/filepath"

	"bson-desk/internal/dbtools"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type ToolFilePreview struct {
	ID      string          `json:"id"`
	Preview dbtools.Preview `json:"preview"`
}

type ToolFileOutcome struct {
	Filename string         `json:"filename"`
	Result   dbtools.Result `json:"result"`
	Error    string         `json:"error"`
}

type preparedTool struct {
	id, connectionID, version, filename, phrase string
	plan                                        *dbtools.Prepared
}

func (a *App) PreviewToolFile(connectionID string, options dbtools.Options) (*ToolFilePreview, error) {
	if a.ctx == nil {
		return nil, errors.New("file picker requires the desktop application")
	}
	if !options.ReadsFile() {
		return nil, errors.New("select a Database Tool that reads a file")
	}
	version := a.activeProfileTime(connectionID)
	if version == "" {
		return nil, errors.New("connect to MongoDB first")
	}
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return nil, err
	}
	defer finish()
	a.transfers.mu.Lock()
	a.transfers.tool = nil
	a.transfers.mu.Unlock()

	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a file for " + string(options.Tool),
		Filters: []runtime.FileFilter{{DisplayName: "MongoDB input", Pattern: toolPattern(options)}},
	})
	if err != nil || path == "" {
		return nil, redactAppError(err)
	}
	uri, err := a.connections.ToolURI(ctx, connectionID, version)
	if err != nil {
		return nil, redactAppError(err)
	}
	plan, preview, err := dbtools.Prepare(ctx, uri, options, path)
	if err != nil {
		return nil, redactAppError(err)
	}
	record := &preparedTool{
		id: uuid.NewString(), connectionID: connectionID, version: version,
		filename: preview.Filename, phrase: preview.Phrase, plan: plan,
	}
	a.transfers.mu.Lock()
	defer a.transfers.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	a.transfers.tool = record
	return &ToolFilePreview{ID: record.id, Preview: preview}, nil
}

func (a *App) RunToolFile(id, phrase string) (ToolFileOutcome, error) {
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return ToolFileOutcome{}, err
	}
	defer finish()
	a.transfers.mu.Lock()
	record := a.transfers.tool
	if record == nil || id != record.id || phrase != record.phrase {
		a.transfers.mu.Unlock()
		return ToolFileOutcome{}, errors.New("confirmation does not match the file preview")
	}
	a.transfers.tool = nil
	a.transfers.mu.Unlock()

	uri, err := a.connections.ToolURI(ctx, record.connectionID, record.version)
	if err != nil {
		return ToolFileOutcome{}, redactAppError(err)
	}
	result, err := record.plan.Run(ctx, uri, phrase)
	return toolOutcome(record.filename, result, err), nil
}

func (a *App) ExportToolFile(connectionID string, options dbtools.Options) (*ToolFileOutcome, error) {
	if a.ctx == nil {
		return nil, errors.New("file picker requires the desktop application")
	}
	if options.Tool != dbtools.Dump && options.Tool != dbtools.Export {
		return nil, errors.New("select a Database Tool that writes a file")
	}
	version := a.activeProfileTime(connectionID)
	if version == "" {
		return nil, errors.New("connect to MongoDB first")
	}
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return nil, err
	}
	defer finish()
	name := options.Collection
	if name == "" {
		name = options.Database
	}
	pattern := toolPattern(options)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save output from " + string(options.Tool),
		DefaultFilename: filenameForExport(name, pattern[1:]),
		Filters:         []runtime.FileFilter{{DisplayName: "MongoDB output", Pattern: pattern}},
	})
	if err != nil || path == "" {
		return nil, redactAppError(err)
	}
	uri, err := a.connections.ToolURI(ctx, connectionID, version)
	if err != nil {
		return nil, redactAppError(err)
	}
	result, err := dbtools.Write(ctx, uri, options, path)
	outcome := toolOutcome(filepath.Base(path), result, err)
	return &outcome, nil
}

func toolOutcome(name string, result dbtools.Result, err error) ToolFileOutcome {
	outcome := ToolFileOutcome{Filename: name, Result: result}
	if err != nil && !result.Canceled {
		outcome.Error = redactAppError(err).Error()
	}
	return outcome
}

func toolPattern(options dbtools.Options) string {
	if options.Tool == dbtools.Dump || options.Tool == dbtools.Restore {
		return "*.archive"
	}
	switch options.Format {
	case "csv":
		return "*.csv"
	case "array":
		return "*.json"
	case "json":
		if options.Tool == dbtools.Import {
			return "*.jsonl;*.ndjson;*.json;*.ejson"
		}
		fallthrough
	default:
		return "*.jsonl"
	}
}
