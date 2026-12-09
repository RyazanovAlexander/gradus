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
was not done. The next free one: of a task — **T54**, raised here by whoever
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
  `Host` — решение T46, стройка T48. Решено записью 35: у контейнера нет
  порта, gradus проверяет `Host` и `Origin` на upgrade до WebSocket, пустой
  `Origin` — отказ; токен для общей машины — D16; стройка — T52.
- IDE и её расширения сами ходят в сеть: телеметрия, обновления, магазин
  расширений, скачивание `gopls`. «Nothing leaves it but the call to the
  model» (AGENTS.md) — проба T46 снимает хосты через `hostlog`, решение
  говорит, что выключается и что берётся заранее. Снято пробой контейнера:
  у контейнера нет сети, strace за всю сессию IDE не увидел ни одного
  соединения; сборка образа ходит к хостам, которые запись 35 называет по
  имени; `golang.Go` пытается `go install` своего помощника телеметрии и
  без сети тихо падает.
- Сервер IDE не встроить в один бинарь: его нужно где-то взять — скачать
  по версии и sha256, найти на машине, поднять в контейнере. Скачивание —
  тоже выход в сеть; контейнер — Docker и образ, которые запись 31
  отвергла. Решено записью 35: образ собирает gradus на машине ученика из
  Dockerfile в бинаре, Docker — требование машины.
- Расширение Go от Microsoft лежит в Marketplace, условия которого не
  дают ставить расширения в сборки VS Code не от Microsoft; есть ли оно в
  Open VSX и под какой лицензией — проба T46.
- Сравнение экранов с макетом (`tools/screens`) по снимку не возьмёт
  живую IDE: нужна подмена — работа T49.
- Тесты, которые запускают настоящую IDE, требуют её в образе dev
  container и в CI, по версии и sha256 — работа T48, теперь T51 и T52.
- После пробы T46 (2026-12-09): Docker и образ владелец принял — запись
  35; расширение Go есть в Open VSX под MIT; IDE и её тесты идут в
  контейнере курса, который собирается через Docker в Docker dev
  container, а не в образе dev container; в CI — задание с Docker (T51,
  T52).
- После пробы контейнера (2026-12-09): `go test -race` требует `gcc` в
  образе — новая зависимость, принята; образ занимает 2 ГБ на диске и
  ~600 МБ сжатым, контейнер — ~535 МиБ памяти; соединение моста через
  `docker exec` — 120–140 мс и процесс в 45 МБ; Docker Desktop на macOS,
  Podman и Windows не проверены — D17.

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
- После пробы контейнера: запись 35 — Accepted, с выбором владельца по
  находкам пробы (`gcc` из snapshot.debian.org, мост через `docker exec`,
  образ под uid ученика, домашняя папка в tmpfs). T48 делится на T51, T52
  и T53 и сама не делается.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T46 | Решение с пробой: IDE в браузере | агент, читаю я | да | — |
| [ ] | T47 | IDE в макете | я + агент | да | T46 |
| [-] | T48 | Сервер IDE: где взять, запуск, граница | агент | да | T46 |
| [ ] | T51 | Образ курса и его сборка | агент | да | T46 |
| [ ] | T52 | Контейнер курса и мост `/ide/` | агент | да | T51 |
| [ ] | T53 | `run` в контейнере, отказ `.vscode/`, без песочницы ОС | агент | да | T52 |
| [ ] | T49 | Экран урока с IDE | агент | да | T47, T52 |
| [ ] | T50 | Проба: урок в IDE на настоящей модели | агент | да | T49, T53 |

**Почему такой порядок.**

- T46 первая: пока запись 31 говорит «no IDE», IDE не строят. Какие IDE,
  где сервер, граница и учётные данные — одно решение, одно ревью, до кода
  и до рисунка; без пробы его факты — догадки (правило 3).
- T47 после T46: кадр рисует то, что решено, — выбор IDE и её состояния.
  Макет — то, с чем сравниваются экраны.
- T48 после T46, параллельно с T47 по смыслу: сервер IDE от рисунка не
  зависит. Если решение даёт больше одного ревью кода, T48 делится при
  планировании T46. Разделена на T51–T53 (2026-12-09): кода больше, чем на
  одно ревью.
- T51 после T46, параллельно с T47: без образа нет контейнера, а образ от
  рисунка не зависит.
