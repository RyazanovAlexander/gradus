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
was not done. The next free one: of a task — **T147**, raised here by whoever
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
  набор, которого больше нет, не убирает никто (D27); свой набор — удаление (T136).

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
| [x] | T145 | Ошибка набора — тьютору: интерфейс | агент | да | T135 |
| [x] | T136 | Удаление своего набора: сервер | агент | да | T131 |
| [ ] | T146 | Удаление своего набора: интерфейс | агент | да | T136, T145 |
| [ ] | T137 | Проба: свои наборы на настоящей модели | агент | да | T127–T136, T138–T146 |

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
- Интерфейс починки (T145) отделён от T135: вместе они больше одного ревью. До него ошибка отдавалась только
  через API, и ни один экран её не предлагал.
- Удаление (T136) зависит только от «Наборов». Его интерфейс (T146) отделён: вместе они больше одного
  ревью. До него набор удаляется только через API.
- Проба (T137) последняя: ей нужен весь путь.

#### T146. Удаление своего набора: интерфейс

**Цель.** Ученик удаляет свой набор из gradus, зная, какие курсы на нём идут и что останется.

**Сделать.** Меню «…» на плитке и на странице своего набора, диалог перед удалением, вид, когда Docker не
ответил, и открытые страницы после удаления. Сервер готов (T136); у вшитого набора меню нет.

