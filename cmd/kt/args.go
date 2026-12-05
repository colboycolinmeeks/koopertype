// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/colboycolinmeeks/koopertype/internal/format"
)

type options struct {
	file    string
	force   *format.Format
	line    int
	help    bool
	version bool
	mono    bool
}

// parseArgs reads the command line. Switches may come before or after the file
// name and take one dash or two.
func parseArgs(args []string) (options, error) {
	var o options
	setFile := func(s string) error {
		if o.file != "" {
			return errors.New("only one file can be viewed at a time")
		}
		o.file = s
		return nil
	}
	for i, a := range args {
		name := strings.TrimPrefix(strings.TrimPrefix(a, "-"), "-")
		switch {
		case a == "--":
			for _, f := range args[i+1:] {
				if err := setFile(f); err != nil {
					return o, err
				}
			}
			return o, nil
		case strings.HasPrefix(a, "+") && len(a) > 1 && isNumber(a[1:]):
			o.line, _ = strconv.Atoi(a[1:])
		case a == "-" || !strings.HasPrefix(a, "-"):
			if err := setFile(a); err != nil {
				return o, err
			}
		case name == "h" || name == "help" || name == "?":
			o.help = true
		case name == "v" || name == "version":
			o.version = true
		case name == "bw" || name == "mono":
			o.mono = true
		default:
			f := format.ByID(name)
			if f == nil {
				return o, fmt.Errorf("unknown switch %s (kt -h lists them)", a)
			}
			o.force = f
		}
	}
	return o, nil
}

func isNumber(s string) bool {
	_, err := strconv.ParseUint(s, 10, 31)
	return err == nil
}
