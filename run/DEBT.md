# DEBT.md — debt of gradus

What was put off on purpose: its risk and when to return to it
([RUN.md](../RUN.md), rule 3).

- Never read whole: take the rows the task names — `grep -n '^| D42 ' run/DEBT.md`
  — and those `grep -n` finds by the paths and parts the task changes —
  `grep -n 'internal/journal' run/DEBT.md` (`RUN.md`, rule 2).
- A row is what a task leaves open and holds only what is open: drop a closed
  part, delete the row once it is closed.
- "From" names the task the row came from. "When to return" names an event or
  a task, not "later".
- Numbers are not reused: next — D43.

## Debt

| ID | Debt | From | Risk while open | When to return |
|---|---|---|---|---|
| D42 | On Anthropic's own API the turns of the current lesson are written to the cache again in each call of its chat: the adapter's third mark, in `internal/provider/anthropic`, stands on the last message, after today's date, before which the next call puts new turns, so no later call finds what it wrote (entry 33 of `docs/DECISIONS.md`, "Measured on Anthropic's own API"). The format allows a fourth mark, before the date and the route, which would let the next call read them. | T165 | about 8,500 tokens a call written again in the probe, right after a lesson opened, at 1.25 of the price of input in place of a twentieth, and more as the lesson grows | when a learner's cost on Anthropic's API comes up, or the marks of the cache or the tail of the context change |
