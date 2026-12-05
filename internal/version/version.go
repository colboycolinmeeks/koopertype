// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

// Package version holds the KooperType release number, the release notes
// shown under "What's new", and the build information printed by
// `kt --version`.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Version is the KooperType release number (semantic versioning). Bump it,
// and add an entry at the top of Releases, for every release. The Makefile
// reads it from this file.
const Version = "1.0.0"

// RepoURL is the project's home on GitHub.
const RepoURL = "https://github.com/colboycolinmeeks/koopertype"

// BuildDate is set at build time by the Makefile
// (-ldflags "-X github.com/colboycolinmeeks/koopertype/internal/version.BuildDate=...").
var BuildDate = ""

// Release describes one version for the "What's new" screen.
type Release struct {
	Version string
	Name    string
	Date    string
	// Notes are lines of text. "── Title ──" starts a section, "•" a bullet
	// and `backquotes` mark keys and commands.
	Notes []string
}

// Releases lists every release, newest first. Releases[0] must be Version.
var Releases = []Release{
	{
		Version: "1.0.0",
		Name:    "First Release",
		Date:    "2026-12-05",
		Notes: []string{
			"The first public release of KooperType.",
			"",
			"── Viewing ──",
			"  • The white-on-blue look of KooperEdit, with line numbers.",
			"  • Markdown: headings, lists, tables, quotes and coloured code blocks.",
			"  • JSON: re-indented and coloured; key order and numbers kept as written.",
			"  • JavaScript and TypeScript: coloured, with the layout unchanged.",
			"  • `Tab` switches between the formatted view and the file as it is.",
			"  • UTF-8, UTF-16 and 8-bit files, LF, CRLF and CR line ends, up to 512 MB.",
			"",
			"── Finding and copying ──",
			"  • Find (`/`), next and previous match (`n` `N`), go to line (`g`).",
			"  • Select with the mouse, `Shift`+arrows or `v` / `V`; `c` copies.",
			"  • Copying uses pbcopy, wl-copy, xclip, xsel or clip.exe, or OSC 52.",
			"",
			"── Files ──",
			"  • A file list to pick from: `kt` or `kt FOLDER`, with type-to-filter.",
			"  • Standard input: `git diff | kt -`.",
			"  • Switches such as `-json` or `-md` choose the file type.",
			"",
			"── Also ──",
			"  • Black and white: `kt -bw`, `m` in the viewer, or set NO_COLOR.",
			"  • The version on the opening screen; What's new is `F1` then `N`.",
			"  • `kt --version` shows the version, release and build information.",
		},
	},
}

// ReleaseName is the name of the current release, e.g. "First Release".
func ReleaseName() string {
	if r := current(); r != nil {
		return r.Name
	}
	return ""
}

// ReleaseDate is the date of the current release (YYYY-MM-DD).
func ReleaseDate() string {
	if r := current(); r != nil {
		return r.Date
	}
	return ""
}

func current() *Release {
	for i := range Releases {
		if Releases[i].Version == Version {
			return &Releases[i]
		}
	}
	return nil
}

// String is the one-line version, e.g. `1.0.0 "First Release"`.
func String() string {
	if n := ReleaseName(); n != "" {
		return fmt.Sprintf("%s %q", Version, n)
	}
	return Version
}

// BuildInfo describes the binary: the git commit it was built from (when
// Go recorded it), the build date, the Go version and the platform.
type BuildInfo struct {
	Commit    string // short commit hash, "" if unknown
	Dirty     bool   // built from a working tree with uncommitted changes
	BuildDate string
	GoVersion string
	Platform  string
}

// GetBuildInfo collects the build information for this binary.
func GetBuildInfo() BuildInfo {
	bi := BuildInfo{BuildDate: BuildDate, GoVersion: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH}
	if info, ok := debug.ReadBuildInfo(); ok {
		// `go install …@version` records the module version but no git
		// details; a pseudo-version such as v1.0.1-0.2026…-abcdef123456
		// still names the commit.
		if v := info.Main.Version; v != "" && v != "(devel)" {
			bi.Commit = v + " (go install)"
		}
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				bi.Commit = s.Value
				if len(bi.Commit) > 12 {
					bi.Commit = bi.Commit[:12]
				}
			case "vcs.modified":
				bi.Dirty = s.Value == "true"
			case "vcs.time":
				if bi.BuildDate == "" {
					bi.BuildDate = s.Value + " (commit time)"
				}
			}
		}
	}
	return bi
}

