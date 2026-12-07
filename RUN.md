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
was not done. The next free one: of a task — **T19**, raised here by whoever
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

## Current epic — E2. Первый разговор с тьютором

**Результат.** Запрос с начального экрана создаёт курс — папку с журналом —
и открывает чат курса по [draft/mockup/Main.dc.html](draft/mockup/Main.dc.html).
Тьютор — модель, которую ученик выбрал из нескольких провайдеров, — отвечает
потоком, спрашивает виджетами, и ученик подтверждает «Цель курса». Всё, что
случилось, — в журнале. Экран чата сверяется с макетом снимками.

**Ветка.** `e2-tutor-chat`, от `main`: E1 влит. Первый коммит — этот план,
дальше коммит на задачу.

**Основа.** [draft/mockup/README.md](draft/mockup/README.md): «The course's
chat», «The dialog «Новый курс»», «What the owner decided», «Where the
documents differ», «What is open» 1, 4, 5, 6; [docs/DESIGN.md](docs/DESIGN.md):
«Principles» 5, «Core loop», «Architecture», «State», «Stack», «Open
questions» 1, 2, 5, 7; [docs/DECISIONS.md](docs/DECISIONS.md): записи 7, 8,
12, 14, 15, 16, 25, 26; [AGENTS.md](AGENTS.md): «Rules».

**Решено владельцем (2026-12-07).**

- По умолчанию модель вызывается не по ключу API: через Claude Code самого
  ученика, под его подпиской, или через другого провайдера. Ключ API
  остаётся одним из вариантов, а не единственным.
- Перед решением — обзор готовых решений, которые дают выбор из нескольких
  провайдеров и локальные модели. Итог — отдельный документ
  `docs/PROVIDERS.md`, решение — записью DECISIONS.md со ссылкой на него.
- К концу эпика работают несколько провайдеров, и ученик выбирает между
  ними. Экрана «Настройки» в макете нет, поэтому выбор — флагом или файлом,
  как решит T11.
- gradus не делает своего входа в claude.ai и не читает, не хранит и не
  передаёт учётные данные Claude. Ученик входит в неизменённый Claude Code
  сам, процессом Anthropic. Так требуют условия Anthropic (Legal and
  compliance, «Authentication and credential use»).
- Объём — до подтверждённой цели курса. Маршрут, страница курса и урок —
  следующие эпики.
- Бинарник по-прежнему работает в dev container, где Claude Code уже есть.
  Контейнер набора — в другом эпике.

**Не входит.** Код ученика, задачи, «Проверить» и «Пропустить», вердикт.
Граф, маршрут, страница курса, урок, IDE. Экраны «Мои курсы» и «Наборы»,
диалог «Новый курс» как экран, «Настройки». Контейнер набора, выбор набора
моделью. Удаление и архив курса. Контекст: файлы, папка, репозиторий.
Распространение gradus другим ученикам — его условия: строка долга.

**Риски.**

- Обзор не найдёт готового решения, которое не нарушает «тонкую обвязку» и
  «спроси перед зависимостью». Тогда — свой интерфейс `Provider` с
  адаптерами, как в записи 15, и T14 или T15 может перерасти одно ревью.
  Разделить её до начала (правило 4).
- С Claude Code цикл агента, его системный промпт и встроенные инструменты
  принадлежат Claude Code, а не gradus. Если запереть их нельзя, то есть
  оставить только инструменты gradus, без команд и записи файлов, этот
  адаптер не годится по умолчанию. Решает T11.
- В CI нет ни модели, ни входа в Claude Code. Всё, что проверяет код, идёт
  через подставной провайдер и заглушки бинарников. Настоящая модель
  проверяется только руками, в T18.
- Квота подписки общая с работой ученика в Claude Code, а её лимиты
  рассчитаны на «обычное индивидуальное» использование.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T10 | Обзор: готовые решения для нескольких провайдеров и локальных моделей | агент, читаю я | да | — |
