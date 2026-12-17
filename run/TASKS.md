# TASKS.md — tasks outside an epic of gradus

The open tasks that belong to no epic, each as its body, in Russian
([RUN.md](../RUN.md), "Task body").

- Never read whole: a session reads only its own task.
  `grep -n '^#### T' run/TASKS.md` lists them;
  `awk '/^#### T07\./{p=1;print;next} /^#### /{p=0} p' run/TASKS.md` gives one
  body.
- A new task outside an epic goes here as a body. Its number is the next free
  one, which `RUN.md` names under "Numbers"; raise it there in the same change.
- There is no table here, so a body opens with «Кто», «План» and, if any,
  «Зависит от», and a task is open while its body is here. A deferred one
  stays, with «Отложено (дата)»: the reason and when to return. A task
  deferred in an epic comes here when the epic is archived (`RUN.md`,
  "Epics").
- When the task is done, or the owner decides not to do it, its body leaves
  for `docs/plan/TASKS.md` (`RUN.md`, rule 6 and "Statuses").

## Tasks outside an epic
