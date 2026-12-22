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
was not done. The next free one: of a task — **T140**, raised here by whoever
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

## Current epic — E11. Свои наборы ученика

**Результат.** Ученик просит курс, для которого в gradus нет набора. Тьютор
говорит об этом и пишет набор в том же чате. Карточка показывает, что в
наборе; ученик подтверждает его, gradus собирает образ и проверяет его
примером, и курс идёт на этом наборе. Набор лежит на машине ученика, вне
бинарника, стоит в списке «Наборов» с меткой «Пользовательский», доступен
другим курсам и удаляется вместе с образами. Папку набора можно положить и
руками. gradus читает набор ученика по тому же контракту, что и вшитые.

**Ветка.** `e11-own-kits`, от `main` после слияния PR #24. Первый коммит —
этот план, дальше по коммиту на задачу.

**Основа.** [AGENTS.md](AGENTS.md) и документы, которые он называет.
DECISIONS.md: записи 41 (контракт набора; «Deferred by the owner» — наборы
ученика), 45 (свои наборы: по ней идёт код эпика), 8 (без сервера и каталога),
27 (хосты, пределы вызова), 29 (чат, триггеры, карточки), 35 (образ и
граница), 36 («Наборы»), 37 (удаление курса), 44 (`widen`, пределы
контейнера). Архив
[docs/plan/E10.md](docs/plan/E10.md). Если задача расходится с решением или с
согласованной доской, сначала правятся решение и кадр макета, потом код.

**Сейчас** (на 2026-12-22):

- наборы вшиты: `kits.Builtin` читается один раз при старте, и список
  `[]kits.Kit` получают `internal/tutor`, `internal/toolset`,
  `internal/image` (`Builders`), `internal/server` и `gradus mcp`
  (`cmd/gradus/tools.go`), отдельный процесс, который знает только папку
  курса, вызов и адрес gradus;
- один набор, который не читается, роняет чтение всех, а с ним и gradus:
  для вшитых это верно, для наборов ученика нет;
- пример набора запускает только тест с Docker
  (`internal/container/kits_docker_test.go`), бинарник примеров не держит;
- старые образы убирает сборка того же набора (`internal/image/prune.go`);
  набор, которого больше нет, не убирает никто (D27).

**Не входит.** Загрузка наборов по ссылке или из git, каталог, обмен
наборами; отдельная мастерская в «Наборах»; правка файлов набора в gradus;
новые вшитые наборы; доступ модели к сети ради версий и сумм.

**Риски.**

- Модель сама пишет список команд, которые сможет запускать. Держат граница
  контейнера и подтверждение ученика.
- Хосты сборки называет сам набор, и gradus их не проверяет: сборка чужого
  Dockerfile может обратиться к любому хосту. Карточка говорит это прямо.
- За вызов модель делает не больше 8 ходов (запись 27), а в наборе около
  десятка файлов.
- Модель не видит сети: версии она помнит, суммы sha256 знать не может.
  Правило точных версий — правило этого репозитория, на набор ученика оно не
  распространяется (запись 41).
- Сборка идёт минуты, а образы занимают гигабайты.

**Решено владельцем (2026-12-22).**