| [ ] | T11 | Решение о провайдерах: по умолчанию Claude Code ученика или другой; правила AGENTS.md | агент, читаю я | да | T10 |
| [ ] | T12 | Решения о курсе и чате: что делает запрос, папка курса, триггеры, виджеты, контракт вызова | агент, читаю я | да | — |
| [ ] | T13 | Папка курса и журнал; запрос с начального экрана создаёт курс | агент | да | T12 |
| [ ] | T14 | Провайдер по умолчанию и подставной; вызов модели и поток по SSE | агент | да | T11, T13 |
| [ ] | T15 | Остальные провайдеры и выбор между ними | агент | да | T14 |
| [ ] | T16 | Экран чата курса и его сверка с макетом | агент | да | T14 |
| [ ] | T17 | Виджеты и «Цель курса» | агент | да | T12, T16 |
| [ ] | T18 | Промпт тьютора и проба на настоящей модели | я + агент | да | T15, T17 |

**Почему такой порядок.**

- T10 первая: от обзора зависит, будет ли у gradus свой интерфейс
  провайдера или готовая библиотека, а с ней зависимость, лицензия и вес.
- T11 отдельно от T10: обзор — документ, который читают целиком, а решение
  правит DECISIONS.md, DESIGN.md и AGENTS.md. Вместе это больше одного
  ревью.
- T12 не зависит от T10 и T11, но стоит до кода: пока расхождение с макетом
  не снято, по нему не строят (README макета, «Where the work falls»).
- T13 до провайдеров: курсу и журналу модель не нужна, а вызов модели пишет
  в журнал.
- T14 и T15 раздельно: первый адаптер вводит интерфейс, поток и подставной
  провайдер для тестов, а остальные адаптеры и выбор только добавляют к
  ним.
- T16 после T14: экрану нужен поток ответа, но не все провайдеры.
- T17 после T16: виджеты — карточки в потоке чата.
- T18 последняя: промпт пробуют на готовом пути, на всех провайдерах.

### Задачи

#### T10. Обзор: готовые решения для нескольких провайдеров и локальных моделей

**Цель.** Владелец видит, какие готовые решения дают Go-программе на машине
ученика выбор провайдера модели и локальные модели, и что каждое стоит.
По этому решает T11.

**Сделать.**

- Найти и сравнить в сети, по первоисточникам — репозиториям, документации,
  лицензиям:
  - Go-библиотеки над несколькими провайдерами, в том числе Eino и ADK Go
    из записи 15;
  - локальные шлюзы и прокси, которые дают один API ко многим провайдерам;
  - среды локальных моделей и их совместимые API;
  - Claude Code как движок: его headless-режим, ограничение инструментов,
    свои инструменты gradus через MCP, работа с другими провайдерами;
  - что ещё найдётся.
- Для каждого: лицензия, зрелость и сопровождение, точная версия, вес
  зависимости, работает ли без сервера и без сети (кроме вызова модели),
  вызов инструментов, поток, структурированный ответ, какие провайдеры и
  локальные модели, как держит учётные данные.
- Отдельно — условия Anthropic для Claude Code с подпиской ученика, со
  ссылками и цитатами.
- Итог — `docs/PROVIDERS.md`: таблица, вывод и рекомендация на 2–3
  варианта. Без решения: его принимает T11.

**Как проверить.** Владелец читает документ целиком. У каждого утверждения
о решении есть ссылка на первоисточник. `just check` зелёный.

**Разделы.** DESIGN.md: «Stack», «Open questions» 1, 2; DECISIONS.md:
записи 8, 15; AGENTS.md: «Rules».

**Не делать.** Код, зависимости, правку DECISIONS.md и DESIGN.md.

**Решить при планировании.** Список кандидатов до поиска — согласовать с
владельцем. Нужна ли маленькая проба кандидатов (вызов, инструмент, поток)
вне репозитория, на ключе или подписке владельца.

#### T11. Решение о провайдерах

**Цель.** Документы говорят, через что gradus вызывает модель, что по
умолчанию, как ученик выбирает и где граница безопасности.

**Сделать.**

- Записью DECISIONS.md: провайдер по умолчанию (Claude Code ученика или
  другой — по T10), остальные провайдеры, как ученик выбирает (флаг, файл),
  готовое решение или свой интерфейс `Provider`, свой цикл агента или чужой.
  Отвергнутое — с причинами. Запись 15 возвращает рассмотренный вариант
  «обёртка Claude Code CLI»: сказать, что изменилось.
- Поправить запись 8 («единственная внешняя зависимость — ключ API
  ученика») и запись 15 («Superseded in part»).
