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
was not done. The next free one: of a task — **T112**, raised here by whoever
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

**Результат.** В gradus девять наборов: Go, Rust, Python, TypeScript,
PostgreSQL для SQL, набор для дизайн-интервью с Excalidraw, Lean, набор
по математике и набор по LLM. Модель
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

**Не входит.** Наборы сверх девяти; наборы, которые пишет ученик или модель; свои цвета набора на странице набора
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
| [x] | T86 | Реестр наборов: Go переезжает в `kits/go/` | агент | да | T85 |
| [x] | T87 | Набор курса: выбор в цели, промпт и команды набора | агент | да | T86 |
| [x] | T88 | Образ набора целиком, образ на набор | агент | да | T87, T90 |
| [x] | T96 | Контейнер набора: `container` в `kit.yaml`, мост, предел, смена набора | агент | — | T88 |
| [x] | T97 | Пример набора и общий тест с Docker | агент | — | T96 |
| [x] | T98 | Прежние образы и том кэша уходят после сборки | агент | — | T97 |
| [x] | T89 | Подсветка кода любого языка в чате | агент | да | T85 |
| [x] | T90 | «Наборы» на несколько наборов: доска без ручных плиток | агент | да | T86 |
| [x] | T91 | Набор Rust | я + агент | да | T89, T90, T97 |
| [x] | T92 | Набор Python | я + агент | да | T91 |
| [x] | T93 | Набор TypeScript | я + агент | да | T91 |
| [x] | T94 | Набор для дизайн-интервью: Excalidraw | я + агент | да | T91 |
| [x] | T95 | Набор PostgreSQL: тренировка SQL-запросов | я + агент | да | T91 |
| [x] | T99 | Набор Lean | я + агент | да | T91 |
| [x] | T107 | Доля подписки рядом с токенами урока | агент | да | T103 |
| [ ] | T100 | Набор по изучению математики | я + агент | да | T91 |
| [x] | T102 | Чат: страница не уходит вниз за экран, пока тьютор пишет | агент | — | — |
| [x] | T103 | Токены урока: сколько израсходовал урок | агент | да | — |
| [x] | T104 | Категория набора и фильтр «Наборов» | агент | да | T99, T100 |
| [ ] | T105 | Набор LLM: устройство модели и приложения на локальной модели | я + агент | да | T91, T104 |
| [ ] | T106 | Примеры курсов на странице набора | агент | да | T105 |
| [x] | T108 | Кэш контекста между вызовами | агент | да | — |
| [x] | T109 | Решение: память длинного курса | агент, читаю я | да | T108 |
| [ ] | T110 | Память курса, изложения уроков и поиск по журналу | агент | да | T109 |
| [x] | T111 | Урок: значка «Страница» нет, пока у урока нет страницы | агент | — | — |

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
- T88 разделён при планировании (2026-12-16) на четыре задачи по одному
  ревью: образ набора (T88) — сборка, тег и API; контейнер набора (T96) —
  запуск образа без требований к нему; пример и общий тест с Docker (T97);
  прежние образы (T98) — когда тег сменился. Rust ждёт T97: его пример идёт
  через общий тест.
- Rust — первый из новых наборов: на нём проверяется, что папки достаточно.
  Python и TypeScript повторяют проверенный путь.
- Набор для дизайн-интервью (T94) и набор PostgreSQL (T95) — последние: в
  них нет компилятора, а в первом, может быть, и команд; во втором своя
  служба, сервер базы. Они проверяют контракт на наборах, самых далёких от
  Go.
- Lean (T99) добавлен владельцем 2026-12-16, при T91, в самый конец
  эпика: язык доказательств, у которого проверка — сборка, а тулчейн и
  библиотеки устроены не так, как у языков выше.
- Набор по математике (T100) добавлен владельцем 2026-12-16, при T91, в
  самый конец эпика: предмет не язык программирования, и набор проверяет,
  что контракт подходит и ему.
- Если набору нужна правка кода, его задача останавливается. Правка
  становится отдельной задачей перед ним.
- T102, T103 и T104 добавлены владельцем 2026-12-17 в конец эпика, по
  замечаниям к живому gradus. T102 — ошибка, её можно брать раньше
  наборов. T104 идёт после T99 и T100: категория нужна всем восьми
  наборам, и фильтр проверяется на всех.
- Набор LLM (T105) добавлен владельцем 2026-12-17 в самый конец эпика,
  после T104: набор приходит уже со своей категорией. Он проверяет
  контракт на самом тяжёлом образе, с моделью внутри, и на службе в
  контейнере, второй после сервера базы набора SQL.
