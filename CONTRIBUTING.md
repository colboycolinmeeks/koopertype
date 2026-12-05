# Contributing to KooperType

Thanks for your interest in KooperType! Bug reports, ideas, documentation
fixes, new file types and code are all welcome.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to help

- **Report a bug:** open an [issue](https://github.com/colboycolinmeeks/koopertype/issues/new/choose).
  Include the output of `kt --version`, your terminal and operating system,
  and the steps that cause it. If a particular file shows wrongly, attach it
  or a cut-down copy if you can.
- **Suggest a feature:** open an issue describing what you want to do and
  why.
- **Add a file type:** often a one-line change; see
  [docs/development.md](docs/development.md#adding-a-file-type).
- **Fix something:** issues labelled `good first issue` are a good start.
  For anything bigger than a small fix, please open an issue first so we can
  agree on the approach before you spend time on it.
- **Security problems:** please **don't** open a public issue; see
  [SECURITY.md](SECURITY.md).

## Development setup

You need Go (see `go.mod`; Go downloads a newer toolchain automatically if
needed), `make`, and a terminal.

```sh
git clone https://github.com/colboycolinmeeks/koopertype.git
cd koopertype
make            # builds ./bin/kt
make check      # gofmt check, go vet and the tests: what CI runs
./bin/kt examples/sample.md
```

[docs/development.md](docs/development.md) explains the code layout, how the
viewer fits together, how the tests work and how to add a file type.

## Making a change

1. Fork the repository and create a branch from `main`.
2. Make your change, with tests. The UI tests drive a real viewer on a
   simulated screen, so most behaviour can be tested; see
   [docs/development.md](docs/development.md#testing).
3. Keep the documentation in step:
   - user-visible behaviour: [docs/user-guide.md](docs/user-guide.md), the
     help screen (`internal/ui/help.go`) and, if it matters to new users,
     [README.md](README.md);
   - a dependency change: run `make docs`, which regenerates
     `THIRD_PARTY_LICENSES.md` and `CHANGELOG.md`.
4. Run `make check`. Tests fail if generated docs are out of date or if a Go
   file lacks the licence header.
5. Open a pull request and fill in the template.

### Code style

- `gofmt` formatting (`make fmt`), and `go vet` clean.
- Every Go file starts with the licence header:

  ```go
  // Copyright 2026 Colin Meeks
  // SPDX-License-Identifier: Apache-2.0
  ```

  Keep that header in files you change. You keep the copyright in your own
  contributions; there is no CLA to sign.
- Prefer small, focused pull requests. Commit messages in the style
  `feat: …`, `fix: …`, `docs: …` are appreciated but not required.
- KooperType only ever reads files. Changes that write to or modify the file
  being viewed won't be accepted.
- New dependencies need a good reason, and must have a licence compatible
  with Apache 2.0 (MIT, BSD, Apache 2.0 and similar).

### Release notes

If your change is something users will notice, add a line to the notes of
the next release at the top of `Releases` in
[internal/version/version.go](internal/version/version.go), or mention it in
the pull request and the maintainer will. Those notes become **What's new**
in the viewer, `CHANGELOG.md` and the GitHub release description.

## Licence

KooperType is licensed under the [Apache License 2.0](LICENSE). Under
section 5 of that licence, any contribution you intentionally submit for
inclusion (for example as a pull request) is licensed under the same terms,
unless you clearly state otherwise. Only submit work that you wrote or have
the right to submit under this licence.