- T52 после T51: контейнер запускается из образа, мост и проверки `Host`
  и `Origin` — на настоящем контейнере.
- T53 после T52: `run` идёт в контейнер, который запускает T52; песочница
  ОС уходит, только когда её заменяет контейнер.
- T49 после T47 и T52: экран ложится на согласованный кадр и на мост
  `/ide/` с состояниями IDE из API; от T53 не зависит.
- T50 последняя: проба на готовом пути, как T32, T40 и T45, — и с `run` в
  контейнере, поэтому после T53.

## Задачи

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

**Не делаем (2026-12-09).** Разделена на T51, T52 и T53 по пробе контейнера
(запись 35 DECISIONS.md, «The probe of the container»): образ и его сборка,
контейнер курса с мостом `/ide/`, `run` в контейнере — больше одного ревью
кода (правило 4). Её цель делят три задачи; номер не переиспользуется.

#### T51. Образ курса и его сборка

**Цель.** gradus собирает на машине ученика образ контейнера курса из
Dockerfile в бинаре — code-server, Go, `golang.Go`, gopls, `gcc` и
`libc6-dev`, всё по точным версиям и суммам, — один раз, по явному
действию ученика, и говорит, в каком состоянии образ.

**Сделать.** По записи 35 DECISIONS.md, «Decision» и «The probe of the
container»:

- Dockerfile, настройки code-server и скрипт его запуска — в бинаре
  (`embed`):
  - база `codercom/code-server:4.149.1` по тегу и digest; архив Go по
    версии и sha256 для amd64 и arm64; `.vsix` `golang.Go` 0.58.0 по
    sha256, ставится из файла в папку образа, только для чтения; gopls
    v0.24.0 через `go install`, `GOTOOLCHAIN=local`;
  - `gcc` и `libc6-dev` из `snapshot.debian.org` на зафиксированный
    момент: архив и его обновления безопасности, первый снимок, где есть
    `libc6` базы (для базы 2026-12-09 — `20261209T000000Z`); точные
    версии, подписи apt; `libc6-dev` — той же версии, что `libc6` базы;
  - убраны: Copilot Chat и `@microsoft/copilot-sdk-linux-*` (JavaScript
    `@microsoft/copilot-sdk` остаётся — без него code-server не стартует),
    файл `sudo` без пароля, `fixuid`, set-uid биты; `entrypoint.sh` базы
    не используется, code-server стартует свой скрипт;
  - настройки: AI, телеметрия, обновления, рекомендации, эксперименты,
    Workspace Trust, автозадачи — выключены; `go.alternateTools.gopls`,
    проверки инструментов Go выключены, `go.showWelcome: false`, без ключа
    vulncheck; файл конфигурации code-server только для чтения;
  - `ENV`: `GOCACHE`, `GOMODCACHE`, `GOPATH`, кэш gopls — в `/cache`,
    `GOPROXY=off`, `GOTOOLCHAIN=local`,
    `EXTENSIONS_GALLERY='{"serviceUrl":""}'`; `/cache` — uid ученика, чтобы
    новый том взял его владельца; у папки, которую создаёт `COPY
    --chmod`, — свой `chmod 0755`.
- аргументы сборки `LEARNER_UID` и `LEARNER_GID`: `coder` перенумерован и
  его группа тоже; тег образа — по uid и по хешу встроенных файлов, новый
  хеш — новая сборка.
- сборка: `docker build` по явному действию ученика, через API; состояния
  — нет Docker или демон не отвечает (gradus говорит поставить Docker),
  ученик не в группе `docker`, образ не собран, собирается (с выводом
  сборки), собран, ошибка сборки.
- версии и суммы — строки таблицы версий QUALITY.md: где живут и как
  поднимаются; проверка в `just`, как для dev container, что версии и суммы
  Dockerfile согласованы.
- тесты: Dockerfile и его закрепления, тег, состояния сборки — на поддельном
  `docker`; настоящая сборка — с Docker.

**Как проверить.** `just check` зелёный. В dev container образ собирается с
нуля; через `tools/hostlog` и strace на dockerd, как в пробе записи 35,
сборка ходит только к хостам, которые запись называет по имени. В
контейнере из образа: `gcc` есть и `go test -race` ловит гонку; Copilot
Chat и set-uid программ нет; `coder` — uid ученика.

