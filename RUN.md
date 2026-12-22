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
was not done. The next free one: of a task — **T146**, raised here by whoever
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
| [x] | T139 | Черновик на место набора и прежняя версия | агент | да | T130 |
| [x] | T140 | Страница своего набора: подтверждение и сборка | агент | да | T130 |
| [x] | T131 | «Наборы» показывают свои наборы | агент | да | T140 |
| [x] | T141 | Набор курса на месте IDE | агент | да | T140 |
| [x] | T132 | Тьютор пишет набор | агент | да | T130 |
| [x] | T142 | Тьютор показывает набор | агент | да | T132 |
| [x] | T133 | Подтверждение набора в чате: сервер и журнал | агент | да | T142, T139 |
| [x] | T143 | Карточка набора в чате курса | агент | да | T133, T140, T131 |
| [x] | T134 | Проверка набора его примером: сервер | агент | да | T130, T143 |
| [x] | T144 | Проверка набора его примером: интерфейс | агент | да | T134 |
| [x] | T135 | Ошибка сборки или примера — тьютору: сервер и журнал | агент | да | T134, T139, T143, T144 |
| [ ] | T145 | Ошибка набора — тьютору: интерфейс | агент | да | T135 |
| [ ] | T136 | Удаление своего набора | агент | да | T131 |
| [ ] | T137 | Проба: свои наборы на настоящей модели | агент | да | T127–T136, T138–T145 |

**Почему такой порядок.**

- Тест (T127) первым: иначе эпик будет изредка краснеть в `just check` и CI
  без причины.
- Решение (T128) до кода: оно меняет несколько записей и правила AGENTS.md.
- Реестр (T129) и подтверждение (T130) до инструментов тьютора: модель не
  должна получить набор, который запускается без ученика.
- Черновик и прежняя версия (T139) до подтверждения в чате (T133), которое ставит
  черновик на место набора, и до «Вернуть прежнюю версию» (T145).
- Отдельный адрес IDE (T138) до подтверждения (T130): с T130 свой набор можно
  запустить через API, и его интерфейс не должен оказаться на адресе gradus.
- Страница своего набора (T140) — первой из трёх задач интерфейса: на неё ведут
  плитка (T131) и карточка на месте IDE (T141). Прежняя T131 была больше одного
  ревью и при планировании разделена на эти три.
- После T140 путь уже работает целиком для папки, положенной руками, — на ней
  видно, верны ли реестр и подтверждение, ещё без модели. T131 и T141 друг от
  друга не зависят.
- Карточка в чате (T143) отделена от T133: вместе они больше одного ревью. До неё ветка
  не сливалась в `main`: тьютор просил подтвердить карточку, которой чат не рисовал.
- Инструменты (T132, T142), подтверждение (T133), карточка (T143), проверка примером
  (T134, T144) и починка (T135, T145) ложатся сверху, каждая на готовое.
- Интерфейс проверки (T144) отделён от T134: вместе они больше одного ревью. До него пример уже
  выполнялся, а итог был виден только в API и тьютору. Починка (T145) ставит действия рядом с ним.
- Интерфейс починки (T145) отделён от T135: вместе они больше одного ревью. До него ошибка отдаётся только
  через API, и ни один экран её не предлагает.
- Удаление (T136) зависит только от «Наборов» и может идти раньше T132.
- Проба (T137) последняя: ей нужен весь путь.

#### T145. Ошибка набора — тьютору: интерфейс

**Цель.** Ученик отдаёт тьютору ошибку сборки или примера своего набора и возвращает
прежнюю версию набора — там, где эту ошибку видит.

**Сделать.** «Отдать тьютору» на карточке упавшей сборки и непрошедшего примера в чате (772 и
388 px) и на месте IDE в уроке; «Вернуть прежнюю версию» рядом с упавшей сборкой там же и на
странице набора. Сервер готов (T135); запросы, поля и слова — ниже.

