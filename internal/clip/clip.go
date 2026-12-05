// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package clip copies text to the system clipboard.
package clip

import (
	"encoding/binary"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"unicode/utf16"
)

type command struct {
	name string
	args []string
}

// commands lists the clipboard programs to try, best first. Over SSH there are
// none: they would set the clipboard of the remote machine, not the user's.
func commands(goos string, getenv func(string) string) []command {
	if getenv("SSH_TTY") != "" || getenv("SSH_CONNECTION") != "" {
		return nil
	}
	switch goos {
	case "darwin":
		return []command{{"pbcopy", nil}}
	case "windows":
		return []command{{"clip.exe", nil}}
	}
	var c []command
	if getenv("WAYLAND_DISPLAY") != "" {
		c = append(c, command{"wl-copy", nil})
	}
	if getenv("DISPLAY") != "" {
		c = append(c, command{"xclip", []string{"-selection", "clipboard"}}, command{"xsel", []string{"--clipboard", "--input"}})
	}
	if getenv("WSL_DISTRO_NAME") != "" {
		c = append(c, command{"clip.exe", nil})
	}
	return c
}

// Copy puts text on the system clipboard. It reports false when no clipboard
// program worked, in which case the caller should fall back to asking the
// terminal (OSC 52).
func Copy(text string) bool {
	for _, c := range commands(runtime.GOOS, os.Getenv) {
		path, err := exec.LookPath(c.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, c.args...)
		in := text
		if c.name == "clip.exe" {
			in = utf16LE(text) // clip.exe mangles UTF-8
		}
		if c.name == "pbcopy" {
			// pbcopy assumes Mac Roman unless the locale says otherwise.
			cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
		}
		cmd.Stdin = strings.NewReader(in)
		if cmd.Run() == nil {
			return true
		}
	}
	return false
}

func utf16LE(s string) string {
	b := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return string(b)
}
