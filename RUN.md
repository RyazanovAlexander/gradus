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
was not done. The next free one: of a task — **T180**, raised here by whoever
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

## Current epic — E14. Свои устройства подключаются к gradus

**Результат.** На странице «Настройки» включается доступ для своих устройств.
gradus показывает QR-код, устройство в той же сети сканирует его, один раз
доверяет сертификату gradus и открывает курсы, уроки и IDE по HTTPS. Устройства
видны списком, каждое отключается отдельно. Пока доступ выключен, а выключен он
по умолчанию, gradus слушает один 127.0.0.1 и работает как раньше.

**Ветка.** `e14-devices`, от `main` после слияния PR #30. Первый коммит — этот
план, дальше по коммиту на задачу.

**Основа.** [AGENTS.md](AGENTS.md) и документы, которые он называет; записи 8,
17, 24, 26, 35, 45 и 46 [docs/DECISIONS.md](docs/DECISIONS.md);
[draft/mockup/README.md](draft/mockup/README.md).

**Не входит.** Установка на экран «Домой», экран ожидания компьютера и вёрстка
под планшет — это E15. Установщики и другие системы сервера — E16 и E17. Доступ
из-за пределов домашней сети.

**Решено владельцем (2026-12-24).**

- Клиент — веб-приложение, одно на все устройства, без App Store.
- Связь по QR-коду, без регистрации на стороннем сервисе и без платных
  зависимостей.
- Сертификат выпускает сам gradus, ученик ставит его на устройство один раз.
- Работа через localhost остаётся. Docker нужен по-прежнему, на компьютере.

**Риски.**

- Корневой сертификат, которому доверяет устройство, позволяет владельцу его
  ключа выдать себя за любой сайт. Предложено уничтожать ключ корня сразу после
  выпуска сертификата gradus.
- Всё, что умеет страница gradus, включая терминал IDE, становится доступно из
  домашней сети тому, у кого есть ключ устройства.
- У IDE с устройства нет имени `*.localhost`, на котором держится её отдельный
  источник (запись 45).
- В dev-контейнере gradus не виден домашней сети: на устройстве он проверяется
  бинарником, запущенным на самом компьютере.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T171 | Проба: сертификат, имя и источник IDE | я + агент | да | — |
| [ ] | T172 | Сертификат gradus | агент | да | T171 |
| [ ] | T173 | Ключи устройств и связывание по коду | агент | да | T171 |
| [ ] | T174 | Второй адрес: HTTPS для домашней сети | агент | да | T172, T173 |
| [ ] | T175 | IDE курса на устройстве | агент | да | T174 |
| [ ] | T176 | Макет: устройства в «Настройках» и страница связывания | агент, читаю я | да | T171 |
| [ ] | T177 | Интерфейс: устройства в «Настройках» и страница связывания | агент | да | T173, T174, T176 |
| [ ] | T178 | WebKit в проверках | агент | да | T175 |
| [ ] | T179 | Проба: урок с другого устройства | я + агент | — | T177, T178 |

**Почему такой порядок.** Проба первой: от неё зависит, годится ли сертификат и
где живёт IDE, а это меняет все остальные задачи. Ключи раньше второго адреса:
адрес не должен открыться сети ни на один коммит без своей проверки. Макет не
ждёт кода, его можно взять сразу после пробы. WebKit в проверках до последней
пробы, чтобы на устройстве искать только то, чего не видит движок.

### Задачи

#### T171. Проба: сертификат, имя и источник IDE

**Цель.** Известно, на чём строить связь, и это записано решением.

**Сделать.**

- Временный код вне репозитория: сервер на Go с корнем и сертификатом своего
  выпуска на имя компьютера в `.local`.
- На телефоне или планшете: установить корень по шагам системы, открыть страницу,
  проверить HTTPS, WebSocket и service worker.
