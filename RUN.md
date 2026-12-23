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
was not done. The next free one: of a task — **T168**, raised here by whoever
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

## Current epic — E12. Долг

**Результат.** В `run/DEBT.md` нет строк, накопленных до этого эпика. Каждая
закрыта кодом, пробой или решением владельца, записанным в DECISIONS.md. Новую
строку задача добавляет, только если сама что-то отложила.

**Ветка.** `e12-debt`, от `main` после слияния PR #28. Первый коммит — этот
план, дальше по коммиту на задачу.

**Основа.** [AGENTS.md](AGENTS.md) и документы, которые он называет; строки
[run/DEBT.md](run/DEBT.md), названные в задачах. DECISIONS.md: записи 24, 27,
30, 32, 33, 35, 38, 39, 41, 44, 45. Задача удаляет свою строку долга и правит
места документов, которые на неё ссылаются.

**Не входит.** Открытые PR Dependabot; вопросы DESIGN.md, «Open questions»;
новые наборы.

**Риски.**

- Правка файлов в `image/` набора меняет хеш образа, и его придётся собирать
  заново: Lean — 16 ГБ, Rattle без кэша — больше двух часов. Где можно, задача
  обходится без правки `image/`.
- Токен сессии (T160, T161) затрагивает всё, что ходит на порт gradus:
  интерфейс, `gradus mcp`, IDE, сравнение экранов, стенд.
- Пробы зависят от модели: если замечание не повторилось, это не доказывает, что
  его больше нет.

**Решено владельцем (2026-12-23).**

- **Доступ есть только к API Anthropic**: владелец запускает gradus со своим
  ключом. Ключа OpenAI или OpenRouter, подписки ChatGPT и Mac нет.
- **То, что закрыть нельзя, принимается как риск**: записывается в DECISIONS.md,
  и строка удаляется. Отклонено: оставить в долге; держать эпик открытым.
- **Формулы рисует Temml** — разрешённая новая зависимость. Отклонён KaTeX: к
  нему нужны стили и шрифты в бинарнике.
- **Расширения gradus в образе не будет**: решение записи 35 остаётся, D22
  закрывается.

| Статус | ID | Задача | Кто | План | Зависит от |
|---|---|---|---|---|---|
| [ ] | T147 | Принятые риски | агент, читаю я | — | — |
| [ ] | T148 | Проверки: NOTICE, версии шагов, хосты моделей | агент | — | — |
| [ ] | T149 | Два gradus на одном журнале | агент | да | — |
| [ ] | T150 | Порядок инструментов и прерванный вызов | агент | да | — |
| [ ] | T151 | Маршрут читает журнал один раз | агент | — | T150 |
| [ ] | T152 | `read_file` по частям, `write_file` не затирает правки | агент | да | — |
| [ ] | T153 | Предел ходов вызова | агент | да | T152 |
| [ ] | T154 | Команда, которая только читает | агент | да | — |
| [ ] | T155 | Пределы контейнера действуют на деле | агент | да | — |
| [ ] | T156 | Профиль seccomp: версия и Docker из snap | агент | да | T155 |
| [ ] | T157 | Образы наборов, которых больше нет | агент | да | — |
| [ ] | T158 | Настройки папки, которые запускают программу | агент | да | — |
| [ ] | T159 | Podman | агент | да | T155, T156 |
| [ ] | T160 | Токен сессии: страницы и API | агент | да | — |
| [ ] | T161 | Токен сессии: IDE курса | агент | да | T160 |
| [ ] | T162 | Формулы в чате и в теории | агент | да | — |
| [ ] | T163 | Подсветка Lean и мелочи своих наборов | агент | — | — |
| [ ] | T164 | Места ожидания в сравнении экранов | агент | да | T162, T163 |
| [ ] | T165 | Проба: API Anthropic | я + агент | — | T152, T153 |
| [ ] | T166 | Проба: локальная модель через OpenAI-совместимый API | агент | — | T152, T153 |
| [ ] | T167 | Проба: слова тьютора на Claude Code | агент | да | T147–T166 |

**Почему такой порядок.**

- T147 первой: она убирает из долга то, что кода не требует.
- Целостность журнала (T149, T150) — до чтения за один проход (T151): оно
  опирается на порядок записей.
