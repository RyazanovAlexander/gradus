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
was not done. The next free one: of a task — **T09**, raised here by whoever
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

## Current epic — E1. Начальный экран

**Результат.** `gradus` — один Go-бинарник, который в dev container слушает
127.0.0.1 и отдаёт начальный экран макета,
[draft/mockup/Start.dc.html](draft/mockup/Start.dc.html): полосу значков с
подсказками и раскрываемой панелью, заголовок «Чему хотите научиться?», поле
запроса и три примера запросов. Программа сверяет его с макетом по снимкам
браузером. Стек интерфейса выбран и записан, а документы не расходятся с
макетом в том, что касается этого экрана.

**Ветка.** `e1-start-screen`, от `interface-mockup`: эпик стоит на макете,
которого ещё нет в `main`. Первый коммит — этот план, дальше коммит на
задачу.

**Основа.** [draft/mockup/README.md](draft/mockup/README.md): «The rail and
the panel», «The look», «What the owner decided», «Where the documents
differ», «What is open»; [docs/DESIGN.md](docs/DESIGN.md): «Stack», «Open
questions»; [docs/DECISIONS.md](docs/DECISIONS.md): записи 10, 15, 19, 20,
23; [docs/QUALITY.md](docs/QUALITY.md): «With the first Go code».

**Решено владельцем (2026-12-07).**

- Первый экран приложения — начальный, `Start.dc.html`. Это решает первую
  половину открытого вопроса 1 README макета, где рекомендовано его убрать.
  Кнопка «Новый курс на этом наборе» в «Наборах» остаётся открытой.
- Первая задача эпика — выбор стека интерфейса в браузере: открытый вопрос 3
  в DESIGN.md и запись 15 со статусом Proposed.
- Отправка запроса в E1 ничего не делает: кнопка видна и недоступна. Модель
  не вызывается, ключ API в E1 не нужен; открытые вопросы 2 и 5 DESIGN.md
  остаются открытыми.
- «Мои курсы» и «Наборы» на полосе и в панели видны, с подсказками, и
  недоступны, пока нет их экранов.
- Бинарник работает прямо в dev container. Контейнер набора — в другом
  эпике.
- Шрифт — системный: `Inter, system-ui, sans-serif`, без загрузки. Файл
  шрифта в бинарник не встраивается, страница в сеть не ходит.
- Совпадение с макетом проверяют снимки браузером, отдельной задачей.

**Не входит.** Вызов модели, ключ API, триггеры записи 7. Сохранение запроса,
папки курсов, журнал. Экраны «Мои курсы» и «Наборы», диалог «Новый курс»,
чат, страница курса, урок. Контейнер набора и IDE в браузере. Ширина меньше
1440 px и светлая тема (README макета, «What is open», 12).

**Риски.**

- Стек со шагом сборки фронтенда или с Node в тестах меняет toolchain stage
  и CI (записи 19, 20, 23). Тогда T03 может перерасти одно ревью: разделить
  его до начала (правило 4). Сбылось: T01 выбрала SPA (запись 24), и T03
  разделена на T03, T07 и T08 до начала.
- Снимкам нужен браузер в dev container, а это крупная зависимость. Если
  владелец её не примет, T06 уходит в `[?]`, и с макетом сверяет глаз
  владельца. Снят: браузер принят записью 24 для всех тестов экранов, его
  ставит T08, а T06 берёт готовый.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T01 | Стек интерфейса: сравнить варианты по всему макету, записать решение | агент, читаю я | да | — |
| [x] | T02 | Документы: снять расхождения с макетом, которые касаются начального экрана | агент, читаю я | да | — |
| [ ] | T03 | Первый Go-код: модуль, бинарник, сервер на 127.0.0.1 | агент | — | T01 |
| [ ] | T07 | Фронтенд: Node в toolchain, пакеты, сборка, проверки и CI | агент | да | T03 |
| [ ] | T08 | Браузер в образе и тесты экранов в Chromium | агент | да | T07 |
| [ ] | T04 | Каркас страницы: полоса значков, подсказки, панель | агент | да | T02, T08 |
| [ ] | T05 | Начальный экран: заголовок, поле запроса, примеры | агент | — | T04 |
| [ ] | T06 | Сверка с макетом снимками браузером | я + агент | да | T05 |

