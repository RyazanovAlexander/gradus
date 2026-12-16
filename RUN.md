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
was not done. The next free one: of a task — **T96**, raised here by whoever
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

## Current epic — E10. Наборы Rust, Python, TypeScript, PostgreSQL и дизайн-интервью

**Результат.** В gradus шесть наборов: Go, Rust, Python, TypeScript,
PostgreSQL для SQL и набор для дизайн-интервью с Excalidraw. Модель
выбирает набор курса в черновике цели, ученик подтверждает его вместе с
целью. Курс работает в образе и с командами своего набора. Набор — это одна
папка `kits/<id>/`: код gradus не знает ни одного набора по имени и работает
с любым через общий контракт папки. Новые наборы добавлены без правки кода,
и это доказано.

**Ветка.** `e10-kits`, от `main` после слияния PR #20. Первый коммит — этот
план, дальше по коммиту на задачу.

**Основа.** [AGENTS.md](AGENTS.md) и документы, которые он называет.
DECISIONS.md: записи 9 (учитель — папка), 14 (список команд), 27 (хосты,
телеметрия), 29 (цель, `draft_goal`), 35 (образ курса, хосты сборки, граница
исполнения), 36 («Наборы», файл набора, его картинка, слои). README макета:
«What is open», 8 («More than one kit»). Архив [docs/plan/E9.md](docs/plan/E9.md).
Если задача расходится с решением или с согласованной доской, сначала
правятся решение и кадр макета, потом код.

**Сейчас Go вшит в код** (на 2026-12-16):

- `teacher/`: `kit.yaml`, `kit.svg`, `go.md`, `teacher.yaml` с командами
  `go …`. Пакет `teacher` отдаёт `teacher.Go`, `teacher.Commands` и
  `teacher.Kits` из одного набора;
- `internal/image/files/`: один Dockerfile, где общие шаги (code-server,
  пользователь ученика, set-uid) перемешаны с шагами Go. Английские имена
  шагов Go лежат в коде (`englishSteps`). Тег образа один, и
  `/api/environment` один;
- `internal/tutor/context.go` добавляет `teacher.Go`,
  `internal/toolset` и `internal/server/run.go` берут `teacher.Commands`;
- интерфейс: хосты сборки Go в `web/src/IDE.tsx`, подсветка только Go и shell
  с угадыванием Go в `web/src/highlight.ts`;
- набор курса нигде не записан, `draft_goal` о нём не знает. Строка «Набор»
  на карточке цели в макете есть (`draft/mockup/Main.dc.html`), но сверка
  экранов пропускает её как расхождение;
- доска «Наборы» (`draft/mockup/Kits.dc.html`) рисует плитку Go вручную.

**Не входит.** Наборы сверх шести; наборы, которые пишет ученик или модель; свои цвета набора на странице набора
(запись 36 их не решает); удаление старых образов (D18); контекст курса —
файлы, папка, репозиторий (README макета, «What is open», 7).

**Риски.** Переезд Dockerfile в набор меняет хэш и тег образа Go: у ученика
пересборка. Шесть образов — это минуты первой сборки в `just check` и в CI и
гигабайты на диске (D18). Без обязательного содержимого образа предел
времени и права файлов команд модели нельзя держать программами внутри
контейнера (`timeout`, оболочка). У новых наборов свои хосты сборки и расширения,
которые могут ходить в сеть или слать телеметрию (запись 27). Картинки
наборов: логотипы Rust, Python и TypeScript — товарные знаки (как логотип Go
в записи 36).

**Решено владельцем (2026-12-16).**

- **Набор добавляется без правки кода.** gradus ничего не знает о конкретных
  наборах, кроме их общего контракта. Это цель эпика наравне с самими
  наборами.
- **Образ — целиком набора** (при планировании T85; заменяет образ из
  частей, решённый в тот же день раньше). В контейнере набора нет ничего
  обязательного: в наборе bash может быть только bash, в наборе SQL — только
  PostgreSQL. gradus ничего не приносит в контейнер, даже IDE: в чём работает
  ученик (code-server, другой веб-интерфейс или ничего), выбирает набор.
  За gradus — граница при запуске контейнера (без сети, без прав, корень
  только для чтения, uid ученика), показ веб-интерфейса набора в уроке и
  команды модели из списка набора.
