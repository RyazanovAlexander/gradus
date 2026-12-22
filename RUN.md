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
was not done. The next free one: of a task — **T142**, raised here by whoever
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
| [ ] | T131 | «Наборы» показывают свои наборы | агент | да | T140 |
| [ ] | T141 | Набор курса на месте IDE | агент | да | T140 |
| [ ] | T132 | Тьютор пишет набор | агент | да | T130 |
| [ ] | T133 | Карточка набора в чате курса | агент | да | T140, T131, T132, T139 |
| [ ] | T134 | Проверка набора его примером | агент | да | T130, T133 |
| [ ] | T135 | Ошибка сборки или примера — тьютору | агент | да | T134, T139 |
| [ ] | T136 | Удаление своего набора | агент | да | T131 |
| [ ] | T137 | Проба: свои наборы на настоящей модели | агент | да | T127–T136, T138–T141 |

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
- Страница своего набора (T140) — первой из трёх задач интерфейса: на неё ведут
  плитка (T131) и карточка на месте IDE (T141). Прежняя T131 была больше одного
  ревью и при планировании разделена на эти три.
- После T140 путь уже работает целиком для папки, положенной руками, — на ней
  видно, верны ли реестр и подтверждение, ещё без модели. T131 и T141 друг от
  друга не зависят.
- Инструменты (T132), карточка в чате (T133), проверка примером (T134) и
  починка (T135) ложатся сверху, каждая на готовое.
- Удаление (T136) зависит только от «Наборов» и может идти раньше T132.
- Проба (T137) последняя: ей нужен весь путь.

#### T131. «Наборы» показывают свои наборы

**Цель.** Набор ученика стоит в «Наборах» рядом со вшитыми, видно, что он
пользовательский и что с ним, и с плитки открывают его страницу.

**Сделать.** Сначала `Kits.dc.html` и доска «Наборов» со своими наборами, потом
экран.

- `/api/kits` меняет вид: вместо списка — `{kits, fault?, marksFault?}`. `fault`
  — папка `kits/` не прочлась, `marksFault` — `kits.json`. У плитки своего набора
  — `own` и `standing`. Поле читают `web/src/Kits.tsx`, имена наборов в
  `web/src/Chat.tsx` и `tools/screens/screens.mjs`.
- `/api/kits/{id}/picture` отдаёт картинку и неподтверждённого набора: он грузится
  в `<img>`, где скрипт не работает.
- Плитка своего набора — в общей сетке, со своей картинкой, категориями и
  назначением. «Все» и категории считают и свои; новая категория получает кнопку.
- «Создать набор» ведёт на стартовый экран.
- Набор появляется в списке без перезапуска gradus.

**Из T129.** У сломанного набора id — `own-` и имя его папки, которое может не
быть id: в адресе его экранируют. Две категории с разными ключами и одним именем
дают две кнопки: так решено в записи 45.

**Из T130.** Подтверждённый набор уже стоит в «Наборах», но без метки: до этой
задачи это принятое состояние. Плиток ждущих и сломанных в `/api/kits` нет:
`Snapshot.Own` надо добавить.

**Решено агентом (2026-12-22).** По картинкам, с причинами:

- **Метка** — плашка «Пользовательский» (“Custom”) со значком человека поверх
  левого верхнего угла картинки, на фоне страницы: категории обведены и стоят под
  картинкой, спутать нельзя. Отклонены строка янтарём над категориями (тот же
  цвет, что «Ждёт подтверждения») и синяя полоса под картинкой (синий уже значит
  «добавил тьютор»).
- **Состояние** — строка под назначением: янтарная «Ждёт подтверждения» (“Waits
  to be confirmed”), красная «Не читается» (“Cannot be read”). У того, что не
  читается, вместо картинки — значок папки и `kits/<папка>`, вместо назначения —
  «gradus не может прочитать этот набор. Причина — на его странице.» (“gradus
  cannot read this kit. Its page says why.”); сама причина длинная и по-английски.
- **Кнопка фильтра** «Пользовательские» (“Custom”) со значком человека, сразу после
  «Все», только когда свои наборы есть. Адрес — `/kits?own`, чтобы не совпасть с
  ключом категории. Без кнопки свой набор искали бы глазами среди шестнадцати.
