// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// KooperType: a text file viewer for the terminal.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/colboycolinmeeks/koopertype/internal/format"
	"github.com/colboycolinmeeks/koopertype/internal/textfile"
	"github.com/colboycolinmeeks/koopertype/internal/ui"
	"github.com/colboycolinmeeks/koopertype/internal/version"
)

func usage(w io.Writer) {
	fmt.Fprintf(w, `KooperType %s — a text file viewer

Usage: kt [switches] [+line] [file | folder | -]

  kt               pick a file from a list
  kt FILE          view a file
  kt FOLDER        pick a file from that folder
  kt -             view standard input

  +N               start at line N
  -h, -help        show this help
  -bw, -mono       black and white (automatic when NO_COLOR is set)
  -v, --version    show the version, release and build information

The kind of file is told from its extension. To choose it yourself:

`, version.String())
	for _, f := range format.Formats {
		fmt.Fprintf(w, "  %-20s %s (.%s)\n", "-"+strings.Join(append([]string{f.ID}, f.Aliases...), ", -"), f.Name, strings.Join(f.Exts, " ."))
	}
	fmt.Fprint(w, "\nInside the viewer, F1 lists the keys and what's new. Esc quits, or goes back\nto the list if that is where you picked the file.\n")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "kt:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	// Used by the Makefile: `kt --release-notes [VERSION]` and `kt --changelog`.
	if len(args) > 0 {
		switch args[0] {
		case "--release-notes":
			v := ""
			if len(args) > 1 {
				v = args[1]
			}
			notes, err := version.ReleaseNotesMarkdown(v)
			if err != nil {
				return err
			}
			fmt.Print(notes)
			return nil
		case "--changelog":
			fmt.Print(version.ChangelogMarkdown())
			return nil
		}
	}
	o, err := parseArgs(args)
	if err != nil {
		return err
	}
	switch {
	case o.help:
		usage(os.Stdout)
		return nil
	case o.version:
		fmt.Println(strings.Join(version.Report(false), "\n"))
		return nil
	}

	// Load before touching the screen, so errors appear in the shell.
	var file *textfile.File
	dir := "."
	switch o.file {
	case "":
	case "-":
		file, err = textfile.Read(os.Stdin, "standard input")
	default:
		file, err = textfile.Load(o.file)
		if errors.Is(err, textfile.ErrIsDir) {
			dir, err = o.file, nil
		}
	}
	if err != nil {
		return err
	}

	scr, err := tcell.NewScreen()
	if err == nil {
		err = scr.Init()
	}
	if err != nil {
		return fmt.Errorf("cannot use this terminal: %w", err)
	}
	defer scr.Fini() // also restores the terminal if something panics

	app := ui.New(scr, o.force)
	if o.mono {
		app.SetMono(true)
	}
	if file != nil {
		app.Show(file, o.line)
	} else {
		app.Browse(dir)
	}
	app.Run()
	return nil
}