**Почему такой порядок.**

- T01 первая по решению владельца: от стека зависят раскладка кода, сборка,
  тесты, образ и CI.
- T02 не зависит от T01, но стоит до кода: пока расхождение не снято, по нему
  не строят (README макета). Запись 15 правит T01, не T02.
- T03 отдельно от экрана: первый `go.mod` включает все Go-проверки, `gomod` в
  Dependabot и значок версии Go — это ревью инфраструктуры, а не интерфейса.
- T07 и T08 отделены от T03 при T01: SPA (запись 24) приносит Node в
  toolchain stage, пакеты npm, сборку, свои проверки, CI и браузер в образе —
  вместе это больше одного ревью (правило 4). T07 — всё, что работает без
  браузера; T08 — браузер, потому что он меняет образ сильнее всего.
- T04 после T08: каркас тестируют в Chromium.
- T04 отдельно от T05: полоса и панель общие для всех экранов макета. Своё
  ревью делает их каркасом, который возьмут следующие экраны, а T05 остаётся
  маленькой.
- T06 последняя: сравнивать можно только готовый экран.

#### T03. Первый Go-код: модуль, бинарник, сервер

**Цель.** В репозитории есть Go-модуль и бинарник `gradus`, который слушает
127.0.0.1 и отдаёт страницу из `embed`. Go-проверки и CI работают по
настоящему коду.

**Сделать.**

- `go.mod` в корне, версия Go — по `GO_VERSION` в .devcontainer/Dockerfile.
  Пакет бинарника и пакет сервера; раскладка — по стеку T01.
- HTTP-сервер на `net/http`: адрес только 127.0.0.1, порт по умолчанию и
  флаг, таймауты, остановка по сигналу. Отдаёт одну страницу-заглушку из
  `embed` — простой HTML, сборку SPA на её место ставит T07 — и ничего не
  берёт из сети.
- Рецепт just для запуска в dev container. VS Code пробрасывает порт, как для
  `just mockup`; порт не совпадает с 8157, чтобы оба работали рядом.
- docs/QUALITY.md, «With the first Go code»: `gomod` в
  .github/dependabot.yml для `/`, с расписанием и cooldown остальных; значок
  версии Go в README.md. Раздел потом переписать: шаги сделаны.
- В .gitignore — то, что оставляет сборка Go.
- Тесты: сервер слушает только loopback; страница отдаётся с верным
  Content-Type; неизвестный путь — 404; остановка по сигналу.

**Как проверить.** `just check` — теперь с настоящими Go-проверками; рецепт
запуска, адрес в браузере; на PR зелёные CI и `codecov/patch`.

**Разделы.** QUALITY.md: «With the first Go code», «Versions»; DESIGN.md:
«Stack», «Layer 2 · Core»; DECISIONS.md: запись 24, записи 8, 19, 20;
AGENTS.md: «Exact versions only», «Ask before adding a dependency».

**Не делать.** Полосу и экран. Вызов модели, файлы состояния. Node, npm,
сборку фронтенда — это T07. Зависимости сверх согласованных в T01.

#### T07. Фронтенд: Node в toolchain, пакеты, сборка, проверки

**Цель.** SPA из записи 24 собирается, проверяется и встраивается в бинарник;
CI гоняет её проверки, как Go-проверки. Браузера ещё нет: тесты — в Node.

**Сделать.**

- Node 24.21.0 — в toolchain stage .devcontainer/Dockerfile: ARG и sha256
  переезжают из `devcontainer`; там остаются gh, gopls, Claude Code.
- `package.json` и `package-lock.json` с точными версиями записи 24 — без
  `playwright` и `@vitest/browser-playwright` (это T08); `.npmrc` с
  `save-exact=true` и `ignore-scripts=true`.
- `vite.config.ts` (сервер разработки на 127.0.0.1, `build.cssMinify:
  'esbuild'`), `tsconfig`, `biome.json`, `vitest.config.ts` с проектом Node.
- Оболочка на React вместо заглушки T03: сборка Vite ложится туда, откуда её
  берёт `embed`, и бинарник отдаёт её с верным Content-Type.