- В WebKit и Chromium Playwright: code-server набора Go за мостом на источнике
  без `*.localhost`. Сравнить свой порт для каждого курса и имя
  `{id}.<имя>.local`: два WebSocket, терминал, показ файла, превью.
- Для порта проверить, что cookie gradus приходит и на порт IDE: cookie не
  различают порты. Значит, мост её вырезает, а страница IDE не может ни читать
  API gradus, ни менять что-либо через него.
- Записать новое решение в `docs/DECISIONS.md` и поправки к записям 8, 17, 35, 45
  и 46; `docs/DESIGN.md` — в той же правке.

**Решить при планировании.**

- Ключ корня: уничтожить после выпуска или хранить. Без него смена имени
  компьютера и конец срока требуют связать устройства заново; Apple даёт такому
  сертификату не больше 825 дней.
- Кто объявляет имя `.local`: система или сам gradus.

**Мой шаг.** Запустить бинарник пробы на компьютере, не в dev-контейнере;
установить сертификат на свой телефон, iPhone или Android, и потом удалить.
Если телефона нет, эта часть переходит в T179, и решение остаётся Proposed.

**Как проверить.** В решении есть таблица: что проверено, на каком устройстве и в
каком браузере, что нет.

**Разделы.** Записи 8, 17, 35, 45, 46; `internal/server/ideorigin.go`,
`internal/server/ide.go`, `internal/server/gate.go`.

#### T172. Сертификат gradus

**Цель.** gradus выпускает и хранит свой сертификат для домашней сети.

**Сделать.**

- Новый пакет: корень и сертификат сервера стандартной библиотекой Go, сроки и
  расширения по требованиям Apple.
- Ключ сервера — в папке курсов, файл 0600, под тем же замком папки, что и токен;
  ключ корня — как решено в T171.
- Перевыпуск, когда срок подходит к концу или имя компьютера сменилось, и строка в
  логе, что устройства надо связать заново.
- Ни ключ, ни его часть не попадают в лог, ответ или журнал.

**Как проверить.** Тесты: цепочка проверяется, чужое имя отвергается, права файла,
перевыпуск, два gradus на одной папке.

**Разделы.** Решение T171; запись 46; `internal/token`, `internal/disk`.

#### T173. Ключи устройств и связывание по коду

**Цель.** У каждого устройства свой ключ, который можно отозвать.

**Сделать.**

- Одноразовый код: живёт несколько минут, годится один раз, число попыток
  ограничено. Код меняется на ключ устройства в cookie `HttpOnly`, `Secure`,
  `SameSite=Strict`.
- На диске — только хеши ключей, имя устройства, дата связывания и последнего
  входа.
- API: выдать код, список устройств, отозвать одно. Отзыв сразу обрывает открытые
  потоки событий и соединения IDE этого устройства.
- Токен gradus на устройство не попадает.

**Решить при планировании.** Чего устройству нельзя: предложено — связывать и
отзывать устройства и включать сам доступ.

**Как проверить.** Тесты: код второй раз, просроченный, перебор; отозванный ключ
получает 401; устройство не может выдать код.

**Разделы.** Решение T171; запись 46; `internal/server/gate.go`.

#### T174. Второй адрес: HTTPS для домашней сети

**Цель.** Включённый доступ открывает второй адрес, выключенный закрывает.

**Сделать.**

- Настройка доступа, по умолчанию выключена; включение и выключение без
  перезапуска gradus.
- Отдельный слушатель HTTPS с сертификатом T172. Пускает только ключи устройств,
  токен gradus на нём не принимается. 127.0.0.1 остаётся на своём слушателе с
  прежними проверками.
- Проверки `Host` и `Origin` и политики страниц — для имени в сети и `https`.
- Страница без ключа по обычному HTTP отдаёт только корневой сертификат и шаги его
  установки, больше ничего.
- Маршрут команд модели `/api/courses/{id}/run` — только на 127.0.0.1.

**Не делать.** Слушать сеть, пока доступ выключен.