- Инструменты и предел ходов (T152, T153) — до всех проб: пробы должны видеть
  итоговые инструменты.
- Podman (T159) — после пределов и профиля: их проверки там и покажут отличия от
  Docker.
- Токен (T160, T161) — отдельной парой после контейнера: он меняет каждый
  запрос.
- Интерфейс (T162, T163) — до сравнения экранов (T164).
- T167 последней: она смотрит на всё сразу и закрывает строки о поведении
  модели.

#### T147. Принятые риски

**Цель.** Записать как принятое то, что в этом эпике проверить или исправить
нельзя.

**Сделать.** В записях DECISIONS.md, где вопрос живёт, — короткий абзац «Принято
владельцем, 2026-12-23»: в чём риск и какое событие его вернёт.

- D3 — запись 27 и PROVIDERS.md: до передачи gradus другим читаются условия
  Anthropic и OpenAI того дня.
- D6 — запись 27: адаптер Codex на подписке ChatGPT не проверен; перечислить,
  что именно не видели.
- D8, часть про OpenAI и OpenRouter — запись 27. В строке остаётся локальная
  модель, до T166.
- D17, часть про macOS и Windows — запись 35. В строке остаётся Podman, до T159.
- D22 — запись 35: папка не ссылка; ссылку на строку долга убрать.
- D24 — запись 24: `webrtc 'block'` уже стоит в политике и заработает сам, когда
  Chromium его узнает; скрипт до тех пор остаётся.

Удалить строки D3, D6, D22, D24, сузить D8 и D17.

**Как проверить.** `grep -n 'DEBT\|D[0-9]' docs/DECISIONS.md` не находит ссылок
на удалённые строки.

**Разделы.** D3, D6, D8, D17, D22, D24; записи 24, 27, 35; PROVIDERS.md,
«Anthropic's terms».

#### T148. Проверки: NOTICE, версии шагов, хосты моделей

**Цель.** Закрыть три строки, где проверка пропускает ошибку.

**Сделать.**

- D2, `tools/licenses/`: необязательный пакет другой платформы не роняет `just
  notice` и `ci-web-licenses`, а NOTICE одинаков на amd64 и arm64. Предлагаемый
  путь: NOTICE называет все такие пакеты из lock-файла, а текст неустановленного
  берётся из `tools/licenses/texts/`; нет текста — понятная ошибка. Сегодня
  таких пакетов в бинарнике нет, поэтому проверка на поддельном lock-файле.
- D28, тест `kits`: версия в каждой метке `# step:` равна версии из `ARG` её
  шага, для каждого набора. Учесть сокращения: `4:14.2.0-1` → `14.2.0`, коммит
  Rattle → первые семь знаков, версия code-server — из `FROM`.
- D33: на раннере GitHub (другой регион) узнать, на какие хосты Hugging Face
  перенаправляет обе модели набора LLM, и дополнить `hosts` в
  `kits/llm/kit.yaml`. Временный workflow в ветку эпика не попадает.

**Не делать.** Не править метки в `image/` без расхождения версий: это
пересборка образа.

**Как проверить.** Тест D28 краснеет, если поменять версию в `ARG`. Тесты
`tools/licenses`.

**Разделы.** D2, D28, D33; записи 20, 24, 41.

#### T149. Два gradus на одном журнале

**Цель.** Два процесса на одной папке курсов не дают двум записям журнала один
`seq`.

**Почему.** `journal.Journal` помнит номер последней записи в памяти, а записи
35 и 45 допускают второй gradus того же пользователя.

**Решить при планировании.** Замок на курс, который держит процесс, — второй
gradus говорит, что курс открыт в другом; или замок на время одной записи с
перечитыванием выросшего файла. Рекомендация — первое: перечитывание спасает
номера, но два вызова модели в одном курсе всё равно перемешаются. Что делать на
Windows, где `disk.LockFolder` ничего не запирает.

**Сделать.** Выбранное, на `disk.LockFolder` (`internal/disk`), в
`internal/course` и `internal/journal`. Чтение журнала замка не требует.
Удаление курса считается с замком.

**Как проверить.** Тест с двумя хранилищами на одной папке и тест с двумя
процессами: сначала падают, потом проходят. На живом gradus — второй экземпляр
на другом порту.