- **Наборы ученика и ИИ — потом.** Набор сможет написать ученик или модель
  по его просьбе, но не в этом эпике.
- **Курс без набора.** Если цель курса не называет набор, gradus сообщает об
  этом тьютору. Тьютор присылает цель заново с набором, ученик подтверждает,
  маршрут продолжается. Имени набора в коде нет. Так продолжаются и два
  прежних курса владельца.
- **Хосты называет файл набора.** Правило AGENTS.md и записи 35 о хостах
  сборки становится таким: «хосты, которые называет файл набора»; своих
  хостов у gradus нет, раз и база образа — набора. Каждая загрузка
  закреплена версией и sha256. Тулчейны берутся свежими, с сайтов
  поставщиков, а не из архива Debian.
- **Слабая связь доказывается тремя способами:**
  - коммит задачи нового набора меняет только
    `kits/<id>/` и документы плана;
  - в папке каждого набора лежит пример с командой, которая на нём проходит.
    Общий тест с Docker собирает образ каждого набора и запускает его пример;
  - в тестах есть выдуманный набор из testdata. Он проходит весь путь:
    реестр, API, выбор в цели, команды.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T85 | Решение: набор — папка `kits/<id>/` | агент, читаю я | да | — |
| [ ] | T86 | Реестр наборов: Go переезжает в `kits/go/` | агент | да | T85 |
| [ ] | T87 | Набор курса: выбор в цели, промпт и команды набора | агент | да | T86 |
| [ ] | T88 | Образ набора целиком, образ на набор | агент | да | T87, T90 |
| [ ] | T89 | Подсветка кода любого языка в чате | агент | да | T85 |
| [ ] | T90 | «Наборы» на несколько наборов: доска без ручных плиток | агент | да | T86 |
| [ ] | T91 | Набор Rust | я + агент | да | T88, T89, T90 |
| [ ] | T92 | Набор Python | я + агент | да | T91 |
| [ ] | T93 | Набор TypeScript | я + агент | да | T91 |
| [ ] | T94 | Набор для дизайн-интервью: Excalidraw | я + агент | да | T91 |
| [ ] | T95 | Набор PostgreSQL: тренировка SQL-запросов | я + агент | да | T91 |

**Почему такой порядок.**

- Сначала решение (T85): контракт папки набора меняет записи 9, 14, 35 и 36
  и правило AGENTS.md о хостах.
- Потом реестр без смены поведения (T86).
- Набор курса (T87) идёт до образа (T88), чтобы контейнер сразу брал образ
  набора курса.
- T89 и T90 убирают последние места, где интерфейс знает Go или рисует
  плитки и диаграмму вручную. Они не зависят от T87. T90 идёт до T88: T88
  убирает из кода метки слоёв, на которых сегодня стоит диаграмма «Среда»,
  а T90 заменяет её описанием набора.
- Rust — первый из новых наборов: на нём проверяется, что папки достаточно.
  Python и TypeScript повторяют проверенный путь.
- Набор для дизайн-интервью (T94) и набор PostgreSQL (T95) — последние: в
  них нет компилятора, а в первом, может быть, и команд; во втором своя
  служба, сервер базы. Они проверяют контракт на наборах, самых далёких от
  Go.
- Если набору нужна правка кода, его задача останавливается. Правка
  становится отдельной задачей перед ним.

## Задачи

#### T86. Реестр наборов: Go переезжает в `kits/go/`

**Цель.** Наборы лежат в `kits/<id>/` и читаются реестром. Поведение gradus не
меняется.

**Сделать.**

- Пакет `kits` в папке `kits/` встраивает `kits/*/` через `//go:embed` и
  читает каждый набор строго, как сегодня `teacher.ReadKit`,
  `teacher.ReadPicture` и `teacher.ReadList`. Набор, который не читается, —
  ошибка gradus, её ловит первый тест.
- `teacher/kit.yaml`, `kit.svg`, `go.md` и `teacher.yaml` переезжают в
  `kits/go/` под именами контракта T85. В `teacher/` остаются `prompt.md` и
  `route.md`.
- Реестр читает `fs.FS`. Тесты подставляют выдуманный второй набор из
  testdata.
- `/api/kits`, `/api/kits/{id}`, `/api/kits/{id}/picture` и синопсис
  команд берут данные из реестра.
