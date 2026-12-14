# RUN.md — work plan of gradus

What gradus is and what it has still to decide —
[docs/DESIGN.md](docs/DESIGN.md); why — [docs/DECISIONS.md](docs/DECISIONS.md);
how every task ends — [AGENTS.md](AGENTS.md), "Finishing a task". This file is
the plan: small tasks, one at a time, each reviewed by the owner. Only the
current epic is in detail.

| What | Where |
|---|---|
| The current epic: its description, its table of tasks, their bodies | here, "Current epic" |
| Epics for later | [run/EPICS.md](run/EPICS.md) |
| Open tasks outside an epic | [run/TASKS.md](run/TASKS.md) |
| Debt: what was put off on purpose | [run/DEBT.md](run/DEBT.md) |
| Done epics and done tasks | the archives, [docs/plan/](docs/plan/README.md) |

Each file of `run/` opens with its own rules. There is no file of questions to
the owner: rule 3 says where a question goes.

**Language.** The rules and the tables of `run/` are in English, for the
session. The current epic — its description, its table and the bodies of its
tasks —, the bodies of `run/TASKS.md` and the archives are in Russian: the
owner writes them and reads them line by line.

## Rules

One task — one session: the next task starts after `/clear` or in a new
session, in the dev container. Its prompt is written by the session before:
the report of a task, and of the planning of an epic, ends with the prompt of
the next task, in Russian, ready to paste. It opens with «Выполни задачу T01
из RUN.md» and adds only what the plan does not hold yet: the branch, what the
owner decided in the session that the body does not say, what to look at
first. It does not retell the body. The last task of an epic writes no such
prompt: the next epic is the owner's choice ("Epics").

1. **Do only the named task.** Touch the files of other tasks only where it
   requires. One departure: the session first closes the findings on the
   previous task, as step 8 of "Finishing a task" in [AGENTS.md](AGENTS.md)
   says, and reports them apart from its own task.
2. **Read first:** [AGENTS.md](AGENTS.md) and the documents it names; the task
   — in "Current epic", or only its own body of `run/TASKS.md`, whose opening
   says how —; the sections and the entries the task cites. From
   `run/DEBT.md` take only the rows the task names and those `grep -n` finds
   by the paths it changes. Never read an archive whole: take the task cited.
3. **Never guess.** A conflict with the documents, or something missing: stop
   and ask in the session. What is still open when the task ends is a row or
   an entry, not text left in the task:
   - an open question of the design — [docs/DESIGN.md](docs/DESIGN.md), "Open
     questions";
   - a decision that waits for the owner — an entry of
     [docs/DECISIONS.md](docs/DECISIONS.md) with the status Proposed or
     Deferred;
   - what was put off on purpose — a row of [run/DEBT.md](run/DEBT.md);
   - anything else the owner has to answer — the report, under what is still
     open.
4. **A task is one review:** about 30–60 minutes of the owner's reading. A
   larger one: propose a split before starting.
5. **End as [AGENTS.md](AGENTS.md), "Finishing a task", says:** the checks,
   the review, no commit, the report.
6. **Close the task in the plan,** in the same change:
   - a task of an epic — its row: `[ ]` → `[x]`. A task outside an epic has
     no row: it is open while its body is in `run/TASKS.md`;
   - append «Сделано (дата)» to its body: what was done, how it was checked,
     what the review found or why there was none — a few lines;
   - move the body verbatim, relative links fixed, to the archive: a task of
     an epic — to `docs/plan/E<n>.md`; a task outside an epic — from
     `run/TASKS.md` to `docs/plan/TASKS.md`. The body does not stay behind: a
     search by its heading finds one body. The shape of an archive —
     [docs/plan/README.md](docs/plan/README.md).

**Statuses** of a row of the epic's table. `[ ]` not started; `[x]` done, the
executor marks it; `[-]` not done — the owner's decision, the body gets «Не
делаем (дата)» with the reason; `[?]` deferred — the owner's decision, the
body gets «Отложено (дата)» with the reason and when to return. A task that
fails the owner's review returns to `[ ]`, and its body comes back from the
archive with what to fix.

