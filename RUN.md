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
was not done. The next free one: of a task — **T171**, raised here by whoever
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

## Current epic — E13. Зависимости, кэш и SonarCloud

**Результат.** Обновления из открытых PR Dependabot стоят в ветке эпика, и
проверки на них зелёные. На API Anthropic вызов в чате урока читает прежние ходы
урока из кэша, D42 удалена. На SonarCloud нет открытых замечаний ни в `main`, ни
в PR эпика, а у каждого «False positive» есть причина словами.

**Ветка.** `e13-upkeep`, от `main` после слияния PR #29. Все правки — только в
ней: PR Dependabot в `main` не сливаются. Первый коммит — этот план, дальше по
коммиту на задачу.

**Основа.** [AGENTS.md](AGENTS.md) и документы, которые он называет;
[docs/QUALITY.md](docs/QUALITY.md), «The services» и «Versions»; запись 33
[docs/DECISIONS.md](docs/DECISIONS.md); строка D42
[run/DEBT.md](run/DEBT.md).

**Не входит.** Версии, которые Dependabot не ведёт и которые поднимают руками:
инструменты `.devcontainer/Dockerfile` и justfile, Playwright с образом браузера,
образы наборов. Непрямые модули Go, если их не тянет обновление прямого.

**Состояние на 2026-12-23.**

- Открыто семь PR Dependabot: #14–#17, #21–#23. Красные — #15, #21, #22, #23.
- На SonarCloud в `main` 0 открытых замечаний и 0 hotspots: всего записей 10,
  одна исправлена, девять закрыты как «False positive», из них шесть без
  причины.
- Открытых alerts CodeQL и Scorecard нет.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T168 | Обновления из PR Dependabot | агент | — | — |
| [ ] | T169 | Четвёртая метка кэша на API Anthropic | я + агент | да | — |
| [ ] | T170 | SonarCloud: причины и замечания к PR эпика | я + агент | — | T168, T169 |

**Почему такой порядок.** Зависимости первыми: новый Biome переформатирует файлы,
и следующая задача пишет код уже на новых версиях. SonarCloud последней: ветку он
анализирует только с открытия PR, и смотреть надо на весь код эпика.

#### T168. Обновления из PR Dependabot

**Цель.** Все обновления из открытых PR стоят в ветке эпика, `just check`
зелёный.

**Сделать.** Версии поднять в ветке эпика, а не сливать PR: часть их веток
отстала от `main`.

| PR | Что | Было → станет | Что известно |
|---|---|---|---|
| #14 | `github/codeql-action`, три шага, по SHA | 4.39.5 → 4.39.7 | зелёный |
| #15 | `modelcontextprotocol/go-sdk` | 1.9.0 → 1.9.1 | падает `ci-web-licenses`: NOTICE устарел, нужен `just notice` |
| #16 | `vite` | 8.4.1 → 8.4.4 | зелёный |
| #17 | `@types/node` | 24.19.4 → 24.19.5 | зелёный |
| #21 | `@types/react` | 19.3.3 → 19.3.4 | падает тест Go, которого обновление не касается (ниже) |
| #22 | `typescript` | 7.0.2 → 7.1.2 | падают два теста `Frame.browser.test.tsx` (ниже) |
| #23 | `@biomejs/biome` | 2.6.10 → 2.6.11 | новое форматирование в `Chat.tsx`, `CoursePage.tsx`, `OwnKit.tsx` |

- Ещё `@tanstack/markdown` 1.2.2 → 1.2.3: PR на него нет, вероятно, потому что
  npm занял все пять мест, которые Dependabot держит открытыми по умолчанию.
- Перед началом посмотреть список PR ещё раз: Dependabot мог поднять версию. Брать
  версию не моложе трёх дней, как `cooldown` в `.github/dependabot.yml`.
- Прочитать, что изменилось в `go-sdk`, `typescript` и `@tanstack/markdown`: на
  первом стоит `gradus mcp`, последний рисует слова тьютора.
- Отдельным коммитом — тесты, упавшие на CI:
  - `TestTheEndOfAnInterruptedCallThatIsNotWrittenIsSaid`
    (`internal/tutor/delete_test.go`): «no event for 5 s» на первом же ожидании;
  - «leaves Escape to the screen while the focus is outside the panel» и «opens on
    the rail and still opens the panel with no storage to keep it in»
    (`web/src/Frame.browser.test.tsx`): кнопка «Свернуть панель» не найдена.

  Сначала выяснить причину: повторить под нагрузкой, тесты `Frame` — и на
  TypeScript 7.0.2, и на 7.1.2. Если неустойчив тест, исправить тест; если ошибка
  в коде, исправить код, начав с теста.

**Не делать.** Не поднимать `@types/node` выше 24 и `playwright`: их ведут руками
вместе с Node и образом браузера. Не закрывать PR Dependabot: он закроет их сам,
когда эпик попадёт в `main`.

**Как проверить.** `just check` зелёный. CI, запущенный на ветке руками
(`gh workflow run ci.yml --ref e13-upkeep`), зелёный. `npm outdated` показывает
только то, что задача не берёт, и версии моложе трёх дней. Упавшие тесты проходят
много раз подряд под нагрузкой. Живой gradus: курс, чат, урок.

**Разделы.** QUALITY.md, «CI», «Versions», «The Go module»; AGENTS.md, «Exact
versions only».

#### T169. Четвёртая метка кэша на API Anthropic

