// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package version

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestVersionAndReleases(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("Version %q is not MAJOR.MINOR.PATCH", Version)
	}
	if len(Releases) == 0 || Releases[0].Version != Version {
		t.Fatal("Releases[0] must describe the current Version")
	}
	seen := map[string]bool{}
	for _, r := range Releases {
		if seen[r.Version] || r.Name == "" || len(r.Notes) == 0 ||
			!regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(r.Date) {
			t.Fatalf("bad release entry %+v", r)
		}
		seen[r.Version] = true
	}
	if got := String(); got != Version+` "`+ReleaseName()+`"` {
		t.Fatalf("String() = %q", got)
	}
	rep := strings.Join(Report(false), "\n")
	for _, want := range []string{"KooperType " + Version, "Release:     " + ReleaseName(), "Released:    " + ReleaseDate(), "Platform:", "Go:", RepoURL} {
		if !strings.Contains(rep, want) {
			t.Fatalf("version report lacks %q:\n%s", want, rep)
		}
	}
	if strings.Contains(rep, "`") {
		t.Fatal("plain version report contains highlight ticks")
	}
	if !strings.Contains(strings.Join(Report(true), "\n"), "`"+Version+"`") {
		t.Fatal("highlighted report doesn't mark the version")
	}
}

func TestReadmeMentionsVersion(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), Version) {
		t.Fatalf("README.md does not mention version %s", Version)
	}
}

func TestReleaseNotesMarkdown(t *testing.T) {
	md, err := ReleaseNotesMarkdown("v" + Version)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"**KooperType " + Version + " — " + ReleaseName() + "**", "\n### ", "\n- ", "`kt --version`"} {
		if !strings.Contains(md, want) {
			t.Fatalf("release notes lack %q:\n%s", want, md)
		}
	}
	if strings.ContainsAny(md, "•─") {
		t.Fatalf("release notes contain viewer markup:\n%s", md)
	}
	if _, err := ReleaseNotesMarkdown("0.0.1"); err == nil {
		t.Fatal("expected an error for an unknown version")
	}
}

func TestWhatsNew(t *testing.T) {
	lines := WhatsNew()
	if len(lines) < 3 || lines[0] != "`Version "+Version+" — "+ReleaseName()+" ("+ReleaseDate()+")`" {
		t.Fatalf("What's new starts %q", lines)
	}
}