- **«Создать набор»** (“Create a kit”) — кнопка справа от заголовка, как «Новый
  курс» (`.courses-new`). Плитка в конце сетки отклонена: до неё надо
  прокрутить, а с фильтром она исчезает или путается с наборами. Кнопка входит
  сразу, до инструментов тьютора: ветка сливается целиком.
- **Стартовый экран** после неё — с готовым началом «Создай новый набор и курс на
  нём. Хочу изучить » (“Create a new kit and a course on it. I want to learn ”),
  курсор в конце, ничего не отправлено. `cameFromKit` в `web/src/paths.ts`
  начинает принимать и `/kits`.
- **`kits.json` или папка `kits/` не прочлись** — та же полоса, что на странице
  набора, над фильтром.
- **Когда спрашивать снова** — как страница набора (T140).

**Как проверить.** Папка набора, положенная руками, появляется плиткой на живом
gradus, меняет состояние после правки файла и подтверждения. Сверка «Наборов» со
своими наборами; без своих экран прежний; оба языка, обе темы.

**Разделы.** Записи 36, 41, 45; README макета, «Наборы»; `web/src/Kits.tsx`,
`web/src/kitCategories.ts`, `web/src/Start.tsx`, `internal/server/kits.go`.

#### T141. Набор курса на месте IDE

**Цель.** Ученик, чей набор ждёт подтверждения, не читается или исчез, видит в
уроке, что случилось и куда идти.

**Сделать.** Сначала доска урока, потом экран.

- Интерфейс читает `why` состояния IDE — `unconfirmed`, `unreadable` или `gone`,
  рядом с `no-kit` или с состоянием контейнера, который доживает. Сейчас поля
  не читает никто.
- `hasArea` в `web/src/ide.ts` держит место IDE, когда `why` есть: сейчас с
  `no-kit` оно исчезает из урока вместе с причиной.
- Три карточки на месте IDE и полоса над живой IDE.

**Из T129 и T130.** «Не подтверждён» бывает и без правки файлов: когда не
прочёлся `kits.json`. Поэтому слова не утверждают, что набор изменился. Имени у
набора, который не читается или исчез, нет: карточка называет папку,
`kits/haskell`.

**Решено агентом (2026-12-22).** По картинкам, с причинами. Слова — «ru» и “en”:

- **Ждёт подтверждения:** «Набор курса ждёт подтверждения». «Набор `kits/haskell`
  сейчас не подтверждён: обычно потому, что его файлы изменились. Пока вы его не
  подтвердите, IDE не запускается, а тьютор не выполняет команды.» «Открыть
  набор». “The course’s kit waits to be confirmed”. “The kit `kits/haskell` is not
  confirmed now, most often because its files have changed. Until you confirm it,
  the IDE does not start and the tutor runs no commands.” “Open the kit”.
- **Не читается:** «Набор курса не читается». «gradus не может прочитать набор
  `kits/haskell`. Причина — на его странице. Когда набор прочитается, курс
  продолжится.» «Открыть набор». “The course’s kit cannot be read”. “gradus cannot
  read the kit `kits/haskell`. Its page says why. Once the kit can be read, the
  course goes on.”
- **Исчез:** «Набора курса больше нет». «Папки `kits/haskell` нет среди ваших
  наборов. Верните её на место, и курс продолжится. Или попросите тьютора в чате
  пересмотреть цель: он выберет другой набор.» «Открыть «Наборы»»: страницы у него
  нет, там был бы 404. “The course’s kit is gone”. “The folder `kits/haskell` is
  not among your kits. Put it back, and the course goes on. Or ask the tutor in
  the chat to revise the goal: it will choose another kit.” “Open the kits”.
- **Под каждой:** «Чат с тьютором работает и без IDE. Код урока цел: его файлы
  лежат в папке курса.» “The chat with the tutor works without the IDE too. The
  lesson’s code is safe: its files are in the course’s folder.”
- **Контейнер ещё живёт** — полоса над IDE, а не карточка вместо неё: код под
  руками. «Набор курса ждёт подтверждения. IDE работает на версии, подтверждённой
  раньше, а тьютор пока не выполняет команды.» «Открыть набор». “The course’s kit
  waits to be confirmed. The IDE runs on the version confirmed earlier, and the
  tutor runs no commands for now.”
- **Урок спрашивает снова**, когда на него вернулись: правка папки руками поток
  курса не будит, его будят только подтверждение и возврат версии (`ide.Wake`).