- AGENTS.md, «Rules»: «The only network call is to the LLM API with the
  learner's key» и «The learner's API key comes from the environment» — под
  новое решение. Сюда же правило: gradus не читает, не хранит и не передаёт
  учётные данные Claude.
- DESIGN.md: «Principles» 5, «Architecture» (LLM client), «Stack» (Agent
  loop, LLM client), «Open questions» 1 и 2.
- Строка долга: распространение gradus другим ученикам с Claude Code —
  условия Anthropic (Commercial Terms), когда вернуться.

**Как проверить.** Владелец читает правку строка за строкой. В DECISIONS.md,
DESIGN.md и AGENTS.md не остаётся «только ключ API». `just check` зелёный.

**Разделы.** `docs/PROVIDERS.md`; DECISIONS.md: записи 8, 14, 15; DESIGN.md:
«Principles», «Architecture», «Stack», «Open questions»; AGENTS.md:
«Rules».

**Не делать.** Код. Решения о курсе и чате — это T12.

**Решить при планировании.** Как Claude Code запирается до инструментов
gradus, если он выбран по умолчанию. Какие провайдеры входят в E2.

#### T12. Решения о курсе и чате

**Цель.** Документы говорят, что делает запрос с начального экрана, где
живёт курс и что тьютор может показать в чате, так что T13–T17 строят по
ним.

**Сделать.**

- README макета, «What is open» 1: что делает отправка запроса и как
  начальный экран стоит рядом с диалогом «Новый курс».
- Строка «Several courses, each a folder»: папка курса, где она лежит, что в
  ней; журнал из записи 12 — для этого эпика.
- Строка о триггерах и запись 7: создание курса, сообщение чата,
  отправленный виджет вызывают модель. «Проверить» и «Пропустить» — не в
  E2.
- «What is open» 5: виджеты — набор примитивов, которые модель собирает
  (рекомендация README), или иное. Какие нужны в E2: «Цель курса» и, если
  владелец решит, шкала. Шкала уровня задевает запись 16 (Deferred).
- «What is open» 6 и открытый вопрос 5 DESIGN.md — в той части, что нужна
  чату: что идёт в контекст, какие инструменты у модели в E2, что пишется в
  журнал.
- Снятые строки убрать из таблицы README макета, как сделала T02.

**Как проверить.** Владелец читает правку строка за строкой; для чата и
цели курса не остаётся противоречий между макетом и документами. `just
check` зелёный.

**Разделы.** README макета: «The flow», «The dialog «Новый курс»», «The
course's chat», «Where the documents differ», «What is open» 1, 4, 5, 6;
DECISIONS.md: записи 7, 12, 16, 25; DESIGN.md: «Core loop», «State»,
«Layer 4 · Disk», «Open questions» 5, 7.

**Не делать.** Код. Решать строки маршрута, урока, наборов и контейнера.

**Решить при планировании.** Список строк таблицы, которые берёт эпик, —
согласовать с владельцем до правки.

#### T13. Папка курса и журнал

**Цель.** Запрос с начального экрана создаёт курс: папку с журналом, где
записан запрос, и ученик попадает на страницу чата курса, пока пустую.

**Сделать.**

- Go: папка курса и журнал `journal.jsonl`, только дописывание, по T12.
  Создание курса по запросу.
- HTTP: создать курс, прочитать курс. Кнопка «Начать курс» становится
  доступной и ведёт в чат курса.
- Тесты: журнал не переписывается, курс создаётся и читается, запрос и
  кнопка.

**Как проверить.** `just check` зелёный; руками: `just run`, запрос, папка
курса с журналом на диске.

**Разделы.** DECISIONS.md: запись 12 и записи T12; DESIGN.md: «State»,
«Layer 4 · Disk»; AGENTS.md: «The journal is append-only».

**Не делать.** Вызов модели. Экран чата сверх пустой страницы.

**Решить при планировании.** Где лежат папки курсов по умолчанию и как это
переопределить. Формат записи журнала.

#### T14. Провайдер по умолчанию и подставной

**Цель.** Сообщение ученика уходит модели через провайдер по умолчанию, и
ответ приходит потоком.

**Сделать.**

- Интерфейс провайдера (или готовое решение) по T11; адаптер по
  умолчанию; подставной провайдер для тестов и CI.
- Вызов только на триггеры T12; запрос и ответ — в журнал.
- Поток ответа по SSE.
- Ошибки: провайдер не найден, нет входа, вызов упал — ученик видит, что
  делать.
