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
- Numbers are not reused: next — D4.

## Debt

| ID | Debt | From | Risk while open | When to return |
|---|---|---|---|---|
| D2 | `tools/licenses/` takes into `NOTICE` every package of the lock that is not marked `dev`, an `optional` one too, and needs its license text in `node_modules/`. npm installs an optional package only on its own platform, so one of another platform fails `just notice` and `ci-web-licenses` as "not installed"; and a NOTICE made of what is installed would differ between amd64 and arm64. None of the `dependencies` has such a package yet. | T09 | none while no package the binary is built from has optional or platform packages | a `dependencies` package that brings optional or platform packages: decide whether NOTICE names them, and from where it takes their texts |
| D3 | gradus starts the learner's own Claude Code (and Codex, if built) under the learner's subscription. That is covered for a learner who runs gradus for themself; offering gradus to other learners with an engine inside it is the case of Anthropic's Commercial Terms, "Can customers offer Claude Code in their products?" (`docs/PROVIDERS.md`, "Anthropic's terms"), and of OpenAI's terms for Codex. | T11 | none while the owner is the only learner; once gradus is given to others, a breach of the vendors' terms | before gradus is first given to anyone but the owner: read the terms of that day and decide what an engine may do in gradus then |
