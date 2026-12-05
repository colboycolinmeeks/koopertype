# KooperType user guide

KooperType (`kt`) shows text files in the terminal. It never changes them.

## Starting it

```
kt                    pick a file from a list of the current folder
kt FILE               view a file
kt FOLDER             pick a file from that folder
kt -                  view standard input, e.g. git diff | kt -
kt +N FILE            start at line N
kt -SWITCH FILE       choose the file type yourself (see below)
kt -bw, -mono         black and white instead of colours
kt -h, --help         list the switches
kt -v, --version      show the version, release and build information
```

Switches take one dash or two, and may come before or after the file name.
Only one file can be viewed at a time; `--` ends the switches, so
`kt -- -odd-name` views a file called `-odd-name`.

`kt --version` prints:

```
KooperType 1.0.0 "First Release"
A text file viewer for the terminal.

  Version:     1.0.0
  Release:     First Release
  Released:    2026-12-05
  Commit:      …
  Built:       …
  Go:          …
  Platform:    linux/amd64
…
```

Please include it when you report a problem.

## The opening screen, help and what's new

- With no file named, `kt` opens the **file list**. Its bottom border shows
  the version and how to reach help and what's new.
- With a file named, the viewer's footer shows the version until you press a
  key.
- **F1** opens the help, which lists the keys. Inside it:
  - **N** shows **What's new**: the release notes of every version, newest
    first. The same notes are in [CHANGELOG.md](../CHANGELOG.md).
  - **A** shows **About**: the same details as `kt --version`.
  - Arrows, PgUp, PgDn, Home and End scroll; Esc or any other key closes the
    window and goes back to the one underneath.

## File types

| Switch | Extensions | What you see |
|---|---|---|
| `-md`, `-markdown` | md markdown mdown mkd | Headings, lists, tables, quotes, coloured code blocks |
| `-json` | json jsonc jsonl ndjson geojson webmanifest | Re-indented and coloured. Key order and numbers are kept as written |
| `-js`, `-javascript` | js mjs cjs jsx | Coloured as JavaScript; layout unchanged |
| `-ts`, `-typescript` | ts mts cts tsx | Coloured as TypeScript; layout unchanged |
| `-txt`, `-text`, `-plain` | everything else | The text as it is |

- A switch overrides the extension. It also applies to files picked from the
  list.
- **Tab** switches between the formatted view and the file as it is.
- JSON that doesn't parse (comments, mistakes) keeps its own layout and colour,
  and the message at the bottom says which line is at fault.
- In Markdown the line numbers are those of the source file. Formatted JSON is
  numbered as displayed.
- UTF-8, UTF-16 and 8-bit files, and LF, CRLF and CR line ends, all work.
- Files up to 512 MB open; JavaScript and TypeScript colouring stops at 1 MB.
- Control characters and terminal escape sequences in a file are shown as
  `·`, never passed to the terminal.

## Keys in the viewer

| | |
|---|---|
| `↑` `↓` `←` `→` `PgUp` `PgDn` `Home` `End`, wheel | Scroll |
| `g`, `Ctrl-G` | Go to line |
| `/`, `Ctrl-F`, `F7` | Find. Case only matters if you type a capital |
| `n` / `N`, `F3` | Next / previous match |
| drag, double-click, triple-click | Select characters, a word, a line |
| `Shift`+arrows | Select with the keyboard |
| `v` / `V` | Mark characters / whole lines, for terminals that keep `Shift`+arrows |
| `a`, `Ctrl-A` | Select everything |
| `c`, `Ctrl-C`, right-click | Copy the selection |
| `Tab`, `F2` | Formatted view / file as it is |
| `w` / `l` | Wrap long lines / line numbers |
| `m` | Black and white / colour |
| `o`, `Backspace` | Open another file |
| `r`, `F5` | Reload |
| `F1` | Help; then `N` for what's new, `A` for about |
| `Esc` | Back to the file list, or quit if you named a file |
| `q`, `F10` | Quit |

In a dialog, Esc just closes the dialog.

## The file list

| | |
|---|---|
| `↑` `↓` `PgUp` `PgDn` `Home` `End`, wheel | Move |
| `Enter`, double-click, `→` on a folder | Open |
| type | Filter the list; `Backspace` removes a letter |
| `←`, `Backspace` | Up a folder |
| `~` | Home folder |
| `/` | Root folder |
| `.` | Show or hide hidden files |
| `F1` | Help |
| `Esc` | Quit, or back to the file you were viewing |

## Black and white

KooperType normally uses KooperEdit's white-on-blue colours. For black and
white (white on black, with bold, italic, underline and reverse video in
place of colour):

- start it with `-bw` or `-mono`, e.g. `kt -bw notes.md`;
- press **m** in the viewer to switch between black and white and colour;
- or set the [`NO_COLOR`](https://no-color.org) environment variable, which
  KooperType honours. It also starts in black and white on a terminal that
  has no colours.

To make it the default, add an alias to your shell's start-up file:
`alias kt='kt -bw'`.

## Copying

Copying uses `pbcopy` (macOS), `wl-copy` (Wayland), `xclip` or `xsel` (X11), or
`clip.exe` (Windows and WSL). Over SSH, or if none of those is there, it asks
the terminal to set the clipboard (OSC 52), which most modern terminals
support.