// Report is the multi-line text printed by `kt --version` and shown on the
// help screen. With ticks, the version is wrapped in `backquotes` for
// highlighting.
func Report(ticks bool) []string {
	hl := func(s string) string {
		if ticks {
			return "`" + s + "`"
		}
		return s
	}
	unknown := func(s string) string {
		if s == "" {
			return "unknown"
		}
		return s
	}
	bi := GetBuildInfo()
	commit := unknown(bi.Commit)
	if bi.Dirty {
		commit += " (modified)"
	}
	return []string{
		"KooperType " + hl(String()),
		"A text file viewer for the terminal.",
		"",
		"  Version:     " + hl(Version),
		"  Release:     " + unknown(ReleaseName()),
		"  Released:    " + unknown(ReleaseDate()),
		"  Commit:      " + commit,
		"  Built:       " + unknown(bi.BuildDate),
		"  Go:          " + bi.GoVersion,
		"  Platform:    " + bi.Platform,
		"",
		"Copyright 2026 Colin Meeks. Licensed under the Apache License 2.0.",
		"Source, releases and issues: " + RepoURL,
	}
}

// WhatsNew renders Releases for the What's new window.
func WhatsNew() []string {
	var out []string
	for i, r := range Releases {
		if i > 0 {
			out = append(out, "")
		}
		title := fmt.Sprintf("Version %s — %s (%s)", r.Version, r.Name, r.Date)
		out = append(out, "`"+title+"`", strings.Repeat("═", len([]rune(title))), "")
		for _, n := range r.Notes {
			if strings.HasPrefix(strings.TrimSpace(n), "──") {
				n = "`" + n + "`" // highlight section titles
			}
			out = append(out, n)
		}
	}
	return out
}

// ReleaseNotesMarkdown renders the notes for version (the current Version
// if empty) as Markdown, for the GitHub release page.
func ReleaseNotesMarkdown(version string) (string, error) {
	if version == "" {
		version = Version
	}
	version = strings.TrimPrefix(version, "v")
	for _, r := range Releases {
		if r.Version == version {
			return fmt.Sprintf("**KooperType %s — %s** (%s)\n\n", r.Version, r.Name, r.Date) +
				notesMarkdown(r.Notes), nil
		}
	}
	return "", fmt.Errorf("no release notes for version %q in internal/version/version.go", version)
}

// ChangelogMarkdown renders every release as CHANGELOG.md (`make docs`).
func ChangelogMarkdown() string {
	var sb strings.Builder
	sb.WriteString("# Changelog\n\n")
	sb.WriteString("<!-- Generated by `make docs` (kt --changelog) from Releases in internal/version/version.go. Do not edit by hand. -->\n\n")
	sb.WriteString("All notable changes to KooperType are listed here, newest first. The same\n")
	sb.WriteString("notes are shown in the viewer under **F1 → What's new**. Versions follow\n")
	sb.WriteString("[semantic versioning](https://semver.org); downloads are on the\n")
	sb.WriteString("[releases page](" + RepoURL + "/releases).\n")
	for _, r := range Releases {
		fmt.Fprintf(&sb, "\n## [%s](%s/releases/tag/v%s) — %s (%s)\n\n", r.Version, RepoURL, r.Version, r.Name, r.Date)
		sb.WriteString(notesMarkdown(r.Notes))
	}
	return sb.String()
}

// notesMarkdown converts release notes to Markdown: "── Title ──" lines
// become headings and "•" bullets become list items. Backquotes are already
// Markdown code.
func notesMarkdown(notes []string) string {
	var sb strings.Builder
	for _, n := range notes {
		t := strings.TrimSpace(n)
		switch {
		case strings.HasPrefix(t, "──"):
			fmt.Fprintf(&sb, "\n### %s\n\n", strings.TrimSpace(strings.Trim(t, "─ ")))
		case strings.HasPrefix(t, "•"):
			fmt.Fprintf(&sb, "- %s\n", strings.TrimSpace(strings.TrimPrefix(t, "•")))
		case t == "":
		default:
			fmt.Fprintf(&sb, "%s\n", t)
		}
	}
	return sb.String()
}
