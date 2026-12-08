# Security policy

## Supported versions

gradus has no releases yet. Fixes go to `main`, and only the latest commit of
`main` is supported.

## Reporting a vulnerability

Please do not open a public issue for a vulnerability. Report it privately
through GitHub:
[Report a vulnerability](https://github.com/RyazanovAlexander/gradus/security/advisories/new)
(the Security tab of the repository).

Say what you found, how to reproduce it and at which commit.

gradus is maintained by one person. Expect a first reply within 7 days. A
confirmed vulnerability is fixed on `main` and published as a security
advisory of the repository, with credit to you unless you ask otherwise.
Please keep the report private until the fix is on `main`, or until 90 days
have passed since the report.

## What counts

gradus runs on the learner's machine and lets a model run commands and write
files there. By design the model runs only the commands the teacher's
allowlist names and reads and writes files only inside the `workspace/` of
the course it works in; each command, and the code it runs, runs in a
sandbox of the OS — Landlock with a seccomp filter on Linux, `sandbox-exec`
on macOS — with an environment of gradus's own, that writes only in that
workspace and a cache of gradus's own, reads only those, the toolchain and
what a program needs to start — not `/proc` —, and creates no socket, and
where there is no such sandbox no command runs (entry 31 of `docs/DECISIONS.md`); an engine the learner signed in to, Claude Code or Codex, runs with
gradus's tools only — and, for Codex, the three tools of its own that read
the resources of gradus's MCP server, which serves none (entry 27 of
`docs/DECISIONS.md`) — and with its telemetry switched off; the learner's API
key leaves the machine only in the call to the provider the learner chose;
gradus never touches the credentials of the learner's engines, Claude Code
or Codex; and the web panel is served to the local machine only. A way
around any of these is a vulnerability:

- a command run outside the allowlist, or a file read or written outside
  the `workspace/` of the course, by the model's output or by a teacher
  folder;
- a command, or the code it runs, that gets past its sandbox: reads the
  learner's files beyond the toolchain and the workspace, writes outside the
  workspace and gradus's cache, reaches the network or a socket file,
  signals a process outside the sandbox, sees a variable of the learner's
  environment — an API key among them —, or runs where there is no
  sandbox;
- an engine started by gradus with a tool or a plugin that is not gradus's
  or accepted, or with its telemetry on;
- the learner's API key sent anywhere but to the provider the learner chose,
  or written to the journal, a log or the workspace;
- the credentials of the learner's engines read, stored or passed on by
  gradus;
- the panel reached or driven from outside the machine, or by another site
  open in the learner's browser.

A mistake the model makes in teaching or in a verdict is not a vulnerability:
the design tolerates it.