**Из T135.** Отдать — `POST /api/courses/{id}/kit/failure`, тело `{"kit","hash","stage"}`, `stage` —
`build` или `example`, `hash` — `version` состояния. 201 с записью `kit.failed`; 409 без `why` — тьютор
отвечает; 409 с `why`: `given` — эта ошибка уже у него; `changed`, `unconfirmed`, `unreadable`, `gone` —
набор уже другой; `none` — такой ошибки больше нет; `lost` — вывод примера ушёл с прежним запуском
gradus; `another` — тьютор этого курса набор не пишет.

- **Что уже отдано**, знает `kitFailures` в `web/src/conversation.ts`: `{kit, hash, stage, at}`, по одной на
  набор, пока вывод у тьютора целиком; новый урок и подтверждённая карточка её убирают, и ту же
  ошибку сервер берёт снова. `at` буква в букву равно `startedAt` упавшей сборки или `example.at` — в `/api/environment/{kit}` и в `…/ide`
  курса, поэтому «отдано» — это совпадение всех четырёх. Новая упавшая сборка — новая ошибка.
- **`previous: {"hash","standing":"ready"}`** стоит рядом с `state: failed` в тех же двух состояниях, пока
  образ прежней версии в Docker; нет поля — возврата нет. Возврат — `POST /api/kits/{id}/previous` с
  `{"hash": previous.hash, "replaces": version}`; 200 — состояние среды уже прежней версии, `built`.
- **`example`** есть и в `…/ide` курса, рядом с `state: crashed`.
- **«Отдать тьютору» не показывают**: курс на вшитом наборе (его тьютор наборов не пишет, хотя
  старая карточка в чате ошибку показывает); у `failed` нет `exitCode` или он 0 (сборка не запустилась
  или Docker не сохранил образ: виноват не набор); у примера нет поля `output` (gradus
  перезапускали). `output: []` — вывода не было, и отдать можно.
- **После перезапуска gradus** упавшая сборка забыта: состояние `not-built`, отдавать нечего.

**Из T143.** «Отдать тьютору» и «Вернуть прежнюю версию» встают рядом с «Собрать снова» в
`web/src/KitBuild.tsx`; он общий со страницей набора, поэтому действия чата передаёт
`ChatKit.tsx`. Строку «сам он об этом не узнает» (`t.chatKit.failedNote`) действие заменяет, и в
записи 45, и на листе `draft/mockup/ChatKit.dc.html`. Узкий вид упавшей сборки сверяет
`KIT_NARROW`. Поле чата на время действия закрывает запись журнала, а не ответ сервера, как у
подтверждения.

**Из T144.** «Отдать тьютору» для примера встаёт рядом с «Проверить снова» в `web/src/KitCheck.tsx`; он
общий со страницей набора. Конец примечания «Если причина в наборе, напишите тьютору, что показано
выше» (`tellHere` в `kitCheck` файлов `web/src/text/`) действие заменяет, как и в записи 45 и на листе
`draft/mockup/ChatKit.dc.html` (виды `example-*`). `output: []` — команда ничего не вывела, и отдать
можно код; поля нет — gradus перезапускали. Поток и действия над средой — `useEnvironment` и
`useAction` в `web/src/environment.ts`. Сверка — `EXAMPLES` и `KIT_NARROW` в `tools/screens/screens.mjs`,
ответ `docker` стенда — его файл `example`.

**Из T141.** Карточка «Среда не собралась» в уроке говорит «Чаще всего причина в
сети: один из адресов не ответил» и о своём наборе, где причина чаще в
`Dockerfile`: слова стоит развести вместе с «Отдать тьютору». Урок читает
состояние через `web/src/courseIDE.ts`.

**Решено оркестратором (2026-12-22)**, по картинкам обеих тем, которых больше нет: они стояли на
этих же словах, и описаны здесь.

