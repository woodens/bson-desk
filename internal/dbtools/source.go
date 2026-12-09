package dbtools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var ErrFileChanged = errors.New("the input file changed; preview it again")

type Preview struct {
	Filename string `json:"filename"`
	Digest   string `json:"digest"`
	Phrase   string `json:"phrase"`
	Output   string `json:"output"`
	Bytes    int64  `json:"bytes"`
}

type Prepared struct {
	options Options
	path    string
	sum     [32]byte
}

func Prepare(ctx context.Context, uri string, opts Options, source string) (*Prepared, Preview, error) {
	if !opts.ReadsFile() {
		return nil, Preview{}, errors.New("choose a tool that reads an input file")
	}
	if _, err := opts.arguments(source, true); err != nil {
		return nil, Preview{}, err
	}
	var preview Preview
	var sum [32]byte
	if opts.Tool == Restore {
		staging, digest, bytes, cleanup, err := copySource(ctx, source)
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			return nil, Preview{}, err
		}
		probe, err := run(ctx, uri, opts, staging, true)
		if err != nil {
			return nil, Preview{}, describeDryRun(probe.Output, err)
		}
		if !probe.matchedRestore {
			return nil, Preview{}, describeDryRun(probe.Output, errors.New("no collections matched the source database in the archive"))
		}
		preview.Output, preview.Bytes, sum = probe.Output, bytes, digest
	} else {
		if _, err := executable(opts.Tool); err != nil {
			return nil, Preview{}, err
		}
		file, err := openSource(source)
		if err != nil {
			return nil, Preview{}, err
		}
		defer file.Close()
		hash := sha256.New()
		reader := io.TeeReader(contextReader{ctx, file}, hash)
		const sampleBytes = 4096
		sample, err := io.ReadAll(io.LimitReader(reader, sampleBytes))
		if err != nil {
			return nil, Preview{}, err
		}
		var remainder int64
		remainder, err = io.Copy(io.Discard, reader)
		if err != nil {
			return nil, Preview{}, err
		}
		preview.Bytes = int64(len(sample)) + remainder
		if preview.Bytes == 0 {
			return nil, Preview{}, errors.New("the import file is empty")
		}
		preview.Output = strings.ToValidUTF8(string(sample), "\uFFFD")
		if remainder > 0 {
			preview.Output += "\n\u2026"
		}
		copy(sum[:], hash.Sum(nil))
	}
	preview.Filename = filepath.Base(source)
	preview.Digest = hex.EncodeToString(sum[:])
	preview.Phrase = opts.Confirmation()
	return &Prepared{options: opts, path: source, sum: sum}, preview, nil
}

func describeDryRun(output string, err error) error {
	if output == "" || errors.Is(err, context.Canceled) {
		return err
	}
	return errors.New(err.Error() + "\n" + output)
}

func (prepared *Prepared) Run(ctx context.Context, uri, phrase string) (Result, error) {
	if prepared == nil || phrase != prepared.options.Confirmation() {
		return Result{}, errors.New("confirmation does not match this preview")
	}
	path, cleanup, err := snapshot(ctx, prepared.path, prepared.sum)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return Result{Canceled: ctx.Err() != nil}, err
	}
	return run(ctx, uri, prepared.options, path, false)
}

func openSource(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("choose a readable regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open the selected file")
	}
	return file, nil
}

func copySource(ctx context.Context, source string) (string, [32]byte, int64, func(), error) {
	var digest [32]byte
	file, err := openSource(source)
	if err != nil {
		return "", digest, 0, nil, err
	}
	defer file.Close()
	staged, err := os.CreateTemp("", "bson-desk-tool-source-*")
	if err != nil {
		return "", digest, 0, nil, errors.New("cannot stage the input file")
	}
	path := staged.Name()
	cleanup := func() { _ = os.Remove(path) }
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(staged, hash), contextReader{ctx, file})
	closeErr := staged.Close()
	if err != nil || closeErr != nil {
		cleanup()
		if ctx.Err() != nil {
			return "", digest, 0, nil, ctx.Err()
		}
		return "", digest, 0, nil, errors.New("cannot read or stage the input file")
	}
	copy(digest[:], hash.Sum(nil))
	return path, digest, size, cleanup, nil
}

func snapshot(ctx context.Context, path string, expected [32]byte) (string, func(), error) {
	staged, actual, _, cleanup, err := copySource(ctx, path)
	if err != nil {
		return "", nil, err
	}
	if actual != expected {
		cleanup()
		return "", nil, ErrFileChanged
	}
	return staged, cleanup, nil
}

func digestFile(ctx context.Context, path string) ([32]byte, error) {
	var digest [32]byte
	file, err := openSource(path)
	if err != nil {
		return digest, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, contextReader{ctx, file}); err != nil {
		return digest, err
	}
	copy(digest[:], hash.Sum(nil))
	return digest, nil
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (reader contextReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.Reader.Read(buffer)
}

func connectionWithoutDefaultDatabase(uri string) (string, error) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return "", errors.New("invalid connection URI")
	}
	query := parsed.Query()
	explicitAuthSource := false
	for key := range query {
		explicitAuthSource = explicitAuthSource || strings.EqualFold(key, "authSource")
	}
	if parsed.Path != "" && parsed.Path != "/" && !explicitAuthSource {
		// Resolve while the URI still has its default database. On SRV, the
		// default may come from DNS TXT instead of the URI path.
		client := options.Client().ApplyURI(uri)
		if err := client.Validate(); err != nil {
			return "", errors.New("could not resolve the connection authentication database")
		}
		if client.Auth != nil && client.Auth.AuthSource != "" {
			query.Set("authSource", client.Auth.AuthSource)
		}
	}
	parsed.Path, parsed.RawPath = "/", ""
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
