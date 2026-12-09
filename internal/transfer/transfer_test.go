package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var testTarget = Target{ConnectionID: "test", Database: "database", Collection: "collection"}

func writeFile(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "documents.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPreflightDetectsFormatAndValidatesBeyondPreview(t *testing.T) {
	svc := NewService(nil)
	ctx := context.Background()
	doc := `{"x":{"$numberLong":"10"}}`
	path := writeFile(t, "\ufeff \r\n"+strings.Repeat(doc+"\r\n", 101))
	preview, err := svc.PreflightImport(ctx, testTarget, path)
	if err != nil || preview.Format != FormatNDJSON || preview.Total != 101 || len(preview.Sample) != 100 || preview.Sample[0] != doc {
		t.Fatalf("unexpected NDJSON preview: format=%s total=%d samples=%d err=%v", preview.Format, preview.Total, len(preview.Sample), err)
	}
	path = writeFile(t, "[\n"+doc+", {\"a\":\n1}\n]")
	preview, err = svc.PreflightImport(ctx, testTarget, path)
	if err != nil || preview.Format != FormatJSONArray || preview.Total != 2 {
		t.Fatalf("unexpected JSON array preview: format=%s total=%d err=%v", preview.Format, preview.Total, err)
	}
	path = writeFile(t, strings.Repeat(doc+"\n", 101)+`{"x":{"$oid":"SECRET_SAMPLE"}}`)
	_, err = svc.PreflightImport(ctx, testTarget, path)
	if err == nil || !strings.Contains(err.Error(), "102") || strings.Contains(err.Error(), "SECRET_SAMPLE") {
		t.Fatalf("expected safe error at row 102, got %v", err)
	}
}

func TestPreflightRejectsMalformedDocumentsAndTrailingData(t *testing.T) {
	svc := NewService(nil)
	for name, input := range map[string]string{
		"invalid JSON": `[{},]`, "missing end": `[{}, {}`, "trailing array data": `[] {}`,
		"array scalar": `[1]`, "array null": `[null]`, "nested array": `[[]]`,
		"two objects per line": `{} {}`, "ambiguous identity": `{"_id":"a","_id":"b"}`,
		"invalid identity": `{"_id":[]}`, "invalid UTF-8": "{\"name\":\"\xff\"}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.PreflightImport(context.Background(), testTarget, writeFile(t, input)); err == nil {
				t.Fatal("invalid input was accepted")
			}
		})
	}
}

func TestPreflightBoundsSampleBytesWithoutTruncatingRecords(t *testing.T) {
	const capBytes = 256 * 1024
	large := `{"large":"` + strings.Repeat("x", capBytes+1) + `"}`
	escaped := `{"escaped":"` + strings.Repeat(`\u0000`, capBytes/6+1) + `"}`
	medium := `{"medium":"` + strings.Repeat("x", 140*1024) + `"}`
	small := `{"small":true}`
	path := writeFile(t, strings.Join([]string{large, escaped, medium, medium, small}, "\n"))
	preview, err := NewService(nil).PreflightImport(context.Background(), testTarget, path)
	if err != nil || preview.Total != 5 || len(preview.Sample) != 2 {
		t.Fatalf("expected 5 validated records and 2 samples, got total=%d samples=%d err=%v", preview.Total, len(preview.Sample), err)
	}
	if preview.Sample[0] != medium || preview.Sample[1] != small || len(preview.Sample[0])+len(preview.Sample[1]) > capBytes {
		t.Fatal("preview did not retain only complete samples within the byte budget")
	}
}

type collectionSourceFunc func(id, database, collection string) (*mongo.Collection, error)

func (source collectionSourceFunc) TransferCollection(id, database, collection string) (*mongo.Collection, error) {
	return source(id, database, collection)
}

func TestImportRejectsChangedFileBeforeWriting(t *testing.T) {
	ctx := context.Background()
	svc := NewService(collectionSourceFunc(func(_, _, _ string) (*mongo.Collection, error) {
		return new(mongo.Collection), nil // Any accidental database operation will fail the test.
	}))
	path := writeFile(t, `{"_id":1}`)
	preview, err := svc.PreflightImport(ctx, testTarget, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"_id":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	result, err := svc.Import(ctx, testTarget, path, preview, ImportOptions{Strategy: ImportSkip}, nil)
	if !errors.Is(err, ErrImportChanged) || result.Processed != 0 {
		t.Fatalf("expected changed source before any database write, got %+v, %v", result, err)
	}
}

func TestDuplicateIDRequiresStructuredKeyPattern(t *testing.T) {
	for _, name := range []string{"_id", "email", ""} {
		t.Run(name, func(t *testing.T) {
			var raw bson.Raw
			if name != "" {
				data, err := bson.Marshal(bson.D{{Key: "keyPattern", Value: bson.D{{Key: name, Value: 1}}}})
				if err != nil {
					t.Fatal(err)
				}
				raw = data
			}
			err := mongo.WriteException{WriteErrors: mongo.WriteErrors{{Code: 11000, Message: "index: _id_", Raw: raw}}}
			if isDuplicateID(err) != (name == "_id") {
				t.Fatal("duplicate key classification must not depend on message text")
			}
		})
	}
}
