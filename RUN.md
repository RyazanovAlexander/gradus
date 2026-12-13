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
was not done. The next free one: of a task — **T64**, raised here by whoever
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

## Current epic — E8. Замечания к интерфейсу

**Результат.** Интерфейс, построенный к E7, исправлен по замечаниям
владельца. Владелец даёт замечания по одному, и каждое становится задачей
этого эпика. Первое замечание: панель больше не держит «Недавние» —
список курсов есть только на «Мои курсы», `/courses`.

**Ветка.** `e8-remarks`, от `main` после слияния PR #13 (E7). Первый
коммит — этот план, дальше по коммиту на задачу.

**Основа.** [docs/DECISIONS.md](docs/DECISIONS.md): записи 25, 26 и 36.
[README макета](draft/mockup/README.md): «The rail and the panel»,
«Наборы» — `Kits.dc.html` и `Kit.dc.html`, «What the owner decided».
Архив [docs/plan/E7.md](docs/plan/E7.md): T55 и T57. Если замечание
расходится с решением или с согласованной доской, сначала правятся
решение и кадр макета, потом код.

**Решено владельцем (2026-12-13).**

- Задачи идут последовательно: одна задача — одна сессия, без режима
  оркестратора. Отчёт задачи заканчивается промптом следующей задачи
  для новой сессии. Ветка у эпика одна.
- Каждое следующее замечание владельца дописывается в эпик задачей
  (T59 и дальше). Эпик закрывается, когда владелец так скажет.
- «Недавние» в панели не нужны: список дублирует страницу «Мои курсы».

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T58 | Убрать «Недавние» из панели | агент | — | — |
| [x] | T59 | Картинка набора вместо текста «go» на плитке | я + агент | да | — |
| [x] | T60 | Схема среды и «Что запускает тьютор» на странице набора | я + агент | да | — |
| [x] | T61 | Вид графа маршрута на странице курса | я + агент | да | — |
| [x] | T62 | Урок без рельса gradus | агент | — | — |
| [ ] | T63 | Markdown тьютора, урок в трёх областях и шаги задачи | я + агент | да | — |

**Почему такой порядок.** Задачи идут в том порядке, в каком владелец
даёт замечания.

#### T63. Markdown тьютора, урок в трёх областях и шаги задачи

**Цель.** Текст тьютора — сообщения в чате, теория и задача урока, итог
предложения финиша — нарисован по его разметке: жирный — жирным, код в
строке и блоки кода — моноширинным шрифтом на своём фоне, списки —
списками, а не со звёздочками и обратными кавычками. Страница урока
разделена на три области: урок или IDE — на всю главную область; задачи и
чат — вкладки одной панели справа, которая скрывается; всё — кнопками-значками
в верхней строке. «Проверить» не уезжает вверх, сколько бы ученик ни
переписывался. Задача урока — шаги, и тьютор при «Проверить» отмечает
сделанные.

**Почему.** Замечание владельца 2026-12-13 к чату урока: «мне не нравится
чат в уроке: 1) он не отображает стили — например,
`**list: какая строка виновата**` и блок
`` ```go tool pprof -list 'normalize' cpu.out``` `` показаны как есть,
со звёздочками и обратными кавычками; 2) не лучше ли поискать готовый
чат?». Видно в карточке урока в чате на странице урока: курс
«Профилирование и оптимизация производительности кода на Go», урок
«CPU-профиль из бенчмарка: найти горячую строку через top и list». Тот же
текст тьютора рисуют и чат курса, и другие карточки. Сейчас это решение
записи 29: пока запись 24 («Open») не решила, как чат рисует Markdown
модели, текст тьютора рисуется как текст, с переносами строк. По ходу
выбора владелец добавил: «нужно отделить сам чат от контента самого урока
с задачами; сами выполненные задачи должны помечаться как сделанные; а чат
для интерактивного взаимодействия с уроком. Если перемешать контент урока
с чатом, то кнопка Проверить, например, останется вверху чата и придётся
скролить, чтобы добраться до неё, если я много чатился во время урока».

**Сделать.** Как в T58–T62: решение, README макета, доски, затем код,
тесты и `tools/screens/screens.mjs`.

- Решения: запись 24 — Markdown модели рисует интерфейс библиотекой
  TanStack Markdown, «Open» закрыт, отклонённые подходы с причинами;
  запись 29 — текст тьютора по разметке; запись 32 — шаги урока и их
  отметки в вердикте; запись 35 — три области урока; DESIGN.md, README
  макета, промпт учителя `teacher/route.md`.
- Зависимость `@tanstack/markdown` 1.2.2: `package.json`,
  `package-lock.json`, `NOTICE`.
