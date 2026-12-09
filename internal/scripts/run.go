package scripts

import (
	"bufio"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type RunOptions struct {
	// BeforeStep is called with a zero-based index before releasing a step.
	// It must honor ctx. Returning an error stops the run and reports it as
	// canceled. Nil means continuous execution.
	BeforeStep func(context.Context, int) error
	// Output receives bounded, redacted text and must return promptly.
	Output func(string)
}

type Result struct {
	ExitCode       int    `json:"exitCode"` // -1 if no normal process exit
	Canceled       bool   `json:"canceled"`
	StepsCompleted int    `json:"stepsCompleted"`
	Output         string `json:"output"`
}

// Run executes a confirmed Plan. The caller owns confirmation and must not
// mutate the plan concurrently. Run never reopens the selected source file;
// the shell starts in a private working directory with no user startup script.
// Steps share a function scope: a top-level var is not a globalThis property.
// An empty database keeps the URI's default. Use print() for script output.
// Cancellation stops the shell, but does not roll back issued operations or
// stop background work intentionally started by trusted local code.
func Run(ctx context.Context, uri, database string, plan *Plan, options RunOptions) (Result, error) {
	result := Result{ExitCode: -1}
	if err := ctx.Err(); err != nil {
		result.Canceled = true
		return result, err
	}
	if plan == nil {
		return result, errors.New("script preview is required")
	}
	checked, spans, strict, err := parsePlan(plan.Filename, plan.Source)
	if err != nil || checked.Digest != plan.Digest || checked.Phrase != plan.Phrase || !reflect.DeepEqual(checked.Steps, plan.Steps) {
		return result, errors.New("script preview has changed; preview it again")
	}
	if len(spans) == 0 {
		result.ExitCode = 0
		return result, nil
	}
	lowerURI := strings.ToLower(uri)
	if !strings.HasPrefix(lowerURI, "mongodb://") && !strings.HasPrefix(lowerURI, "mongodb+srv://") {
		return result, errors.New("a MongoDB connection URI is required")
	}
	target, err := json.Marshal(struct{ URI, Database string }{uri, database})
	if err != nil || len(target) > maxSourceBytes {
		return result, errors.New("invalid MongoDB script target")
	}
	target = append(target, '\n')
	bin, err := findMongosh()
	if err != nil {
		return result, err
	}
	dir, err := os.MkdirTemp("", "bson-desk-script-")
	if err != nil {
		return result, fmt.Errorf("create private script directory: %w", err)
	}
	defer os.RemoveAll(dir)
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return result, fmt.Errorf("create script session ID: %w", err)
	}
	gate := "__bsonDesk_" + hex.EncodeToString(nonce[:])
	if err := writeSnapshot(dir, gate, checked.Source, spans, strict); err != nil {
		return result, fmt.Errorf("write private script snapshot: %w", err)
	}

	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := exec.CommandContext(runCtx, bin, "--nodb", "--norc", "--quiet", "--file", "runner.js")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "HOME="+dir, "USERPROFILE="+dir, "APPDATA="+dir, "LOCALAPPDATA="+dir,
		"NODE_OPTIONS=", "NODE_PATH=", "NO_COLOR=1")
	return runSession(ctx, stop, cmd, gate, len(spans), target, newRedactor(uri), options)
}

func findMongosh() (string, error) {
	if bin, err := exec.LookPath("mongosh"); err == nil {
		return bin, nil
	}
	if runtime.GOOS != "windows" {
		for _, bin := range []string{"/opt/homebrew/bin/mongosh", "/usr/local/bin/mongosh", "/usr/bin/mongosh"} {
			if bin, err := exec.LookPath(bin); err == nil {
				return bin, nil
			}
		}
	}
	return "", errors.New("mongosh not found; install MongoDB Shell 2.4 or later")
}

//go:embed runner.js
var runnerJS string