**Разделы.** D4; записи 28, 30, 35, 37, 45.

#### T150. Порядок инструментов и прерванный вызов

**Цель.** Во время вызова открыт тот же урок, что и в проекции журнала, а
несостоявшееся удаление курса не оставляет вызов без конца.

**Сделать.**

- D14, `internal/lesson`, `internal/toolserver`: два `start_lesson` или два
  `give_verdict` одного хода действуют в порядке вызовов. Сначала тест, который
  это воспроизводит.
- D23, `internal/tutor/delete.go`: если контейнер не удалился и курс вернулся,
  записать конец прерванного вызова — уже сказанные слова и `call.ended` со
  своим исходом — и показать ученику, что ответ прерван.

**Решить при планировании.** Для D14: выполнять инструменты одного хода по
очереди в сервере MCP gradus или сделать порядок частью состояния урока.
Рекомендация — по очереди: так на всех провайдерах одно правило.

**Как проверить.** Тесты с детектором гонок; удаление с поддельным `docker`,
который отказывает во время вызова.

**Разделы.** D14, D23; записи 27, 29, 32, 37.

#### T151. Маршрут читает журнал один раз

**Цель.** `GET /api/courses/{id}/route` не перечитывает журнал на каждое
предложение финиша.

**Сделать.** Дать `internal/route` и `internal/lesson` чтение запись за записью
со снимком в нужной точке и перевести на него `finish.Upto` и `routeOf`
(`internal/server/route.go`). `Read` остаётся тем же чтением до конца.
Комментарий про долг в `route.go` убрать.

**Как проверить.** Итог совпадает с прежним на журналах тестов в каждой точке.
Замер на длинном курсе записи 33 с 20 предложениями: было 150 мс, должно почти
не зависеть от их числа.

**Разделы.** D15; записи 32, 33, 34.

#### T152. `read_file` по частям, `write_file` не затирает правки

**Цель.** Тьютор видит длинный файл целиком, а правки ученика не теряются, пока
тьютор пишет.

**Сделать.**

- D39: `read_file` отдаёт части в пределах, которые движки не режут, как
  `read_kit` (34 КБ, запись 45), и говорит, сколько осталось. Вывод `run` (16
  КиБ) сверить с теми же пределами.
- D25: `read_file` даёт хеш файла, `write_file` принимает его и отказывает, если
  файл с тех пор изменился. Отказ говорит модели прочитать файл заново.
- Описания инструментов и факт в `teacher/route.md`.

**Решить при планировании.** Обязателен ли хеш для существующего файла, который
тьютор в этом вызове не читал; как хеш передаётся для файла, прочитанного по
частям.

**Как проверить.** Тесты `internal/workspace`. На живом курсе: файл в 60 КБ
читается до конца; правка ученика между чтением и записью остаётся на месте.

**Разделы.** D25, D39; записи 27, 31, 38, 45.

#### T153. Предел ходов вызова

**Цель.** Обычный урок открывается с запасом до предела.

**Почему.** Проба 2026-12-22: четыре урока из шести заняли все 8 вызовов
инструментов.

**Решить при планировании.** Новое число — рекомендация 12 — и хватает ли ему 5
минут. Альтернатива — `write_file` с несколькими файлами за вызов, как
`write_kit`.

**Сделать.** Один предел на все провайдеры: `DefaultMaxTurns` (`claudecode`),
`DefaultMaxCalls` (`codex`), `MaxTurns` (`api`). Числа в `teacher/route.md` и
`teacher/kit.md`. Поправка к записи 27.

**Как проверить.** Тесты пределов каждого адаптера; два урока на живой модели,
число вызовов — по журналу.

**Разделы.** D11; записи 27, 32, 45.

#### T154. Команда, которая только читает

**Цель.** Вердикт, который опирается на `excalidraw-outline`, не показывается
как «проверено запуском».

**Сделать.** Признак команды в `teacher.yaml`, по которому запуск не даёт
`executed` (`internal/lesson/verdict.go`). Поставить его набору System Design,
учесть в `prompt.md` набора, в `internal/draft/contract.md`, на странице набора
и на карточке подтверждения. Старые журналы читаются как прежде.

**Решить при планировании.** Имя поля; что с вердиктом, который называет и
читающую команду, и проверяющую.

