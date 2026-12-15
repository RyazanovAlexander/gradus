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
was not done. The next free one: of a task — **T84**, raised here by whoever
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
| [x] | T77 | IDE урока готова к отладке: Delve, профиль запуска, расширения набора | агент | да | — |
| [x] | T78 | Промпт учителя без ограничений: учитель делает в файлах урока то, о чём просит ученик | агент | да | — |
| [x] | T79 | Почему маршрут курса короткий | агент | — | — |
| [-] | T80 | Подробный маршрут с самого начала | агент | да | T79 |
| [x] | T81 | Урок помнит место прокрутки при переключении областей | агент | — | — |
| [ ] | T82 | Анимация ожидания вместо текста «Тьютор …» | я + агент | да | T81 |
| [ ] | T83 | Урок даёт задачи по одной и проверяет каждую отдельно | я + агент | да | — |

**Почему такой порядок.** Задачи идут в том порядке, в каком владелец
их даёт. T76 — после T75: страница урока для движения дополняет схемы
SVG, а не заменяет их. T77 от них не зависит: это образ курса и IDE. T78 — после T77 по
порядку замечаний владельца, от неё не зависит. T79 разбирает замечание о
коротком маршруте, T80 — правка, которую владелец выбрал по её итогам.
T82 — после T81: обе меняют экран урока. T83 от них не зависит: это
урок и его проверка.

#### T80. Подробный маршрут с самого начала

**Цель.** По итогам T79 (владелец, 2026-12-15): маршрут курса сразу
показывает все темы пути к цели, а не крупные блоки на дальнюю часть. На
запрос «Составь мне курс по конкурентности в Go от азов до продвинутого
уровня» тем должно быть в разы больше, чем сейчас строит настоящая модель
(17 узлов, из них 8 крупных тем).

**Сделать.**

- `teacher/route.md`: убрать предложение строить дальнюю часть крупными
  темами («topics far from where the learner stands may be large ones
  (`area`), to be split into nodes when the learner comes near»), так чтобы
  маршрут целиком был в узлах. Фактом, а не запретом (запись 38).
- Предел узлов маршрута: 60 → около 150 (`route.MaxNodes`, `maxItems`
  схемы `change_route`, описание инструмента). Проверить, что страница
  курса рисует столько узлов — граф, линии `after`, счётчик «впереди», —
  и что маршрут в контексте каждого вызова (запись 33) не раздувает его.
- Решение: поправка записи 32 («The route is the model's», «The bounds
  of the graph»), отклонённое «дальняя часть крупными темами» — с
  причиной; DESIGN.md, «The course's page». Доска `CourseHome.dc.html`
  остаётся как есть: расхождение — в README макета, «Where the documents
  differ».
- Тесты: предел, схема, промпт.

**Как проверить.** Стенд на настоящей модели (Claude Code), тот же
запрос и те же ответы, что в пробе T79: маршрут в узлах, во много раз
больше 17, без крупных тем или почти без них; страница курса его рисует,
скриншоты прочитаны. Маршрут строится в пределах одного вызова (8 ходов,
8 вызовов инструментов). `just check`.

**Разделы.** DECISIONS.md, записи 32, 33, 38; DESIGN.md, «The course's
page»; `teacher/route.md`; `internal/route`; страница курса в `web/`;
[README макета](draft/mockup/README.md), «The course's page» и «Where the
documents differ».

**Решено владельцем (2026-12-15).** Подробный маршрут сразу: модель
строит весь маршрут узлами с начала, предел растёт с 60 примерно до 150,
доска макета остаётся как есть.

**Решить при планировании.** Остаётся ли `area`: например, для того, что
ученик добавил к цели позже, — или уходит вместе с отметкой «крупная
тема» в легенде. Точный предел и почему он: что рисует страница, сколько
маршрут занимает в контексте вызова. Хватит ли одного `change_route`,
если в списке изменения не больше 60 пунктов. Сценарный учитель макета
(`tools/screens/tutor.mjs`) рисует маршрут доски и не меняется.

**Риски.** Длинная страница курса; граф с десятками линий `after`
нечитаем; модель строит длинный маршрут и потом не меняет его по
ученику.

**Не делаем (2026-12-15).** Владелец проверил маршрут на стенде с
настоящей моделью: всё нормально. Короткий маршрут со скриншота T79 был
маршрутом сценарного учителя макета, а не модели. Запись 32 и
`teacher/route.md` остаются как есть: дальняя часть — крупными темами,
предел — 60 узлов.

#### T82. Анимация ожидания вместо текста «Тьютор …»