func writeSnapshot(dir, gate, source string, spans []span, strict bool) error {
	// The private mongosh profile is used instead of the user's history and
	// configuration. The bootstrap also verifies logging is off before cred delivery.
	profile := filepath.Join(dir, ".mongodb", "mongosh")
	if runtime.GOOS == "windows" {
		profile = filepath.Join(dir, "mongodb", "mongosh")
	}
	if err := os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(profile, "config"), []byte(`{"disableLogging":true,"enableTelemetry":false}`), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "runner.js"), []byte(strings.ReplaceAll(runnerJS, "__BSON_DESK_GATE__", gate)), 0600); err != nil {
		return err
	}
	var snapshot strings.Builder
	// mongosh file mode accepts await inside a function, but not at top level.
	last := spans[0].Start
	snapshot.WriteString(source[:last])
	snapshot.WriteString("\n(async () => {\n")
	for i, st := range spans {
		snapshot.WriteString(source[last:st.Start])
		if i == 0 && strict {
			// Keep the compile-time strict directive ahead of executable gates.
			snapshot.WriteString("\"use strict\";\n")
		}
		fmt.Fprintf(&snapshot, "\n;await %s(%d);\n", gate, i)
		last = st.Start
	}
	snapshot.WriteString(source[last:])
	fmt.Fprintf(&snapshot, "\n;await %s(%d, true);\n})();\n", gate, len(spans))
	return os.WriteFile(filepath.Join(dir, "snapshot.js"), []byte(snapshot.String()), 0600)
}

func runSession(ctx context.Context, stop context.CancelFunc, cmd *exec.Cmd, gate string, steps int, target []byte, redact redactor, opts RunOptions) (Result, error) {
	result := Result{ExitCode: -1}
	input, err := cmd.StdinPipe()
	if err != nil {
		return result, fmt.Errorf("open mongosh input: %w", err)
	}
	defer input.Close()
	out, childOut, err := os.Pipe()
	if err != nil {
		return result, fmt.Errorf("open mongosh output: %w", err)
	}
	defer out.Close()
	defer childOut.Close()
	cmd.Stdout, cmd.Stderr = childOut, childOut
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			result.Canceled = true
			return result, ctx.Err()
		}
		return result, fmt.Errorf("start mongosh: %w", err)
	}
	_ = childOut.Close()
	waited := make(chan error, 1)
	done := make(chan struct{})
	defer close(done)
	go func() {
		waited <- cmd.Wait()
		// A descendant of the shell may still hold its output descriptor.
		select {
		case <-done:
		case <-time.After(time.Second):
			_ = out.Close()
		}
	}()
	stopReading := context.AfterFunc(ctx, func() { _ = out.Close() })
	defer stopReading()

	capture := outputCapture{redact: redact, emit: opts.Output}
	read := bufio.NewReader(out)
	prefix := "\x1e" + gate + ":"
	next := -1
	var runErr error
	for runErr == nil {
		line, oversized, readErr := readOutputLine(read)
		if oversized {
			capture.add("[oversized output line omitted]\n")
		} else if strings.HasPrefix(line, prefix) {
			if line != prefix+strconv.Itoa(next)+"\n" || next > steps {
				runErr = errors.New("unexpected mongosh step signal")
				break
			}
			switch {
			case next == -1:
				_, runErr = input.Write(target)
			case next <= steps:
				result.StepsCompleted = next
				if next == steps {
					_ = input.Close()
					break
				}
				if opts.BeforeStep != nil && ctx.Err() == nil {
					if err := opts.BeforeStep(ctx, next); err != nil {
						result.Canceled, runErr = true, err
						break
					}
				}
				if runErr = ctx.Err(); runErr == nil {
					_, runErr = input.Write([]byte{1})
				}
			}
			next++
		} else {
			capture.add(line)
		}
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				runErr = errors.New("mongosh output stream closed")
			}
			break
		}
	}
	if runErr != nil {
		stop()
	}
	waitErr := <-waited
	result.ExitCode = cmd.ProcessState.ExitCode()
	result.Output = capture.text.String()
	if err := ctx.Err(); err != nil {
		result.Canceled = true
		return result, err
	}
	if runErr != nil {
		return result, runErr
	}
	if waitErr != nil {
		return result, fmt.Errorf("mongosh failed: %w", waitErr)
	}
	if next != steps+1 {
		return result, errors.New("mongosh exited before completing all script steps")
	}
	return result, nil
}
