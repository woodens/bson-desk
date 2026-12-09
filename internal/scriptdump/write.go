// Package scriptdump writes single-collection mongosh restore scripts.
package scriptdump

import (
	"bufio"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Result describes a successfully saved script.
type Result struct {
	Documents    int64
	Indexes      int
	IncludesData bool
}

// Write exports collection to path. Errors leave the destination unchanged.
func Write(ctx context.Context, collection *mongo.Collection, path string, includeData bool) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if collection == nil {
		return Result{}, errors.New("dump requires a source collection")
	}
	if strings.TrimSpace(path) == "" {
		return Result{}, errors.New("dump requires a destination file")
	}
	result := Result{IncludesData: includeData}
	if err := saveScript(ctx, path, func(w *bufio.Writer) error {
		return writeDump(ctx, collection, w, &result)
	}); err != nil {
		return Result{}, err
	}
	return result, nil
}

func saveScript(ctx context.Context, path string, write func(*bufio.Writer) error) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".bson-desk-dump-*")
	if err != nil {
		return errors.New("cannot create temporary dump file")
	}
	defer os.Remove(file.Name())
	defer file.Close()

	w := bufio.NewWriter(file)
	if err := write(w); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if w.Flush() != nil || file.Sync() != nil || file.Close() != nil {
		return errors.New("cannot finish temporary dump file")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return errors.New("cannot replace dump destination")
	}
	return nil
}
