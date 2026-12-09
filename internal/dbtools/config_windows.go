package dbtools

import (
	"context"
	"errors"
	"io"
	"time"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"github.com/google/uuid"
	"golang.org/x/sys/windows"
)

var waitNamedPipe = windows.NewLazySystemDLL("kernel32.dll").NewProc("WaitNamedPipeW")

func pipeConfig(ctx context.Context, config []byte) (string, io.Reader, func(), error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", nil, nil, errors.New("could not determine the Windows user for the credential pipe")
	}
	path := `\\.\pipe\bson-desk-` + uuid.NewString()
	listener, err := winio.ListenPipe(path, &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;" + user.User.Sid.String() + ")",
		MessageMode:        true,
	})
	if err != nil {
		return "", nil, nil, errors.New("could not open the Database Tools credential pipe")
	}
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write(config)
		if writer, ok := conn.(interface{ CloseWrite() error }); ok {
			_ = writer.CloseWrite()
		}
	}()
	cleanup := func() { _ = listener.Close() }
	// ListenPipe reserves the name; Accept creates the client-visible instance.
	// Do not let a Database Tool try to open its config before that instance exists.
	ready, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	name, _ := windows.UTF16PtrFromString(path)
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if available, _, _ := waitNamedPipe.Call(uintptr(unsafe.Pointer(name)), 1); available != 0 {
			return path, nil, cleanup, nil
		}
		select {
		case <-ready.Done():
			cleanup()
			return "", nil, nil, errors.New("the Database Tools credential pipe did not become ready")
		case <-ticker.C:
		}
	}
}
