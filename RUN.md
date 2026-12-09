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
was not done. The next free one: of a task — **T51**, raised here by whoever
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

## Current epic — E6. IDE в браузере

**Результат.** Ученик выбирает IDE, видит её в браузере, в интерфейсе
gradus — на странице урока рядом с чатом, — и пишет код урока в ней.
Решено, какие IDE на выбор, где работает её сервер, какая граница
исполнения у её терминала, задач и расширений, что с учётными данными
движков, с лицензиями и расширением Go. Агент проходит урок в IDE на
настоящей модели.

**Ветка.** `e6-browser-ide`, от `e5-course-finish`: E3, E4 и E5 ещё не
влиты в `main`. Первый коммит — этот план, дальше коммит на задачу. После
их слияния ветка переносится на `main`.

**Основа.** [docs/DECISIONS.md](docs/DECISIONS.md): записи 9, 10, 24, 25,
27, 31; [docs/DESIGN.md](docs/DESIGN.md): «Layer 1 · Learner», «Stack»,
«Out of scope for now», «Open questions» 7;
[draft/mockup/README.md](draft/mockup/README.md): «A lesson»
(`Course.dc.html`), «What the owner decided», «What is open» 9, 10;
[AGENTS.md](AGENTS.md): «No server, no multi-user, no accounts», «Never
handle the learner's credentials», «Keep the execution boundary», «Ask
before adding a dependency», «Exact versions only». Сейчас запись 31
говорит: страница урока не держит ни IDE, ни редактора, ученик пишет в
своём; там же отвергнут контейнер набора с gradus и IDE в браузере. Эпик
её пересматривает: владелец решил 2026-12-09 работать в IDE в браузере —
это и есть «что изменилось» (AGENTS.md, «Do not reintroduce rejected
options»).

**Не входит.** Несколько наборов и их выбор моделью («What is open» 8).
Рабочая область для предметов без кода. Архив и удаление курса. iPad
(запись 17). Долги D7, D10, D11 — по своим строкам.

**Риски.**

- Сервер IDE на 127.0.0.1 с терминалом — это исполнение кода от имени
  ученика: его может достать любая страница браузера или локальный процесс
  (подделка запроса, DNS rebinding). Нужны токен и проверка `Origin` и
  `Host` — решение T46, стройка T48.
- IDE и её расширения сами ходят в сеть: телеметрия, обновления, магазин
  расширений, скачивание `gopls`. «Nothing leaves it but the call to the
  model» (AGENTS.md) — проба T46 снимает хосты через `hostlog`, решение
  говорит, что выключается и что берётся заранее.
- Сервер IDE не встроить в один бинарь: его нужно где-то взять — скачать
  по версии и sha256, найти на машине, поднять в контейнере. Скачивание —
  тоже выход в сеть; контейнер — Docker и образ, которые запись 31
  отвергла.
- Расширение Go от Microsoft лежит в Marketplace, условия которого не
  дают ставить расширения в сборки VS Code не от Microsoft; есть ли оно в
  Open VSX и под какой лицензией — проба T46.
- Сравнение экранов с макетом (`tools/screens`) по снимку не возьмёт
  живую IDE: нужна подмена — работа T49.
- Тесты, которые запускают настоящую IDE, требуют её в образе dev
  container и в CI, по версии и sha256 — работа T48.
- После пробы T46 (2026-12-09): Docker и образ владелец принял — запись
  35, Proposed; расширение Go есть в Open VSX под MIT; IDE и её тесты идут
  в контейнере курса, который собирается через Docker в Docker dev
  container, а не в образе dev container.

**Решено владельцем (2026-12-09).**

- Работать в IDE в браузере; запись 31 пересматривается (строка эпика в
  `run/EPICS.md`).
- Решение — с пробой: агент сначала сам запускает кандидатов в dev
  container — сервер, расширение Go, хосты через `hostlog`, лицензии, —
  потом раскладывает варианты с рекомендацией; владелец решает при чтении.
  Одна задача, как запись 31.
- Экран урока с IDE — сначала кадр в макете, согласованный владельцем:
  выбор IDE, IDE на странице урока, состояния её сервера. Потом стройка и
  сравнение со снимком.
- Проба на настоящей модели — агент сам: gradus на Claude Code в dev
  container, IDE в headless Chromium через Playwright, решение пишется в
  IDE, «Проверить» — через HTTP API gradus, журнал читается. От владельца
  ничего не нужно.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T46 | Решение с пробой: IDE в браузере | агент, читаю я | да | — |