- Пока набор у курса не записан (до T87), курс берёт единственный набор
  реестра. Это временное правило, T87 его убирает.

**Как проверить.** `just check` зелёный без правок досок и сверки экранов.
`grep -rn 'teacher\.\(Go\|Commands\|Kits\)'` ничего не находит. Тест реестра
с выдуманным набором: оба набора в `/api/kits`, у каждого свои команды.

**Разделы.** Запись 41 (T85), записи 9, 14, 36. Долг: `grep -n 'teacher/'
run/DEBT.md`.

**Решить при планировании.** Имя пакета и место `ReadList`; куда переезжают
тесты `teacher/`; ключ кэша CI `image` (`teacher/**` → `kits/**`).

#### T87. Набор курса: выбор в цели, промпт и команды набора

**Цель.** У курса свой набор. Модель выбирает его в черновике цели, ученик
подтверждает с целью. Тьютор получает часть предмета своего набора и
запускает только его команды.

**Сделать.**

- `draft_goal` получает поле `kit`. Его схема строится из реестра: `enum`
  из id наборов. Запись журнала о цели несёт набор, проекция отдаёт набор
  курса.
- Промпт до цели: gradus дописывает к `teacher/prompt.md` список наборов из
  их файлов (id, имя, строка для модели).
- После цели в системный промпт идёт `prompt.md` набора курса.
  `internal/toolset` и `internal/server/run.go` берут команды набора
  курса.
- Курс без набора (цель подтверждена до этой задачи): gradus говорит тьютору
  фактом, что цель курса не называет набор. Тьютор присылает цель заново с
  набором. Подтверждение не сбрасывает маршрут.
- Карточка цели показывает строку «Набор», как на доске
  `draft/mockup/Main.dc.html`. Её расхождение уходит из
  `tools/screens/screens.mjs`. Тьютор макета (`tools/screens/tutor.mjs`)
  называет набор в черновике.
- Временное правило T86 «единственный набор» уходит.

**Как проверить.** Тесты: схема `draft_goal` с `enum` из реестра; выдуманный
набор выбран в цели — промпт и команды курса его; курс без набора — тьютору
сказано об этом, а `run` не запускает ничего, пока набор не выбран.
`just check` зелёный. Проба на стенде на настоящей модели: новый курс — в
цели набор Go; прежний курс владельца — тьютор предлагает цель с набором,
после подтверждения урок продолжается.

**Разделы.** Запись 41, записи 28 (журнал), 29 (цель), 32 (маршрут и урок),
36. README макета: «What is open», 8. Долг: D21.

**Решить при планировании.** Где в журнале набор: поле записи цели или своя
запись. Что делает `run` и «Проверить» у курса без набора. Как карточка
цели называет набор: имя, имя и назначение.

**Риски.** Смена схемы `draft_goal` меняет контракт вызова (запись 29):
старые журналы с черновиками без `kit` должны читаться.

#### T88. Образ набора целиком, образ на набор

**Цель.** У каждого набора свой образ, целиком из `kits/<id>/image/`: gradus
ничего в него не добавляет. Контейнер курса стартует из образа набора курса,
граница — флагами запуска.

**Сделать.**

- Dockerfile Go переезжает из `internal/image/files/` в `kits/go/image/`
  целиком, со своими настройками code-server и скриптом запуска. В
  `internal/image/files/` не остаётся ничего набора.
- `internal/image`: сборка любого набора из его `image/` с аргументами
  `LEARNER_UID` и `LEARNER_GID`. gradus ничего не требует от образа: метка
  `# step:` необязательна, без неё карточка сборки показывает строку
  BuildKit; `# layer:` и проверка версий в именах шагов уходят из кода.
  `englishSteps` уходит из кода в файл набора.
- Тег и хэш на набор, том кэша — по записи 41. `Builder` на набор.
- `/api/environment` и сборка образа — для набора курса на странице урока и
  для своего набора на странице набора.
- `internal/container` запускает образ набора курса с его собственным
  стартом, с границей записи 35 и с тем, что набор называет в `container`
  (порт веб-интерфейса, пишущие пути, путь кэша). Мост `/ide/` ведёт на
  порт набора; показ файла и тема — только для набора с code-server.
- `ci-lint` проверяет закрепление версий в Dockerfile каждого набора;
  сверка Go и gopls с dev container уходит.
