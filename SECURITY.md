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
allowlist names and writes only inside the `workspace/` of the course it
works in; an engine the learner signed in to, Claude Code or Codex, runs with
gradus's tools only — and, for Codex, the three tools of its own that read
the resources of gradus's MCP server, which serves none (entry 27 of
`docs/DECISIONS.md`) — and with its telemetry switched off; the learner's API
key leaves the machine only in the call to the provider the learner chose;
gradus never touches the credentials of the learner's engines, Claude Code
or Codex; and the web panel is served to the local machine only. A way
around any of these is a vulnerability:

- a command run outside the allowlist, or a file written outside the
  `workspace/` of the course, by the model's output or by a teacher folder;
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