- **Упавшая сборка, карточка в чате.** Под выводом абзац: «Причина может быть в Dockerfile набора.
  Тьютор получит шаг, код выхода и конец вывода, поправит набор и покажет новую карточку. Если не
  ответил один из адресов, соберите снова: пройденные шаги Docker сохранил.» Он заменяет
  `t.chatKit.failedNote`. Ниже одним рядом: залитая «Отдать тьютору» (`ide-action`), контурная «Собрать снова»
  (`chat-card-button`), тихая ссылка цветом акцента «Вернуть прежнюю версию», 44 px высотой. На 388 px и в
  карточке урока, 640 px, ссылка переносится под кнопки. EN: "The cause may be in the kit's Dockerfile.
  The tutor will get the step, the exit code and the end of the output, mend the kit and show a new
  card. If one of the addresses did not answer, build it again: Docker kept the steps that passed.";
  "Give it to the tutor", "Build again" (как сейчас), "Put the earlier version back".
- **Второй шаг возврата** — на месте, без диалога: под рядом действий блок с чертой акцента слева,
  сама ссылка на это время уходит. «Вернуть прежнюю версию?» полужирным; «Вернётся прежняя версия
  набора, собирать её не нужно. Та, что не собралась, удалится.»; контурная «Вернуть», тихая «Отмена».
  EN: "Put the earlier version back?"; "The earlier version of the kit comes back, and it need not be
  built. The one that did not build will be deleted."; "Put it back", "Cancel". Возврат стирает и
  правки, сделанные в папке руками и подтверждённые на странице набора, но gradus не знает, были ли
  они, — поэтому слова короткие и правок не обещают и не выдумывают.
- **Ошибка отдана.** Абзац и «Отдать тьютору» заменяет «Эта ошибка у тьютора. Поправленный набор
  придёт в чат новой карточкой, её нужно будет подтвердить.»; «Собрать снова» становится контурной
  единственной, ссылка возврата остаётся. EN: "The tutor has this failure. The mended kit will come to
  the chat as a new card, and you will need to confirm it."
- **Версия возвращена.** Вместо шага, вывода и действий: «Прежняя версия снова на месте, неудачная
  удалена.» и «Открыть набор». EN: "The earlier version is back in place, and the failed one is
  deleted."; "Open the kit". Это вид карточки до её обновления: после него она заменённая или
  устаревшая, как теперь.
- **Пример не прошёл, не уложился, контейнер не запустился.** Слова итога прежние; конец
  примечания (`t.kitCheck.tellHere`) заменяет «Тьютор получит код и конец вывода, поправит набор и
  покажет новую карточку.» (не уложился: «Тьютор получит конец вывода, …»). «Отдать тьютору» и
  «Проверить снова» обе контурные: главное на карточке уже сделано; на 388 px встают одна под
  другой. Отдано — та же фраза, что у сборки, и одна «Проверить снова». EN: "The tutor will get the code
  and the end of the output, mend the kit and show a new card."; "The tutor will get the end of the
  output, mend the kit and show a new card."
- **Место IDE, образ не собрался.** У своего набора — тот же абзац и тот же ряд, что на карточке; у
  вшитого остаётся `t.ide.failedText` и одна «Собрать снова». «Чат с тьютором работает и без IDE.»
  стоит, как стояло.
- **Место IDE, контейнер упал**, а `example` — `no-start` с `output`: ошибка и журнал, затем «Код урока цел:
  сохранённые файлы лежат в папке курса. Контейнер не запустился и при проверке набора. Тьютор
  получит код и конец вывода, поправит набор и покажет новую карточку в чате.»; залитая «Отдать
  тьютору», контурная «Перезапустить». EN: "The lesson's code is safe: the saved files are in the
  course's folder. The container did not start when the kit was checked either. The tutor will get
  the code and the end of the output, mend the kit and show a new card in the chat."; отдаётся
  `stage: example`. Иной упавший контейнер — как сейчас.
- **Отдали в уроке** — панель открывается на чате (`show('chat')` в `Lesson.tsx`), как после «Проверить».
- **Страница набора**: залитая «Собрать снова» и ссылка возврата с тем же вторым шагом. «Отдать
  тьютору» там нет: нет курса.
- **Поле чата** закрывается от нажатия до записи журнала, а не до ответа сервера, как у
  подтверждения; двойное нажатие — один запрос.

