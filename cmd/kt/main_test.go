// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package main

import "testing"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args   []string
		file   string
		format string
		line   int
		fails  bool
	}{
		{args: nil},
		{args: []string{"a.txt"}, file: "a.txt"},
		{args: []string{"-json", "a.txt"}, file: "a.txt", format: "json"},
		{args: []string{"a.txt", "-ts"}, file: "a.txt", format: "ts"},
		{args: []string{"--javascript", "a"}, file: "a", format: "js"},
		{args: []string{"-md"}, format: "md"},
		{args: []string{"+12", "a"}, file: "a", line: 12},
		{args: []string{"+x"}, file: "+x"},
		{args: []string{"-"}, file: "-"},
		{args: []string{"--", "-json"}, file: "-json"},
		{args: []string{"-nope", "a"}, fails: true},
		{args: []string{"-bw", "a"}, file: "a"},
		{args: []string{"a", "--mono"}, file: "a"},
		{args: []string{"a", "b"}, fails: true},
	}
	for _, tt := range tests {
		o, err := parseArgs(tt.args)
		if (err != nil) != tt.fails {
			t.Errorf("%q: error %v", tt.args, err)
		}
		if tt.fails {
			continue
		}
		id := ""
		if o.force != nil {
			id = o.force.ID
		}
		if o.file != tt.file || id != tt.format || o.line != tt.line {
			t.Errorf("%q: got file %q, format %q, line %d", tt.args, o.file, id, o.line)
		}
	}
}

func TestErrorsBeforeScreen(t *testing.T) {
	if err := run([]string{"/no/such/file"}); err == nil {
		t.Error("missing file accepted")
	}
	if err := run([]string{"/dev/null"}); err == nil {
		t.Error("device accepted")
	}
}

func TestMonoSwitch(t *testing.T) {
	for _, args := range [][]string{{"-bw"}, {"--mono"}, {"a.md", "-bw"}} {
		o, err := parseArgs(args)
		if err != nil || !o.mono {
			t.Errorf("%q: mono %v, error %v", args, o.mono, err)
		}
	}
	if o, _ := parseArgs([]string{"a.md"}); o.mono {
		t.Error("mono without a switch")
	}
}