| [ ] | T47 | IDE в макете | я + агент | да | T46 |
| [ ] | T48 | Сервер IDE: где взять, запуск, граница | агент | да | T46 |
| [ ] | T49 | Экран урока с IDE | агент | да | T47, T48 |
| [ ] | T50 | Проба: урок в IDE на настоящей модели | агент | да | T49 |

**Почему такой порядок.**

- T46 первая: пока запись 31 говорит «no IDE», IDE не строят. Какие IDE,
  где сервер, граница и учётные данные — одно решение, одно ревью, до кода
  и до рисунка; без пробы его факты — догадки (правило 3).
- T47 после T46: кадр рисует то, что решено, — выбор IDE и её состояния.
  Макет — то, с чем сравниваются экраны.
- T48 после T46, параллельно с T47 по смыслу: сервер IDE от рисунка не
  зависит. Если решение даёт больше одного ревью кода, T48 делится при
  планировании T46.
- T49 после T47 и T48: экран ложится на согласованный кадр и готовый
  сервер.
- T50 последняя: проба на готовом пути, как T32, T40 и T45.

## Задачи

#### T46. Решение с пробой: IDE в браузере

**Цель.** Запись 31 пересмотрена новой записью DECISIONS.md: решено,
какие IDE ученик выбирает, где работает сервер IDE, какая граница у её
терминала, задач и расширений, что с учётными данными движков, с
лицензиями, расширением Go и новой зависимостью. Факты решения проверены
пробой, а не взяты из документации.

**Сделать.**

- Проба в dev container, до текста решения:
  - кандидаты — сервер IDE на машине ученика (code-server, OpenVSCode
    Server и другие, что найдутся): версии, лицензии, размер, как берутся
    (архив релиза, пакет), на каких ОС и архитектурах;
  - расширение Go: есть ли `golang.go` в Open VSX, под какой лицензией,
    ставится ли из `.vsix` без сети; откуда берётся `gopls`;
  - сеть: через `hostlog` — к каким хостам ходят сервер IDE и расширение
    при запуске и в работе, какими флагами и настройками это выключается
    (телеметрия, обновления, магазин расширений, загрузки);
  - доступ: как сервер IDE закрывается от чужих страниц и процессов —
    токен, пароль, `Origin` и `Host`; встаёт ли он в `iframe` страницы
    gradus (заголовки, cookies, путь за прокси gradus или свой порт);
  - терминал и задачи IDE: от чьего имени, в каком окружении, видят ли
    они `~/.claude`, ключ API, переменные движков.
