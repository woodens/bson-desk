package dbtools

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestConfigPipeReadByFile(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const config = `{"uri":"mongodb://example.invalid"}`
	path, _, cleanup, err := pipeConfig(ctx, []byte(config))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	type reply struct {
		data []byte
		err  error
	}
	result := make(chan reply, 1)
	go func() {
		data, err := os.ReadFile(path)
		result <- reply{data, err}
	}()
	select {
	case got := <-result:
		if got.err != nil || string(got.data) != config {
			t.Fatalf("read credential pipe: %q, %v", got.data, got.err)
		}
	case <-ctx.Done():
		t.Fatal("reading credential pipe did not finish")
	}
}
