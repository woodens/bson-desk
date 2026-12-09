//go:build !windows

package dbtools

import (
	"bytes"
	"context"
	"io"
)

// The tools read their YAML/JSON credentials from this pipe until EOF.
func pipeConfig(_ context.Context, config []byte) (string, io.Reader, func(), error) {
	return "/dev/stdin", bytes.NewReader(config), func() {}, nil
}
