// Package scripts previews and runs trusted local mongosh JavaScript. It is
// not a sandbox: scripts can access the filesystem, network and other programs.
package scripts

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/dop251/goja"
)

const maxSourceBytes = 1 << 20

type Plan struct {
	Filename string `json:"filename"`
	Digest   string `json:"digest"`
	Phrase   string `json:"phrase"`
	Source   string `json:"source"`
	Steps    []Step `json:"steps"`
}

type Step struct {
	Line     int      `json:"line"`
	Source   string   `json:"source"`
	Warnings []string `json:"warnings"`
}

// PreviewFile reads a UTF-8 .js file (at most 1 MiB). It neither starts a shell
// nor accesses the network. Warnings are hints, not a safety classification.
func PreviewFile(path string) (*Plan, error) {
	if !strings.EqualFold(filepath.Ext(path), ".js") {
		return nil, errors.New("select a .js script file")
	}
	if info, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("inspect script: %w", err)
	} else if !info.Mode().IsRegular() {
		return nil, errors.New("script must be a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open script: %w", err)
	}
	defer file.Close()
	source, err := io.ReadAll(io.LimitReader(file, maxSourceBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read script: %w", err)
	}
	plan, _, _, err := parsePlan(filepath.Base(path), string(source))
	return plan, err
}

// acorn.js is the unmodified npm acorn@8.15.0 distribution (MIT, see LICENSE).
//
//go:embed acorn.js
var acornJS string

//go:embed parse.js
var parseJS string

var parserProgram = sync.OnceValues(func() (*goja.Program, error) {
	return goja.Compile("script-parser.js", acornJS+"\n"+parseJS, false)
})

type span struct {
	Start, End, Line int
	Warnings         []string
}

func parsePlan(filename, source string) (*Plan, []span, bool, error) {
	if len(source) > maxSourceBytes {
		return nil, nil, false, errors.New("script exceeds 1 MiB")
	}
	if !utf8.ValidString(source) {
		return nil, nil, false, errors.New("script must be UTF-8")
	}
	compiled, err := parserProgram()
	if err != nil {
		return nil, nil, false, fmt.Errorf("initialize JavaScript parser: %w", err)
	}
	vm := goja.New()
	vm.SetMaxCallStackSize(2048)
	parser, err := vm.RunProgram(compiled)
	if err != nil {
		return nil, nil, false, fmt.Errorf("initialize JavaScript parser: %w", err)
	}
	parse, _ := goja.AssertFunction(parser)
	value, err := parse(goja.Undefined(), vm.ToValue(source))
	if err != nil {
		return nil, nil, false, errors.New("JavaScript parser exceeded its nesting limit")
	}
	var parsed struct {
		Steps  []span
		Strict bool
		Error  string
	}
	if err := vm.ExportTo(value, &parsed); err != nil {
		return nil, nil, false, errors.New("read JavaScript parser result")
	}
	if parsed.Error != "" {
		return nil, nil, false, errors.New(parsed.Error)
	}

	// Acorn returns UTF-16 positions; Go strings are indexed by byte.
	byteOffsets := make([]int, 0, len(source)+1)
	for pos, r := range source {
		byteOffsets = append(byteOffsets, pos)
		if r > 0xffff {
			byteOffsets = append(byteOffsets, pos)
		}
	}
	byteOffsets = append(byteOffsets, len(source))
	steps := make([]Step, 0, len(parsed.Steps))
	for i := range parsed.Steps {
		st := &parsed.Steps[i]
		st.Start, st.End = byteOffsets[st.Start], byteOffsets[st.End]
		steps = append(steps, Step{Line: st.Line, Source: source[st.Start:st.End], Warnings: st.Warnings})
	}
	hash := sha256.Sum256([]byte(source))
	digest := hex.EncodeToString(hash[:])
	return &Plan{Filename: filename, Digest: digest, Phrase: "RUN SCRIPT " + digest[:12], Source: source, Steps: steps}, parsed.Steps, parsed.Strict, nil
}