**API.** `GET /api/kits/{id}/deletion` — `{"courses": [{"id", "name"}], "docker", "building", "kept"}`: все курсы на
наборе, изменённые последними первыми; `docker` ложно, если набор, насколько gradus знает, не подтверждали и в Docker его нет;
`building` — сейчас собирается; `kept` — есть файлы в `kits/.kept/`. 404 — набора нет. `DELETE /api/kits/{id}`
без тела: 204; 200 `{"left": {"images": [], "volume", "error", "silent"}}` — набор удалён, а в Docker могло остаться
названное; 404 — уже удалён, для диалога это успех, как у курса; остальное — неудача. Ответ приходит, когда
всё кончено: это до минуты, поэтому на кнопке нужно ожидание. Повтор `DELETE` после `left` доделывает
уборку. Id в адресе кодировать: в нём бывает `\`.

**Решено агентом (2026-12-22)**, при планировании T136, по картинкам обеих тем, которых больше нет.

- **Меню — `CourseMenu`, разделённый на общую часть и слова.** Кнопка 44 px, меню 248 px с одним пунктом
  «Удалить» цвета опасного действия, диалог 520 px, как у курса (`web/src/course-menu.css`).
- **На плитке** кнопка стоит в правом верхнем углу картинки, 8 px от краёв, рядом со ссылкой, а не внутри неё:
  плитка — ссылка целиком. Знак «Пользовательский» остаётся слева. Меню открывается под кнопкой, у её правого края,
  и плитка не обрезает его. **На странице** кнопка — у правого края строки имени, меню под ней.
- **Меню есть у каждого своего набора**: ждущего, не читаемого, с упавшей сборкой.
- **Диалог**: заголовок, абзацы ниже по порядку, лишние не показаны; имена курсов — строки на `--hover` со
  скруглением 10 px, каждое в одну строку с многоточием; «и ещё N курсов» под ними, без фона. Кнопки справа:
  контурная «Отмена» и залитая цветом опасности «Удалить».
- **Курсов названо пять**, остальные числом: список из десятков имён не читают.
- **Имя набора** — то, что на плитке; у не читаемого — имя папки. Пути — моноширинным шрифтом.
- **Неудача** — строка цвета ошибки над кнопками, диалог остаётся, «Удалить» можно нажать снова.
- **Docker не ответил** — тот же диалог с другим заголовком, имена в блоке кода на `--page`, моноширинным, с
  переносом. Кнопки обе контурные: «Закрыть» и «Попробовать ещё раз». Экран уходит с набора и отсюда, когда диалог
  закрыт. `silent` истинно, когда Docker не ответил, и имя образа тогда кончается на `*`; иначе он отказал,
  имена точные, и слова другие.
- **Места на диске слова не обещают**: слои держит кэш сборки Docker по своим правилам. **И новой цели от тьютора
  сами собой не обещают**: удаление модель не зовёт, она ответит на следующее сообщение.
- **Карточка набора в чате** (находка при планировании): сегодня после удаления она говорит «подтверждён» и ведёт на
  страницу, которой нет. Становится «Набора больше нет», без ссылки и действий. Её слова о сборке и примере тоже
  уходят.
- **Возврат прежней версии и удаление не идут вместе**: пока одно в пути, другого не нажать
  (`web/src/KitFailure.tsx` на странице набора).

**Слова.**

| Где | По-русски | По-английски |
|---|---|---|
| Кнопка меню, для чтения с экрана | Действия с набором «Elixir» | Actions with the kit “Elixir” |
| Пункт, кнопка | Удалить | Delete |
| Заголовок | Удалить набор? | Delete the kit? |
| Всегда | Набор «Elixir» будет стёрт целиком: папка `kits/elixir` со всеми файлами, а в Docker — образ и кэш. Вернуть его нельзя. | The kit “Elixir” will be erased whole: the folder `kits/elixir` with all its files and, in Docker, its image and cache. It cannot be brought back. |
| То же, `docker` ложно | Набор «Elixir» будет стёрт целиком: папка `kits/elixir` со всеми файлами. Вернуть его нельзя. | The kit “Elixir” will be erased whole: the folder `kits/elixir` with all its files. It cannot be brought back. |
| `kept` | Вместе с ним уйдут файлы, которые gradus сохранил в `kits/.kept/elixir`: вы их не подтверждали. | The files gradus kept in `kits/.kept/elixir` go with it: you never confirmed them. |
| `building` | Сейчас собирается его образ, сборка будет прервана. | Its image is being built now: the build will be interrupted. |
| Над курсами | На нём идут курсы: | Courses on this kit: |
| Больше пяти | и ещё 1 курс / 2 курса / 7 курсов | and 1 more course / 7 more courses |
| Под курсами | Сами курсы останутся: разговоры, маршруты и код уроков целы. Но IDE в них закроется, а тьютор не сможет запускать команды, пока вы не согласуете с ним в чате цель с другим набором. | The courses themselves stay: their conversations, routes and code of the lessons are safe. But their IDE will close, and the tutor cannot run commands until you agree with it in the chat on a goal with another kit. |
| Кнопки | Отмена · Удаляем… | Cancel · Deleting… |
| Неудача | Не удалось удалить набор. Попробуйте ещё раз. | Could not delete the kit. Try again. |
| Заголовок после | Набор удалён | The kit is deleted |
| Docker не ответил | Папка набора стёрта. Но Docker не ответил, поэтому в нём могли остаться образ и кэш набора: | The kit’s folder is erased. But Docker did not answer, so the kit’s image and cache may still be in it: |
| Docker отказал | Папка набора стёрта. Но Docker убрал не всё, в нём осталось: | The kit’s folder is erased. But Docker did not remove everything, and this is still in it: |
| Под именами | gradus уберёт их сам при следующем запуске, если Docker ответит. | gradus will remove them itself at its next start, if Docker answers. |
| Под именами, отказ | gradus попробует ещё раз при следующем запуске. | gradus will try again at its next start. |
| Кнопки | Закрыть · Попробовать ещё раз | Close · Try again |
| Карточка в чате | Набора больше нет | The kit is gone |

**Открытые страницы.** «Наборы» спрашивают список заново; если после удаления своих не осталось, выбранная кнопка
«Пользовательские» не должна оставить пустой экран. Страница набора уходит в «Наборы»; открытая в другом окне
говорит, что набора нет, когда на неё вернулись. Урок узнаёт из потока курса (`no-kit`, `gone`), карточка IDE
для него есть. Карточка в чате спрашивает набор заново, когда поток курса говорит о другом его состоянии
(`useEnvironment` в `web/src/environment.ts`, `web/src/courseIDE.ts`): удаление этот поток будит. Карточка цели назовёт
набор его папкой, когда наборы прочтут снова.

**Макет и сверка.** На досках `KitsOwn`, `KitOwn`, `KitOwnFailed` — кнопка меню; карточка «Набора больше нет» —
ещё один вид на листе `ChatKit`. Диалог — новая доска, если сверка умеет открыть его сама; у курса доски диалога
нет. Доска без `class Component` не откроется. Сценарии — в `tools/screens/screens.mjs` и `ownkit.mjs`: `keeps` держит
образ прежней версии, `putNewVersion` кладёт новую; `docker` сверки должен отвечать на `volume rm`, `image rm` и
`stop`. Снимок не обновлять ради зелёного.

**Как проверить.** Тесты в браузере: нет курсов, один, пять, шесть, двенадцать; числа 1, 2, 5, 11, 21; длинное
имя; `docker` ложно; `kept`; `building`; 404; неудача и повтор; `left` обоих видов и повтор; Esc, нажатие мимо и
фокус; двойное нажатие — один запрос; вшитый набор без меню; не читаемый набор; обе темы и оба языка. Руками на
живом gradus с настоящим Docker, на копии своего набора: с плитки и со страницы, во время сборки, при открытом
уроке и чате, с Docker, который не отвечает (своя программа `docker` раньше в `PATH`, а не остановка
демона). Записать в запись 45, что меню и диалог построены, и поправить DESIGN.md, AGENTS.md, README макета.

**Разделы.** Записи 37 и 45 («Settled in the task of the deletion»); `web/src/`: `CourseMenu.tsx`, `Kits.tsx`,
`OwnKit.tsx`, `KitFailure.tsx`, `ChatKit.tsx`, `Chat.tsx`, `api.ts`, `text/`; `internal/server/deletekit.go`.

#### T137. Проба: свои наборы на настоящей модели

**Цель.** Путь работает на настоящей модели, а промпт держится на
наблюдениях.

**Сделать.** Пройти через HTTP API живого gradus: язык без набора (Haskell);
предмет не о языке программирования; папка набора, положенная руками; сборка,
которая упала и отдана тьютору; удаление. На новых наборах — цель и первый
урок с проверкой. Записать, сколько вызовов, токенов и сборок стоил набор.
Поправить промпт и мелкие ошибки.

**Из T145.** Экраны починки пройдены с моделью-сценарием; настоящая ошибок ещё не чинила. Проверить: читает
ли она конец вывода и правит ли набор одним вызовом, отвечает ли словами до карточки, и что пишет, если
виноват не набор, а сеть. Ошибку отдают `POST /api/courses/{id}/kit/failure`, прежнюю версию возвращает
`POST /api/kits/{id}/previous`; возврат предлагают, только пока новая версия не собралась ни разу. Готового
случая ошибки модели нет: пример набора Prolog не прошёл потому, что его намеренно испортили, чтобы посмотреть на
отказ, а в том виде, в каком его написала модель, он проходил. Ошибку для пробы надо найти или сделать.

**Как проверить.** Владелец видит скрины каждого шага и урока и обновлённый
стенд. Правки больше одного ревью — новая задача.

**Разделы.** Запись 45; строки долга о пробах D7, D10, D11.