**Разделы.** DECISIONS.md: запись 35, записи 9, 27; QUALITY.md: таблица
версий; AGENTS.md: «Exact versions only», «No secrets in the repository»;
D17.

**Не делать.** Контейнера и моста — T52; `run` в контейнере — T53.
Своего реестра и выпуска образа (запись 35).

**Решить при планировании.** Как тесты с настоящим Docker входят в `just
check` и в CI: метка сборки, переменная, отдельное задание с Docker; как
часто CI собирает образ и чем кэширует базу; пакет Dockerfile в дереве;
имена образа и тома.

**Риски.** Сборка с нуля — около минуты и 432 МБ базы: CI медленнее.
`snapshot.debian.org` медленный или недоступен — сборка падает, и ученик
видит ошибку.

#### T52. Контейнер курса и мост `/ide/`

**Цель.** gradus запускает контейнер курса из образа T51 — без сети, с uid
ученика, без capabilities, с корнем только для чтения, — проводит `/ide/`
своего origin к code-server в нём через `docker exec`, проверяет `Host` и
`Origin` и останавливает контейнер, когда страниц курса не осталось и когда
останавливается сам.

**Сделать.** По записи 35 DECISIONS.md, «Decision» и «The probe of the
container»:

- запуск: `docker run --network none --user <uid>:<gid> --cap-drop ALL
  --security-opt no-new-privileges --read-only`; tmpfs — домашняя папка,
  `/tmp` с `exec`, папка сокета; bind mount `workspace/` курса; том кэша,
  названный по uid; ничего из окружения и домашней папки ученика.
- code-server: `--auth none`, `--disable-telemetry`,
  `--disable-update-check`, `--disable-workspace-trust`,
  `--disable-proxy`, без галереи расширений,
  `--reconnection-grace-time 300`, `--config` только для чтения, сокет
  `--socket-mode 600` в tmpfs.
- мост `/ide/`: соединение — `docker exec -i` реле на Node образа к сокету;
  HTTP-транспорт gradus держит соединения; WebSocket — через него же.
- проверки в `internal/server`: `Host` на `/ide/`, как на всём; на upgrade
  до WebSocket — только `Origin` gradus, без `Origin` — отказ. Мост
  передаёт заголовки code-server без изменений; файлов `workspace/` gradus
  иначе под своим origin не отдаёт.
- жизнь: один контейнер на курс; старт для страницы урока; стоп, когда ни
  одной страницы курса не открыто, и вместе с gradus; падение — состояние;
  контейнеры, оставшиеся от прошлого запуска gradus, убираются.
- API для экрана: состояние IDE — от сборки образа (T51) до контейнера:
  запускается, работает, упал — и адрес `iframe`.
- тесты: проверки `Host` и `Origin` — без Docker; мост — на поддельном
  dialer; с настоящим контейнером — то, что ниже.

**Как проверить.** `just check` зелёный. С настоящим контейнером в dev
container: `/ide/` отдаёт рабочее место code-server, WebSocket через gradus
— 101; чужой `Host`, чужой и пустой `Origin` — 403; HTML из `workspace/`
через `/ide/` приходит с `sandbox` в `Content-Security-Policy` и с
`X-Content-Type-Options: nosniff`; внутри — uid ученика,
`CapEff` 0, корень только для чтения, только `lo`, нет `~/.claude` и
`~/.codex`, нет переменных движков; файлы, записанные из терминала IDE, в
`workspace/` — ученика; контейнер останавливается с gradus; strace на
dockerd — контейнер никуда не ходит.

**Разделы.** DECISIONS.md: запись 35, записи 24, 27; AGENTS.md: «Never
handle the learner's credentials», «Keep the execution boundary»; D16,
D17.

**Не делать.** Экрана урока — T49; `run` в контейнере — T53.

**Решить при планировании.** Как gradus узнаёт, что страниц курса не
осталось (поток курса, SSE); `docker` CLI или API Docker на его сокете
(клиент API — новая зависимость, CLI — нет); имена контейнеров; что
показывает API, пока образ собирается.

**Риски.** Соединение моста — 120–140 мс и процесс в 45 МБ: первая
загрузка IDE медленнее, пока соединения не накоплены. Контейнер — около
535 МиБ памяти.

