package dbtools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type Tool string

const (
	Dump    Tool = "mongodump"
	Restore Tool = "mongorestore"
	Import  Tool = "mongoimport"
	Export  Tool = "mongoexport"
)

type Options struct {
	Tool           Tool   `json:"tool"`
	Database       string `json:"database"`
	Collection     string `json:"collection"`
	SourceDatabase string `json:"sourceDatabase"`
	Format         string `json:"format"`
	Fields         string `json:"fields"`
	Drop           bool   `json:"drop"`
}

type Result struct {
	Output         string `json:"output"`
	Canceled       bool   `json:"canceled"`
	ExitCode       int    `json:"exitCode"`
	matchedRestore bool
}

func (options Options) ReadsFile() bool { return options.Tool == Restore || options.Tool == Import }

func (options Options) Confirmation() string {
	if options.Tool == Import {
		return "IMPORT " + options.Database + "." + options.Collection
	}
	if options.Tool == Restore {
		if options.Drop {
			return "RESTORE DROP " + options.Database
		}
		return "RESTORE " + options.Database
	}
	return ""
}

func (options Options) arguments(path string, preview bool) ([]string, error) {
	if !validDatabase(options.Database) {
		return nil, errors.New("database name must be a literal, non-empty name")
	}
	if strings.ContainsRune(options.Collection, 0) {
		return nil, errors.New("invalid collection name")
	}
	if (options.Tool == Import || options.Tool == Export) && options.Collection == "" {
		return nil, errors.New("a collection is required")
	}
	if options.ReadsFile() && (options.Database == "admin" || options.Database == "config" || options.Database == "local") {
		return nil, errors.New("the writer only accepts application databases")
	}

	target := []string{"--db=" + options.Database}
	if options.Collection != "" {
		target = append(target, "--collection="+options.Collection)
	}
	switch options.Tool {
	case Dump:
		return append(target, "--archive="+path), nil
	case Restore:
		if !validDatabase(options.SourceDatabase) {
			return nil, errors.New("enter the exact source database name in the backup")
		}
		if options.SourceDatabase == "admin" || options.SourceDatabase == "config" || options.SourceDatabase == "local" {
			return nil, errors.New("choose an application database from the backup")
		}
		from, to := options.SourceDatabase+".*", options.Database+".*"
		args := []string{"--archive=" + path, "--nsInclude=" + from, "--stopOnError"}
		if from != to {
			args = append(args, "--nsFrom="+from, "--nsTo="+to)
		}
		if options.Drop {
			args = append(args, "--drop")
		}
		if preview {
			args = append(args, "--dryRun", "--verbose")
		}
		return args, nil
	case Import, Export:
		switch options.Format {
		case "json", "array":
			target = append(target, "--type=json")
			if options.Format == "array" {
				target = append(target, "--jsonArray")
			}
		case "csv":
			target = append(target, "--type=csv")
			if options.Tool == Import {
				target = append(target, "--headerline")
			} else {
				if strings.TrimSpace(options.Fields) == "" {
					return nil, errors.New("enter the CSV field list")
				}
				target = append(target, "--fields="+options.Fields)
			}
		default:
			return nil, errors.New("choose JSON Lines, JSON array, or CSV")
		}
		if options.Tool == Import {
			return append(target, "--file="+path, "--mode=insert", "--maintainInsertionOrder"), nil
		}
		if options.Format != "csv" {
			target = append(target, "--jsonFormat=canonical")
		}
		return append(target, "--out="+path), nil
	}
	return nil, errors.New("unknown MongoDB Database Tool")
}

func validDatabase(name string) bool {
	return name != "" && len(name) < 64 && !strings.ContainsAny(name, "/\\. \"$*?<>:|\x00\r\n\t")
}

func executable(tool Tool) (string, error) {
	switch tool {
	case Dump, Restore, Import, Export:
	default:
		return "", errors.New("unknown MongoDB Database Tool")
	}
	if p, err := exec.LookPath(string(tool)); err == nil {
		return p, nil
	}
	if runtime.GOOS == "darwin" {
		for _, root := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
			path, err := exec.LookPath(filepath.Join(root, string(tool)))
			if err == nil {
				return path, nil
			}
		}
	}
	return "", fmt.Errorf("%s was not found. Install MongoDB Database Tools and add its bin directory to PATH", tool)
}

