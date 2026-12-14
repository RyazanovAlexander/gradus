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
was not done. The next free one: of a task — **T79**, raised here by whoever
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
| [x] | T72 | Удаление курса | я + агент | да | — |
| [x] | T73 | Короче подпись первого примера на стартовом экране | агент | — | — |
| [x] | T74 | Убрать собеседование из примера и из сценария макета | агент | — | T73 |
| [x] | T75 | Схемы учителя в SVG | агент | да | — |
| [x] | T76 | Страница урока для механики в движении | я + агент | да | T75 |
| [ ] | T77 | IDE урока готова к отладке: Delve, профиль запуска, расширения набора | агент | да | — |
| [ ] | T78 | Промпт учителя без ограничений: учитель делает в файлах урока то, о чём просит ученик | агент | да | — |

**Почему такой порядок.** Задачи идут в том порядке, в каком владелец
их даёт. T76 — после T75: страница урока для движения дополняет схемы
SVG, а не заменяет их. T77 от них не зависит: это образ курса и IDE. T78 — после T77 по
порядку замечаний владельца, от неё не зависит.

#### T77. IDE урока готова к отладке: Delve, профиль запуска, расширения набора

**Цель.** Замечание владельца на стенде (2026-12-14): в IDE урока панель
«Run and Debug» пуста — только «create a launch.json file», а расширение
Go при запуске пишет «The `dlv` command is not available» и предлагает
поставить `dlv@latest`; владелец доставляет это руками. IDE курса должна
открываться готовой: отладчик в образе, профиль запуска и отладки задан,
полезные для набора инструменты и расширения поставлены сборкой образа —
для Go всё, что расширение Go просит само.

**Сделать.** В образ курса (`internal/image/files/Dockerfile`) — Delve
точной версии, как gopls: `go install` модуля с версией и
`GOTOOLCHAIN=local`; и те инструменты Go, что выберем при планировании.
Профиль запуска и отладки по умолчанию — без файлов модели в `.vscode/`
урока (запись 35 запрещает `write_file` туда). Расширения сверх
`golang.Go` — если решим, что нужны: точной версии, с sha256, с хостов,
которые уже называет запись 35. Набор Go в `teacher/kit.yaml` и
«Наборы» — новые шаги образа; размер загрузки и место на диске —
заново, замером. Сначала запись 35 (и 36, если меняется набор) и кадры
макета, затем код.

**Как проверить.** На стенде с образом, собранным заново: в уроке «Run
and Debug» сразу предлагает профиль; точка останова в коде или тесте
урока останавливает отладку, видны переменные и стек; уведомления о
`dlv` нет, расширение Go не просит ставить инструменты; `just
ci-image` зелёный; сборка образа не обращается к хостам сверх записи 35
(`just proxy`).

**Разделы.** DECISIONS.md: записи 27 (хосты, телеметрия), 35 (образ,
хосты сборки, граница исполнения, запрет `.vscode/`), 36 (набор). README
макета: «The lesson with the IDE», ««Наборы»». Долг: `grep -n
'internal/image' run/DEBT.md`.

**Решить при планировании.** Какие инструменты Go, кроме `dlv`
(staticcheck, gotests, impl, gomodifytags — что из этого расширение
просит и что нужно ученику). Нужны ли расширения сверх `golang.Go` и
какие; у каждого — хост, версия, sha256, лицензия, телеметрия. Где живёт
профиль: `launch` в пользовательских настройках code-server из образа,
`.vscode/launch.json`, который пишет сам gradus при открытии урока, или
только code lens «debug test». Какие профили: тест урока, `go run` пакета
урока, с `-race` или без. Отладка в контейнере с `--cap-drop ALL`,
`no-new-privileges` и read-only root: Delve трассирует свой дочерний
процесс — проверить пробой, не добавляя capability; если без неё нельзя,
это изменение записи 35, решает владелец. Образ получит новый тег — у
ученика пересборка (запись 35).

**Риски.** ptrace в контейнере без capability; рост образа и времени
сборки; новое расширение может обращаться к своим хостам (запись 27).

#### T78. Промпт учителя без ограничений: учитель делает в файлах урока то, о чём просит ученик

**Цель.** Замечание владельца на стенде (2026-12-14): в чате урока он
попросил «реализуй за меня функцию ParkedGoroutines» и ждал, что учитель
напишет её прямо в `gmp.go`, в IDE. Учитель отказал — «в вашу папку я не
пишу, вставьте её в gmp.go сами» — и дал код в чате, дважды. Если ученик
просит что-то сделать в файлах урока, учитель это делает.

**Сделать.** Убрать из промпта учителя ограничения на работу в файлах
ученика: строку `teacher/route.md` «Write nothing over the learner's files» и
всё, что запрещает учителю писать за ученика. Что делать по просьбе
ученика, решает модель, как и остальную педагогику (AGENTS.md, «Do not
hard-code pedagogy»). Принцип 2 DESIGN.md («The learner does the work by
hand. The LLM is a mentor, not an executor») поправить, с записью в
DECISIONS.md (новая или поправка записи 32), отклонённое сохранить.
Граница записи 35 остаётся: это безопасность, а не педагогика, — только
папка открытого урока, без `.vscode/`.

**Как проверить.** На стенде, в уроке: «реализуй за меня функцию …» —
учитель пишет функцию в файл, IDE её показывает, учитель коротко
говорит, что сделал. В промпте не осталось запретов, которые не держат
интерфейс или безопасность. Проба курса на настоящей модели от запроса
до проверки урока проходит не хуже, чем до правки (карточки, маршрут,
урок, вердикт).

**Разделы.** DESIGN.md: «Principles», 2. DECISIONS.md: записи 3, 5, 29, 32
(вердикт и отметки узла), 35 (граница записи файлов, показ файла в IDE).
`teacher/prompt.md`, `teacher/route.md`, `teacher/go.md`; описания инструментов в
internal/widget, internal/lesson, internal/pages, internal/workspace. Долг: D7, D10, D11.

**Решено владельцем (2026-12-14).** Ограничения из промпта учителя
убрать, а не заменять правилом «можно по просьбе». Промпт должен как
можно меньше ограничивать модель: запреты плохо сказываются на LLM, она
начинает хуже работать. Поэтому задача проходит весь промпт учителя —
`teacher/prompt.md`, `teacher/route.md`, `teacher/go.md` и описания
инструментов в коде — и убирает запреты и правила педагогики, оставляя
факты: какие есть инструменты и что gradus с ними делает, что видит
ученик, что держит код (граница записи 35, пределы вызова). Запись 3
(«No rigid frames for the LLM») распространяется с кода на промпт: её
поправка в этой задаче.

**Решить при планировании.** Каждую строку промпта с запретом или
ограничением (сейчас их около 11: «do not», «never», «at most», «only»)
— убрать, переписать фактом или оставить, если без неё ломается
интерфейс (например, одна карточка за ход — это ограничение экрана или
педагогика?); показать владельцу списком «было — стало». Что значит
работа учителя для отметки узла:
даёт ли урок, решённый учителем, «подтверждено делом» (запись 32) — без
жёсткой педагогики в коде. Файл, открытый в IDE с несохранёнными правками
ученика: что будет при записи учителя. Показать ли изменённый файл в IDE
сразу (показ путей, запись 35). Хватит ли `write_file`, который пишет файл
целиком, или нужен инструмент правки куска.

**Риски.** Учитель перетирает несохранённые правки ученика в открытом
файле; ученик проходит маршрут чужими руками, а отметки узлов говорят
«подтверждено делом».