**Цель.** Замечание владельца на стенде (2026-12-15): пока тьютор работает,
интерфейс пишет строку текста — «Тьютор проверяет решение…» под
«Проверить» и «Пропустить», «Тьютор готовит урок…», «Тьютор пишет…». Вместо
текста — анимация, во всех местах, где ученик ждёт: создание урока,
проверка решения и остальные.

**Сделать.**

- Собрать все места ожидания: ответ тьютора в чате («Тьютор пишет…»),
  урок готовится («Тьютор готовит урок…»), проверка решения в задачах урока
  и в чате («Тьютор проверяет решение…»), схема рисуется («Схема
  рисуется…»), курс удаляется («Удаляется…»); сверить с состояниями IDE
  (образ собирается, IDE запускается) — у них свои карточки.
- Сначала макет в Claude Artifacts: анимация каждого места, в тёмной и
  светлой теме, с `prefers-reduced-motion`. Владелец выбирает вариант.
- После выбора — решение (запись DECISIONS.md или поправка записи) и кадры
  доски `draft/mockup/` с её README; потом код в `web/`: анимация
  на месте текста, для читалки экрана — прежние слова (`aria-live`,
  `role="status"`), тесты, сравнение экранов с макетом.

**Как проверить.** Макет открыт владельцем и вариант выбран. Стенд с
настоящей моделью: создание урока, проверка решения, ответ в чате — везде
анимация, без строки текста; с уменьшенным движением системы — без
движения. `just check`.

**Разделы.** [README макета](draft/mockup/README.md); DECISIONS.md, записи
29 (чат), 32 (урок и вердикт), 35 (экран урока); `web/src/text/`;
`web/src/Tasks.tsx`, `Chat.tsx`, `Lesson.tsx`, `Picture.tsx`, `CourseMenu.tsx`.

**Мой шаг.** Выбрать вариант анимации по макету в Claude Artifacts.

**Решить при планировании.** Одна анимация на все места или своя у
каждого (проверка, урок, ответ). Остаются ли рядом короткие слова.
Что видно, когда ожидание долгое (проверка с прогоном тестов — до минуты).

#### T83. Урок даёт задачи по одной и проверяет каждую отдельно

**Цель.** Замечание владельца на стенде (2026-12-15): в уроке «Горутины,
go-выражение и sync.WaitGroup» три задачи — `ParallelMap`, ошибки
`SumSquares`, ответы в `answers.md` — видны сразу, и «Проверить» проверяет
все три разом: первая решена, а вердикт — «Неверно», потому что две другие
не тронуты. На вопрос «ты проверяешь сразу 3 задачи а не одну?» тьютор
ответил: «Да, я проверяю урок целиком: все три шага за раз». Так неправильно.
Тьютор даёт одну задачу; когда ученик её выполнил, даёт следующую и
проверяет каждую отдельно.

**Сделать.**

- Разобрать, почему так: `start_lesson` берёт `steps` урока сразу все, панель
  задач показывает их списком, «Проверить» сдаёт урок, а `give_verdict`
  судит решение целиком и закрывает урок только целиком (запись 32,
  `teacher/route.md`, `internal/lesson`).
- Решение с владельцем: как тьютор даёт следующую задачу урока (новый
  инструмент, поправка `start_lesson` или `steps`, или урок на одну задачу),
  что значит «Проверить» — текущая задача, — и вердикт по ней: «верно»
  открывает следующую, «неверно» оставляет её. Без жёсткой педагогики в
  коде (AGENTS.md, «Do not hard-code pedagogy»): сколько задач и какие —
  решает модель; промпт — фактами, без запретов (запись 38).
- Поправить запись 32 или новая запись, DESIGN.md, при нужде — кадр доски
  урока и README макета; код, тесты, сценарный учитель макета.

**Как проверить.** Стенд с настоящей моделью: урок с несколькими задачами
показывает одну; решена первая — «Проверить» судит только её, вердикт
«верно», появляется вторая; вторая не решена — «неверно» только по ней,
первая остаётся сделанной. `just check`.

**Разделы.** DECISIONS.md, записи 32 (урок, `steps`, вердикт), 35 (экран
урока), 38 (промпт фактами); DESIGN.md, «Core loop»; `teacher/route.md`;
`internal/lesson`; `web/src/Tasks.tsx`; [README макета](draft/mockup/README.md),
экран урока.

**Мой шаг.** Решение о форме: как тьютор выдаёт следующую задачу и что
судит «Проверить».

**Решить при планировании.** Остаются ли `steps` списком, видным сразу,
или следующая задача появляется только после «верно». Что значит
«Пропустить» — задачу или урок. Как узел получает «подтверждено делом»:
по последней задаче или по всем.
