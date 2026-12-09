package transfer

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	previewLimit    = 100
	previewMaxBytes = 256 * 1024
	maxBSONBytes    = 16 * 1024 * 1024
)

var ErrImportChanged = errors.New("import file changed after preflight")

type ImportPreview struct {
	Format Format   `json:"format"`
	Total  int64    `json:"total"`
	Sample []string `json:"sample"`
	seal   *importSeal
}

type importSeal struct {
	target Target
	path   string
	total  int64
	digest [sha256.Size]byte
}

func (service *Service) PreflightImport(ctx context.Context, target Target, path string) (ImportPreview, error) {
	if err := target.validate(); err != nil {
		return ImportPreview{}, err
	}
	if err := ctx.Err(); err != nil {
		return ImportPreview{}, err
	}
	file, err := openImport(path)
	if err != nil {
		return ImportPreview{}, err
	}
	defer file.Close()
	digest := sha256.New()
	preview := ImportPreview{Sample: make([]string, 0, previewLimit)}
	remaining := previewMaxBytes
	preview.Format, err = scanImport(ctx, io.TeeReader(file, digest), func(_ bson.D, raw bson.Raw) error {
		preview.Total++
		// Avoid canonical encoding of large documents just to discard the sample.
		if len(preview.Sample) < previewLimit && len(raw) <= remaining {
			sample, err := bson.MarshalExtJSON(raw, true, false)
			if err != nil {
				return fmt.Errorf("cannot encode import record %d for preview", preview.Total)
			}
			if len(sample) <= remaining {
				preview.Sample = append(preview.Sample, string(sample))
				remaining -= len(sample)
			}
		}
		return nil
	})
	if err != nil {
		return ImportPreview{}, err
	}
	preview.seal = &importSeal{target: target, path: path, total: preview.Total, digest: [sha256.Size]byte(digest.Sum(nil))}
	return preview, nil
}

func openImport(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("import source must be a readable regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open import file")
	}
	return file, nil
}

func importSnapshot(ctx context.Context, path string, want [sha256.Size]byte) (*os.File, func(), error) {
	file, err := openImport(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	snapshot, err := os.CreateTemp("", "bson-desk-import-*")
	if err != nil {
		return nil, nil, errors.New("cannot create temporary import file")
	}
	cleanup := func() {
		_ = snapshot.Close()
		_ = os.Remove(snapshot.Name())
	}
	digest := sha256.New()
	// Verify a private copy before writing anything, so later edits cannot change the approved import.
	_, err = io.Copy(io.MultiWriter(snapshot, digest), contextReader{ctx, file})
	switch {
	case ctx.Err() != nil:
		err = ctx.Err()
	case err != nil:
		err = errors.New("cannot stage import file")
	case [sha256.Size]byte(digest.Sum(nil)) != want:
		err = ErrImportChanged
	default:
		if _, seekErr := snapshot.Seek(0, io.SeekStart); seekErr != nil {
			err = errors.New("cannot read temporary import file")
		}
	}
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return snapshot, cleanup, nil
}

func scanImport(ctx context.Context, source io.Reader, visit func(bson.D, bson.Raw) error) (Format, error) {
	reader := bufio.NewReader(contextReader{ctx, source})
	if prefix, _ := reader.Peek(3); bytes.Equal(prefix, []byte("\xef\xbb\xbf")) {
		_, _ = reader.Discard(3)
	}
	for {
		first, err := reader.Peek(1)
		if err == io.EOF {
			return FormatNDJSON, ctx.Err()
		}
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", errors.New("cannot read import file")
		}
		if !bytes.ContainsRune([]byte(" \t\r\n"), rune(first[0])) {
			break
		}
		_, _ = reader.Discard(1)
	}
	format := FormatNDJSON
	var next func() ([]byte, error)
	var finish func() error
	if first, _ := reader.Peek(1); first[0] == '[' {
		format = FormatJSONArray
		decoder := json.NewDecoder(reader)
		if _, err := decoder.Token(); err != nil {
			if ctx.Err() != nil {
				return format, ctx.Err()
			}
			return format, errors.New("cannot read import array")
		}
		next = func() ([]byte, error) {
			if !decoder.More() {
				return nil, io.EOF
			}
			var entry json.RawMessage
			if err := decoder.Decode(&entry); err != nil {
				return nil, errors.New("invalid JSON array entry")
			}
			return entry, nil
		}
		finish = func() error {
			if token, err := decoder.Token(); err != nil || token != json.Delim(']') {
				return errors.New("invalid closing delimiter in import array")
			}
			if _, err := decoder.Token(); err != io.EOF {
				return errors.New("unexpected data after import array")
			}
			return nil
		}
	} else {
		next = func() ([]byte, error) {
			for {
				line, err := reader.ReadBytes('\n')
				line = bytes.Trim(line, " \t\r\n")
				if len(line) != 0 && (err == nil || err == io.EOF) {
					return line, nil
				}
				if err != nil {
					return nil, err
				}
			}
		}
	}
	for record := int64(1); ; record++ {
		if err := ctx.Err(); err != nil {
			return format, err
		}
		entry, err := next()
		if ctx.Err() != nil {
			return format, ctx.Err()
		}
		if err == io.EOF {
			if finish != nil {
				err = finish()
				if ctx.Err() != nil {
					return format, ctx.Err()
				}
				return format, err
			}
			return format, nil
		}
		if err != nil {
			return format, fmt.Errorf("cannot read import record %d", record)
		}
		doc, raw, err := decodeImportDocument(entry)
		if err != nil {
			return format, fmt.Errorf("import record %d: %w", record, err)
		}
		if err := visit(doc, raw); err != nil {
			return format, err
		}
	}
}

func decodeImportDocument(entry []byte) (bson.D, bson.Raw, error) {
	var doc bson.D
	if len(entry) == 0 || entry[0] != '{' || !utf8.Valid(entry) || !json.Valid(entry) || bson.UnmarshalExtJSON(entry, false, &doc) != nil {
		return nil, nil, errors.New("expected a valid Extended JSON object")
	}
	seenID := false
	for _, field := range doc {
		if field.Key != "_id" {
			continue
		}
		if seenID {
			return nil, nil, errors.New("more than one _id field")
		}
		seenID = true
		switch field.Value.(type) {
		case bson.A, bson.Regex, bson.Undefined:
			return nil, nil, errors.New("unsupported _id type")
		}
	}
	encoded, err := bson.Marshal(doc)
	if err != nil {
		return nil, nil, errors.New("object cannot be represented as BSON")
	}
	size := len(encoded)
	if !seenID {
		size += 17 // BSON type byte, _id cstring, and ObjectId.
	}
	if size > maxBSONBytes {
		return nil, nil, errors.New("object exceeds the BSON document size limit")
	}
	return doc, encoded, nil
}