- Карточка сборки (`web/src/IDE.tsx`) берёт хосты из API, а не из кода.
- `kits/go/example/` и общий тест с тегом docker: для каждого набора
  реестра собрать образ, запустить контейнер и выполнить команду примера.
- CI: ключ кэша задания `image` включает `kits/**`. `just ci-image` гоняет
  все наборы.
- Docker сверки экранов (`tools/screens/`) отвечает за образ любого набора.

**Как проверить.** `just check` зелёный, включая `ci-image` с примером Go.
Образ Go собран gradus заново: те же шаги на тех же слоях, урок в IDE,
«Проверить» проходит, `just proxy` — только хосты набора Go. Тест с
выдуманным набором без code-server и без оболочки: сборка, хэш, тег, хосты,
контейнер стартует.

**Разделы.** Запись 41, записи 35, 36. QUALITY.md: «Versions». Долг: D18,
`grep -n 'internal/image\|internal/container' run/DEBT.md`.

**Решить при планировании.** Точная форма `container` в `kit.yaml`. Как
держать предел времени и права файлов команды (`umask`), если в образе нет
`timeout` или оболочки. Как набор без долгоживущего процесса держит
контейнер. Что с образами и томом кэша прежнего тега (D18).

**Риски.** Пересборка у ученика; время `ci-image`; кэш BuildKit между
наборами.

#### T89. Подсветка кода любого языка в чате

**Цель.** Чат подсвечивает блок кода на языке, который назван в блоке, а не
только Go и shell. Интерфейс не держит список языков наборов.

**Сделать.**

- `web/src/highlight.ts`: языки TanStack Highlight подгружаются по имени из
  блока, по требованию (разделение кода в Vite). Неизвестный язык рисуется
  простым текстом.
- Строка `teacher/prompt.md` о языке блока становится общей, без «go for
  Go».

**Как проверить.** Тесты подсветки: блоки `rust`, `python`, `ts`, `go`,
`sh`, неизвестный язык, блок без языка. Сборка Vite: языки вынесены в
отдельные куски, первый экран их не грузит. `just check` зелёный.
Стенд: блоки нескольких языков в чате.

**Разделы.** Запись 24 (TanStack Markdown и Highlight), запись 41. Долг:
`grep -n 'highlight' run/DEBT.md`.

**Решить при планировании.** Что делать с угадыванием Go у блоков без языка
в старых курсах. Рекомендация: блоки без языка рисовать простым текстом.
Псевдонимы (`golang`, `py`, `rs`, `typescript`) — из библиотеки или свои.
Размер сборки интерфейса и лицензии подгружаемых языков (`just
ci-web-licenses`).

#### T90. «Наборы» на несколько наборов: доска без ручных плиток

**Цель.** Экран и доска «Наборы» показывают сколько угодно наборов. Новый
набор не правит ни доску, ни сверку экранов.

**Сделать.**

- Сетка плиток на экране для N наборов: как переносятся плитки на узком
  экране, порядок плиток (по id или по файлу).
- Доска `draft/mockup/Kits.dc.html` перестаёт держать плитку Go вручную:
  среда макета (`tools/mockup/`) рисует плитки из `kits/*/kit.yaml` и
  `kit.svg`. Способ подтверждает запись 41.
- Страница набора показывает описание среды из `image/` набора вместо
  диаграммы «Среда», которую gradus строит из меток Dockerfile (запись 41):
  Markdown (`README.md`, `README.ru.md`) — как слова тьютора в чате; HTML
  (`README.html`, `README.ru.html`) — в песочнице, как страница урока, с
  темой и цветами интерфейса. Набор Go получает HTML с нынешней диаграммой
  без потери вида; состояние образа остаётся за gradus рядом с описанием.
  Доска `Kit.dc.html` перерисовывается первой.
- Сверка экранов «Наборов» (`tools/screens/screens.mjs`) не называет набор
  по имени. Единственное исключение (запись 41) — страница набора, которую
  рисует доска `Kit.dc.html`: сверка называет этот один набор.

**Как проверить.** Тест среды макета: доска с выдуманным вторым набором
рисует две плитки. `just check` зелёный. Стенд: «Наборы» с двумя наборами
(выдуманный в сборке для проверки) в обеих темах, на широком и узком экране.

**Разделы.** Записи 23 (среда макета), 26 (сверка экранов), 36, 41. README
макета: ««Наборы»».

