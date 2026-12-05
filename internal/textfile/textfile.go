// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package textfile loads files and normalises them to UTF-8 text with LF line
// endings, whatever they looked like on disk.
package textfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// MaxSize is the largest file that will be loaded into memory.
const MaxSize = 512 << 20

// ErrIsDir is returned by Load when the path is a directory.
var ErrIsDir = errors.New("is a directory")

// File is a loaded text file.
type File struct {
	Name     string   // display name
	Path     string   // absolute path, "" for standard input
	Text     string   // whole text, LF line endings
	Lines    []string // Text split into lines (always at least one)
	Encoding string   // "UTF-8", "UTF-16LE", "8-bit", ...
	EOL      string   // "LF", "CRLF", "CR" or "" when there are no line ends
	Size     int64    // bytes on disk
	Binary   bool     // contains NUL bytes
}

// Load reads the file at path.
func Load(path string) (*File, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, describe(path, err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s: %w", path, ErrIsDir)
	}
	// Pipes are fine (process substitution), devices and sockets are not.
	if !st.Mode().IsRegular() && st.Mode()&fs.ModeNamedPipe == 0 {
		return nil, fmt.Errorf("%s: not a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, describe(path, err)
	}
	defer f.Close()
	out, err := Read(f, filepath.Base(path))
	if err != nil {
		return nil, err
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	out.Path = path
	return out, nil
}

// Read loads a file from r, which need not be seekable.
func Read(r io.Reader, name string) (*File, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, describe(name, err)
	}
	if len(data) > MaxSize {
		return nil, fmt.Errorf("%s: too large (over %d MB)", name, MaxSize>>20)
	}
	f := Parse(data)
	f.Name = name
	return f, nil
}

// Parse decodes raw file contents.
func Parse(data []byte) *File {
	f := &File{Size: int64(len(data))}
	var text string
	text, f.Encoding, f.Binary = decode(data)

	crlf := strings.Count(text, "\r\n")
	lf := strings.Count(text, "\n") - crlf
	switch {
	case crlf > 0 && lf > 0:
		f.EOL = "Mixed"
	case crlf > 0:
		f.EOL = "CRLF"
	case lf > 0:
		f.EOL = "LF"
	case !f.Binary && strings.Contains(text, "\r"):
		f.EOL = "CR"
		text = strings.ReplaceAll(text, "\r", "\n")
	}
	if crlf > 0 {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	// DOS programs often ended text files with a Ctrl-Z.
	if !f.Binary {
		text = strings.TrimSuffix(text, "\x1a")
	}
	f.Text = text
	f.Lines = SplitLines(text)
	return f
}

// SplitLines splits LF text into lines. A final newline ends the last line
// rather than starting another, and there is always at least one line.
func SplitLines(text string) []string {
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func decode(data []byte) (text, encoding string, binary bool) {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		data = data[3:]
		if utf8.Valid(data) {
			return string(data), "UTF-8 BOM", bytes.IndexByte(data, 0) >= 0
		}
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return decode16(data[2:], false), "UTF-16LE", false
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return decode16(data[2:], true), "UTF-16BE", false
	}
	binary = bytes.IndexByte(data, 0) >= 0
	if utf8.Valid(data) {
		return string(data), "UTF-8", binary
	}
	// Not UTF-8: keep whatever is valid and read the stray bytes as Latin-1.
	var sb strings.Builder
	sb.Grow(len(data) + len(data)/8)
	for len(data) > 0 {
		r, n := utf8.DecodeRune(data)
		if r == utf8.RuneError && n == 1 {
			r = rune(data[0])
		}
		sb.WriteRune(r)
		data = data[n:]
	}
	return sb.String(), "8-bit", binary
}

func decode16(data []byte, bigEndian bool) string {
	u := make([]uint16, len(data)/2)
	for i := range u {
		a, b := uint16(data[2*i]), uint16(data[2*i+1])
		if bigEndian {
			a, b = b, a
		}
		u[i] = a | b<<8
	}
	return string(utf16.Decode(u))
}

func describe(path string, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%s: file not found", path)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("%s: permission denied", path)
	}
	return err
}