func run(ctx context.Context, uri string, opts Options, path string, preview bool) (Result, error) {
	args, err := opts.arguments(path, preview)
	if err != nil {
		return Result{}, err
	}
	exe, err := executable(opts.Tool)
	if err != nil {
		return Result{}, err
	}
	toolURI, err := connectionWithoutDefaultDatabase(uri)
	if err != nil {
		return Result{}, err
	}
	config, err := json.Marshal(map[string]string{"uri": toolURI})
	if err != nil {
		return Result{}, err
	}
	configPath, stdin, cleanup, err := pipeConfig(ctx, config)
	if err != nil {
		return Result{}, err
	}
	defer cleanup()
	cmd := exec.CommandContext(ctx, exe, append([]string{"--config=" + configPath}, args...)...)
	cmd.Stdin = stdin
	cmd.WaitDelay = 3 * time.Second
	var output cappedOutput
	cmd.Stdout = &output
	cmd.Stderr = &output
	err = cmd.Run()
	result := Result{Output: outputRedactor(uri)(output.String()), Canceled: ctx.Err() != nil, matchedRestore: output.matchedRestore}
	if result.Canceled {
		return result, ctx.Err()
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			result.ExitCode = exit.ExitCode()
			return result, fmt.Errorf("%s exited with code %d", opts.Tool, result.ExitCode)
		}
		return result, fmt.Errorf("could not start %s", opts.Tool)
	}
	return result, nil
}

type cappedOutput struct {
	buf            bytes.Buffer
	truncated      bool
	matchedRestore bool
	tail           []byte
}

func (output *cappedOutput) Write(p []byte) (int, error) {
	const maxOutput = 128 << 10
	const marker = "\tfound collection `"
	if !output.matchedRestore {
		// Detect the dry-run match even when the archive prelude fills the log.
		block := append(output.tail, p...)
		output.matchedRestore = bytes.Contains(block, []byte(marker))
		if !output.matchedRestore {
			output.tail = append(output.tail[:0], block[len(block)-min(len(block), len(marker)-1):]...)
		}
	}
	n := min(len(p), maxOutput-output.buf.Len())
	_, _ = output.buf.Write(p[:n])
	output.truncated = output.truncated || n < len(p)
	return len(p), nil
}

func (output *cappedOutput) String() string {
	if output.truncated {
		// The cutoff may split a credential across the limit.
		return "Tool output exceeded the display limit"
	}
	return output.buf.String()
}

var uriInOutput = regexp.MustCompile(`(?i)mongodb(?:\+srv)?://[^\s"'<>]+`)

func outputRedactor(uri string) func(string) string {
	var password string
	if parsed, err := url.Parse(uri); err == nil && parsed.User != nil {
		password, _ = parsed.User.Password()
	}
	return func(output string) string {
		output = uriInOutput.ReplaceAllString(output, "mongodb://<redacted>")
		if password != "" {
			output = strings.ReplaceAll(output, password, "<redacted>")
			output = strings.ReplaceAll(output, url.QueryEscape(password), "<redacted>")
			output = strings.ReplaceAll(output, strings.TrimPrefix(url.UserPassword("", password).String(), ":"), "<redacted>")
		}
		return strings.TrimSpace(output)
	}
}

func Write(ctx context.Context, uri string, opts Options, destination string) (Result, error) {
	if opts.ReadsFile() {
		return Result{}, errors.New("use the input file workflow for this tool")
	}
	if _, err := opts.arguments(destination, false); err != nil {
		return Result{}, err
	}
	file, err := os.CreateTemp(filepath.Dir(destination), ".bson-desk-tool-*")
	if err != nil {
		return Result{}, errors.New("cannot prepare output in the selected folder")
	}
	path := file.Name()
	defer os.Remove(path)
	if err := file.Close(); err != nil {
		return Result{}, errors.New("cannot prepare output file")
	}
	result, err := run(ctx, uri, opts, path, false)
	if err != nil {
		return result, err
	}
	if err := ctx.Err(); err != nil {
		result.Canceled = true
		return result, err
	}
	if err := os.Rename(path, destination); err != nil {
		return result, errors.New("cannot replace the destination file")
	}
	return result, nil
}

var _ io.Writer = (*cappedOutput)(nil)
