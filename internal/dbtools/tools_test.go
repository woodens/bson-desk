package dbtools

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRestoreTargetLimitsNamespaceAndDestructiveFlags(t *testing.T) {
	options := Options{Tool: Restore, Database: "destination", SourceDatabase: "source"}
	args, err := options.arguments("backup.archive", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--archive=backup.archive", "--nsInclude=source.*", "--nsFrom=source.*", "--nsTo=destination.*", "--dryRun", "--stopOnError"} {
		if !slices.Contains(args, want) {
			t.Errorf("missing %s in %v", want, args)
		}
	}
	if slices.Contains(args, "--drop") {
		t.Fatal("restore unexpectedly drops collections")
	}
	for _, invalid := range []string{"source*", "source$db", "source.other"} {
		options.SourceDatabase = invalid
		if _, err := options.arguments("backup.archive", true); err == nil {
			t.Errorf("accepted nonliteral database %q", invalid)
		}
	}
}

func TestSnapshotRejectsChangedInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.jsonl")
	if err := os.WriteFile(path, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum, err := digestFile(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("second"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, cleanup, err := snapshot(context.Background(), path, sum)
	if cleanup != nil {
		cleanup()
	}
	if !errors.Is(err, ErrFileChanged) {
		t.Fatalf("changed file error: %v", err)
	}
}

func TestToolOutputRedactsURIAndSeparatePassword(t *testing.T) {
	redact := outputRedactor("mongodb://user:sec%20ret@localhost/?authSource=admin")
	got := redact("could not connect to mongodb://user:sec%20ret@localhost/?authSource=admin (sec ret)")
	if strings.Contains(got, "sec") || !strings.Contains(got, "<redacted>") {
		t.Fatalf("unsafe tool output: %q", got)
	}
}

func TestToolURIKeepsAuthenticationDatabase(t *testing.T) {
	for _, candidate := range []struct{ uri, authSource string }{
		{"mongodb://user:pw@localhost:27017/original", "original"},
		{"mongodb://user:pw@localhost:27017/original?authSource=admin", "admin"},
		{"mongodb+srv://user:pw@example.invalid/original?authSource=admin", "admin"},
		{"mongodb://localhost:27017/original", ""},
	} {
		rewritten, err := connectionWithoutDefaultDatabase(candidate.uri)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := url.Parse(rewritten)
		if err != nil || parsed.Path != "/" || parsed.Query().Get("authSource") != candidate.authSource {
			t.Fatalf("wrong tool authentication database for %s", candidate.uri)
		}
	}
}

func TestRestoreMatchSurvivesOutputTruncationAndSplitWrites(t *testing.T) {
	var output cappedOutput
	_, _ = output.Write([]byte(strings.Repeat("archive prelude\n", 20000)))
	_, _ = output.Write([]byte("2026-01-01T00:00:00.000+0000\tfound coll"))
	_, _ = output.Write([]byte("ection `source.collection` bson to restore\n"))
	if !output.truncated || !output.matchedRestore {
		t.Fatal("lost collection match after large archive prelude")
	}
}