#### T53. `run` в контейнере, отказ `.vscode/`, без песочницы ОС

**Цель.** Команды модели идут в контейнере курса через `docker exec`, его
граница заменяет песочницу ОС; `write_file` не пишет настроек IDE;
песочница ОС удалена.

**Сделать.** По записи 35 DECISIONS.md:

- `run` (`internal/workspace`): `docker exec` в контейнер курса, с uid
  ученика и `umask 022`; белый список `teacher.yaml` — как есть; лимит
  времени — внутри контейнера, `timeout -s KILL`, потому что убитый на
  машине `docker exec` оставляет команду работать; вывод, код выхода и
  отметка `executed` вердикта — как сейчас; нет контейнера — его запуск
  из T52.
- `write_file` отказывает в путях под `.vscode/` и в файлах
  `*.code-workspace`.
- удалить песочницу ОС: `internal/sandbox`, `gradus sandbox`, Landlock и
  seccomp, `sandbox-exec`, задание CI на macOS; `golang.org/x/sys` —
  косвенная зависимость, если так выйдет; окружение команды и файл
  телеметрии Go в кэше gradus — что из них остаётся; кэш `~/.cache/gradus`
  на машине — что с ним.
- документы: AGENTS.md — обзор и «Keep the execution boundary»; DESIGN.md
  и записи 14, 31, 35 — без «until it is built» для команд; `teacher/` —
  что в промпте говорит о песочнице.
- тесты.

**Как проверить.** `just check` зелёный. С настоящим контейнером в dev
container: команда вне белого списка — отказ; лимит времени убивает
процесс внутри контейнера; файлы `run` — 0644 и uid ученика; у `run` нет
сети; `go test -race` проходит и ловит гонку; `.vscode/settings.json` и
`x.code-workspace` — отказ `write_file`.

**Разделы.** DECISIONS.md: записи 35, 14, 31, 32 (отметка `executed`);
DESIGN.md: «Layer 3 · Tools and context», «Verification»; AGENTS.md: «Keep
the execution boundary».

**Не делать.** Экрана урока — T49.

**Риски.** Удаление песочницы трогает много файлов и CI — если не влезает
в одно ревью, удаление уходит в отдельную задачу (правило 4).

#### T49. Экран урока с IDE

**Цель.** Страница урока показывает IDE — code-server из контейнера курса —
рядом с чатом курса, как на кадре T47; ученик пишет код урока в ней.

**Сделать.**

- страница урока: `iframe` `/ide/` на `workspace/` курса, состояния IDE
  из API T52 — нет Docker, образ не собран, собирается, ошибка, контейнер
  запускается, упал — и сборка образа по действию ученика (T51), как их
  нарисовала T47; чат, «Проверить» и «Пропустить» — как есть;
- слова, что обещают IDE («Мои курсы» без курсов, «Наборы») — как решит
  кадр T47;
- `tools/screens`: подмена IDE, чтобы снимок был стабильным; сравнение
  урока с кадром T47;
- тесты экрана в Chromium; README макета и DESIGN.md, «Layer 1 · Learner»
  — что построено и где отступает от кадра.

**Как проверить.** `just check` зелёный, со сравнением экранов; урок
открывается в `just run` с настоящей IDE.

**Разделы.** DECISIONS.md: записи 35, 24, 26, 32; README макета: «A
lesson», «What is open» 9, 10; DESIGN.md: «Layer 1 · Learner».

#### T50. Проба: урок в IDE на настоящей модели

**Цель.** Урок на настоящей модели пройден в IDE в браузере: видно, что
работает, что мешает и куда ходит IDE.

**Сделать.** Агент сам, как в T45: запускает gradus на Claude Code в dev
container и `hostlog`; ведёт новый узкий курс через HTTP API до урока;
открывает страницу урока в headless Chromium через Playwright, пишет
решение в IDE, запускает тест в её терминале — `go test -race` в
контейнере курса; «Проверить» — через API;
читает журнал и вердикт. Что нашлось — строки `run/DEBT.md` или поправки;
снимки экрана — в отчёт.

**Как проверить.** Отчёт: курс, уроки, вердикты, хосты IDE, снимки.
`just check` зелёный.

**Разделы.** DECISIONS.md: записи 35, 27, 32; D7, D10, D11, D17.
