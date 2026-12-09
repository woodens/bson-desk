package main

import (
	"testing"

	"bson-desk/internal/transfer"
)

func TestImportConfirmationRequiresTheExactPreviewAndTarget(t *testing.T) {
	app := NewAppWithManager(nil)
	target := transfer.Target{ConnectionID: "profile", Database: "sample", Collection: "items"}
	app.transfers.prepared = &preparedImport{id: "preview-one", target: target}
	for _, args := range [][2]string{
		{"preview-two", "IMPORT sample.items"},
		{"preview-one", "IMPORT sample.different"},
	} {
		if _, err := app.ImportFile(args[0], args[1], transfer.ImportOptions{Strategy: transfer.ImportSkip}); err == nil {
			t.Fatal("accepted unmatched import confirmation")
		}
	}
	if app.transfers.prepared == nil {
		t.Fatal("failed confirmation should leave the preview available")
	}
}