**Как проверить.** Тесты `kits`, `internal/lesson`, экраны набора. `image/` не
меняется, образ не пересобирается.

**Разделы.** D29; записи 32, 41, 45.

#### T155. Пределы контейнера действуют на деле

**Цель.** gradus знает, если Docker молча отбросил предел памяти, swap или
процессов.

**Сделать.** Перед стартом спросить `docker info` о поддержке пределов
(`MemoryLimit`, `SwapLimit`, `PidsLimit`) рядом с уже существующим запросом
памяти в `internal/container` либо прочитать их после старта из `docker
inspect`. Выяснить на rootless Docker и cgroup без делегирования, что из этого
говорит правду.

**Решить при планировании.** Отказать в старте или запустить и сказать об этом
на карточке IDE. Рекомендация — отказ без пределов процессов и памяти,
предупреждение без предела swap. Новое состояние карточки сначала рисуется в
макете.

**Как проверить.** Тесты с поддельным `docker` на каждый случай; проба на
rootless Docker в dev-контейнере.

**Разделы.** D35; запись 44.

#### T156. Профиль seccomp: версия и Docker из snap

**Цель.** Видно, когда профиль Docker обновился, а ученик с Docker из snap
знает, что делать.

**Сделать.**

- D36: рецепт `just`, который сравнивает
  `internal/container/seccomp/default.json` с профилем в
  `github.com/moby/profiles` и называет разницу; порядок подъёма — в записи 44.
  Сейчас поднять коммит, если есть новый. Что профиль gradus не следует за
  Docker ученика, записать как принятое.
- D37: проверить на Docker из snap или на его ограничениях, видит ли он профиль,
  если gradus запущен с `TMPDIR` в видимой папке домашнего каталога. Если да —
  сказать это на карточке упавшего контейнера вместо одной причины.

**Не делать.** Не возвращать отклонённое записью 44: профиль в папке курсов или
в папке данных программ, профиль через `/dev/stdin`.

**Как проверить.** Рецепт — на нарочно изменённом файле. Слова карточки — тест
`internal/container` на обоих языках.

**Разделы.** D36, D37; записи 30, 44.

#### T157. Образы наборов, которых больше нет

**Цель.** Образы и том кэша набора, которого gradus больше не знает, не остаются
на диске незаметно.

**Решить при планировании.** Когда убирать — при старте или после любой удачной
сборки. Как не удалить чужое: другой gradus того же пользователя, старее или
новее, может знать этот набор, а у своих наборов в имени стоит хеш папки курсов.
Рекомендация — вшитые наборы убирать после удачной сборки, а о своих, чья папка
пропала или переехала, только сказать в журнале gradus с готовой командой.

**Сделать.** На основе `internal/image/prune.go` и `delete.go`: только метка
gradus и uid ученика, образ с контейнером остаётся, всё пишется в журнал gradus.

**Как проверить.** Тесты с поддельным `docker` и тест с настоящим на наборе
`internal/kittest`. На стенде сначала посмотреть список того, что было бы
удалено.

**Разделы.** D27; записи 41, 45.

#### T158. Настройки папки, которые запускают программу

**Цель.** Известно, какие настройки `.vscode/` в `workspace/` сами запускают
программу в IDE, и такие отключены.

**Сделать.** На образе Go и ещё одном наборе с языковым сервером проверить:
оболочку терминала и её аргументы, пути инструментов расширений
(`go.alternateTools`), `launch.json`, `tasks.json`, рекомендации расширений. Для
каждой — запускается ли сама, при открытии папки, или после действия ученика.
Запускающиеся сами закрыть: Workspace Trust, настройки уровня машины или запрет
в code-server.

**Решить при планировании.** Где закрывать. Настройки, которые gradus пишет в
работающий контейнер (`internal/image/ide.go`), пересборки не требуют, но
настройки папки сильнее пользовательских. Правка `image/` — это пересборка
каждого набора с code-server.

**Как проверить.** Тест с Docker: папка с такими настройками открыта, программа
не запустилась. Итог — таблица в записи 35.

**Разделы.** D19; записи 35, 41, 45.

#### T159. Podman

**Цель.** Известно, идёт ли урок на Podman, и gradus говорит об этом прямо.