- Рецепты just: Biome и `tsc --noEmit`; Vitest в Node с покрытием
  `coverage/lcov.info`; `npm audit --omit=dev`; проверка лицензий
  `package-lock.json` против `ALLOWED_LICENSES` с `licenses.json` — исключение
  `lightningcss` с причиной записи 24; NOTICE того, что попадает в бинарник
  из npm. Всё — в `just check`.
- CI: ci.yml гоняет новые рецепты и `mockup-test` в toolchain stage, шлёт
  lcov в Codecov рядом с `go.out`; codeql.yml — язык
  `javascript-typescript`; .github/dependabot.yml — экосистема npm, cooldown
  как у остальных, группа для vitest, `@vitest/*`, vite и
  `@vitejs/plugin-react`.
- .gitignore: `node_modules/`, сборка, покрытие. .sonarcloud.properties — если
  что-то из этого он должен пропускать.
- docs/QUALITY.md: «Local checks», «CI», «Versions» — новые рецепты, Node в
  toolchain stage, npm в Dependabot; абзац «In `check` and not in CI»
  переписать. AGENTS.md, «Finishing a task», шаг 3 — если меняется состав
  `just check`.
- Тесты: проверки лицензий — разрешённая, исключённая, запрещённая,
  выражение с OR; оболочки — в Node; Go — сборка отдаётся из `embed`.

**Как проверить.** `just check` зелёный; запуск бинарника, оболочка в
браузере; на PR зелёные CI, CodeQL обоих языков и `codecov/patch`.

**Разделы.** DECISIONS.md: записи 19, 20, 23, 24; QUALITY.md; AGENTS.md:
«Exact versions only», «Ask before adding a dependency», «Finishing a task»;
justfile: `ALLOWED_LICENSES`.

**Не делать.** Браузер и тесты в нём — T08. Полосу и экран — T04, T05.
Пакеты сверх записи 24.

**Решить при планировании.** Раскладка папок фронтенда. Как Go-проверки и
CodeQL видят `embed`, когда сборки ещё нет: заглушка в репозитории или
сборка до них. Имена рецептов и их место среди `ci-`. Где живёт проверка
лицензий и на чём она написана. Как собирается NOTICE. Если задача выходит
больше одного ревью — предложить деление до начала.

#### T08. Браузер в образе и тесты экранов в Chromium

**Цель.** Экраны тестируются в настоящем Chromium, в dev container и в CI, с
покрытием в Codecov (запись 24).

**Сделать.**

- Chrome Headless Shell из `mcr.microsoft.com/playwright` по тегу и digest —
  тег совпадает с версией пакета `playwright` — в образ, с
  `PLAYWRIGHT_BROWSERS_PATH`, и системные библиотеки, которые ему нужны.
  Пакет ничего не скачивает при установке.
- `licenses.json`: исключение Chrome Headless Shell с причиной записи 24.
- `playwright` и `@vitest/browser-playwright` в `package.json`; в
  .github/dependabot.yml `playwright` — ignore: движется руками вместе с
  образом.
- Проект Vitest в Chromium, headless, с покрытием v8 в тот же
  `coverage/lcov.info`; Testing Library для React; один тест оболочки в
  браузере.
- CI запускает его в образе, как остальные проверки. docs/QUALITY.md,
  «Versions» и «Local checks».

**Как проверить.** `just check` зелёный; в CI тест в Chromium проходит, его
строки — в `codecov/patch`.

**Разделы.** DECISIONS.md: записи 19, 20, 24; QUALITY.md: «Versions»;
AGENTS.md: «Exact versions only».

**Не делать.** WebKit и Firefox (запись 24, «Not now»). Снимки и сверку с
макетом — T06.

**Решить при планировании.** Откуда системные библиотеки браузера и как
закреплены их версии. Браузер в toolchain stage или в своём слое, чтобы
Go-проверки CI его не тянули. Насколько вырастает образ.

#### T04. Каркас страницы: полоса и панель

**Цель.** Общий каркас экранов, как на всех экранах макета: полоса значков
слева, их подсказки и раскрываемая панель. Начальный экран будет первым, кто
его возьмёт.

**Сделать.**

- Полоса 64 px: значок приложения, три янтарные ступени, — под указателем и
  фокусом он становится значком панели с подсказкой «Открыть панель», нажатие
  открывает панель; «Мои курсы»; «Наборы». Подсказки — на наведение и на
  фокус.