- Примеры курсов на странице набора (T106) добавлены владельцем 2026-12-17
  в самый конец эпика, после T105: новое поле `kit.yaml` получают сразу
  все девять наборов.
- Доля подписки рядом с токенами урока (T107) добавлена владельцем
  2026-12-17, после T99, по замечанию к живому gradus, и идёт следующей:
  она меняет шапку урока, которую только что сделала T103, и не зависит
  от наборов.
- Контекст длинного курса (T108–T110) добавлен владельцем 2026-12-17 в
  конец эпика, по замеру на живом gradus: «привет» в чате 4-го урока стоил
  95 тыс. токенов. Задачи не зависят от наборов, и T108 можно брать раньше
  них. Сначала кэш (T108): быстрый выигрыш без изменений в обучении и
  порядок частей контекста, на который ложится память. Потом решение
  (T109): оно меняет запись 33. Потом код (T110).
- Значок «Страница» (T111) добавлен владельцем 2026-12-20, по замечанию
  к живому gradus, и сделан сразу: правка меню урока, от наборов и
  контекста не зависит.

## Задачи

#### T100. Набор по изучению математики

**Цель.** Курс по математике: модель выбирает набор, ученик решает задачи
урока — вычисления, выкладки, доказательства на бумаге — и записывает
решение в среде набора, тьютор разбирает его и, где можно, проверяет
вычислением. Набор — только папка `kits/<id>/`, не похожая на наборы
языков программирования.

**Сделать.** Папка набора по контракту записи 41:

- `kit.yaml` в двух языках, с хостами сборки и строкой для модели: какие
  курсы набор ведёт (от школьной алгебры до анализа, линейной алгебры,
  вероятностей — решить при планировании) и категорией (T104), не меньше
  одной: «Математика», `mathematics`, с теми же именами, что у Lean;
- `kit.svg` — владелец выбирает из вариантов на плитке, в её размере и
  цветах;
- `prompt.md` — факты, без запретов: как ученик записывает решение (формулы
  в Markdown с LaTeX или иначе), что тьютор читает его через `read_file`,
  чем можно проверить вычисление;
- `teacher.yaml` — команды проверки вычислений, если они нужны (запись 41
  позволяет пустой список: тогда вердикты — `judged`);
- `image/` — образ целиком: интерфейс ученика и инструменты вычислений;
- `example/` — пример урока: задача и решение; команда примера, если она
  есть, его проверяет.

**Как проверить.**

- `git show --stat` коммита — только папка набора и документы плана;
- `just check` зелёный; общий тест с Docker собирает образ набора и
  запускает его контейнер, а команда примера, если есть, проходит;
- сборка через `just proxy` — только хосты набора; в уроке интерфейс не
  ходит в сеть (шрифты, рендер формул);
- проба на стенде на настоящей модели через HTTP API: курс по математике,
  тьютор выбирает этот набор, урок, ученик записывает решение,
  «Проверить» — тьютор разбирает его по файлу.

**Разделы.** Запись 41, записи 27, 35, 36, 38 (промпт фактами), 40 (задачи
урока по одной); запись 24 (формулы и SVG в словах тьютора).

**Решить при планировании.**

- Что за курсы: какие разделы математики, какой уровень.
- Где ученик пишет решение: code-server с Markdown и предпросмотром
  формул (KaTeX без сети), JupyterLab с ноутбуками, другой веб-интерфейс;
  как его файлы попадают в `workspace/`.
- Инструменты вычислений и проверки: Python с SymPy и NumPy, другой CAS
  или никаких — тогда список команд пуст и вердикты `judged`.
- Как тьютор показывает формулы и графики: в чате (Markdown чата рисует
  ли LaTeX — запись 24), на странице урока (`show_page`), в файлах урока.
- Граница с набором Lean (T99): формальные доказательства — там, здесь —
  решения на бумаге.
- Размер образа и время сборки, замером.

**Риски.** Если набору нужна правка кода (например, формулы в чате),
задача останавливается: правка становится своей задачей перед этой.

#### T105. Набор LLM: устройство модели и приложения на локальной модели

**Цель.** Курс о больших языковых моделях с двух сторон. Изнутри: ученик
сам пишет токенизатор, attention и маленький GPT и обучает его. Снаружи:
ученик строит приложение на модели — структурированный вывод, вызов
инструментов, RAG, эвалы — на маленькой модели, которая работает в
контейнере курса. Глубину и долю каждой стороны тьютор выбирает по цели
ученика. Набор — только папка `kits/<id>/`.

