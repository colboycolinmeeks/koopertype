# Development

## Building and testing

You need Go (see `go.mod`; Go downloads a newer toolchain automatically if
needed) and `make`. Run `make help` for every target.

| Target | What it does |
|---|---|
| `make` / `make build` | Build `bin/kt`, stamping the build date (the version comes from `internal/version/version.go`) |
| `make run ARGS="file.txt"` | Build and run |
| `make debug` | Build with debug symbols and the race detector |
| `make test` / `make test-race` | Run the tests |
| `make cover` | Coverage summary, plus `coverage.html` |
| `make bench` | Run the benchmarks |
| `make check` | Format check, `go vet` and the tests, as CI runs them |
| `make fmt` / `make lint` | `gofmt`; `golangci-lint` or `staticcheck` if installed, otherwise `go vet` |
| `make docs` | Regenerate `CHANGELOG.md` and `THIRD_PARTY_LICENSES.md` |
| `make licenses` | Regenerate just `THIRD_PARTY_LICENSES.md` (run it after changing dependencies) |
| `make version` | Print the version that will be built |
| `make release` | Cross-compile into `dist/` for Linux, macOS, Windows and FreeBSD |
| `make package` | `make release`, then archives, `SHA256SUMS` and `RELEASE_NOTES.md` in `dist/` (what GitHub releases publish) |
| `make install` / `make uninstall` | Install to `$(PREFIX)/bin` (default `/usr/local`) |
| `make deploy` | Copy `bin/kt` to `$(DEPLOY_DIR)` |
| `make clean` | Remove build output |

`CHANGELOG.md` and `THIRD_PARTY_LICENSES.md` are generated. Tests (and CI)
fail if they don't match the code, so run `make docs` after changing release
notes or dependencies. Every Go file must start with the licence header (see
[CONTRIBUTING.md](../CONTRIBUTING.md#code-style)).

## Layout

```
cmd/kt/                 the kt command
  main.go               start-up: usage, loading the file, screen setup
  args.go               command line parsing
internal/version/       version number, release notes, build information
internal/textfile/      loading files: encodings, line ends, size limits
internal/format/        file types: turning a file into styled lines
  format.go             the Formats list, View/Line/Span, plain text
  markdown.go           Markdown, laid out to the screen width
  json.go               JSON, re-indented
  code.go               source code coloured by Chroma
internal/ui/            the terminal interface
  app.go                App: the screen, the stack of layers, the event loop
  viewer.go             the viewer: state, rendering in the background, layout
  viewer_draw.go        drawing the header, footer and text
  viewer_select.go      selecting and copying
  viewer_input.go       keys and the mouse
  viewer_search.go      find and go to line
  browser.go            the file list (the opening screen of `kt`)
  help.go               scrolling text windows: help, What's new, About
  prompt.go             one-line questions
  text.go               cell widths, clipping, word boundaries
  theme.go              colours
internal/clip/          the system clipboard
examples/               sample files to try the viewer on
scripts/                build helpers (third-party licence list)
docs/                   user and developer documentation
.github/                CI, release workflow, issue and PR templates
```

## How it fits together

**Loading.** `textfile.Load` reads a file, works out its encoding (UTF-8,
UTF-16, or 8-bit), normalises line ends and splits it into lines. Errors are
reported before the screen is touched, so they appear in the shell.

**Formatting.** A `format.Format` turns a `textfile.File` into a
`format.View`: lines of text with `Span`s saying what kind each piece is
(keyword, string, heading…). Formats know nothing about colours; the UI maps
each `Kind` to a style in `theme.go`. Large files are rendered in the
background and the viewer shows plain text in the meantime.

**Layers.** The `App` holds a stack of layers (the file list, the viewer,
dialogs). Each layer draws itself and takes input when it is on top. `push`
and `pop` open and close them, so Esc naturally goes back to whatever was
underneath.

## Testing

The UI tests drive a real `App` on `tcell.SimulationScreen`:

```go
func TestSomething(t *testing.T) {
	x := view(t, "a.txt", "hello\nworld\n")
	x.keys("/", "world", tcell.KeyEnter)
	x.wantOnScreen("Line 2 of 2")
}
```

`x.keys` sends keys (strings are typed one rune at a time), `x.mouse`
clicks, and `x.row`, `x.screen` and `x.wantOnScreen` inspect the screen.

Tests also check that every Go file has the licence header, that
`CHANGELOG.md` and `THIRD_PARTY_LICENSES.md` are up to date, that the README
mentions the current version and that release notes fit an 80-column screen.

## Adding a file type

Add an entry to `Formats` in `internal/format/format.go`. Its ID becomes a
switch and its extensions are recognised. For a language Chroma knows that is
all it takes:

```go
{ID: "py", Name: "Python", Aliases: []string{"python"}, Exts: []string{"py"}, render: code("python")},
```

Add a test in `internal/format/format_test.go`, a sample in `examples/`, a
row to the table in [user-guide.md](user-guide.md), and a release note.

## Versions and releases

The version lives in one place, `internal/version/version.go`:

- `Version` is the release number (`MAJOR.MINOR.PATCH`, [semantic
  versioning](https://semver.org)).
- `Releases` lists every release, newest first, with its name, date and
  notes. **F1 → N (What's new)** shows these notes, `make docs` turns them
  into `CHANGELOG.md`, and the release workflow uses them as the GitHub
  release description. A test checks that `Releases[0]` matches `Version`.

The release number appears on the opening screen, on the help screen, in
**About**, and in `kt --version`. The git commit is taken from the build
information Go records (`go build` inside the repository), and `make` stamps
the build date with `-ldflags`.

### Publishing a release on GitHub

Releases are built and published by GitHub Actions
(`.github/workflows/release.yml`) when a version tag is pushed:

1. Change `Version` and add a new entry at the top of `Releases`; its notes
   become the release description.
2. Update the version mentioned in `README.md` (a test checks it).
3. Run `make docs` and `make check`, and commit.
4. Tag and push:

   ```sh
   git push
   git tag -a v1.0.1 -m "KooperType 1.0.1"
   git push origin v1.0.1
   ```

The workflow checks that the tag matches `Version` (it stops if not), runs
`make check`, then `make package`, and creates the release with:

- `kt-VERSION-OS-ARCH.tar.gz` for Linux (amd64, arm64), macOS (amd64,
  arm64) and FreeBSD, and `kt-VERSION-windows-ARCH.zip` for Windows (amd64,
  arm64), each holding `kt` with the README, changelog and licence files;
- `SHA256SUMS`, to check the downloads with `sha256sum -c SHA256SUMS`
  (`shasum -a 256 -c` on macOS).

Watch it under the repository's **Actions** tab, or with `gh run watch`. If
it fails, fix the problem, delete the tag (`git push --delete origin v1.0.1`
and `git tag -d v1.0.1`) and tag again.

`make package` builds the same files locally into `dist/`, and
`make release-notes` writes just `dist/RELEASE_NOTES.md`.
