package scripts

import (
	"bufio"
	"strings"
	"testing"
)

func TestOutputRedactsURIsAndPasswords(t *testing.T) {
	r := newRedactor("mongodb://user:my%27pass%21@localhost/db?tlsCertificateKeyFilePassword=private-key-pass")
	for _, input := range []string{
		"redact: my'pass!",
		"redact: my%27pass%21",
		"redact: private-key-pass",
		`redact: "mongodb+srv://other:other'password@host/db"`,
	} {
		result := r.clean(input)
		if !strings.HasPrefix(result, "redact: ") || !strings.Contains(result, "[redacted]") || strings.Contains(result, "pass") {
			t.Fatalf("redaction failed: %q", result)
		}
	}
}

func TestOutputBoundsStreamAndKeepsControlLines(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader(strings.Repeat("x", maxOutputBytes+1) + "\nnext\n"))
	if _, oversized, err := readOutputLine(reader); !oversized || err != nil {
		t.Fatalf("long line not omitted: oversized=%v err=%v", oversized, err)
	}
	if line, oversized, err := readOutputLine(reader); line != "next\n" || oversized || err != nil {
		t.Fatalf("next line: %q; oversized=%v err=%v", line, oversized, err)
	}
	var stream strings.Builder
	capture := outputCapture{redact: newRedactor(""), emit: func(s string) { stream.WriteString(s) }}
	for i := 0; i < 200; i++ {
		capture.add(strings.Repeat("x", 1024) + "\n")
	}
	if capture.text.Len() > maxOutputBytes || !strings.HasSuffix(capture.text.String(), "[output truncated]\n") || capture.text.String() != stream.String() {
		t.Fatal("retained or streamed output was not bounded consistently")
	}
}
