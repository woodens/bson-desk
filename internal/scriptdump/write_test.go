package scriptdump

import (
	"bufio"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestWriteCanceledBeforeOpeningDestination(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path := filepath.Join(t.TempDir(), "dump.js")
	result, err := Write(ctx, nil, path, true)
	if !errors.Is(err, context.Canceled) || result != (Result{}) {
		t.Fatalf("Write = %+v, %v; want zero result and cancellation", result, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("canceled dump created a destination")
	}
}

func TestEJSONRejectsLossyRepresentations(t *testing.T) {
	tests := map[string]bson.D{
		"duplicate keys": {{Key: "x", Value: true}, {Key: "x", Value: false}},
		"numeric order":  {{Key: "2", Value: true}, {Key: "1", Value: false}},
		"date range":     {{Key: "date", Value: bson.DateTime(8640000000000001)}},
		"undefined":      {{Key: "legacy", Value: bson.Undefined{}}},
	}
	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ejsonExpression(doc); err == nil {
				t.Fatal("expected non-portable BSON to be rejected")
			}
		})
	}
}

func TestSaveScript(t *testing.T) {
	writeFailure := errors.New("write failed")
	for _, tc := range []struct {
		name   string
		fail   error
		cancel bool
		want   string
	}{
		{name: "complete", want: "staged"},
		{name: "write failure", fail: writeFailure, want: "previous"},
		{name: "canceled after staging", cancel: true, want: "previous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			dir := t.TempDir()
			path := filepath.Join(dir, "dump.js")
			if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
				t.Fatal(err)
			}
			err := saveScript(ctx, path, func(w *bufio.Writer) error {
				if _, err := w.WriteString("staged"); err != nil {
					return err
				}
				if err := w.Flush(); err != nil {
					return err
				}
				contents, err := os.ReadFile(path)
				if err != nil || string(contents) != "previous" {
					t.Fatal("destination changed before commit")
				}
				if tc.cancel {
					cancel()
				}
				return tc.fail
			})
			wantErr := tc.fail
			if tc.cancel {
				wantErr = context.Canceled
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("saveScript error = %v; want %v", err, wantErr)
			}
			contents, err := os.ReadFile(path)
			if err != nil || string(contents) != tc.want {
				t.Fatalf("destination = %q, %v; want %q", contents, err, tc.want)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
				t.Fatal("temporary dump left behind")
			}
		})
	}
}