**Решено владельцем (2026-12-17).** Вариант C из трёх, предложенных в
сессии: обе стороны в одном наборе. Отклонены: только «LLM с нуля»
(устройство модели) и только «инженерия приложений на локальной модели».
Курс по API OpenAI или Anthropic из кода ученика невозможен: в контейнере
нет сети и ключей (записи 35 и 41, правило AGENTS.md о секретах). Поэтому
модель, к которой обращается код ученика, лежит в образе и работает в
контейнере.

**Сделать.** Папка набора по контракту записи 41, на основе набора
Python (T92):

- `kit.yaml` в двух языках, с хостами сборки, категорией (T104) и строкой
  для модели: какие курсы набор ведёт, что в контейнере нет сети и
  внешних API, какая модель лежит в образе и что она маленькая;
- `kit.svg` — владелец выбирает из вариантов на плитке, в её размере и
  цветах, без чужого логотипа;
- `prompt.md` — факты, без запретов: что есть в образе (Python, его
  пакеты, модель, служба модели и её адрес), где лежит корпус для
  обучения, сколько примерно идут обучение и генерация на CPU; что при
  `temperature=0` и фиксированном seed ответы модели повторяются; что
  тесты урока проверяют код ученика, а не ум модели;
- `teacher.yaml` — команды pytest и Python, как у набора Python, с
  пределом времени под обучение маленькой модели на CPU;
- `image/` — образ целиком: code-server с расширениями Python, Python с
  пакетами для тензоров, llama.cpp (`llama-server` с OpenAI-совместимым
  API) из релизов GitHub по версии и sha256 на архитектуру, маленькая
  instruct-модель и модель эмбеддингов в GGUF по sha256, небольшой
  корпус текста для обучения. Служба модели запускается при старте
  контейнера (`start.sh`, как сервер базы в наборе SQL);
- `example/` — урок из двух частей: тест слоя attention против ручного
  расчёта и тест клиента к `llama-server` со структурированным выводом.
  Команда примера проходит на нём.

**Как проверить.**

- `git show --stat` коммита — только папка набора и документы плана;
- `just check` зелёный; общий тест с Docker собирает образ набора,
  запускает его контейнер, и пример проходит;
- сборка через `just proxy` — только хосты набора; в уроке ни IDE, ни
  `llama-server` не ходят в сеть;
- проба на стенде на настоящей модели через HTTP API: курс по LLM,
  тьютор выбирает этот набор; урок изнутри (обучение маленькой модели) и
  урок снаружи (вызов модели в контейнере), «Проверить» в каждом.

**Разделы.** Запись 41, записи 27, 35, 36, 38 (промпт фактами), 40 (задачи
урока по одной); T92 (набор Python), T95 (служба в контейнере набора
SQL), T104 (категория набора).

**Решить при планировании.**

- Стек для части изнутри: NumPy, PyTorch CPU или оба; размер колеса
  PyTorch CPU и образа — замером.
- Модель в образе: Qwen3-0.6B (около 0,5 ГБ в Q4, умнее) или
  SmolLM2-135M (около 0,1–0,25 ГБ, быстрее); модель эмбеддингов; их
  лицензии и хосты (huggingface.co).
- llama.cpp: готовые архивы релиза для amd64 и arm64 или сборка из
  исходников в образе; запускать `llama-server` при старте контейнера
  или командой модели; сколько памяти он держит.
- Корпус для обучения: какой текст, его лицензия, размер.
- Нужны ли ноутбуки Jupyter в code-server (расширение и `ipykernel`).
- Предел времени команд и время обучения на CPU ученика; как тесты
  обучения остаются быстрыми (несколько шагов, порог loss при seed).
- Повторяются ли ответы модели на amd64 и arm64 и при разном числе
  потоков CPU.
- Время сборки образа и его вес в `just check` и CI (D18).
- Если задача больше одного ревью (правило 4), разделить её: образ со
  службой модели — отдельно, промпт и пример — отдельно.

**Риски.** Если набору нужна правка кода (например, службе в контейнере
нужно то, чего не даёт `container` в `kit.yaml`), задача останавливается:
правка становится своей задачей перед этой. Маленькая модель заметно
слабее настоящих, и ученик может принять её слабость за свойство LLM
вообще. Образ будет самым тяжёлым из наборов: гигабайты на диске ученика
и минуты сборки в CI.

#### T106. Примеры курсов на странице набора

**Цель.** На странице набора есть раздел «Курсы с этим набором»: примеры
запросов в чат, с которых начинается курс на этом наборе. Ученик видит,
какие курсы можно создать, и начинает курс с примера.

