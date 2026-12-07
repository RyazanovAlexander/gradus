# DEBT.md — debt of gradus

What was put off on purpose: its risk and when to return to it
([RUN.md](../RUN.md), rule 3).

- Never read whole: take the rows the task names — `grep -n '^| D4 ' run/DEBT.md`
  — and those `grep -n` finds by the paths and parts the task changes —
  `grep -n 'internal/journal' run/DEBT.md` (`RUN.md`, rule 2).
- A row is what a task leaves open and holds only what is open: drop a closed
  part, delete the row once it is closed.
- "From" names the task the row came from. "When to return" names an event or
  a task, not "later".
- Numbers are not reused: next — D2.

## Debt

| ID | Debt | From | Risk while open | When to return |
|---|---|---|---|---|
| D1 | `tools/mockup/serve.mjs` does not check the `Host` header: a page that rebinds its domain to 127.0.0.1 reads the mockup's files while `just mockup` runs. Fix: answer 403 unless the host is `127.0.0.1:<port>` or `localhost:<port>`, with a test that fails first | T01, the review | low: the files are a synthetic mockup, served only while the owner runs `just mockup` | T07, when CI takes `mockup-test`, or the next change of `tools/mockup/` |
