# Security policy

## Supported versions

Security fixes are made for the latest release. Please upgrade to it before
reporting a problem.

| Version | Supported |
|---|---|
| 1.0.x (latest) | Yes |
| Earlier development builds | No |

## Reporting a vulnerability

Please **do not report security problems in public issues**. Instead, report
them privately, either way:

- with GitHub's **[Report a vulnerability](https://github.com/colboycolinmeeks/koopertype/security/advisories/new)**
  form (the repository's **Security** tab), or
- by email to [support@colinmeeks.com](mailto:support@colinmeeks.com), with
  "KooperType security" in the subject.

Please include:

- the version (`kt --version`) and operating system;
- what the problem is and what an attacker could do with it;
- steps or a file that reproduces it.

KooperType is maintained by one person in their own time, so there is no
guaranteed response time. You should hear back within a week. Once the
problem is confirmed, a fix will be released as soon as practical, and you
will be credited in the release notes unless you would rather not be.

## What counts as a vulnerability

KooperType is a viewer: showing a file should never do anything but show it.
Examples of things to report privately:

- viewing a file causing code to run, files to be written, or a crash or hang
  that can be triggered on purpose;
- content of a file reaching the terminal as control or escape sequences
  (KooperType replaces them with `·`), which could change the terminal's
  state or fake what is on screen;
- release downloads that don't match `SHA256SUMS`.

### By design

- Copying runs the system clipboard program (`pbcopy`, `wl-copy`, `xclip`,
  `xsel` or `clip.exe`) found on your `PATH`, and otherwise asks the terminal
  to set the clipboard (OSC 52). Whatever is first on your `PATH` under those
  names is trusted.
- Files are read with your permissions; KooperType can show anything you can
  read.
