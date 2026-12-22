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
the course it works in, and writes no setting of the IDE — nothing under
`.vscode/`, no `*.code-workspace`; each command, and the code it runs, runs
in the course's container — with no network, no capability, no new
privileges, a read-only root, as the learner's uid, with only that
workspace, a cache volume of gradus's own and its own temporary folders
writable, and nothing of the learner's home or environment —, by `docker
exec`, with its limit of time enforced inside it, and where there is no
container no command runs (entry 35 of `docs/DECISIONS.md`); the IDE,
code-server in that container, is reached only through gradus, on an origin
of the course's own, `<course id>.localhost`, whose script can neither read
gradus's pages and API nor change anything through them (entry 45);
an engine the learner signed in to, Claude Code or Codex, runs with
gradus's tools only — and, for Codex, the three tools of its own that read
the resources of gradus's MCP server, which serves none (entry 27 of
`docs/DECISIONS.md`) — and with its telemetry switched off; the learner's API
key leaves the machine only in the call to the provider the learner chose;
gradus never touches the credentials of the learner's engines, Claude Code
or Codex; and the web panel is served to the local machine only. A way
around any of these is a vulnerability:

- a command run outside the allowlist, a file read or written outside the
  `workspace/` of the course, or a setting of the IDE written, by the
  model's output or by a teacher folder;
- a kit of the learner's own built, run or told to the model though the
  learner did not confirm its files as they are, or confirmed by anything but
  the learner's action (entry 45);
- a command, or the code it runs, that gets past the course's container:
  reads the learner's files beyond the workspace, writes outside the
  workspace and gradus's cache, reaches the network or a socket of the
  machine, gains a capability or root, sees a variable of the learner's
  environment — an API key among them —, outlives its limit of time in the
  group it started in, or runs where there is no container;
- an engine started by gradus with a tool or a plugin that is not gradus's
  or accepted, or with its telemetry on;
- the learner's API key sent anywhere but to the provider the learner chose,
  or written to the journal, a log or the workspace;
- the credentials of the learner's engines read, stored or passed on by
  gradus;
- the panel or the IDE reached or driven from outside the machine, or by
  another site open in the learner's browser;
- the panel, its API or the IDE of another course read or driven by the page
  of a course's IDE, whatever program of the container answers it. That page
  may reach the internet from the learner's browser: a policy hinders it and
  is no boundary (entry 45).

A mistake the model makes in teaching or in a verdict is not a vulnerability:
the design tolerates it.