**Сделать.** Повторить пробу записи 35 на Podman в Linux, rootless и rootful,
через его команду, совместимую с `docker`: сборка образа, старт с флагами
gradus, профиль seccomp, пределы, мост IDE через `docker exec`, владелец файлов
`workspace/`, том кэша, удаление. Мелкие расхождения исправить в
`internal/docker` и `internal/container`.

**Решить при планировании.** Поддерживать Podman или нет — по итогам пробы,
решает владелец. Если нет — gradus узнаёт его и говорит на карточке IDE.

**Как проверить.** Урок набора Go на Podman от старта до «Проверить» или
понятный отказ. Итог — в записи 35 и в DESIGN.md, «Out of scope for now».

**Разделы.** D17; записи 35, 44; DESIGN.md, «Out of scope for now».

#### T160. Токен сессии: страницы и API

**Цель.** Другой пользователь той же машины не может обратиться к страницам и
API gradus.

**Сделать.** gradus при старте создаёт случайный токен и печатает адрес с ним.
Первый заход меняет токен на cookie (`HttpOnly`, `SameSite=Strict`) и убирает
его из адреса; без cookie — страница, которая говорит открыть адрес из
терминала. `gradus mcp` получает токен для `/api/courses/{id}/run` через
окружение, не через аргумент, который видят все процессы. Проверки `Host` и
`Origin` остаются. Перевести на токен сравнение экранов, пробы и тесты.

**Решить при планировании.** Живёт ли токен между запусками — рекомендация: да,
в файле `0600`, иначе каждая перезагрузка стенда рвёт открытые вкладки; как не
потерять открытые страницы курса; как передать токен движку, не показав его
модели.

**Не делать.** Учётных записей и входа: это токен машины (запись 8).

**Как проверить.** Тест на каждый маршрут: без токена — отказ. На живом gradus —
`curl` от другого пользователя.

**Разделы.** D16; записи 8, 27, 35, 45; DESIGN.md, «Architecture».

#### T161. Токен сессии: IDE курса

**Цель.** Терминал ученика в IDE закрыт так же, как страницы gradus.

**Сделать.** У IDE свой адрес, `{id}.localhost`, и cookie gradus туда не
попадает. Страница урока получает одноразовый пропуск для IDE своего курса, мост
(`internal/server/ide.go`, `ideorigin.go`) меняет его на cookie этого адреса и
проверяет его на каждом запросе и WebSocket. Программа внутри IDE не узнаёт
токен gradus и не открывает им чужой курс.

**Решить при планировании.** Как cookie живёт в iframe в Chromium и Firefox; что
видит страница, если пропуск устарел.

**Как проверить.** Тесты моста; урок в браузере на стенде: IDE, терминал,
предпросмотр Markdown, показ файла по ссылке, перезагрузка страницы. После этого
D16 удаляется.

**Разделы.** D16; записи 35, 45.

#### T162. Формулы в чате и в теории

**Цель.** `$…$` и `$$…$$` в словах тьютора рисуются формулами.

**Сделать.** Temml точной версии (зависимость разрешена владельцем). Разбор
формул — в Markdown чата и теории, но не в коде и не там, где `$` — деньги или
переменная оболочки. Грузится отдельной частью, когда формула появилась, как
подсветка кода. Ошибка в LaTeX показывает исходный текст. Вставка — элементами,
без готовой строки HTML. Лицензия и `just notice`. Факты в `kits/math/prompt.md`
и `kits/llm/prompt.md`, поправка к записи 24.

**Решить при планировании.** Нужен ли шрифт в бинарнике или хватает системного;
как формула ведёт себя, пока текст ещё приходит; ширина длинной формулы в чате.

**Как проверить.** Тесты в браузере на строках с `$` в тексте, коде и формулах;
скрины чата и теории в обеих темах; сравнение экранов не изменилось.

**Разделы.** D32; записи 24, 41.

#### T163. Подсветка Lean и мелочи своих наборов

**Цель.** Код Lean в чате подсвечен, а два мелких замечания к своим наборам
исправлены.

**Сделать.**

- D30, `web/src/highlight.ts`: определение языка Lean средствами самой
  библиотеки (`defineLanguage`), в той же отложенной загрузке. Запись 24
  говорит, что gradus не держит списка языков; поправка: одно определение для
  языка, которого у библиотеки нет, пока она его не добавит.
