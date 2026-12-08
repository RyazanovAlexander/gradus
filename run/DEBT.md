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
- Numbers are not reused: next — D7.

## Debt

| ID | Debt | From | Risk while open | When to return |
|---|---|---|---|---|
| D2 | `tools/licenses/` takes into `NOTICE` every package of the lock that is not marked `dev`, an `optional` one too, and needs its license text in `node_modules/`. npm installs an optional package only on its own platform, so one of another platform fails `just notice` and `ci-web-licenses` as "not installed"; and a NOTICE made of what is installed would differ between amd64 and arm64. None of the `dependencies` has such a package yet. | T09 | none while no package the binary is built from has optional or platform packages | a `dependencies` package that brings optional or platform packages: decide whether NOTICE names them, and from where it takes their texts |
| D3 | gradus starts the learner's own Claude Code (and Codex) under the learner's subscription. That is covered for a learner who runs gradus for themself; offering gradus to other learners with an engine inside it is the case of Anthropic's Commercial Terms, "Can customers offer Claude Code in their products?" (`docs/PROVIDERS.md`, "Anthropic's terms"), and of OpenAI's terms for Codex. | T11 | none while the owner is the only learner; once gradus is given to others, a breach of the vendors' terms | before gradus is first given to anyone but the owner: read the terms of that day and decide what an engine may do in gradus then |
| D4 | `internal/journal` keeps the number of the last entry in memory, for one process. Two processes of gradus over one folder of courses — started with two `-port` — could give two entries of one journal the same `seq`: nothing locks the file. | T13 | none while the learner runs one gradus; else a journal that fails its strict reading | a second process over the folder of courses becomes likely — gradus given to others, or work in the background: lock the journal, or the folder of courses |
| D5 | A journal whose last line was cut off — gradus or the machine stopped in the middle of an entry, or the disk failed during its write — fails its strict reading, and the course no longer opens; gradus offers no repair, and the append-only rule forbids cutting the line away. An entry is one write followed by fsync, so the window is small. | T13 | the course is lost to the interface until the line is fixed by hand | the first such journal, or before gradus is given to others: decide how a torn last line is set aside without rewriting the journal |
| D6 | `internal/provider/codex` is checked on Codex 0.174.0 against a fake Responses API, not on a ChatGPT plan: the owner has none. Not seen: what the plan's backend answers to the catalog of the model gradus writes (its required fields alone, no level of reasoning), how Codex tells a sign-in that expired and the limits of the plan, and which hosts it reaches with these switches (entry 27, "when the adapter of Codex was built"). | T19 | a learner with a plan may find `-provider codex` failing, or a failure told as "failed" rather than what to do; a host besides OpenAI's may be reached unseen | when the owner, or a learner who tries gradus, has a ChatGPT plan: run a course on `-provider codex` through a proxy, as T18 does for Claude Code |