**Решить при планировании.** Как среда макета читает `kits/` и как это
согласуется с записью 23. Какую страницу набора сверять с доской `Kit.dc.html`.

**Риски.** Доска перестаёт быть чистым рисунком: часть её строится из файлов.

#### T91. Набор Rust

**Цель.** Курс по Rust: модель выбирает набор, урок идёт в IDE с
rust-analyzer, тьютор проверяет решения запуском. Набор — только папка.

**Сделать.** Папка `kits/rust/` по контракту записи 41:

- `kit.yaml` в двух языках, с хостами сборки;
- `kit.svg` — владелец выбирает из вариантов на плитке, в её размере и
  цветах. Словесная марка, без логотипа (товарный знак);
- `prompt.md` — факты, без запретов: контейнер без сети, крейты не
  скачиваются, только стандартная библиотека;
- `teacher.yaml` — `cargo test`, `cargo check`, `cargo clippy`, `cargo fmt
  --check`, `cargo run` с допустимыми флагами;
- `image/` — образ целиком (запись 41): база и IDE — code-server, как у Go;
  тулчейн Rust (архив static.rust-lang.org по версии и sha256,
  с clippy, rustfmt, rust-analyzer), расширение rust-analyzer из Open VSX,
  отладчик — если решим. Кэш cargo — под `/cache`;
- `example/` — крейт без зависимостей с тестом.

**Как проверить.**

- `git show --stat` коммита — только `kits/rust/` и документы плана;
- `just check` зелёный, пример Rust проходит в своём контейнере;
- сборка через `just proxy` — только хосты набора;
- проба на стенде на настоящей модели через HTTP API: курс по Rust,
  тьютор выбирает набор Rust, урок, «Проверить» проходит; IDE подсвечивает и
  дополняет код.

**Разделы.** Запись 41, записи 27, 35, 36, 38 (промпт фактами). Долг: D7,
D10, D21 (вернуться, «когда пишется промпт набора»).

**Решить при планировании.** Версии; отладчик (CodeLLDB качает свою часть при
первом запуске — проверить, работает ли без сети); телеметрия
rust-analyzer; размер образа и время сборки, замером.

**Риски.** Если набору нужна правка кода, задача останавливается: правка
становится своей задачей перед этой.

#### T92. Набор Python

**Цель.** Курс по Python, как T91. Набор — только папка `kits/python/`.

**Сделать.** То же, что в T91:

- тулчейн: сборка python-build-standalone по версии и sha256;
- pytest — wheel из PyPI по версии и sha256, ставится офлайн;
- расширения Python и языкового сервера из Open VSX — какие, решить при
  планировании;
- команды: `python`, `python -m pytest` с флагами;
- `example/` — модуль с тестом pytest.

**Как проверить.** Как в T91, для `kits/python/`.

**Разделы.** Как в T91.

**Решить при планировании.** Источник Python (python-build-standalone или
python.org); языковой сервер (basedpyright, Pylance недоступен в Open VSX);
отладчик debugpy; mypy.

**Риски.** Как в T91.

#### T93. Набор TypeScript

**Цель.** Курс по TypeScript, как T91. Набор — только папка
`kits/typescript/`.

**Сделать.** То же, что в T91:

- тулчейн: Node с nodejs.org по версии и sha256;
- `typescript` из npm точной версией;
- языковой сервер — встроенный в code-server;
- команды: `node --test` (Node сам снимает типы), `tsc --noEmit`, `node`;
- `example/` — модуль с тестом `node:test`.

**Как проверить.** Как в T91, для `kits/typescript/`.

**Разделы.** Как в T91.

**Решить при планировании.** Версия Node и её снятие типов без флагов;
нужен ли `tsx` или сборка; `tsconfig` примера; отладчик Node (встроенный в
code-server).

**Риски.** Как в T91.

#### T94. Набор для дизайн-интервью: Excalidraw

**Цель.** Курс для тренировки к интервью по проектированию систем. Ученик
рисует схему в Excalidraw, тьютор разбирает её и ведёт интервью:
требования, оценки нагрузки, компоненты, узкие места, компромиссы. Набор —
только папка `kits/<id>/`, совсем не похожая на наборы языков.

**Сделать.** Папка набора по контракту записи 41:

