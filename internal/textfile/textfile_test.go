// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package textfile

import (
	"errors"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name, in, enc, eol string
		lines              []string
		binary             bool
	}{
		{"empty", "", "UTF-8", "", []string{""}, false},
		{"lf", "a\nb\n", "UTF-8", "LF", []string{"a", "b"}, false},
		{"no final newline", "a\nb", "UTF-8", "LF", []string{"a", "b"}, false},
		{"blank last line", "a\n\n", "UTF-8", "LF", []string{"a", ""}, false},
		{"crlf", "a\r\nb\r\n", "UTF-8", "CRLF", []string{"a", "b"}, false},
		{"cr", "a\rb", "UTF-8", "CR", []string{"a", "b"}, false},
		{"mixed", "a\r\nb\nc", "UTF-8", "Mixed", []string{"a", "b", "c"}, false},
		{"bom", "\xEF\xBB\xBFhi", "UTF-8 BOM", "", []string{"hi"}, false},
		{"dos eof", "a\r\n\x1a", "UTF-8", "CRLF", []string{"a"}, false},
		{"latin1", "caf\xe9", "8-bit", "", []string{"café"}, false},
		{"utf16le", "\xff\xfeh\x00\xe9\x00\n\x00", "UTF-16LE", "LF", []string{"hé"}, false},
		{"utf16be", "\xfe\xff\x00h\x00i", "UTF-16BE", "", []string{"hi"}, false},
		{"binary", "a\x00b\rc", "UTF-8", "", []string{"a\x00b\rc"}, true},
	}
	for _, tt := range tests {
		f := Parse([]byte(tt.in))
		if f.Encoding != tt.enc || f.EOL != tt.eol || f.Binary != tt.binary || !reflect.DeepEqual(f.Lines, tt.lines) {
			t.Errorf("%s: got %q %q %v %q", tt.name, f.Encoding, f.EOL, f.Binary, f.Lines)
		}
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := Load(t.TempDir()); !errors.Is(err, ErrIsDir) {
		t.Errorf("directory: %v", err)
	}
	if _, err := Load("/no/such/file"); err == nil {
		t.Error("missing file loaded")
	}
}
