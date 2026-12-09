package main

import (
	"context"
	"testing"
)

func TestScriptStepApprovalsAreScopedAndSingleUse(t *testing.T) {
	a := NewAppWithManager(nil)
	wait := &pendingScriptStep{id: "run", index: 2, permit: make(chan struct{})}
	a.transfers.scriptStep = wait
	for _, candidate := range []struct {
		id    string
		index int
	}{{"other", 2}, {"run", 1}, {"run", 3}} {
		if err := a.ApproveScriptStep(candidate.id, candidate.index); err == nil {
			t.Fatalf("accepted a different run or step: %+v", candidate)
		}
	}
	select {
	case <-wait.permit:
		t.Fatal("a wrong approval released the step")
	default:
	}
	if err := a.ApproveScriptStep("run", 2); err != nil {
		t.Fatal(err)
	}
	select {
	case <-wait.permit:
	default:
		t.Fatal("valid approval did not release the step")
	}
	if err := a.ApproveScriptStep("run", 2); err == nil {
		t.Fatal("reused a step approval")
	}
}

func TestCancelClearsScriptApprovalAndPreview(t *testing.T) {
	a := NewAppWithManager(nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.transfers.cancel = cancel
	a.transfers.script = &preparedScript{id: "preview"}
	a.transfers.scriptStep = &pendingScriptStep{id: "run", permit: make(chan struct{})}
	a.CancelFileTransfer()
	if ctx.Err() != context.Canceled || a.transfers.script != nil {
		t.Fatal("cancel did not clear the script preview and cancel the job")
	}
	if err := a.ApproveScriptStep("run", 0); err == nil {
		t.Fatal("accepted a step after cancellation")
	}
}