**Как проверить.** Тесты: выключен — второго порта нет; каждый маршрут второго
адреса без ключа отвечает 401; чужой `Host` — 421. Прежние тесты 127.0.0.1 не
изменились.

**Разделы.** Решение T171; записи 35 и 46; `internal/server/server.go`,
`cmd/gradus/main.go`, `internal/settings`.

#### T175. IDE курса на устройстве

**Цель.** Урок с IDE открывается с устройства, а IDE по-прежнему отделена от API.

**Сделать.**

- Источник IDE, выбранный в T171, рядом с `*.localhost`: адрес, ключ в пути,
  политики, `wss`, `Referer`.
- Мост вырезает cookie gradus из каждого запроса и каждого WebSocket к контейнеру.
- Показ файла, тема и остановка контейнера работают, когда открыта только страница
  на устройстве.

**Как проверить.** Тесты моста на оба источника; тест, что до программы в
контейнере cookie не доходит; тест, что IDE одного курса не открывает другой. На
живом gradus — урок набора Go в WebKit и Chromium.

**Разделы.** Решение T171; записи 35, 45 и 46; `internal/server/ide.go`,
`internal/server/ideorigin.go`.

#### T176. Макет: устройства в «Настройках» и страница связывания

**Цель.** Экраны согласованы до кода.

**Сделать.** Доски макета, тёмная и светлая тема:

- карточка устройств в «Настройках»: выключено, включено, QR-код с временем его
  жизни, список, подтверждение отзыва;
- страница на устройстве: шаги установки сертификата для iPadOS и iOS и для
  Android, ввод имени устройства, готово, код просрочен;
- страница на устройстве, которое отозвали.

**Как проверить.** Владелец смотрит доски и соглашает слова.

**Разделы.** `draft/mockup/README.md`; записи 24, 25 и 26.

#### T177. Интерфейс: устройства в «Настройках» и страница связывания

**Цель.** Доски T176 работают.

**Сделать.** Карточка и страницы по макету, на русском и английском, в обеих
темах; экраны — в сравнении с макетом.

**Решить при планировании.** Чем рисовать QR-код: пакет npm или Go — новая
зависимость, её утверждает владелец — или свой код.

**Как проверить.** Тесты в браузере, сравнение экранов; на живом gradus устройство
связывается и отзывается, снимки прочитаны.

**Разделы.** Записи 24 и 26; `web/src/Settings.tsx`, `tools/screens/`.

#### T178. WebKit в проверках

**Цель.** Поломку в Safari видно до устройства.

**Сделать.**

- WebKit Playwright рядом с Chromium в dev-контейнере и в CI, той же версии, что
  пакет.
- В нём — тесты интерфейса в браузере и урок через второй адрес с размерами iPad.
- Изменить «Not now. WebKit and Firefox» записи 24: Safari стал браузером клиента.
  `docs/QUALITY.md` — в той же правке.

**Решить при планировании.** Все тесты в двух движках или часть: сколько времени
это добавляет к `just check`.

**Как проверить.** `just check` зелёный; нарочно сломанный в WebKit тест падает.

**Разделы.** Запись 24; `docs/QUALITY.md`; `.devcontainer/`, `justfile`.

#### T179. Проба: урок с другого устройства

**Цель.** Весь путь пройден на настоящем устройстве.

**Сделать.** gradus на компьютере, не в dev-контейнере: включить доступ, связать
устройство по QR, пройти урок с «Проверить», усыпить и разбудить устройство,
отозвать его, выключить доступ. То, что не успели в T171, — здесь.

**Мой шаг.** Действия на устройстве и сертификат на нём; после пробы — удалить
сертификат, если устройство не нужно.

**Как проверить.** В отчёте — устройство, система, браузер и что не проверено.
Мелкое чинится здесь, остальное — задачами или строками долга.

**Разделы.** Решение T171; `docs/DESIGN.md`, «Out of scope for now».