- D41, `web/src/Kits.tsx`: кнопка меню не лежит на картинке плитки.
- D41, `kits`: ошибка `kit.yaml` говорится словами набора, без имён типов Go, с
  номером строки, на обоих языках.

**Как проверить.** Тесты в браузере; скрин блока Lean с комментарием, строкой,
тактикой и символами Unicode; плитка с широкой картинкой на доске «Свои наборы».

**Разделы.** D30, D41; записи 24, 36, 41, 45.

#### T164. Места ожидания в сравнении экранов

**Цель.** Изменение разметки вокруг мест ожидания видно в сравнении с макетом.

**Сделать.** `tools/screens/`: тьютор сравнения задерживает вызов в нужной точке
и отпускает его по команде. Снять места доски `Waiting.dc.html` и заготовку
карточки набора с `ChatKit.dc.html`; каждое — кусок экрана с выключенным
движением.

**Решить при планировании.** Как сопоставить куски доски с кусками экрана;
сколько это добавит к `just check`.

**Как проверить.** Нарочно сдвинутый отступ в месте ожидания даёт расхождение;
три прогона подряд одинаковы.

**Разделы.** D26; записи 26, 39, 45.

#### T165. Проба: API Anthropic

**Цель.** Проверить на настоящем API кэш между вызовами и набор, написанный
через API.

**Мой шаг.** Запустить gradus с `-provider anthropic` и ключом в
`GRADUS_API_KEY`, назвать порт. Проба тратит деньги с ключа.

**Сделать.** Через HTTP API gradus:

- D9: длинный курс, два коротких сообщения подряд в чате урока. По `usage` в
  журнале второй вызов читает ходы до урока из кэша.
- D40: курс, под который нет набора, до карточки набора. Обрывается ли ответ на
  16 000 токенов (`MaxTokens` в `internal/provider/anthropic`); если да —
  поднять предел и повторить.

Скрины и числа — во временной папке, путь в отчёте.

**Как проверить.** Числа `usage` обоих вызовов и итог набора записаны в записях
33 и 45; строки D9 и D40 удалены.

**Разделы.** D9, D40; записи 27, 33, 42, 45.

#### T166. Проба: локальная модель через OpenAI-совместимый API

**Цель.** Адаптер `internal/provider/openai` проверен на настоящей модели.

**Сделать.** Поднять локальный сервер (llama.cpp или Ollama) с моделью, которая
умеет вызывать инструменты и помещается в 93 ГБ памяти без видеокарты. Провести
курс от запроса до подтверждённой цели, если выйдет — до первого урока.
Исправить, что найдётся в адаптере: шаблон чата, номера вызовов, пустой текст.
Слабость самой модели — не ошибка адаптера.

**Риски.** На процессоре вызов может не уложиться в 5 минут: тогда модель
меньше, а не другой предел.

**Как проверить.** Журнал курса с подтверждённой целью; на каждую найденную
ошибку — тест. Модель, сервер и версии — в записи 27; строка D8 удалена.

**Разделы.** D8; запись 27; PROVIDERS.md, «Local models».

#### T167. Проба: слова тьютора на Claude Code

**Цель.** Закрыть строки о поведении модели: лишняя строка под карточкой, ход,
повторённый дважды, чужой язык, библиотеки вне контейнера.

**Сделать.** На текущих Claude Code и модели — три новых курса на разных наборах
и один длинный, у которого начало уже с повторами. Посчитать: тексты под
карточками и что в них, повторы хода, тексты не на языке ученика, цели с
библиотеками вне контейнера, порядок слов и карточки финиша. Проверить заодно
T152–T154, T160–T163 на живом курсе.

**Решить при планировании.** Что менять по D7. Запретов в промпте не добавлять:
запись 38, и прежние запреты делали хуже. Варианты — факт в результате
инструмента; порядок слов и карточки на экране; принять как есть. Решает
владелец по числам.

**Как проверить.** Числа — в записи 38, решение по D7, D10 и D21 записано,
строки удалены. В `run/DEBT.md` не осталось строк D2–D41. Скрины каждого урока —
во временной папке, путь в отчёте.

**Разделы.** D7, D10, D21; записи 27, 29, 34, 38, 41.