**Как проверить.** На живом gradus: курс на своём наборе, правка файла при
открытом уроке и при закрытом, подтверждение на странице набора, возврат в урок;
папка убрана и возвращена. Сверка с доской; оба языка, обе темы.

**Разделы.** Записи 35, 41, 45; README макета, «Lesson»; `web/src/ide.ts`,
`web/src/IDE.tsx`, `web/src/Lesson.tsx`, `internal/server/ide.go`.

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

**Из T139.** Черновик уже читает `Registry.ReadDraft(папка курса, own-<id>)`,
строго и не идя по ссылкам, в том числе у `kits/` курса; ошибка — в `Own.Err`.
Подтверждённый черновик уходит из курса, и следующая правка начинается от
набора в `Snapshot`.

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
берёт подтверждение T140 и состояние `/api/environment/{kit}`. После
подтверждения набор можно назвать в цели, и gradus зовёт модель (триггер
`kit.confirmed`): тьютор пишет цель, пока идёт сборка. Прежняя версия на
карточке выше по чату не подтверждается.

**Из T138.** Как и на странице набора (T140), карточка ничего не обещает про
скрипт IDE и интернет.

**Из T140.** Карточка — `web/src/KitCard.tsx`, та же, что на странице набора; для
чата в ней уже есть место голове с картинкой и второму действию, «Попросить
изменить», а содержимого файлов может не быть. Доска чата рисует её в 772 px и в
388 px, узком чате урока.

**Из T130.** Карточку данных собирает `Own.Card()`. В журнал идёт она одна, с
путями, размерами и хэшами файлов, без содержимого: набор бывает до 1 МБ.
Содержимое открывает запрос, который называет хэш. Черновик на место набора
ставит T139, маршрут и запись `kit.confirmed` — эта задача.

**Из T139.** Черновик читает `Registry.ReadDraft(папка курса, own-<id>)`,
подтверждает `Registry.ConfirmDraft(папка курса, own-<id>, хэш, replaces)`:
`replaces` — `Hash` того, что даёт `Snapshot.OwnKit`, «» — набора нет. Черновика
нет — `ErrNoDraft`; изменилось или не читается — `ErrAnotherHash` и
`ErrUnreadable`, как у подтверждения (`refuseKit` в
`internal/server/confirm.go`). Повтор после обрыва проходит, даже если черновика
в курсе уже нет: запись `kit.confirmed` можно дописать. Сборку просит маршрут,
реестр сам её не начинает. Черновик, который пишется, пока его подтверждают,
никто не держит: пока идёт вызов, маршрут отказывает.

- `ReadDraft` не знает прошлой отметки, и `Card().Replaces` у черновика пуст:
  что изменилось, карточка считает от `Own.Files` папки, которую заменяет, — она
  могла и не быть подтверждена.
- Файлы, которые ученик не подтверждал, при замене не стираются, а в конце
  оказываются в `kits/.kept/<id>/<хэш>`. Если черновик заменяет такую папку,
  карточка говорит, что её файлы сохранятся и где.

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
замками, что в `Registry.Confirm`, — это `Registry.hold`. `docker rm` убирает
безымянные тома у всех наборов.

**Из T139.** Итог, раз он поле отметки, сам переезжает вместе с ней в `previous`
и возвращается с прежней версией. Повторное подтверждение тех же файлов отметку
не трогает; подтверждение другой версии пишет новую, без итога.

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

**Из T139.** Есть ли прежняя версия, говорит `GET /api/kits/{id}/confirmation`:
`previous: {hash, standing}`, `standing` — `ready` или `unconfirmed`. Возврат —
`POST /api/kits/{id}/previous` с `{"hash", "replaces"}`, `replaces` — `hash`
того же ответа, он есть и у набора, который не читается и потому без `card`. Ответ 200 — состояние среды или `{"why":"unconfirmed"}`, если эту
версию ученик не подтверждал; 409 с `why` `changed`, `unreadable` или `none`. У
неудачной версии, которую ученик правил руками и не подтвердил, файлы не
удаляются, а остаются в `kits/.kept/`.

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

**Из T130 и T139.** Отметку и папки убирают под замками `Registry.hold`. Вместе с
`kits/<id>` уходят `.previous/<id>`, `.kept/<id>` и `.replaced/<id>`: иначе
следующий старт вернёт набор на пустое место. Папку стирает `shelf.erase` в
`kits/replace.go`. Диалог говорит, что уходят и сохранённые файлы.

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