**Цель.** Следующий вызов в чате урока читает из кэша ходы урока, которые
записал предыдущий, а не пишет их заново.

**Почему.** В пробе T165 второе короткое сообщение записало в кэш 8 546 токенов,
и с ростом урока это число растёт. Последняя метка стоит после маршрута и
сегодняшней даты. В следующем вызове на этом месте уже новые ходы, поэтому
записанное никто не находит.

**Сделать.** На собственном API Anthropic поставить четвёртую метку, последнюю
из разрешённых форматом, на конец разговора: перед тем, что gradus дописывает в
каждом вызове, — маршрутом, черновиками набора и датой.

- Запрос (`provider.Request`) должен говорить, где кончается разговор: сейчас
  `internal/tutor/context.go` добавляет маршрут и черновики в те же `Turns`, а
  дату добавляет `api.Dated`.
- Хвост — отдельный блок сообщения. Сейчас `api.Conversation` склеивает его с
  последними словами ученика в один текст, а кэш сравнивает блоки целиком.
- Место метки одно во всех запросах одного вызова: цикл инструментов дописывает
  сообщения после хвоста.
- Другим серверам формата, OpenAI-совместимому API и движкам уходит то же, что и
  раньше.

**Решить при планировании.**

- Как запрос называет границу. Рекомендация: число ходов разговора рядом с
  `Settled`, чтобы адаптер не угадывал хвост по тексту.
- Что делать после вызова с длинной цепочкой инструментов. API ищет прежнюю
  запись не дальше 20 позиций от метки; подряд идущие `tool_use` считаются за
  одну, `tool_result` тоже. Рекомендация: принять, что после такого вызова ходы
  урока один раз пишутся заново, и записать это в запись 33.

**Мой шаг.** Запустить gradus с `-provider anthropic` и ключом в
`GRADUS_API_KEY`, назвать порт. Проба тратит деньги с ключа; T165 целиком, вместе
с набором, стоила около 2 долларов, эта короче.

**Как проверить.**

- Тест на два вызова подряд, которые отличаются новыми ходами, маршрутом и датой:
  всё до четвёртой метки первого вызова повторяется во втором блок в блок. Без
  правки падает.
- Тест: в каждом запросе цикла не больше четырёх меток, и новая стоит на одном
  месте; серверу по другому адресу меток нет.
- Проба, как в T165: курс, один урок, короткие сообщения подряд, ещё одно — после
  вызова с инструментами. По `usage` в журнале второе сообщение читает ходы урока
  из кэша, а пишет только новое и хвост. Числа — в запись 33, рядом с прежними.

**Разделы.** D42, строку удалить; запись 33 («Decision», «Measured on
Anthropic's own API»); DESIGN.md, где названы метки кэша; комментарии `Request` и
`cached`. Правила кэша —
[документация Anthropic](https://platform.claude.com/docs/en/build-with-claude/prompt-caching).
По ней запись в кэш у Opus 5.6 стоит как обычный ввод, а не 1,25 от него:
проверить и не переносить старое число из D42.

#### T170. SonarCloud: причины и замечания к PR эпика

**Цель.** Открытых замечаний SonarCloud нет ни в `main`, ни в PR эпика, и каждое
закрытое как «False positive» закрыто с причиной.

**Почему.** Решать в `main` сейчас нечего: открытых замечаний ноль. Но у шести
закрытых нет причины, а AGENTS.md её требует; и код эпика SonarCloud увидит
только в PR.

**Сделать.**

- Проверить по коду шесть закрытых без причины. Если замечание верно, исправить
  код; если ложно, написать причину для комментария. Предварительно ложны все:

  | Правило | Где | Предварительная причина |
  |---|---|---|
  | docker:S5332 | `internal/container/testdata/tunnel/image/Dockerfile` | в образе нет сертификатов, архив Debian читается по HTTP; причина в комментарии файла |
  | docker:S6472, два | `kits/lean/image/Dockerfile` | `GIT_CONFIG_KEY_*` — имя настройки git, не ключ |
  | docker:S6472 | `kits/sql/image/Dockerfile` | `POSTGRES_KEY_SHA256` — сумма открытого ключа |
  | docker:S6471 | `internal/kittest/testdata/abacus/image/Dockerfile` | образ тестов из `scratch`; uid задаёт gradus при запуске контейнера |
  | javascript:S4036 | `tools/mockup/serve.mjs` | инструмент разработки зовёт `go` из `PATH` разработчика |

- Когда все задачи эпика закрыты и PR открыт по слову владельца, прочитать
  замечания к нему:
  `curl -s 'https://sonarcloud.io/api/issues/search?componentKeys=RyazanovAlexander_gradus&pullRequest=<n>&issueStatuses=OPEN,CONFIRMED&ps=500'`,
  так же hotspots (`api/hotspots/search`), CodeQL и `codecov/patch`. Исправить в
  коде; «False positive» — последнее средство.
- Причину, которая вернётся с новым кодом, записать в QUALITY.md, «The services»,
  как там записана причина docker:S8545.

**Мой шаг.** Вписать причины в комментарии на SonarCloud: для этого нужен вход
владельца. Сказать, когда открыть PR.

**Как проверить.** Запросы выше дают 0 для PR, а после слияния — для `main`. У
каждого «False positive» есть комментарий: `additionalFields=comments` в том же
запросе.

**Разделы.** AGENTS.md, «Finishing a task», шаг 8; QUALITY.md, «The services» и
«Versions».