**Решено владельцем (2026-12-17).** Карточки курсов: раздел после описания
набора, до «Среды»; в нём три карточки в ряд, у каждой уровень, короткое
название, полный запрос, темы и кнопка «Начать курс». Это вариант 3 из
четырёх на странице Artifacts
[«Примеры курсов набора»](https://claude.ai/artifact/5VJWdYjmdcJ1QaFeKvGPrz);
отклонены: строки, как примеры стартового экрана; сообщения ученика
пузырями чата; начало разговора — запрос и первый ответ тьютора во
вкладках. Кнопка открывает стартовый экран, и запрос уже стоит в его поле:
ученик может поправить запрос и сам начинает курс.

**Сделать.**

- Сначала запись 41 (поле примеров в контракте папки набора), кадр макета
  страницы набора (`draft/mockup/Kit.dc.html`) и README макета; потом код.
- Примеры — поле `kit.yaml`: у каждого название, уровень, запрос и темы,
  в двух языках интерфейса. Строгое чтение `kit.yaml` проверяет поле;
  `/api/kits` отдаёт примеры на языке интерфейса.
- Раздел на странице набора (`web/src/Kit.tsx`) по кадру макета.
- Стартовый экран принимает запрос от страницы набора и ставит его в
  поле (`web/src/Start.tsx`); курс сам не создаётся.
- Примеры получают все девять наборов и `internal/kittest`.

**Как проверить.**

- Тесты: чтение поля (нет, пусто, один язык, лишнее поле); `/api/kits` с
  примерами на обоих языках; раздел рисует карточки набора; кнопка
  открывает стартовый экран с запросом в поле, а курс не создаётся;
- на стенде: страница каждого набора, «Начать курс» с карточки, запрос в
  поле, курс начат, тьютор выбирает этот набор;
- `just check` зелёный, сверка экранов — с новым кадром макета.

**Разделы.** Записи 25 и 28 (стартовый экран, запрос создаёт курс), 29
(модель выбирает набор в цели), 36 («Наборы», страница набора), 41
(контракт папки набора); README макета, «What is open», 1 (кнопка «Новый
курс на этом наборе» убрана: набор выбирает модель).

**Решить при планировании.**

- Пример не выбирает набор: модель выбирает его по запросу, как раньше.
  Нужна ли тьютору подсказка, что запрос пришёл со страницы набора, или
  достаточно запроса, который ясно называет предмет.
- Сколько примеров у набора (три в ряд на карточках; меньше или больше —
  как ложатся на узкой странице).
- Уровень — свободный текст набора или ключ из короткого списка с
  переводом; нужны ли темы, или карточке хватает запроса.
- Как стартовый экран получает запрос: параметр адреса или состояние
  перехода; что видно по кнопке «Назад».
- Попадают ли примеры в строку набора для модели (`tutor`), или это слова
  только для ученика.

**Не делать.** Кнопку, которая сразу создаёт курс на выбранном наборе
(README макета, «What is open», 1).

#### T110. Память курса, изложения уроков и поиск по журналу

**Цель.** gradus работает по решению T109: тьютор ведёт память курса и
изложения уроков, ищет старое в журнале, и контекст вызова не растёт с
длиной курса.

**Сделать.**

- Инструменты `remember` и `search_journal` и поле `previous` у
  `start_lesson` (запись 43) — в `internal/widget`, `internal/lesson` или в
  своём пакете — со схемами (`internal/schema`), в наборе инструментов
  вызова (`internal/toolset`) и в MCP-сервере gradus (`internal/toolserver`).
- Проекции журнала: нынешняя память курса, изложения уроков.
- Контекст вызова (`internal/tutor/context.go`) по слоям решения, в порядке
  T108.
- Промпт учителя (`teacher/prompt.md`, `teacher/route.md`): что есть память
  и поиск и что gradus с ними делает — фактами; было — стало владельцу.

**Как проверить.**

- Тесты: проекции памяти и изложений; поиск; контекст курсов из 12, 100 и
  1000 уроков, собранных в тесте, укладывается в предел записи 43, и
  разница между 12 и 1000 — не больше 2 000 символов; правка памяти
  посреди урока не меняет неизменную часть, как и подтверждение черновика
  цели из старого урока; курс, начатый до решения, получает то, что
  решение назначило.
- Проба на настоящей модели через HTTP API gradus: курс на 6–8 уроков, на
  каждом — пожелание ученика или ошибка, которую тьютор должен помнить
  через несколько уроков. Контекст по урокам (размер и токены из журнала)
  и скриншоты уроков — в отчёте.
- `just check` зелёный.

**Разделы.** Записи 27, 32, 33 и 43; тела T108 и T109.

**Решить при планировании.** Что решение T109 оставило задаче кода.