- Go: `start_lesson` — необязательный `steps`, список шагов в Markdown;
  `give_verdict` — необязательный `steps`, отметки по шагам урока;
  проекция отметок; `/api/courses/{id}/route` отдаёт шаги и отметки
  открытого урока; укороченный контекст (запись 33) укорачивает и шаги.
  Старые журналы без шагов читаются как прежде.
- Интерфейс: `Markdown.tsx` поверх TanStack Markdown — картинок нет,
  сырой HTML текстом, ссылки http(s) в новой вкладке; текст тьютора в
  чате и в карточках — по разметке; `Lesson.tsx` — меню значками, область
  урока, IDE, панель «Задачи» и «Чат»; `Tasks.tsx` — задача, шаги с
  отметками, «Проверить» и «Пропустить» в подвале.
- Макет: восемь досок урока — меню, области, панель; Markdown в словах
  досок урока и чата; тьютор сравнения отвечает теми же словами, его урок —
  с шагами и вердиктом, отметившим первый.

**Как проверить.** `just check` зелёный: урок в состояниях меню, семь
состояний IDE, чат курса и финиш совпадают с досками; лицензии npm и
`NOTICE`. `just run -port 8160`: в курсе «Профилирование…» на уроке
«CPU-профиль из бенчмарка…» теория — в области «Урок», задача — во
вкладке «Задачи», с разметкой, без звёздочек и обратных кавычек; меню
значками, панель скрывается, «Проверить» в подвале «Задачи»; в чате
курса — разметка. Новый урок настоящей модели — с шагами, а после
«Проверить» — с отметками.

**Разделы.** DECISIONS.md: запись 24 («Open», лицензии, зависимости),
запись 29 (текст тьютора как текст, решение 2026-12-08), запись 32
(урок, `start_lesson`, `give_verdict`), запись 33 (укороченный контекст),
запись 35 (рамка урока), запись 26 (сравнение экранов). AGENTS.md: «Ask
before adding a dependency». README макета: чат курса, «The lesson with
the IDE», «What the owner decided». Комментарий в начале
`web/src/Chat.tsx`. Архив [docs/plan/E8.md](docs/plan/E8.md): T60 и
T61 — как владелец выбирал из вариантов.

**Мой шаг.** Выбрать подход и вид из вариантов; разрешить зависимость.

**Не делать.** Не менять того, что модель уже записала в журнал: журнал
хранит текст, разметку рисует интерфейс. Не делать шаги и их отметки
обязательными: журналы начатых курсов должны читаться. Не трогать
полосу значков code-server внутри IDE.

**Риски.** Задача больше одного ревью (правило 4): владелец решил делать
её одной задачей.

**Решено владельцем (2026-12-13).**

- Markdown рисует библиотека TanStack Markdown, `@tanstack/markdown`
  1.2.2 (MIT, без зависимостей, ≈ 6 КБ gzip), в элементы React;
  зависимость разрешена. Пока маленькое подмножество, картинки и прочее —
  потом. Варианты первого круга —
  https://claude.ai/artifact/6ayMHDcYLRcE7fqnxHKbsy: свой рендер (A),
  markdown-to-jsx с highlight.js (B), готовые чаты (C). Свой рендер
  отклонён: подмножество будет расти. Готовый чат отклонён — после
  поиска по обзорам 2026 года (assistant-ui, Streamdown, deep-chat,
  chatscope, NLUX, LlamaIndex chat-ui, CopilotKit, Ant Design X, Gravity UI
  AIKit, MUI X Chat, AI Elements): лицензии вне списка, сотни пакетов или
  чужой набор компонентов, а чат gradus с карточками уже есть. Подсветки
  кода пока нет.
- Версия 1.2.2, хотя она вышла в день решения: выдержка Dependabot в
  3 дня к ручному выбору не относится.
- Ссылки http(s) открываются в новой вкладке без передачи адреса gradus,
  прочие — текстом.
- Урок — в трёх областях, макет —
  https://claude.ai/artifact/JtdRK2C6LjN51MbsF7dhAZ («макет подходит»):
  в верхней строке справа меню значками без текста — «Урок» и «IDE»
  переключают главную область на весь экран; «Задачи» и «Чат» — вкладки
  одной панели справа; у панели своя кнопка, которая её скрывает. Раскладки
  L1 (урок над чатом), L3 (три колонки) и L4 (задание поверх IDE) —
  https://claude.ai/artifact/XiQN3wwDSqcqC1T7utFY3F — отклонены.
- «Проверить» — только в подвале вкладки «Задачи»: при скрытой панели
  ученик открывает её значком «Задачи».
- Шаги отмечает тьютор при «Проверить» (S2): модель даёт шаги списком при
  открытии урока, вердикт отмечает подтверждённые. Отметки ученика (S1) и
  двойные отметки (S3) отклонены.
- Всё — одной задачей T63, а не тремя (Markdown; три области; шаги).
