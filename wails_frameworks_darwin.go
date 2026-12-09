//go:build cgo && (desktop || dev)

package main

// Wails uses UTType for file dialog filters on macOS.

// #cgo LDFLAGS: -framework UniformTypeIdentifiers
import "C"