- Варианты с примерами и рекомендацией, по пунктам строки эпика:
  - какие IDE на выбор, и остаётся ли «свой редактор» одним из них;
  - где сервер IDE — машина ученика или контейнер только для IDE, без
    gradus и движков, в отличие от отвергнутого контейнера набора; какие
    причины отказа в записи 31 при этом сняты, какие остаются;
  - граница исполнения (запись 31; AGENTS.md, «Keep the execution
    boundary»): команды модели — как сейчас, в песочнице; терминал ученика
    в IDE — его собственный, как в его редакторе, или в песочнице;
    расширения IDE и `gopls`;
  - учётные данные: IDE не видит и не передаёт данных Claude Code, Codex
    и ключа API (AGENTS.md, «Never handle the learner's credentials»);
  - как сервер IDE попадает к ученику: gradus скачивает по версии и
    sha256, ученик ставит сам, контейнер; что это для «Nothing leaves it»;
  - лицензии и новая зависимость — вопрос владельцу (AGENTS.md, «Ask
    before adding a dependency»); что идёт в dev container и CI для тестов.
- Решение владельца — новой записью DECISIONS.md, с отвергнутым и
  причинами; поправки к записям 9, 10, 24, 31 и к шапке журнала;
  DESIGN.md: «Layer 1 · Learner» (Editor, The lesson), «Stack», «Out of
  scope for now», «Open questions» 7; README макета: «A lesson», «What the
  owner decided», «What is open» 9 и 10 — что решено и что остаётся кадру
  T47.

**Как проверить.** Владелец читает решение построчно. Проба описана в
записи так, чтобы её можно было повторить: версии, команды, что увидено.
`just check` зелёный.

**Разделы.** DECISIONS.md: записи 9, 10, 24, 27, 31; DESIGN.md: «Layer 1 ·
Learner», «Stack», «Development environment», «Out of scope for now»;
README макета: «A lesson», «What is open» 9, 10; AGENTS.md: «No server, no
multi-user, no accounts», «Never handle the learner's credentials», «Keep
the execution boundary», «Ask before adding a dependency», «Exact versions
only»; D3.

**Не делать.** Кода gradus: проба идёт во временной папке, и из неё в
репозиторий попадает только то, что решение записывает словами. Не ставить
кандидатов в Dockerfile dev container — это работа T48, если решение так
скажет.

**Решить при планировании.** Каких кандидатов брать в пробу. Если решение
даёт больше одного ревью кода — как делится T48.

**Риски.** Проба нескольких IDE может не уложиться в одно ревью: тогда
при планировании — предложить раздел (правило 4).

**Решено владельцем (2026-12-09).** При планировании: вживую пробуются
code-server, OpenVSCode Server и `code serve-web`; Eclipse Theia — нет;
редактор в SPA — только на бумаге. По пробе и вариантам — запись 35
DECISIONS.md, пока Proposed:

1. IDE — только code-server; «своего редактора» нет ни выбором, ни
   запасным. OpenVSCode Server, `code serve-web`, Theia и редактор в SPA
   отвергнуты.
2. Сервер IDE — в контейнере только для IDE, без gradus и движков. Docker
   обязателен: без него урок не открывается, gradus говорит его поставить.
   Podman — открыт.
3. Образ собирает gradus на машине ученика, из Dockerfile в бинаре: база
   `codercom/code-server:4.149.1` по тегу и digest, архив Go по версии и
   sha256, `golang.Go` 0.58.0 из Open VSX по sha256, gopls v0.24.0 по
   точной версии; `docker build` один раз, по явному действию ученика.
   Своего реестра и выпуска образа нет.
4. Команды модели (`run`, `go test`) — в том же контейнере, и контейнер —
   их граница: белый список остаётся; `--network none`, не root (uid
   ученика — проверить), `--cap-drop ALL`, `no-new-privileges`, корень
   только для чтения, смонтированы только `workspace/` курса и кэш
   gradus. Песочница ОС (`internal/sandbox`, `gradus sandbox`, Landlock и
   seccomp, `sandbox-exec`, задание CI на macOS) убирается в T48; Go на
   машине ученику не нужен.
5. Терминал ученика в IDE — его собственный, без своей песочницы.
6. `write_file` отказывает в путях под `.vscode/` и в `*.code-workspace`;
   тест — в T48.
7. Доступ: у контейнера нет сети; gradus проводит `/ide/` к unix-сокету
   code-server в контейнере — через сокет в bind mount или через `docker
   exec` со stdio, как покажет проба; gradus проверяет `Host` и `Origin`
   (`Origin` на upgrade до WebSocket — новая проверка). Токен для общей
   машины — строка D16 `run/DEBT.md`.
8. Смонтированы только workspace и кэш; встроенный Copilot вырезан в
   Dockerfile, плюс `chat.disableAIFeatures`.
9. Зависимости приняты: образ code-server 4.149.1 (MIT), архив Go,
   `golang.Go` 0.58.0 (MIT), gopls v0.24.0 (BSD-3-Clause), Docker на машине
   ученика. «Nothing leaves it»: разовая сборка — записанное исключение
   (Docker Hub, go.dev/dl, open-vsx.org, proxy.golang.org и
   sum.golang.org); в работе у контейнера сети нет.
10. Dev container — Docker в Docker (свой dockerd, privileged); отказ
    записи 31 от него пересмотрен: контейнер теперь граница продукта и
    проверяется там, где разрабатывается. Принято и то, что добавила
    задача: статический Docker 29.10.1, плагин buildx 0.39.1, том на
    `/var/lib/docker`, `dockerd.sh` при старте; privileged и `sudo` без
    пароля — это root на хосте для всего в dev container (запись 35).
11. T48 делится на три: образ и его сборка; контейнер курса и мост
    `/ide/`; `run` в контейнере с отказом `.vscode/` и удалением
    песочницы ОС. Точный раздел — после пробы контейнера.
12. Порядок: сейчас запись Proposed и Docker в Docker; T46 открыта. Новая
    сессия в пересобранном dev container пробует путь контейнера — сборка
    образа, `--network none`, не root и владелец файлов bind mount, корень
    только для чтения, мост через сокет или `docker exec`, iframe, `go test
    -race` внутри, code-server, gopls и `golang.Go` внутри, `Host` и
    `Origin`, хосты через strace при сборке и в работе, — дописывает
    DESIGN.md и README макета целиком, делает запись Accepted и закрывает
    T46.

**Мой шаг.** Пересобрать dev container после этого коммита: в нём Docker
в Docker (`.devcontainer/`).

#### T47. IDE в макете

**Цель.** Кадр урока с IDE в макете, согласованный владельцем: с ним
сравнивается экран T49.

**Сделать.** По решению T46, в `draft/mockup/`:

- урок: IDE на месте нынешней папки урока — файлы задачи, редактор,
  терминал — и чат рядом, как в `Course.dc.html`;
- выбор IDE: где ученик его делает и как меняет;
- состояния сервера IDE: запускается, не установлена или не скачана,
  ошибка; что видно, когда выбран свой редактор, если решение его
  оставило;
- README макета: «The files», «A lesson», «What is open» — что нарисовано
  и что решено.

**Как проверить.** Владелец открывает кадр в рантайме макета и
согласовывает. `just check` зелёный: тесты рантайма макета.

**Разделы.** README макета: «A lesson», «The look», «What is open» 9, 12;
DECISIONS.md: запись, которую пишет T46, записи 23, 26.

**Мой шаг.** Согласовать кадр.

#### T48. Сервер IDE: где взять, запуск, граница

**Цель.** gradus поднимает выбранную IDE для курса: берёт её сервер, как
решила T46, запускает на `workspace/` курса, закрывает от чужих страниц и
процессов, держит её окружение без учётных данных движков и останавливает
вместе с собой.

**Сделать.** По решению T46; ориентир, уточняется при её планировании:

- откуда берутся сервер IDE и расширение Go — по версии и sha256, без
  сети там, где решение так скажет;
- запуск и жизнь: один сервер на курс или на gradus, порт, папка,
  остановка, его падение;
- доступ: токен, проверка `Origin` и `Host`, путь за прокси gradus или
  свой порт — как решила T46;
- окружение: без ключа API и переменных Claude Code и Codex, без доступа
  к их файлам, если решение так скажет; телеметрия и обновления выключены;
- API для экрана: состояние сервера IDE и адрес для `iframe`;
- dev container и CI: сервер IDE для тестов, по версии и sha256;
- тесты: запуск, отказ без токена, окружение без учётных данных,
  остановка.

**Как проверить.** `just check` зелёный; тесты с настоящим сервером IDE в
dev container; через `hostlog` — IDE ходит только к хостам, которые
разрешила T46.

**Разделы.** DECISIONS.md: запись, которую пишет T46, записи 27, 31;
AGENTS.md: «Keep the execution boundary», «Never handle the learner's
credentials», «Exact versions only».

**Решить при планировании.** Раздел на две задачи, если T46 так скажет.

**Решено владельцем (2026-12-09):** делится на три — образ и его сборка;
контейнер курса и мост `/ide/`; `run` в контейнере с отказом `.vscode/`
и удалением песочницы ОС; точный раздел — после пробы контейнера (запись
35 DECISIONS.md).

#### T49. Экран урока с IDE

**Цель.** Страница урока показывает выбранную IDE рядом с чатом курса, как
на кадре T47; ученик выбирает IDE и пишет код урока в ней.

**Сделать.**

- страница урока: `iframe` IDE на папке урока, состояния сервера IDE из
  API T48; чат, «Проверить» и «Пропустить» — как есть;
- выбор IDE — там, где его нарисовала T47;
- `tools/screens`: подмена IDE, чтобы снимок был стабильным; сравнение
  урока с кадром T47;
- тесты экрана в Chromium; README макета и DESIGN.md, «Layer 1 · Learner»
  — что построено и где отступает от кадра.

**Как проверить.** `just check` зелёный, со сравнением экранов; урок
открывается в `just run` с настоящей IDE.

**Разделы.** DECISIONS.md: запись, которую пишет T46, записи 24, 26, 32;
README макета: «A lesson»; DESIGN.md: «Layer 1 · Learner».

#### T50. Проба: урок в IDE на настоящей модели

**Цель.** Урок на настоящей модели пройден в IDE в браузере: видно, что
работает, что мешает и куда ходит IDE.

**Сделать.** Агент сам, как в T45: запускает gradus на Claude Code в dev
container и `hostlog`; ведёт новый узкий курс через HTTP API до урока;
открывает страницу урока в headless Chromium через Playwright, пишет
решение в IDE, запускает тест в её терминале; «Проверить» — через API;
читает журнал и вердикт. Что нашлось — строки `run/DEBT.md` или поправки;
снимки экрана — в отчёт.

**Как проверить.** Отчёт: курс, уроки, вердикты, хосты IDE, снимки.
`just check` зелёный.

**Разделы.** DECISIONS.md: запись, которую пишет T46, записи 27, 31, 32;
D7, D10, D11.
