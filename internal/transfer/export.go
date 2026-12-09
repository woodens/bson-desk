package transfer

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Export calls onProgress synchronously for each staged record. Committed is
// only set after the destination is replaced; a failed job leaves it untouched.
func (service *Service) Export(ctx context.Context, target Target, path string, opts ExportOptions, onProgress func(Progress)) (result ExportResult, err error) {
	result.Total = -1
	defer func() { result.Canceled = isCanceled(err) }()
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := target.validate(); err != nil {
		return result, err
	}
	if strings.TrimSpace(path) == "" {
		return result, errors.New("export file is required")
	}
	if opts.Format != FormatNDJSON && opts.Format != FormatJSONArray {
		return result, errors.New("invalid export format")
	}
	if len(opts.AllowFields) != 0 && len(opts.DenyFields) != 0 {
		return result, errors.New("set only one export field list")
	}
	filter, find, err := exportQuery(opts)
	if err != nil {
		return result, err
	}
	collection, err := service.collection(target)
	if err != nil {
		return result, err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".bson-desk-export-*")
	if err != nil {
		return result, errors.New("cannot create temporary export file")
	}
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	if err := streamExport(ctx, collection, filter, find, opts, writer, &result.Progress, onProgress); err != nil {
		return result, err
	}
	if writer.Flush() != nil || file.Sync() != nil || file.Close() != nil {
		return result, errors.New("cannot finish temporary export file")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return result, errors.New("cannot replace export destination")
	}
	result.Total = result.Written
	result.Committed = true
	return result, nil
}

func exportQuery(opts ExportOptions) (bson.D, *options.FindOptionsBuilder, error) {
	find := options.Find()
	filter := bson.D{}
	switch opts.Scope {
	case ScopeCollection:
	case ScopeSelected:
		if len(opts.Identities) == 0 {
			return nil, nil, errors.New("selected export requires at least one identity")
		}
		matches := make(bson.A, 0, len(opts.Identities))
		for _, value := range opts.Identities {
			identity, err := parseExportDocument(value)
			if err != nil || len(identity) != 1 || identity[0].Key != "_id" {
				return nil, nil, errors.New("selected identity must contain exactly one _id field")
			}
			matches = append(matches, equalID(identity[0].Value))
		}
		filter = bson.D{{Key: "$or", Value: matches}}
		find.SetCollation(&options.Collation{Locale: "simple"})
	case ScopeQuery:
		var err error
		filter, err = parseExportDocument(opts.Filter)
		if err != nil {
			return nil, nil, errors.New("invalid export query filter")
		}
		sort, err := parseExportDocument(opts.Sort)
		if err != nil {
			return nil, nil, errors.New("invalid export query sort")
		}
		projection, err := parseExportDocument(opts.Projection)
		if err != nil {
			return nil, nil, errors.New("invalid export query projection")
		}
		if len(sort) != 0 {
			find.SetSort(sort)
		}
		if len(projection) != 0 {
			find.SetProjection(projection)
		}
	default:
		return nil, nil, errors.New("invalid export scope")
	}
	return filter, find, nil
}

func parseExportDocument(input string) (bson.D, error) {
	data := bytes.TrimSpace([]byte(input))
	doc := bson.D{}
	if len(data) != 0 && (data[0] != '{' || !utf8.Valid(data) || !json.Valid(data) || bson.UnmarshalExtJSON(data, false, &doc) != nil) {
		return nil, errors.New("expected a valid Extended JSON object")
	}
	return doc, nil
}

func streamExport(ctx context.Context, collection *mongo.Collection, filter bson.D, find *options.FindOptionsBuilder, opts ExportOptions, writer *bufio.Writer, result *Progress, onProgress func(Progress)) error {
	cursor, err := collection.Find(ctx, filter, find)
	if err != nil {
		return exportReadError(ctx)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = cursor.Close(closeCtx)
	}()

	fields := make(map[string]bool, len(opts.AllowFields)+len(opts.DenyFields))
	for _, field := range opts.AllowFields {
		fields[field] = true
	}
	for _, field := range opts.DenyFields {
		fields[field] = true
	}
	writeError := errors.New("cannot write temporary export file")
	array := opts.Format == FormatJSONArray
	if array && writer.WriteByte('[') != nil {
		return writeError
	}
	for ctx.Err() == nil && cursor.Next(ctx) {
		doc, err := exportDocument(cursor.Current, fields, len(opts.AllowFields) != 0)
		if err != nil {
			return err
		}
		if array {
			separator := "\n"
			if result.Written > 0 {
				separator = ",\n"
			}
			if _, err := writer.WriteString(separator); err != nil {
				return writeError
			}
		}
		if _, err := writer.Write(doc); err != nil {
			return writeError
		}
		if !array && writer.WriteByte('\n') != nil {
			return writeError
		}
		result.Written++
		result.Processed++
		if onProgress != nil {
			onProgress(*result)
		}
	}
	if ctx.Err() != nil || cursor.Err() != nil {
		return exportReadError(ctx)
	}
	if array {
		end := "]\n"
		if result.Written > 0 {
			end = "\n" + end
		}
		if _, err := writer.WriteString(end); err != nil {
			return writeError
		}
	}
	return nil
}

func exportReadError(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New("cannot read MongoDB export results")
}

func exportDocument(raw bson.Raw, fields map[string]bool, allow bool) ([]byte, error) {
	var doc any = raw
	if len(fields) != 0 {
		elements, err := raw.Elements()
		if err != nil {
			return nil, errors.New("cannot read BSON export document")
		}
		selected := make(bson.D, 0, len(elements))
		for _, element := range elements {
			key := element.Key()
			if fields[key] == allow {
				selected = append(selected, bson.E{Key: key, Value: element.Value()})
			}
		}
		doc = selected
	}
	encoded, err := bson.MarshalExtJSON(doc, true, false)
	if err != nil {
		return nil, errors.New("cannot encode Extended JSON export document")
	}
	return encoded, nil
}