- `kit.yaml` в двух языках, с хостами сборки и строкой для модели;
- `kit.svg` — владелец выбирает из вариантов на плитке, в её размере и
  цветах, без чужого логотипа;
- `prompt.md` — факты, без запретов: как устроен файл схемы Excalidraw, что
  тьютор читает его через `read_file` как данные, а не как картинку;
- `teacher.yaml` — список команд может быть пуст (запись 41): тогда у курса
  нет `run`, а вердикты — `judged`;
- `image/` — Excalidraw и его настройки;
- `example/` — пример урока, файл схемы.

**Как проверить.**

- `git show --stat` коммита — только папка набора и документы плана;
- `just check` зелёный; общий тест с Docker собирает образ набора и
  запускает его контейнер;
- сборка через `just proxy` — только хосты набора; в уроке без сети
  Excalidraw не ходит за шрифтами и библиотеками;
- проба на стенде на настоящей модели через HTTP API: курс «подготовка к
  дизайн-интервью», тьютор выбирает этот набор, ученик рисует схему, на
  «Проверить» тьютор разбирает её по файлу.

**Разделы.** Запись 41, записи 27, 35, 36, 38 (промпт фактами), 40 (задачи
урока по одной).

**Решить при планировании.**

- Где ученик рисует: само веб-приложение Excalidraw как интерфейс набора
  (запись 41 это позволяет: интерфейс — выбор набора) или расширение
  Excalidraw в code-server из Open VSX. Как файлы схем попадают в
  `workspace/`, если интерфейс — не code-server.
- Работает ли Excalidraw без сети: шрифты, библиотеки фигур, совместная
  работа, телеметрия.
- Нужна ли команда: например, вывод элементов и связей схемы текстом, чтобы
  тьютор читал её короче, чем JSON.
- Как тьютор видит схему: только JSON через `read_file` или ещё картинку
  (экспорт в SVG или PNG).
- Какие слои рисует диаграмма среды на странице набора без тулчейна.

**Риски.** Если набору нужна правка кода (например, картинка схемы для
модели), задача останавливается: правка становится своей задачей перед этой.

#### T95. Набор PostgreSQL: тренировка SQL-запросов

**Цель.** Курс для тренировки SQL-запросов на PostgreSQL. Ученик пишет
запросы к живой базе урока, тьютор проверяет их выполнением на той же базе.
Набор — только папка `kits/<id>/`, в образе — PostgreSQL и то, в чём
работает ученик, без Go и без чего-либо от gradus.

**Сделать.** Папка набора по контракту записи 41:

- `kit.yaml` в двух языках, с хостами сборки, строкой для модели и
  `container`: пишущие пути сервера базы, порт интерфейса ученика;
- `kit.svg` — владелец выбирает из вариантов на плитке, в её размере и
  цветах, без логотипа PostgreSQL (слон — товарный знак);
- `prompt.md` — факты, без запретов: сервер в контейнере курса, без сети;
  как урок создаёт свою схему и данные; как тьютор проверяет запрос;
- `teacher.yaml` — команды выполнения SQL (например, `psql` с допустимыми
  флагами) и предел времени;
- `image/` — PostgreSQL от поставщика по тегу и digest; сервер стартует с
  контейнером от uid ученика; интерфейс ученика;
- `example/` — урок со схемой, данными и запросом; команда примера его
  выполняет.

**Как проверить.**

- `git show --stat` коммита — только папка набора и документы плана;
- `just check` зелёный; общий тест с Docker собирает образ набора, запускает
  контейнер и выполняет команду примера;
- сборка через `just proxy` — только хосты набора;
- проба на стенде на настоящей модели через HTTP API: курс по SQL, тьютор
  выбирает этот набор, урок, «Проверить» выполняет запрос ученика.

**Разделы.** Запись 41, записи 27, 35, 36, 38 (промпт фактами), 40 (задачи
урока по одной).

**Решить при планировании.**

- Интерфейс ученика: code-server с расширением SQL, веб-клиент базы или
  терминал с `psql`.
- Где живут данные сервера: tmpfs (база заново при каждом старте
  контейнера) или том курса; как урок приводит базу к своему началу.
- Сервер от uid ученика при корне только для чтения: пути, сокет, права.
- Одна база на курс или своя на урок.

**Риски.** Если набору нужна правка кода (служба, которую контракт не
покрывает), задача останавливается: правка становится своей задачей перед
этой.