**Слова отказов** (агента, не нарисованы), строкой под действиями, как у карточки: тьютор отвечает —
«Сейчас не отдать: тьютор ещё отвечает.» / "It cannot be given now: the tutor is still answering.";
сбой — «Не удалось отдать ошибку. Попробуйте ещё раз.» / "The failure could not be given. Try again.";
возврат — «Не удалось вернуть прежнюю версию. Попробуйте ещё раз.» / "The earlier version could not be
put back. Try again." `given` рисуется как отданная; остальные `why` значат, что страница отстала: она
спрашивает состояние заново.

**Промпт.** В `teacher/kit.md` сборка и пример «neither calls anybody when it ends or fails»: туда же,
фактом: "The learner may give you a failure of either: it is a turn of theirs, and after it gradus says
what failed and gives the end of its output. A draft you write then begins as the kit they confirmed,
and a card and their confirmation follow it as before." До этой задачи это было бы неправдой.

**Доски и сверка.** Сначала лист `draft/mockup/ChatKit.dc.html`: виды `failed` и `example-*` с новыми
действиями, вид отданной ошибки, открытого второго шага, возвращённой версии, узкие; доски урока со
своим набором: образ не собрался, контейнер упал при `no-start`; страница своего набора с возвратом;
README макета. Потом `tools/screens/screens.mjs` (`EXAMPLES`, `KIT_NARROW`, «the build failed») и
`tools/screens/ownkit.mjs`.

**Как проверить.** Модульные: каждый вид и слова на обоих языках; когда действия нет (вшитый набор
курса, нет `exitCode`, нет `output`, нет `previous`); отданное узнаётся по `at` после перезагрузки страницы
и не цепляется к следующей ошибке; двойное нажатие; каждый отказ; фокус после действия, которое
уходит; второй шаг с клавиатуры, Esc и «Отмена». В браузере на настоящем Docker: набор, чья сборка
падает, и возврат прежнего. Сверка экранов, обе темы.

**Не делать.** Собирать снова или звать модель без действия ученика.

**Разделы.** Запись 45, «Settled in the task of the failure given»; записи 24, 26, 35;
`internal/server/confirm.go` (`giveFailure`), `web/src/KitBuild.tsx`, `KitCheck.tsx`, `ChatKit.tsx`, `IDE.tsx`,
`OwnKit.tsx`, `environment.ts`, `courseIDE.ts`.

#### T136. Удаление своего набора

**Цель.** Ученик удаляет свой набор целиком и получает место обратно.

**Сделать.** Меню «…» на плитке и на странице своего набора, диалог, как у
курса (запись 37): он называет курсы на этом наборе. Удаление прерывает
сборку, останавливает контейнеры набора, убирает образы, том кэша, папку и
отметку о подтверждении. Курсы остаются: без набора тьютор присылает цель
заново. У вшитого набора меню нет. Если Docker не ответил, папка не исчезает
молча, а образы остаются названными.

**Из T130 и T139.** Отметку и папки убирают под замками `Registry.hold`. Вместе с
`kits/<id>` уходят `.previous/<id>`, `.kept/<id>` и `.replaced/<id>`: иначе
следующий старт вернёт набор на пустое место. Идущий пример набора (T134) удаление прерывает и ждёт:
его контейнер держит образ. Папку стирает `shelf.erase` в
`kits/replace.go`. Диалог говорит, что уходят и сохранённые файлы.

**Из T131.** Плитка своего набора — ссылка целиком: меню «…» на ней стоит рядом со
ссылкой, а не внутри, как у карточки курса. «Наборы» спрашивают `/api/kits`,
когда на них вернулись, — после удаления список спрашивает сам экран. Набор,
который не читается, тоже удаляют, а id у него может не быть id: байт не в UTF-8
в нём записан как `\xe9`, и папку по такому id не найти.

**Решить при планировании** (из ревью T139). Тег образа и том кэша знают uid и id
набора, но не папку курсов. Два gradus с разными `-courses` и своим `haskell` в
каждой делят их: удачная сборка в одном убирает образы другого, вместе с образом
прежней версии, а удаление набора убрало бы и том. Файлы не теряются, образ
собирается заново. Рекомендация: метка папки курсов на образе своего набора, и
уборка по ней.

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
