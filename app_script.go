package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"bson-desk/internal/scriptdump"
	"bson-desk/internal/scripts"
	"bson-desk/internal/transfer"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type ScriptFilePreview struct {
	ID   string       `json:"id"`
	Plan scripts.Plan `json:"plan"`
}

type ScriptFileOutcome struct {
	Result scripts.Result `json:"result"`
	Error  string         `json:"error"`
}

type ScriptDumpOutcome struct {
	Filename  string `json:"filename"`
	Documents int64  `json:"documents"`
	Indexes   int    `json:"indexes"`
	Canceled  bool   `json:"canceled"`
}

type preparedScript struct {
	id      string
	target  transfer.Target
	version string
	plan    *scripts.Plan
}

type pendingScriptStep struct {
	id     string
	index  int
	permit chan struct{}
}

var jsFileFilters = []runtime.FileFilter{{DisplayName: "MongoDB Shell script", Pattern: "*.js"}}

func (a *App) PreviewScriptFile(target transfer.Target) (*ScriptFilePreview, error) {
	if a.ctx == nil {
		return nil, errors.New("file picker requires the desktop application")
	}
	version := a.activeProfileTime(target.ConnectionID)
	if target.Database == "" || version == "" {
		return nil, errors.New("choose a connected target database")
	}
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return nil, err
	}
	defer finish()
	a.transfers.mu.Lock()
	a.transfers.script = nil
	a.transfers.mu.Unlock()

	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open MongoDB Shell script", Filters: jsFileFilters,
	})
	if err != nil || path == "" {
		return nil, redactAppError(err)
	}
	plan, err := scripts.PreviewFile(path)
	if err != nil {
		return nil, redactAppError(err)
	}
	a.transfers.mu.Lock()
	defer a.transfers.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	record := &preparedScript{id: uuid.NewString(), target: target, version: version, plan: plan}
	a.transfers.script = record
	return &ScriptFilePreview{ID: record.id, Plan: *plan}, nil
}

func (a *App) RunScriptFile(id, phrase string, stepByStep bool) (ScriptFileOutcome, error) {
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return ScriptFileOutcome{}, err
	}
	defer finish()
	a.transfers.mu.Lock()
	record := a.transfers.script
	if record == nil || record.id != id || record.plan.Phrase != phrase {
		a.transfers.mu.Unlock()
		return ScriptFileOutcome{}, errors.New("confirmation does not match the script preview")
	}
	a.transfers.script = nil
	a.transfers.mu.Unlock()

	uri, err := a.connections.ToolURI(ctx, record.target.ConnectionID, record.version)
	if err != nil {
		return ScriptFileOutcome{}, redactAppError(err)
	}
	options := scripts.RunOptions{}
	if stepByStep {
		var output strings.Builder
		options.Output = func(chunk string) { output.WriteString(chunk) }
		options.BeforeStep = func(ctx context.Context, index int) error {
			text := output.String()
			output.Reset()
			return a.waitForScriptStep(ctx, id, index, text)
		}
	}
	result, err := scripts.Run(ctx, uri, record.target.Database, record.plan, options)
	outcome := ScriptFileOutcome{Result: result}
	if err != nil && !result.Canceled {
		outcome.Error = redactAppError(err).Error()
	}
	return outcome, nil
}

func (a *App) waitForScriptStep(ctx context.Context, id string, index int, output string) error {
	step := &pendingScriptStep{id: id, index: index, permit: make(chan struct{})}
	a.transfers.mu.Lock()
	if err := ctx.Err(); err != nil {
		a.transfers.mu.Unlock()
		return err
	}
	a.transfers.scriptStep = step
	a.transfers.mu.Unlock()
	defer func() {
		a.transfers.mu.Lock()
		if a.transfers.scriptStep == step {
			a.transfers.scriptStep = nil
		}
		a.transfers.mu.Unlock()
	}()
	runtime.EventsEmit(a.ctx, "script-step", map[string]any{"id": id, "index": index, "output": output})
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-step.permit:
		return ctx.Err()
	}
}

func (a *App) ApproveScriptStep(id string, index int) error {
	a.transfers.mu.Lock()
	defer a.transfers.mu.Unlock()
	step := a.transfers.scriptStep
	if step == nil || step.id != id || step.index != index {
		return errors.New("the script is not waiting for this step")
	}
	a.transfers.scriptStep = nil
	close(step.permit)
	return nil
}

func (a *App) DumpScriptFile(target transfer.Target, includeData bool) (*ScriptDumpOutcome, error) {
	if a.ctx == nil {
		return nil, errors.New("file picker requires the desktop application")
	}
	version := a.activeProfileTime(target.ConnectionID)
	if target.Database == "" || target.Collection == "" || version == "" {
		return nil, errors.New("choose a connected source collection")
	}
	ctx, finish, err := a.beginFileTransfer()
	if err != nil {
		return nil, err
	}
	defer finish()

	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "Save MongoDB Shell script", DefaultFilename: filenameForExport(target.Collection, ".js"), Filters: jsFileFilters,
	})
	if err != nil || path == "" {
		return nil, redactAppError(err)
	}
	if !strings.EqualFold(filepath.Ext(path), ".js") {
		return nil, errors.New("save the script with a .js extension")
	}
	collection, err := a.connections.CollectionForOperation(ctx, target.ConnectionID, version, target.Database, target.Collection)
	if err != nil {
		return nil, redactAppError(err)
	}
	result, err := scriptdump.Write(ctx, collection, path, includeData)
	if errors.Is(err, context.Canceled) {
		return &ScriptDumpOutcome{Canceled: true}, nil
	}
	if err != nil {
		return nil, redactAppError(err)
	}
	return &ScriptDumpOutcome{Filename: filepath.Base(path), Documents: result.Documents, Indexes: result.Indexes}, nil
}
