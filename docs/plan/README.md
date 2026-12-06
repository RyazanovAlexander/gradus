# The archives of the plan

What is done leaves [RUN.md](../../RUN.md) and `run/` for this folder, so that
the plan holds only what is open (`RUN.md`, rule 6 and "Epics"). The archives
are in Russian, as the bodies they hold.

- Never read an archive whole: take the task cited —
  `grep -n '^#### T03\.' RUN.md run/TASKS.md docs/plan/*.md`.
- A body is moved verbatim, with only its relative links fixed for the new
  place. Nothing here is rewritten afterwards, but for a body that goes back
  to the plan: a task that failed the owner's review.

## `E<n>.md` — an epic

The first task of the epic that is closed creates the file; each later one
appends its body at the end.

```markdown
# Эпик E<n>. <название>

## Задачи

#### T<nn>. <название>

#### T<nn>. <название>
```

When the epic is done, its description and its table of tasks go between the
title and «Задачи», under a first line that names the day:
«Сделан <дата>, перенесён из RUN.md дословно».

## `TASKS.md` — the tasks outside an epic

The first such task that is closed creates the file with the title
`# Задачи вне эпика`; each later one appends its body at the end.
