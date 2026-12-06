# Instructions for coding agents

## What this is

`gradus` is a local, single-user AI tutor. An LLM leads a learner through a
subject in short iterations (a little theory, hands-on practice, a check) and
reshapes the learning route as it goes. The first subject is concurrency in Go.

There is no code yet. The design is in `docs/`.

## Read first

1. `docs/DESIGN.md` — goal, principles, core loop, architecture, stack, open
   questions.
2. `docs/DECISIONS.md` — what was decided, why, and what was rejected.

## Rules

- **Do not reintroduce rejected options.** `docs/DECISIONS.md` lists them. If
  you think one should come back, say so and explain what changed; do not just
  build it.
- **Respect the status of each decision.** "Accepted" is settled. "Proposed" is
  the default direction but needs the owner's confirmation before it is built
  as a fixed part of the system. "Deferred" means do not design it yet.
- **No server, no multi-user, no accounts.** Everything runs on the learner's
  machine. The only network call is to the LLM API with the learner's key.
- **Do not hard-code pedagogy.** Code handles state, safety and execution. The
  model decides what to teach next, how to verify, and when to revisit. Do not
  add fixed schedules, fixed task formats or fixed scoring rules.
- **Do not call the LLM outside the agreed triggers.** No calls on file save or
  on a timer.
- **The journal is append-only.** Never rewrite or delete entries in
  `state/journal.jsonl`. Derived files are rebuilt from it.
- **Keep the execution boundary.** Commands the model runs must come from the
  teacher's allowlist; file writes stay inside `workspace/`.
- **Ask before adding a dependency.** The harness is meant to stay thin.

## When a decision changes

Update `docs/DECISIONS.md` (add or amend an entry, keep the rejected option and
the reason) and `docs/DESIGN.md` in the same change.
