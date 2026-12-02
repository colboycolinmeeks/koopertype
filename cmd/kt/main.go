// KooperType: a text file viewer for the terminal.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"

	"koopertype/internal/format"
	"koopertype/internal/textfile"
	"koopertype/internal/ui"
)

// version is overridden at build time by the Makefile (-ldflags -X main.version=...).
var version = "0.1.0-dev"

type options struct {
	file    string
	force   *format.Format
	line    int
	help    bool
	version bool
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

func usage(w io.Writer) {
	fmt.Fprintf(w, `KooperType %s - a text file viewer

Usage: kt [switches] [+line] [file | folder | -]

  kt               pick a file from a list
  kt FILE          view a file
  kt FOLDER        pick a file from that folder
  kt -             view standard input

  +N               start at line N
  -h, -help        show this help
  -v, -version     show the version

The kind of file is told from its extension. To choose it yourself:

`, version)
	for _, f := range format.Formats {
		fmt.Fprintf(w, "  %-20s %s (.%s)\n", "-"+strings.Join(append([]string{f.ID}, f.Aliases...), ", -"), f.Name, strings.Join(f.Exts, " ."))
	}
	fmt.Fprint(w, "\nInside the viewer, F1 lists the keys. Esc quits, or goes back to the list\nif that is where you picked the file.\n")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "kt:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	o, err := parseArgs(args)
	if err != nil {
		return err
	}
	switch {
	case o.help:
		usage(os.Stdout)
		return nil
	case o.version:
		fmt.Println("kt", version)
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
	if file != nil {
		app.Show(file, o.line)
	} else {
		app.Browse(dir)
	}
	app.Run()
	return nil
}