A task outside an epic keeps the same in its body: one the owner will not do
leaves for the archive with «Не делаем (дата)»; a deferred one stays in
`run/TASKS.md` with «Отложено (дата)»; one that fails the review comes back
there from the archive.

**Who.** «агент» — the agent does it, the owner reviews; «агент, читаю я» —
texts the owner reads line by line; «я + агент» — the owner does some of the
steps: decisions, sign-ins, the settings of GitHub and of the services.

**Plan.** «да» — plan mode first: the task needs decisions the documents do
not have, or may be larger than one review (rule 4); «—» — run at once.

**Epic.** The heading `## Current epic — E1. <название>`, then, in Russian:
«Результат», «Ветка», «Основа»; as needed «Не входит», «Риски», «Решено владельцем
(дата)»; the table of tasks; «Почему такой порядок»; the bodies of the tasks.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|

**Task body.** The heading `#### T01. <название>`, then, in Russian: «Цель»,
«Сделать», «Как проверить», «Разделы»; as needed «Не делать», «Решить при
планировании», «Мой шаг», «Риски»; from planning «Почему», «Решено владельцем
(дата)»; when done «Сделано (дата)» (rule 6). «Разделы» names what the task
rests on: sections of the documents, entries of the log, rows of the debt. A
task outside an epic has no row, so its body opens with what the row would
hold: «Кто», «План» and, if any, «Зависит от».

**Numbers.** Tasks are `T01`, epics `E1`, rows of the debt `D1`. Each kind
counts on its own, and a number is never reused, not even that of a task that
was not done. The next free one: of a task — **T73**, raised here by whoever
writes a task down; of an epic and of a row of the debt — in the opening of
its file. No program checks the numbers: the files' rules hold them.

**Citations.** A decision is «entry 20», a section is its document and its
heading, a row of the debt is «D3», a task is «T03». The number of a task, of
an epic or of a row of the debt stands only here, in `run/` and in
`docs/plan/`: code, comments and the other documents may name this file and
its rules, never such a number. To find a task:
`grep -n '^#### T03\.' RUN.md run/TASKS.md docs/plan/*.md`.

## Epics

- **The current epic** is the section below: its tasks in detail, run one at a
  time.
- **The next epic.** Once every task of the current one is closed — `[x]` or,
  by the owner's decision, `[-]` or `[?]` —, the owner picks the next from
  [run/EPICS.md](run/EPICS.md) and splits it with the agent, in plan mode,
  into tasks of one review each. Its description, its table and the bodies go
  below, and its row leaves `run/EPICS.md`.
- **A branch per epic.** The session that plans an epic makes its branch,
  `e<n>-<slug>`, and names it in the epic's description. The plan of the epic
  is the first commit on it, and each task is one commit more: the task with
  its closing in the plan (rule 6), made when the owner says so (AGENTS.md,
  "Finishing a task", step 6). A fix of the findings on the previous task
  (rule 1) is a commit of its own. The epic leaves its branch by one pull
  request.
- **A done epic** goes to `docs/plan/E<n>.md`. The bodies of its done tasks
  are there already (rule 6); its description, its table of tasks and the
  bodies of the tasks `[-]` move verbatim, relative links fixed, as
  [docs/plan/README.md](docs/plan/README.md) lays the archive out. «Этот
  файл» and «правило N» in what was moved mean this file as it was then.
- **What stays open.** The body of a task `[?]` moves to `run/TASKS.md` with
  its number, opened by «Кто», «План» and «Зависит от» of its row: a deferred
  task stays in the plan. The debt stays in `run/`. Until the next epic the
  section below reads "none" and names the last done one.

## Current epic — E9. Замечания по ходу тестирования

**Результат.** gradus исправлен и дополнен по тому, что владелец находит,
пользуясь им на стенде. Каждое замечание или новая потребность владельца
становится задачей этого эпика. Первая: курс можно удалить.

**Ветка.** `e9-testing`, от `main` после слияния PR #18 (E8). Первый
коммит — этот план, дальше по коммиту на задачу.