- Тесты без сети и без модели: подставной провайдер; для Claude Code —
  заглушка бинарника, как заглушки gradus в
  `tools/screens/test/screens.test.mjs`.

**Как проверить.** `just check` зелёный; руками: курс, сообщение, ответ
настоящей модели в ответе HTTP.

**Разделы.** Записи T11 и T12; DECISIONS.md: записи 7, 14; DESIGN.md:
«Layer 2 · Core», «Layer 3 · Tools and context»; AGENTS.md: «Do not call
the LLM outside the agreed triggers», «Keep the execution boundary».

**Не делать.** Остальные провайдеры — T15. Виджеты — T17.

**Решить при планировании.** Как запирается Claude Code, если он по
умолчанию. Тайм-ауты и отмена.

#### T15. Остальные провайдеры и выбор между ними

**Цель.** Ученик выбирает провайдера из тех, что решила T11, и путь
работает на каждом.

**Сделать.** Адаптеры по T11; выбор флагом или файлом; ученику видно, какой
провайдер работает; тесты на каждый адаптер без сети.

**Как проверить.** `just check` зелёный; руками: тот же курс на каждом
провайдере, что есть у владельца.

**Разделы.** Записи T11; `docs/PROVIDERS.md`.

**Не делать.** Экран «Настройки».

**Решить при планировании.** Список адаптеров и где лежит выбор.

#### T16. Экран чата курса

**Цель.** Чат курса выглядит как
[Main.dc.html](draft/mockup/Main.dc.html) и показывает разговор потоком.

**Сделать.**

- Экран: название курса, столбец сообщений (ученика — пузыри справа,
  тьютора — текст слева), поле «Напишите тьютору», поток ответа.
- Сверка с макетом снимками: состояния чата в `tools/screens/`, по записи
  26; отличия от макета — отступлениями, как в T06.
- Тесты экрана в Chromium.

**Как проверить.** `just check` зелёный, включая сверку; руками: разговор в
браузере.

**Разделы.** README макета: «The course's chat», «The look»; DECISIONS.md:
записи 24, 26.

**Не делать.** Виджеты — T17. Готовые ответы над полем — по решению T12.

**Решить при планировании.** Что сверять, если сообщения в макете — текст
образца, а в gradus — ответ модели: подставной провайдер с теми же
текстами.

#### T17. Виджеты и «Цель курса»

**Цель.** Тьютор спрашивает виджетами, а ученик подтверждает «Цель курса»,
и это записано в журнал.

**Сделать.** Виджеты по T12 как инструменты модели; их карточки в потоке
чата; ответ виджета — в журнал и, по T12, вызов модели; «Цель курса» —
черновик, «Изменить», «Подтвердить и построить маршрут»; подтверждённая
цель — в журнале. Сверка карточек с макетом.

**Как проверить.** `just check` зелёный; руками: цель подтверждена, запись
в журнале.

**Разделы.** README макета: «The course's chat»; записи T12; DECISIONS.md:
записи 3, 16.

**Не делать.** Маршрут после «Подтвердить и построить маршрут»: кнопка
записывает цель, маршрут — следующий эпик.

**Решить при планировании.** Куда ведёт «Подтвердить и построить маршрут»,
пока маршрута нет.

#### T18. Промпт тьютора и проба на настоящей модели

**Цель.** Владелец проходит путь от запроса до цели курса на своём запросе
(конкурентность в Go к собеседованию Staff) и на каждом провайдере, и
тьютор ведёт разговор так, как владелец ждёт.

**Сделать.** Промпт тьютора для начала курса — в папке учителя, по записи
9 и DESIGN.md, «Layer 4 · Disk»; без зашитой педагогики (AGENTS.md).
Проба с владельцем; правки промпта; что не так у модели или провайдера — в
отчёт и в долг.

**Как проверить.** Владелец доходит до подтверждённой цели; журнал читается.
`just check` зелёный.

**Разделы.** DESIGN.md: «Principles», «Core loop»; DECISIONS.md: записи 1,
3, 9; AGENTS.md: «Do not hard-code pedagogy».

**Мой шаг.** Пройти путь на своём запросе, на каждом провайдере.

**Решить при планировании.** Где лежит промпт, если записи 9 и макет
расходятся («A teacher is a folder» и набор).