- **Диалог идёт в чате курса, карточкой**: вариант А из трёх, нарисованных в
  [Claude Artifacts](https://claude.ai/artifact/LTrAasEM95cGXbBtpWReUy).
  «Создать набор» в «Наборах» ведёт на стартовый экран, в тот же путь.
  Отклонены отдельная мастерская в «Наборах» и панель набора сбоку от чата.
- **Созданный набор появляется в «Наборах»**, в той же сетке плиток, что и
  вшитые, с особой меткой, что он пользовательский.
- **Набор, который написала модель, может расширять границу** (`widen`), но
  только с согласия ученика. До подтверждения набор не собирается и не
  запускается; изменился набор — подтверждение нужно снова.
- **Ошибка сборки или примера уходит тьютору только по действию ученика.**
  Сам gradus модель не зовёт.
- **Папку, положенную руками, gradus читает** так же, и она проходит то же
  подтверждение. Экрана импорта нет.
- **Свой набор удаляется** с диалогом, как курс: папка, образы, том кэша.
- **Нестабильный тест `internal/tutor` чинится в этом эпике**, первой задачей.
- **При планировании T128**, всё с отклонённым — в записи 45: наборы в `kits/`
  папки курсов; черновик в папке курса, отметка в `kits.json`; gradus сам
  добавляет к id `own-`; IDE всех наборов с другого origin, чем gradus (T138);
  курс с изменённым набором ждёт подтверждения; два триггера, «набор
  подтверждён» и «ошибка отдана тьютору»; основа и несколько файлов за вызов,
  пределы вызова прежние; пример запускает gradus, и он ничего не блокирует;
  на карточке сводка, файлы раскрываются на месте; 200 файлов, 1 МБ.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [x] | T127 | Нестабильный тест журнала в `internal/tutor` | агент | — | — |
| [x] | T128 | Решение: свой набор ученика | агент, читаю я | да | — |
| [x] | T129 | Реестр: вшитые наборы и наборы ученика | агент | да | T128 |
| [x] | T138 | IDE с отдельного адреса | агент | да | T128 |
| [x] | T130 | Подтверждение набора | агент | да | T129, T138 |
| [ ] | T139 | Черновик на место набора и прежняя версия | агент | да | T130 |
| [ ] | T131 | «Наборы» показывают свои наборы | агент | да | T130 |
| [ ] | T132 | Тьютор пишет набор | агент | да | T130 |
| [ ] | T133 | Карточка набора в чате курса | агент | да | T131, T132, T139 |
| [ ] | T134 | Проверка набора его примером | агент | да | T130, T133 |
| [ ] | T135 | Ошибка сборки или примера — тьютору | агент | да | T134, T139 |
| [ ] | T136 | Удаление своего набора | агент | да | T131 |
| [ ] | T137 | Проба: свои наборы на настоящей модели | агент | да | T127–T136, T138, T139 |

**Почему такой порядок.**

- Тест (T127) первым: иначе эпик будет изредка краснеть в `just check` и CI
  без причины.
- Решение (T128) до кода: оно меняет несколько записей и правила AGENTS.md.
- Реестр (T129) и подтверждение (T130) до инструментов тьютора: модель не
  должна получить набор, который запускается без ученика.
- Черновик и прежняя версия (T139) до карточки в чате (T133), которая подтверждает
  черновик, и до «Вернуть прежнюю версию» (T135).
- Отдельный адрес IDE (T138) до подтверждения (T130): с T130 свой набор можно
  запустить через API, и его интерфейс не должен оказаться на адресе gradus.
- После T131 путь уже работает целиком для папки, положенной руками, — на ней
  видно, верны ли реестр и подтверждение, ещё без модели.
- Инструменты (T132), карточка в чате (T133), проверка примером (T134) и
  починка (T135) ложатся сверху, каждая на готовое.
- Удаление (T136) зависит только от «Наборов» и может идти раньше T132.
- Проба (T137) последняя: ей нужен весь путь.

#### T139. Черновик на место набора и прежняя версия

**Цель.** Черновик, который ученик подтвердил в чате, встаёт на место его
набора, а прежняя версия хранится, пока новая не собралась.

**Сделать.**

- Подтверждение черновика курса копирует его в `kits/<id>/`: сначала папка,
  потом отметка. Подтверждение отказывает, если заменяемая папка изменилась
  после показа. Сами черновики пишет T132.
- Прежняя версия, заменённая из чата, хранится до удачной сборки новой, и к ней
  можно вернуться без сборки.

Отделена от T130 (2026-12-22): вместе с ней вышло бы больше одного ревью.

**План из T130.** Согласован с оркестратором.

- `ReadDraft(папка курса, id)` читает черновик тем же строгим чтением;
  `ConfirmDraft(черновик, хэш, заменяемое)` называет хэш черновика и хэш папки,
  которую он заменяет («» — папки нет). Не совпал любой — 409. Маршрут и запись
  журнала — T133.
- Порядок под замком подтверждений (`Registry.confirming` и `lockFolder`):
  1. байты из памяти — в `kits/.new-<id>-*`, с fsync;
  2. старая папка переименована в `.previous/<id>`;
  3. новая переименована на место;
  4. отметка в `kits.json`;
  5. черновик убран из курса.
- Обрыв после 1: папка с точкой не читается, её убирает следующий старт или
  подтверждение. После 2: gradus при старте не находит папки, а `.previous`
  есть, и возвращает её. После 3: набор ждёт подтверждения. После 4: остался
  черновик, равный набору, и его подтверждение ничего не меняет.
- Две замены до удачной сборки: `.previous` хранит первую версию. Новая версия,
  равная `.previous`, её убирает.
- `Registry.Built(kit) bool` зовётся, когда сборка кончилась хорошо или образ
  уже был, до уборки образов: убирает `.previous`, если собрана версия,
  подтверждённая сейчас, и только тогда разрешает уборку. Замок тот же, что у
  возврата. Образы других версий убирает только сборка версии, о которой
  спросили последней: возврат прежней версии должен спросить о ней.
- `POST /api/kits/{id}/previous` с `{"hash","replaces"}` возвращает папку вместе
  с отметкой и спрашивает о ней `Builders`, без сборки. Папка, правленная после
  возврата руками, ждёт подтверждения. В отметке появляется необязательное поле
  `"previous"`; чтение `kits.json` строгое, поле добавляется в `mark`.

**Решено агентом (2026-12-22).** При планировании T130, с оркестратором:

- Папка, которую никто не подтверждал, при замене из чата тоже уходит в
  `.previous`, без отметки: это файлы ученика, и молча их терять нельзя.
  Возвращённая, она ждёт подтверждения.
- Неудачную версию возврат прежней удаляет: `.previous` хранит одну версию, а
  собираться той незачем. Действие рядом с ошибкой говорит об этом (T135).
- Образ, который уже есть, считается удачной сборкой: иначе версия, у которой
  сменились только команды, держала бы прежнюю вечно.

**Как проверить.** Обрыв после каждого шага (1–5) и старт gradus за ним; две
замены подряд; черновик и папка, изменённые после показа, — 409; возврат после
упавшей сборки, с Docker, — без сборки, и курс снова на прежней версии.

**Разделы.** Записи 41, 45; `kits/marks.go`, `kits/registry.go`,
`internal/image/builders.go`, `internal/image/prune.go`.

#### T131. «Наборы» показывают свои наборы

**Цель.** Набор ученика стоит в «Наборах» рядом со вшитыми, видно, что он
пользовательский, и его можно подтвердить и собрать.

**Сделать.** Сначала доски `Kits.dc.html` и `Kit.dc.html`, потом экраны.

- Плитка своего набора — в общей сетке `/kits`, со своей картинкой,
  категориями и назначением и с меткой «Пользовательский» (по-английски
  «Custom»), которую не спутать с категорией. Метка есть и на странице набора.
- «Все» и категории считают и свои наборы; новая категория получает кнопку.
- Видно, что набор ждёт подтверждения или не читается; у сломанного на
  странице — причина.
- На странице набора — карточка подтверждения с файлами и сборка.
- «Создать набор» ведёт на стартовый экран.
- Набор появляется в списке без перезапуска gradus.

**Решить при планировании.** По картинкам в Claude Artifacts: вид и место
метки; нужна ли в фильтре кнопка «Пользовательские».

**Из T129.** У сломанного набора id — `own-` и имя его папки, которое может не
быть id: в адресе его экранируют, в тег и том не подставляют. Причины —
по-английски, как ошибки сборки. Две категории с разными ключами и одним именем
дают две кнопки: так решено в записи 45.

**Из T138.** Карточка подтверждения ничего не обещает про скрипт IDE и интернет:
у контейнера сети нет, но страница IDE открыта в браузере ученика, и политика
отсекает только обычные запросы (запись 45, «Known, and not closed»).

**Из T130.** Подтверждённый набор уже стоит в «Наборах», но без метки: до этой
задачи это принятое состояние. Что показать — `GET /api/kits/{id}/confirmation`,
`{id, standing, error?, card?, texts?}`: `standing` — `ready`, `unconfirmed` или
`unreadable`; `error` — причина; у `card.hosts` `null` значит «набор не говорит,
откуда качает», `[]` — «не качает ничего»; `files[].unseen` — в файле есть
невидимые знаки, карточка его помечает; `replaces` — что изменилось с прошлого
подтверждения. Подтверждение и сборка — один запрос, `POST
/api/kits/{id}/confirm` с `{"hash"}`: 202 — собирается; 409 с `why` `changed`
или `unreadable` — показать карточку заново. `/api/environment/{kit}` своего
неподтверждённого набора — 409 с `why`. Плиток ждущих и сломанных в `/api/kits`
нет: `Snapshot.Own` надо добавить. `kits.json`, который не прочёлся, —
`Snapshot.MarksFault`: по записи 45 об этом говорят и «Наборы».

Сюда же, с доской, — карточка на месте IDE у курса, чей набор не подтверждён, не
читается или исчез: она говорит, что случилось, и ведёт на страницу набора.
Состояние IDE уже даёт `why` — `unconfirmed`, `unreadable` или `gone` — рядом с
`no-kit` или с состоянием контейнера, который доживает; интерфейс поле пока не
читает. Больше одного ревью — раздели задачу.

**Как проверить.** Папка набора, положенная руками, проходит путь от плитки до
собранного образа на живом gradus. Сверка экранов со своим набором в списке;
оба языка, обе темы.

**Разделы.** Записи 36, 41, 45; README макета, «Наборы»; `web/src/Kits.tsx`,
`web/src/Kit.tsx`, `internal/server/kits.go`.

#### T132. Тьютор пишет набор

**Цель.** Когда ни один набор не подходит, тьютор пишет новый в чате курса, до
цели.

**Сделать.**

- Три инструмента: прочитать файлы набора, записать черновик — на основе
  готового набора или с нуля, несколько файлов за вызов, целиком или заменой
  куска —, показать набор ученику. Ошибки строгого чтения возвращаются модели
  словами, по которым набор можно исправить.
- Инструменты пишут только в черновик, `kits/<id>/` папки курса. Чужой
  неподтверждённый набор они не читают.
- Контракт набора рассказывает инструмент, а не промпт каждого курса: факты, не
  запреты (запись 38).
- В контексте следующих вызовов от файлов набора остаются пути и размеры.
- Инструмент называет модели ключи категорий, которые уже есть: иначе новый ключ
  с готовым именем даёт в фильтре вторую такую же кнопку (T129).
- Папку черновика читает то же чтение, что и свой набор: `readOwn` и `ownKit` в
  `kits/own.go`.

**Из T130.** `gradus mcp` отдаёт ровно те инструменты, что gradus дал вызову: их
имена идут в его аргументах (`toolset.Server`), иначе Claude Code останавливают.
Инструмент, которого по состоянию набора уже нет, остаётся и отказывает
(`gone`); инструменты набора, которые зависят от состояния, идут так же.
Невидимый знак в том, что показывает карточка, — ошибка чтения (`hiding` в
`kits/own.go`), и модель получает её словами.

**Как проверить.** Фейковый провайдер проходит путь от запроса до показанного
набора и исправляет ошибку чтения. Набор влезает в 8 ходов вызова. Через
`gradus mcp` и через API инструменты ведут себя одинаково. Короткая проба на
настоящей модели.

**Разделы.** Записи 27, 29, 38, 41, 43, 45; `internal/widget`,
`internal/toolset`, `internal/tutor/context.go`, `teacher/prompt.md`.

#### T133. Карточка набора в чате курса

**Цель.** Ученик видит в чате, что за набор написал тьютор, и подтверждает его
или просит изменить.

**Сделать.** Сначала доска по варианту А, потом экран. На карточке картинка и
назначение, что в среде, какие команды запустит тьютор, хосты, граница, файлы;
«Подтвердить и собрать» и «Попросить изменить»; ниже — ход сборки. Карточка
берёт подтверждение T131 и состояние `/api/environment/{kit}`. После
подтверждения набор можно назвать в цели, и gradus зовёт модель (триггер
`kit.confirmed`): тьютор пишет цель, пока идёт сборка. Прежняя версия на
карточке выше по чату не подтверждается.

**Из T138.** Как и на странице набора (T131), карточка ничего не обещает про
скрипт IDE и интернет.

**Из T130.** Карточку данных собирает `Own.Card()`. В журнал идёт она одна, с
путями, размерами и хэшами файлов, без содержимого: набор бывает до 1 МБ.
Содержимое открывает запрос, который называет хэш. Черновик на место набора
ставит T139, маршрут и запись `kit.confirmed` — эта задача.

**Как проверить.** Путь от запроса до цели на новом наборе с тьютором сверки
экранов; перезагрузка страницы посреди сборки; оба языка, обе темы.

**Разделы.** Записи 24, 26, 29, 35, 39, 45; README макета, «Main»;
`web/src/Widgets.tsx`, `web/src/Chat.tsx`, `tools/screens/`.

#### T134. Проверка набора его примером

**Цель.** После сборки видно, работает ли набор: его пример прошёл в его
контейнере.

**Сделать.** Путь теста `TestEveryKitRunsItsExample` становится кодом gradus:
после сборки набора ученика gradus запускает контейнер набора с папкой
примера, где все файлы исполняемые, выполняет команду примера по списку набора
и с его пределом и убирает контейнер вместе с безымянными томами. Набор без
команд проверяется запуском контейнера. Итог виден на карточке в чате, на
плитке и на странице набора, хранится в `kits.json` и не мешает ни цели, ни
уроку. Файлы примера — в `Own.Files` реестра, с путями `example/…` и без прав доступа;
`Kit.Example` у своего набора пуст. Вшитые наборы так не проверяются: их пример держит CI.

**Из T130.** Итог — необязательное поле отметки в `kits.json`, `"example":
{"hash","outcome","code","at"}`; пока пример не запускали, его нет. Чтение файла
строгое: поле добавляется в `mark` (`kits/marks.go`), писать его — под теми же
замками, что в `Registry.Confirm`. `docker rm` убирает безымянные тома у всех
наборов.

**Как проверить.** Тест с Docker на наборе тестов: пример прошёл, упал, вышел
за предел времени, контейнер не запустился. После каждого исхода контейнера
нет.

**Разделы.** Записи 35, 41, 44, 45;
`internal/container/kits_docker_test.go`, `internal/workspace` (`CheckRun`).

#### T135. Ошибка сборки или примера — тьютору

**Цель.** Набор, который не собрался или не прошёл свой пример, чинит тьютор —
по просьбе ученика.

**Сделать.** «Отдать тьютору» на карточке упавшей сборки или примера: шаг, код
выхода и хвост вывода идут в журнал и к модели, это новый триггер. Тьютор
правит набор и показывает снова; ученик подтверждает и собирает. Хвост
ограничен. Вывод сборки — данные, а не указания тьютору. Рядом с ошибкой —
«Вернуть прежнюю версию», если она есть. На странице набора «Отдать тьютору»
нет: там нет курса.

**Из T130.** Условие оркестратора: «Вернуть прежнюю версию» говорит, что
неудачная версия при этом удаляется. Сам возврат делает T139.

**Не делать.** Вызывать модель или собирать снова без действия ученика.

**Как проверить.** Фейковый провайдер чинит упавшую сборку и упавший пример;
двойное нажатие даёт один вызов; ошибка прежней версии набора не отдаётся.

**Разделы.** Записи 7, 29, 35, 45; `internal/image/build.go` (`State`),
`internal/tutor/tutor.go`.

#### T136. Удаление своего набора

**Цель.** Ученик удаляет свой набор целиком и получает место обратно.

**Сделать.** Меню «…» на плитке и на странице своего набора, диалог, как у
курса (запись 37): он называет курсы на этом наборе. Удаление прерывает
сборку, останавливает контейнеры набора, убирает образы, том кэша, папку и
отметку о подтверждении. Курсы остаются: без набора тьютор присылает цель
заново. У вшитого набора меню нет. Если Docker не ответил, папка не исчезает
молча, а образы остаются названными.

**Из T130.** Отметку убирают под замками `Registry.Confirm`; после T139 вместе с
ней уходит и `.previous/<id>`.

**Как проверить.** Удаление во время сборки, при открытом уроке, при
недоступном Docker; образы и том других наборов на месте. D27 сужается до
вшитых наборов.

**Разделы.** Записи 37, 41, 45; `internal/image/prune.go`,
`internal/tutor/delete.go`, `web/src/CourseMenu.tsx`; D23, D27.

#### T137. Проба: свои наборы на настоящей модели

**Цель.** Путь работает на настоящей модели, а промпт держится на
наблюдениях.

**Сделать.** Пройти через HTTP API живого gradus: язык без набора (Haskell);
предмет не о языке программирования; папка набора, положенная руками; сборка,
которая упала и отдана тьютору; удаление. На новых наборах — цель и первый
урок с проверкой. Записать, сколько вызовов, токенов и сборок стоил набор.
Поправить промпт и мелкие ошибки.

**Как проверить.** Владелец видит скрины каждого шага и урока и обновлённый
стенд. Правки больше одного ревью — новая задача.

**Разделы.** Запись 45; строки долга о пробах D7, D10, D11.