**Основа.** [AGENTS.md](AGENTS.md) и документы, которые он называет.
[README макета](draft/mockup/README.md): «What the owner decided»,
«What is open». Архив [docs/plan/E8.md](docs/plan/E8.md). Если задача
расходится с решением или с согласованной доской, сначала правятся
решение и кадр макета, потом код.

**Решено владельцем (2026-12-14).**

- Задачи идут последовательно: одна задача — одна сессия, ветка у эпика
  одна. Отчёт задачи заканчивается промптом следующей задачи для новой
  сессии.
- Каждая следующая задача владельца дописывается в эпик (T73 и дальше).
  Эпик закрывается, когда владелец так скажет.
- Курс можно удалить: после подтверждения gradus стирает папку курса с
  диска целиком, вместе с журналом и кодом уроков. Действие — в меню «…»
  карточки на «Мои курсы» и на странице курса.
- «В архив» не будет: вопрос макета закрыт без архива.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T72 | Удаление курса | я + агент | да | — |

**Почему такой порядок.** Задачи идут в том порядке, в каком владелец
их даёт.

## Задачи

#### T72. Удаление курса

**Цель.** Владелец (2026-12-14): нужен способ удалить курс. Сейчас курс
остаётся в «Мои курсы» навсегда, а его папку можно убрать только
руками.

**Сделать.**

- Решение: новая запись DECISIONS.md, Accepted: «Удалить» стирает
  папку курса с диска целиком, после подтверждения, вернуть нельзя;
  «В архив» не строится. Отклонённые варианты с причиной: перенос в
  корзину gradus (место не освобождается, вернуть можно только руками)
  и архив вместо удаления. Правило «The journal is append-only» не
  нарушается: оно о записях живого курса, а удаление курса — его конец;
  AGENTS.md говорит это одной фразой. Закрыть вопрос в записях 28 и 30,
  в DESIGN.md («State», «Open questions», п. 7) и в README макета («What
  is open», п. 3, и строка таблицы об «Удалить» и «В архив»).
- Сервер: `DELETE /api/courses/{id}`. Останавливает и удаляет контейнер
  курса, затем стирает его папку — только папку этого курса внутри папки
  курсов. Том Docker с кэшем сборок общий для всех курсов и остаётся.
  Открытые страницы курса узнают об удалении из его потока и уходят на
  «Мои курсы».
- Интерфейс: на карточке курса в «Мои курсы» — кнопка «…» с меню из
  одного пункта «Удалить»; на странице курса — то же действие. Перед
  удалением — диалог подтверждения: что будет стёрто и что вернуть
  нельзя; кнопка удаления цветом «Удалить» из «The look» (`#FF9B8F` в
  тёмной, `#C8382A` в светлой). После удаления — «Мои курсы». Слова — на
  английском и русском.
- Отличия от макета — меню «…» с одним пунктом вместо пяти, «…» на
  незакреплённой карточке — записать в README макета.

**Как проверить.** На стенде с отдельной папкой курсов: создать курс,
удалить его из меню карточки и со страницы курса — папки нет, контейнера
нет, курс пропал из списка; «Отмена» ничего не трогает; вторая открытая
вкладка курса уходит на «Мои курсы». Сравнение экранов совпадает или
расходится только там, где это записано в README макета.

**Решить при планировании.**

- Что делает удаление, пока тьютор отвечает, урок проверяется или в
  контейнере идёт команда: ждать, прервать или отказать с объяснением.
- Как показывать «…» на карточке — всегда или при наведении — по доске
  `CourseList.dc.html`; где действие на странице курса и как выглядит
  диалог, раз макет его не рисует.
- Курс с неподтверждённой целью открывается в чате, а не на странице: его
  удаляют только из «Мои курсы» — так и оставить или дать действие и в
  чате.

**Разделы.** AGENTS.md: «The journal is append-only», «Keep the execution
boundary». DECISIONS.md: записи 28, 30, 35. DESIGN.md: «State», «Open
questions». README макета: «Мои курсы» (`Courses.dc.html`,
`CourseList.dc.html`), «The look», «What is open», п. 3.
