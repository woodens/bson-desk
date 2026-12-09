package scripts

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func scriptFile(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.js")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPreviewTopLevelStatements(t *testing.T) {
	script := "// db.dropDatabase()\r\n" +
		"'use strict';\r\n" +
		"let value = `a;${/a;b/.source}`\r\n" +
		"if (value) { db.items.deleteMany({}); db.items['drop'](); }\r\n" +
		"(() => { const s = 'eval()'; return s; })(); db.dropDatabase();\r\n" +
		"await db.items.findOne({}) // trailing comment\r\n"
	t.Setenv("PATH", t.TempDir())
	plan, err := PreviewFile(scriptFile(t, script))
	if err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(script)))
	if plan.Filename != "test.js" || plan.Source != script || plan.Digest != digest || plan.Phrase != "RUN SCRIPT "+digest[:12] {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	want := []Step{
		{Line: 2, Source: "'use strict';", Warnings: []string{}},
		{Line: 3, Source: "let value = `a;${/a;b/.source}`", Warnings: []string{}},
		{Line: 4, Source: "if (value) { db.items.deleteMany({}); db.items['drop'](); }", Warnings: []string{"deleteMany({})", "drop"}},
		{Line: 5, Source: "(() => { const s = 'eval()'; return s; })();", Warnings: []string{}},
		{Line: 5, Source: "db.dropDatabase();", Warnings: []string{"dropDatabase"}},
		{Line: 6, Source: "await db.items.findOne({})", Warnings: []string{}},
	}
	if !reflect.DeepEqual(plan.Steps, want) {
		t.Fatalf("steps = %#v, want %#v", plan.Steps, want)
	}
}

func TestPreviewRejectsInvalidFiles(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"syntax", "db.items.insertOne({x: ;"},
		{"missing const initializer", "const x;"},
		{"redeclaration", "let x; let x;"},
		{"non JavaScript", "const x = <div/>;"},
		{"module import", "import x from './other.js'"},
		{"top level return", "return 1"},
		{"not utf8", "//\xff"},
		{"oversized", strings.Repeat(" ", 1024*1024+1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if plan, err := PreviewFile(scriptFile(t, tc.source)); err == nil || plan != nil {
				t.Fatal("invalid script was accepted")
			}
		})
	}
}

func TestPreviewUnicodeAndAutomaticSemicolonInsertion(t *testing.T) {
	const source = "#!/usr/bin/env mongosh\n// \U0001f4be\nlet x = '\u4e2d'\n  + '\U0001f4be';\u2028(x.trim());\n"
	plan, err := PreviewFile(scriptFile(t, source))
	if err != nil {
		t.Fatal(err)
	}
	want := []Step{
		{Line: 3, Source: "let x = '\u4e2d'\n  + '\U0001f4be';", Warnings: []string{}},
		{Line: 5, Source: "(x.trim());", Warnings: []string{}},
	}
	if !reflect.DeepEqual(plan.Steps, want) {
		t.Fatalf("steps = %#v, want %#v", plan.Steps, want)
	}
}
