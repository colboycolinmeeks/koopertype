// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package clip

import "testing"

func TestCommands(t *testing.T) {
	tests := []struct {
		goos string
		env  map[string]string
		want string // first choice
	}{
		{"darwin", nil, "pbcopy"},
		{"darwin", map[string]string{"SSH_TTY": "/dev/pts/1"}, ""},
		{"windows", nil, "clip.exe"},
		{"linux", nil, ""},
		{"linux", map[string]string{"DISPLAY": ":0"}, "xclip"},
		{"linux", map[string]string{"DISPLAY": ":0", "WAYLAND_DISPLAY": "w"}, "wl-copy"},
		{"linux", map[string]string{"WSL_DISTRO_NAME": "Ubuntu"}, "clip.exe"},
	}
	for _, tt := range tests {
		got := ""
		if c := commands(tt.goos, func(k string) string { return tt.env[k] }); len(c) > 0 {
			got = c[0].name
		}
		if got != tt.want {
			t.Errorf("%s %v: got %q, want %q", tt.goos, tt.env, got, tt.want)
		}
	}
}

func TestUTF16(t *testing.T) {
	if got := utf16LE("é😀"); got != "\xff\xfe\xe9\x00\x3d\xd8\x00\xde" {
		t.Errorf("got %q", got)
	}
}