- «Мои курсы» и «Наборы» недоступны (решение 2026-12-07): видны, получают
  фокус, подсказка есть, `aria-disabled`, никуда не ведут.
- Панель: «gradus», кнопка «Свернуть панель», те же два пункта с текстом,
  тоже недоступные, «Недавние» со строкой «Курсы появятся здесь, когда вы
  создадите первый.».
- Вид — README макета, «The look»: цвета, цели не меньше 44 × 44 px,
  настоящие `button` и `a` с подписями. Значки — SVG из макета. Шрифт —
  системный стек (решение 2026-12-07); ни одного внешнего адреса.
- Тесты: разметка — подписи, aria, недоступные пункты, нет внешних адресов;
  поведение подсказок и панели — Vitest в Chromium и Testing Library
  (запись 24, T08).

**Как проверить.** Запустить gradus рядом с `just mockup` и сравнить с
`/Start.dc.html` полосу, подсказки, панель и клавиатуру; `just check`
зелёный.

**Разделы.** README макета: «The rail and the panel», «The look»;
`Start.dc.html`; DECISIONS.md: записи 24 и 25.

**Не делать.** Экраны «Мои курсы» и «Наборы». «Недавние» из настоящих
курсов.

**Решить при планировании.** Как видно, что пункт недоступен: приглушённый
цвет, текст подсказки или ничего, кроме `aria-disabled`.

#### T05. Начальный экран

**Цель.** Главная область начального экрана, как в макете, в каркасе T04, по
адресу `/`.

**Сделать.**

- Заголовок «Чему хотите научиться?».
- Поле: скрытая подпись «Что и зачем вы хотите изучить», подсказка «Опишите,
  что и зачем хотите изучить».
- Кнопка «Начать курс» видна и недоступна (решение 2026-12-07). Enter в поле
  тоже ничего не отправляет.
- Три примера с подписями, как в макете. Нажатие ставит в поле полный текст
  запроса из сценария макета, `pick1`–`pick3`.
- Тесты: тексты, подписи, недоступная кнопка, тексты примеров; поведение
  примеров — средствами T01.

**Как проверить.** Рядом с `just mockup`, `/Start.dc.html`: вид совпадает,
примеры заполняют поле, кнопка не реагирует; `just check` зелёный.

**Разделы.** `Start.dc.html`; README макета: «The look», «The start
screen»; DECISIONS.md: запись 25; DESIGN.md: «Goal».

**Не делать.** Сохранение запроса, вызов модели, переход в чат.

#### T06. Сверка с макетом снимками браузером

**Цель.** Программа сравнивает начальный экран gradus с `Start.dc.html` по
снимкам браузером, чтобы расхождение вида находил не только глаз владельца.

**Сделать.**

- Выбрать инструмент. Chromium в образе и Vitest в нём уже есть (запись 24,
  T08): выбрать, чем снимать и сравнивать — Vitest в браузере, `playwright`
  напрямую или другое.
- Снимать оба экрана в 1440 × 900, размер `$preview` макета: макет — через
  `just mockup`, gradus — через свой сервер. Состояния: исходное, подсказка,
  открытая панель, выбранный пример. Снимать без сети, чтобы и макет взял
  системный шрифт (README макета, «How to open it»). Сравнивать с допуском.
- Рецепт just и его место в `just check`.
- Записать решение: запись DECISIONS.md, как запись 23 для `mockup-test`;
  QUALITY.md, «Local checks».

**Как проверить.** Изменённый вид экрана роняет проверку; `just check`
зелёный.

**Разделы.** DECISIONS.md: записи 19, 20, 23 и запись 24; QUALITY.md: «Local
checks», «Versions»; README макета: «How to open it»; justfile:
`mockup`, `mockup-test`.

**Мой шаг.** Согласие на пакет для сравнения снимков, если он нужен сверх
записи 24, и его версию. Идёт ли проверка в CI.

**Решить при планировании.** Инструмент; только dev container или CI тоже;
сравнение прямо с макетом или с сохранёнными снимками; допуск.

**Риски.** Снимки нестабильны из-за сглаживания шрифтов. Если пакет для
сравнения не принят и Vitest его не заменяет — `[?]`, сверяет глаз
владельца.
