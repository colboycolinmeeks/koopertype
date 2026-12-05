# KooperType (`kt`)

[![CI](https://github.com/colboycolinmeeks/koopertype/actions/workflows/ci.yml/badge.svg)](https://github.com/colboycolinmeeks/koopertype/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/colboycolinmeeks/koopertype)](https://github.com/colboycolinmeeks/koopertype/releases/latest)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

**Version 1.0.0 — "First Release"** (2026-12-05)

A text file viewer for the terminal, in the spirit of the DOS-era `t.com`, with
the white-on-blue look of [KooperEdit](https://github.com/colboycolinmeeks/kooperedit).
It shows line numbers, formats Markdown and JSON, colours JavaScript and
TypeScript, and copies to the clipboard. It never changes the files it shows.

## Installing

**Download a release.** The [releases page](https://github.com/colboycolinmeeks/koopertype/releases/latest)
has archives for Linux, macOS (Intel and Apple Silicon), Windows and FreeBSD.
Unpack one and put `kt` (`kt.exe` on Windows) somewhere on your `PATH`:

```sh
tar -xzf kt-1.0.0-linux-amd64.tar.gz
sudo install kt-1.0.0-linux-amd64/kt /usr/local/bin/
```

Check the download against `SHA256SUMS` from the same page with
`sha256sum -c SHA256SUMS --ignore-missing` (`shasum -a 256 -c` on macOS).
The macOS binaries aren't signed: if macOS refuses to open `kt`, run
`xattr -d com.apple.quarantine kt` once.

**With Go:**

```sh
go install github.com/colboycolinmeeks/koopertype/cmd/kt@latest
```

**From source:**

```sh
git clone https://github.com/colboycolinmeeks/koopertype.git
cd koopertype
make                 # builds ./bin/kt
make install         # copies kt to /usr/local/bin (PREFIX=~/.local for your home dir)
```

## Using it

```sh
kt                    # pick a file from a list
kt notes.md           # view a file
kt ~/projects         # pick a file from that folder
kt -json data.txt     # treat a file as JSON
kt +120 main.ts       # start at line 120
git diff | kt -       # view standard input
kt --version          # version, release and build information
```

Try it on the samples in [`examples/`](examples): `kt examples/sample.md`.

**Esc** goes back to where you came from. A file named on the command line
closes the program; a file picked from the list (`kt` or `kt FOLDER`) goes back
to the list, where Esc quits. `q` or F10 in the viewer always quits.

**F1** lists the keys. From there, **N** shows what's new in this version and
**A** shows the version and build details. The version is also shown on the
opening screen.

| File type | Extensions | What you see |
|---|---|---|
| Markdown (`-md`) | md markdown mdown mkd | Headings, lists, tables, quotes, coloured code blocks |
| JSON (`-json`) | json jsonc jsonl ndjson geojson webmanifest | Re-indented and coloured; key order and numbers kept |
| JavaScript (`-js`) | js mjs cjs jsx | Coloured; layout unchanged |
| TypeScript (`-ts`) | ts mts cts tsx | Coloured; layout unchanged |
| Plain text (`-txt`) | everything else | The text as it is |

**Tab** switches between the formatted view and the file as it is. For
black and white instead of colours, start with `kt -bw` (or set `NO_COLOR`),
or press **m** in the viewer.

The [user guide](docs/user-guide.md) covers every key, switch and detail.

## Documentation

- [User guide](docs/user-guide.md): switches, file types, keys, the file list, copying
- [Development](docs/development.md): building, code layout, testing, adding a file type, releasing
- [Changelog](CHANGELOG.md): what changed in each release
- [Contributing](CONTRIBUTING.md), [Code of Conduct](CODE_OF_CONDUCT.md), [Security policy](SECURITY.md)

## Licence

KooperType is open source under the [Apache License 2.0](LICENSE). The
release binaries include third-party modules under their own permissive
licences; see [NOTICE](NOTICE) and
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).
