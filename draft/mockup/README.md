# The interface mockup

A mockup of the learner's interface, agreed by the owner on 2026-12-06: from
the list of courses and the creation of a course to a lesson in the IDE. It is
the look and the flow of the screens. What a screen sends, stores and runs is
for the documents to say.

This README is the brief for the work that follows the mockup. It covers:

- the files, how to read them and how to open them in a browser;
- the flow and each screen, with its words as they are drawn;
- what the owner decided while the mockup was drawn;
- where the documents differ from it;
- what is open.

**Where the mockup and the documents differ, nothing is built from either.**
The mockup is the later word of the owner, and
[docs/DECISIONS.md](../../docs/DECISIONS.md) and
[docs/DESIGN.md](../../docs/DESIGN.md) are what a task is held to. A task that
meets one of the differences below stops and asks ([RUN.md](../../RUN.md),
rule 3) until a change of the two documents takes the difference in.

The topics, the tutor's words, the task and the code on the screens are an
example of what a model might choose for one learner. They are not pedagogy
to build into code ([AGENTS.md](../../AGENTS.md), "Do not hard-code
pedagogy").

## The files

The sources of the claude.ai Design canvas
[gradus — макет интерфейса](https://claude.ai/artifact/3k4sTe8Tnks9zBW3FxWhCy),
its 20th version, `1796595870-0886`, as published on 2026-12-06. The canvas is
private to the owner. The interface text is in Russian: gradus is in English
with no language chosen and in Russian once the learner chooses it
(DECISIONS.md, entry 24), and the boards draw it in Russian, the comparison of
the screens running its gradus in Russian; the English words have no board,
the owner reads them in the review. The data is synthetic:
the courses, the learner's answers, the lesson and its code are made up.

| File | Its board on the canvas | What it draws |
|---|---|---|
| `Courses.dc.html` | 2 · Мои курсы (пусто) и диалог нового курса | «Мои курсы» with no course yet, and the dialog «Новый курс» open over it |
| `CourseList.dc.html` | Мои курсы: список созданных | «Мои курсы» with three courses, one pinned, its menu open |
| `Main.dc.html` | 3 · Чат курса: уточнение деталей | the chat of a course just created, with the tutor's two widgets |
| `CourseHome.dc.html` | 4 · Страница курса: граф и «Продолжить урок» | the page of a course: the lesson to continue and the graph of topics |
| `Course.dc.html` | 5 · Урок: IDE и чат | a lesson: the IDE and the chat with the tutor |
| `Lesson.dc.html` | 5a · Урок с IDE | the lesson with the IDE: code-server's workbench in the whole main area, and the chat; its menu shows the lesson's text and the tutor's page there too |
| `LessonNoDocker.dc.html` | 5b · Урок: нет Docker | the lesson with no Docker, or with its daemon not answering, in the IDE's place |
| `LessonNoAccess.dc.html` | 5c · Урок: нет доступа к Docker | the lesson with Docker the learner may not reach: not in its group |
| `LessonNoImage.dc.html` | 5d · Урок: среда не собрана | the lesson with the course's environment not built: what it is, and «Собрать среду» |
| `LessonBuilding.dc.html` | 5e · Урок: среда собирается | the environment building: its step and the build's output |
| `LessonBuildFailed.dc.html` | 5f · Урок: сборка не удалась | the build failed: the tail of its output and «Собрать снова» |
| `LessonStarting.dc.html` | 5g · Урок: IDE запускается | the course's container starting |
| `LessonFallen.dc.html` | 5h · Урок: IDE остановилась | the course's container fallen, and «Перезапустить» |
| `LessonKitWaits.dc.html` | 5i · Урок: набор ждёт подтверждения | the lesson of a course whose kit, one of the learner's own, waits to be confirmed, in the IDE's place, and «Открыть набор» |
| `LessonKitLives.dc.html` | 5j · Урок: IDE на прежней версии набора | the same while the container of the version confirmed earlier still runs: a strip over the IDE |
| `LessonKitFailed.dc.html` | 5k · Урок: свой набор не собрался | the lesson of a course on a kit of the learner's own whose image did not build, in the IDE's place: «Отдать тьютору», «Собрать снова» and «Вернуть прежнюю версию» |
| `LessonKitFallen.dc.html` | 5l · Урок: контейнер своего набора не запускается | the same with the container of the kit ending as it starts: «Отдать тьютору» and «Перезапустить» |
| `LessonNoLimits.dc.html` | 5m · Урок: Docker не ограничивает контейнеры | the lesson with a Docker that cannot limit a container's memory and processes, in the IDE's place, and «Проверить снова» |
| `LessonNoSwapLimit.dc.html` | 5n · Урок: Docker не ограничивает swap | the IDE running on a Docker that cannot limit swap alone: a strip over it |
| `LessonPodman.dc.html` | 5o · Урок: вместо Docker — Podman | the lesson with Podman in Docker's place, on which gradus starts no container, in the IDE's place |
| `Waiting.dc.html` | Ожидание тьютора | the six places where the learner waits for the tutor, each with its own motion: the chat's answer, a lesson prepared, a check in the tasks and in the chat's card, a picture drawn, a course deleted |
| `Kits.dc.html` | Каталог наборов | «Наборы», the page of the kits built into gradus: the filter by their categories and a tile for each kit of `kits/`, which the mockup's runtime gives it, each opening the page of a kit; «Создать набор», which opens the start screen |
| `KitsOwn.dc.html` | Каталог наборов: свои наборы | the same page with three kits of the learner's own among the others: «Elixir», confirmed, whose example did not pass, «Haskell», which waits for them, and a folder gradus cannot read |
| `Kit.dc.html` | Открытый набор: Go | the page of an open kit, «Go»: what it is for, its description, its examples of courses, each with «Начать курс», its environment — the state of the image by the heading, and the kit's description, a diagram of layers with the steps of its image —, what the tutor may run as a synopsis |
| `KitOwn.dc.html` | Свой набор: ждёт подтверждения | the page of a kit of the learner's own that waits for them, «Haskell»: its picture, its mark and what it waits for, and the card they confirm it by — what changed, what the tutor will run, what the build downloads, the container's boundary, every file, each opened in its place —, with «Подтвердить и собрать» |
| `KitOwnFailed.dc.html` | Свой набор: образ не собрался | the page of the same kit once it is confirmed and its image did not build: the lines, «Собрать снова» and «Вернуть прежнюю версию», over what every kit's page has |
| `KitDeletion.dc.html` | Удаление своего набора | not a screen, but the dialog that deletes a kit of the learner's own, in each of its ten states: what goes with the kit, with no course on it, three, many, and of one never confirmed; what goes with it asked for, and not learnt; the deletion under way, and failed; and the kit deleted with Docker silent or refusing |
| `ChatKit.dc.html` | Карточка набора в чате | not a screen, but the card of a kit the tutor wrote, in each of its twenty-one states, at the width of the course's chat and of the lesson's: waiting to be confirmed, its image building or not built, its example run or not and how it ended, a failure of either given to the tutor, the earlier version put back, the kit deleted, replaced by a later card, out of date, and the skeleton in its place while the tutor writes the kit |
| `Settings.dc.html` | Настройки: модель и язык | «Настройки», the settings of gradus: the card of the model, with a tile for each provider, the learner's own Claude Code chosen, and the fields of the model and of the base URL; under it the card of the language, Russian chosen |
| `Start.dc.html` | 1 · Начальный экран | the start screen, the first screen of the application: one field and three ready requests. No screen of the agreed flow leads to it, see "The flow" |
| `FinishChat.dc.html` | 6 · Финиш: предложение в чате | the chat of a course at its finish: a proposal of the finish replaced, the learner not ready, the proposal made again, to confirm |
| `FinishHome.dc.html` | 7 · Страница курса на финише | the page of a course whose finish is confirmed: the route in its states and the card of the finish under the graph |
| `FinishList.dc.html` | Мои курсы: финиш достигнут | «Мои курсы» with the finish reached on one course |
| `canvas.json` | — | the boards, their titles and places on the canvas, and its one note, in Russian |

Each `*.dc.html` is one screen. Its markup is in `<x-dc>`, its styles inline
but for the few rules of the helmet's `<style>`: the colours of links and of
placeholders. Its state and behaviour are in the class `Component` of the
script after it: what a screen draws is the values of its `renderVals`.

The three boards of the finish, `FinishChat.dc.html`, `FinishHome.dc.html`
and `FinishList.dc.html`, were drawn here, after the 20th version, by entry
34 of [docs/DECISIONS.md](../../docs/DECISIONS.md), and `canvas.json` took
their boards: the canvas on claude.ai does not have them. They are made of the
published screens' markup — the rail, the panel, the cards, the graph — and
draw what entry 34 left to the mockup: see "The finish".

The eight boards of the lesson with the IDE, `Lesson.dc.html` and the seven
of its states, were drawn here too, after the 20th version, by entry 35, and
`canvas.json` took their boards, in two rows under «Мои курсы». Each is
`Course.dc.html` — its rail, its top line, its chat and its script — with
the main area drawn anew: code-server's workbench, or a state of the IDE in
its place. Their rail was taken off on 2026-12-13, by the owner's remark
on the lesson, and on the same day, by another remark, they were drawn anew
in three areas: the top line with a menu of icons, the lesson or the IDE in
the main area, and a panel of the tasks and the chat. See "The lesson with
the IDE". On 2026-12-22, by entry 45, two more joined them, of a kit of the
learner's own that waits to be confirmed: "The lesson on a kit gradus may not
use now".

The two boards of the kits were drawn here on 2026-12-13, by entry 36:
`Kits.dc.html`, the published board, redrawn with no button on its tile,
and `Kit.dc.html`, the page of an open kit, a board of its own, which
`canvas.json` took under «Каталог наборов». The new board is made of the
published screens' markup — the rail, the panel, the way back of the
course's page, the cards, the chips. See "«Наборы»". On 2026-12-16, by entry
41, the tile of `Kits.dc.html` became one the runtime repeats for each kit
of `kits/`, and the chip of the image in `Kit.dc.html` moved from Docker's
frame to the heading «Среда». On 2026-12-17, by the owner's word, the tile
lost the kit's name, which its picture already writes, and its line says
what the kit is for in place of the line every kit repeated. On 2026-12-22,
by entry 45, `KitOwn.dc.html`, the page of a kit of the learner's own, joined
them, and then `KitsOwn.dc.html`, «Наборы» with kits of the learner's own;
the same day `Kits.dc.html` took «Создать набор», and `ChatKit.dc.html`, the
card of a kit the tutor wrote, was drawn: not a screen but a sheet of its states,
which `canvas.json` took left of the other boards of the kits. See "The card of a kit in the chat".
It took the actions on a failure the same day, with three boards more:
`KitOwnFailed.dc.html`, `LessonKitFailed.dc.html` and `LessonKitFallen.dc.html`. See
"A kit of the learner's own that failed". And with the deletion the same day a sheet of
the states of its dialog joined them, `KitDeletion.dc.html`, left of the other boards of the
kits, and the menu «…» stands on `KitsOwn.dc.html`, `KitOwn.dc.html` and
`KitOwnFailed.dc.html`. See "The deletion of a kit of the learner's own".

The board of the waiting, `Waiting.dc.html`, was drawn here on 2026-12-15,
by entry 39: not a screen, but the six places where the learner waits for
the tutor, each a piece of the published screens' markup — the chat, the
lesson's area, the panel of the tasks, the card of the lesson, a picture of
the tutor's text, the dialog of the deletion — with its motion in place of
the line of words. `canvas.json` took it beside «Мои курсы», left of the
boards of the lesson. Its motion is in the helmet's `<style>`, by classes:
an animation has no inline style. See "Waiting for the tutor".

The graph of the course's page, in `CourseHome.dc.html` and
`FinishHome.dc.html`, was drawn anew on 2026-12-13, by entry 32: a node a
row with the tracks between them on the left, the legend by the stations
and the finish as a dark card, in the markup the published page gives, its
tracks placed by the page's own rule. See "The course's page".

The published files stay as published, but where a section above says they
were redrawn. Three things in them are left over from earlier drafts and
decide nothing:

- the scripts of several screens still compute values for a button «Новый
  курс» of the rail (`tipNew`, `onNew`, `bgNew`), which the owner removed;
- «Мои курсы» is two files, one for each state. The rail of
  `Courses.dc.html` leads to itself; the rail of every other screen leads to
  `CourseList.dc.html`;
- every card of `CourseList.dc.html` leads to `CourseHome.dc.html`, the card
  of a course whose goal is not confirmed too.

The canvas's own runtime, `support.js`, is not here: it is not gradus's, and
its license is unknown. A browser alone therefore draws none of these files.
gradus's own runtime, [tools/mockup/](../../tools/mockup/runtime.js), draws
them instead: see "How to open it". The helmets link Inter, and JetBrains Mono
where code is drawn, from Google Fonts; that is the canvas's convenience, not
a choice for the product, which makes no network call but the agreed ones.

## How to open it

```
just mockup              # in the dev container; --port N, 8157 by default
```

It prints the address, `http://127.0.0.1:8157/`. VS Code forwards the port, so
the address opens in the browser of the machine the editor runs on. The first
page lists the screens; a screen is its file, `/CourseList.dc.html`. Inside a
screen everything works as it does on the canvas in Play: the links between
the screens, the rail's tooltips and its panel, the dialog and its menu, the
scales, the course's menu and the switch «Чат». A reload shows the files as
they are now.

How it is made:

- [serve.mjs](../../tools/mockup/serve.mjs) listens on 127.0.0.1 alone, takes
  no package and serves the screens, `canvas.json` and nothing else. At
  `/support.js`, the script every screen names in its head, it gives gradus's
  runtime. At `/kits.js`, which `Kits.dc.html` and `KitsOwn.dc.html` name in their heads, it gives
  the kits of the repository, `kits/`, as `DC_KITS`, read by Go as gradus
  reads them ([tools/mockup/kits](../../tools/mockup/kits/main.go), entry 41).
- [runtime.js](../../tools/mockup/runtime.js) does what these files use of
  the canvas's runtime and nothing more: `{{ path }}` in text and attributes,
  the handlers `on…="{{ handler }}"`, `<sc-if>`, `<helmet>`, and the class
  `Component` with its state and `renderVals`; and one tag the canvas's runtime
  is not known to have, gradus's own, `<sc-for each="{{ path }}" as="name">`,
  which draws its content for each item of a list, as the tiles of the kits.
  Another tag `sc-*` or `dc-*` is an error shown in the page, so that a newer
  file is not drawn silently wrong.
- A screen's fonts are the one thing a browser takes from the network; without
  it the next font of each list is used.

`just mockup-test` runs the tests of both; `just check` and CI run it too
([docs/QUALITY.md](../../docs/QUALITY.md)).

The start screen, «Мои курсы», the course's chat, the course's page, the
lesson with the IDE, the finish and «Наборы» are also the reference of a
check: `just ci-web-mockup` draws `Start.dc.html`, `Courses.dc.html`,
`CourseList.dc.html`, `Main.dc.html`, `CourseHome.dc.html`,
`Lesson.dc.html`, the seven boards of its states, the two of its kit
that waits to be confirmed and the two of its kit that failed, `FinishChat.dc.html`,
`FinishHome.dc.html`, `FinishList.dc.html`, `Kits.dc.html`, `KitsOwn.dc.html`,
`Kit.dc.html`, `KitOwn.dc.html`, `KitOwnFailed.dc.html`, the dialogs of `KitDeletion.dc.html` and the cards of `ChatKit.dc.html` beside gradus's start screen, list of courses with none and
with two, chat, course's page, lesson with the IDE and in each state of it,
finish, kits, with the learner's own and without, page of a kit and page of a kit of the learner's own, the dialog that deletes one, and the card of a kit in the chat, the chat with the mockup's conversation, the
page with the mockup's route, the lesson the mockup's, its IDE the board's
drawing of code-server's workbench, the finish the mockup's, and the kit's
image built and not, and fails where a pixel differs, but for the departures the owner decided, which
[tools/screens/screens.mjs](../../tools/screens/screens.mjs) lays over the
mockup (entry 26 of [docs/DECISIONS.md](../../docs/DECISIONS.md)). A change of
any of these files is a change of what gradus must look like. The boards of
the finish joined the check when the screen of the finish was built: "The
finish"; the boards of the kits, when their screens were built: "«Наборы»".

The boards of the lesson with the IDE took the place of `Course.dc.html` in
the comparison when the screen of the lesson with the IDE was built, on
2026-12-10 ("The lesson with the IDE"). `Course.dc.html` is no longer
compared.

One thing differs from the canvas for the eye: a node of a screen that stays
on the page is updated in place, and what a hidden block held is made anew
when it is shown again — a field in it is empty again.

## The flow

gradus opens on the start screen, as the owner decided on 2026-12-07: entry
25 of [docs/DECISIONS.md](../../docs/DECISIONS.md). Sending its request
creates a course and opens its chat, as «Создать курс» of the dialog «Новый
курс» does: entry 28, decided on 2026-12-08. The flow drawn from «Мои курсы»
on:

1. «Мои курсы» → the button «Новый курс» → the dialog «Новый курс».
2. «Создать курс» → the course's chat, where the tutor asks what it needs.
3. «Подтвердить и построить маршрут» → the course's page.
4. «Продолжить урок» → the lesson. Its arrow leads back to the course's page.

A card of «Мои курсы» opens the course's page; the card of a course whose
goal is not confirmed yet opens its chat (entry 28), though the mockup has it
lead to the page. While there is no dialog, «Новый курс» of «Мои курсы»
leads to the start screen, whose request creates a course: decided on
2026-12-08, entry 26 of [docs/DECISIONS.md](../../docs/DECISIONS.md). «Мои курсы» and «Наборы» are reached by
the rail from every screen but the lesson, whose arrow leads back to the
course's page.

## The screens

### The rail and the panel

On the left of every screen but the lesson's is a rail 64 px wide, with
icons and no text (the lesson's page has none since the owner's remark of
2026-12-13: "The lesson with the IDE"):

- the application's icon, three amber steps. Under the pointer or the
  keyboard focus it becomes the icon of a panel, with the tooltip «Открыть
  панель», and a click opens the panel; the same steps are the icon of
  the browser's tab, amber as the accent of the browser's own scheme, by
  the owner's remark of 2026-12-20;
- «Мои курсы»;
- «Наборы»;
- «Настройки», a gear, apart at the bottom of the rail, by the owner's remark
  of 2026-12-14.

Each icon shows its name as a tooltip on hover and on focus. The open panel
holds the name «gradus», the button «Свернуть панель» and the same three
items with their text, «Настройки» at its bottom. The owner removed the list «Недавние» of courses, which it
held, on 2026-12-13: it repeated «Мои курсы». The panel opened stays open
on the page its item leads to, and folded stays folded, kept in the
browser, by the owner's remark of 2026-12-14: moving between its items
closed it. The boards, separate pages, open folded, and gradus does too
with nothing kept.

The rail, and the panel when it is open, stay where they are while the page
scrolls beside them — at the top of the window and as tall as it —, by the
owner's remark of 2026-12-14: on a long page the rail went up with it. The
look of the rail is as it was. Where the window is so narrow that the page
goes under them, they scroll with it; in a window lower than the rail, the
rail does, and the panel scrolls its own items. The boards hold them so at
their width, and draw no other change.

The rail has no item to create a course, no search and no profile. The
owner removed «Новый курс» from it as redundant; the rest was never agreed,
and gradus has no accounts. The settings, never agreed before, the owner
asked for on 2026-12-14: «Настройки», below.

### The start screen — `Start.dc.html`

The rail, and in the centre of the page:

- the title «Чему хотите научиться?»;
- the field, labelled «Что и зачем вы хотите изучить» for a screen reader,
  with the placeholder «Опишите, что и зачем хотите изучить», and the button
  «Начать курс», an arrow. In the mockup it leads to the course's chat,
  `Main.dc.html`; in gradus it creates the course and opens its chat too
  (entry 28 of [docs/DECISIONS.md](../../docs/DECISIONS.md));
- three examples: «Конкурентность в Go», «Go с нуля: написать свой
  HTTP-сервис», «Профилирование и ускорение кода на Go». A click puts the
  full text of the request in the field.

In gradus the start screen also opens with a request in its field, the focus
there and the caret at its end, when «Начать курс» of an example of a course
on a kit's page brings it, `/?request=` and its text — from a kit's page of
gradus's origin alone, by the browser's referrer; it then replaces its
address by `/`, so that a reload opens the field empty and the browser's back
returns to the kit (entry 41, "Decided in the task of the examples of
courses"). No board draws it: the field is the board's with a request in it,
as an example puts one.

### «Мои курсы», with no course — `Courses.dc.html`

The title, then one block: the heading «Курс — это разговор с тьютором и
маршрут к вашей цели», a line under it, four points and the button «Новый
курс». The points:

- «Маршрут под вашу цель: тьютор перестраивает его по вашим результатам и
  вопросам»;
- «Короткая теория и сразу практика в IDE»;
- «Решения проверяются запуском, а не на глаз»;
- «Курс и среда работают на вашей машине».

### The dialog «Новый курс» — `Courses.dc.html`

Opened by «Новый курс», over the dimmed page:

- «Название»;
- «Что и зачем хотите изучить?», optional;
- «Контекст», optional: the button «+» opens a menu of «Добавить
  репозиторий», «Загрузить файлы» and «Загрузить папку». The line under the
  heading says what it is for: «Материалы, которые тьютор учтёт при
  построении курса: описание вакансии, ваш код, конспекты»;
- «Отмена» and «Создать курс», with the line «Детали тьютор уточнит в чате
  курса».

The learner does not choose a kit here. The dialog takes context, not a kit:
the owner corrected a draft that had it the other way.

### «Мои курсы», with courses — `CourseList.dc.html`

- At the top: the title, a search, a sorting and the button «Новый курс».
- Two sections, «Закреплённые» and «Остальные», the courses as cards in two
  columns.
- A card: an icon, the course's name and a second line, «Вы здесь: «…»» with
  the current topic, or «Цель уточняется в чате» for a course whose goal is
  not confirmed yet.
- A pinned card has two buttons, «…» and the pin. The menu of «…»: «Открыть в
  новой вкладке», «Открепить», «Настройки», «В архив», «Удалить».

**Built since**, on 2026-12-14, by entry 37 of
[docs/DECISIONS.md](../../docs/DECISIONS.md), with the choices the owner
made that day — departures of the comparison of the screens:

- **«…» on every card**, shown always, as the board draws it on the pinned
  card; there is no pin, since there is no pinning.
- **Its menu has one item, «Удалить»**, in the colour of «Удалить» of "The
  look": «Открыть в новой вкладке», «Открепить», «Настройки» and «В архив»
  are not built.
- **The same «…»** stands at the right of the course's name on its page,
  `CourseHome.dc.html`, and at the end of the header of its chat,
  `Main.dc.html`, for a course whose goal is not confirmed too, which opens
  its chat alone. No board draws either.
- **A dialog asks first**, which no board draws, after the dialog «Новый
  курс» of `Courses.dc.html`: «Удалить курс?», the course's name, that it is
  erased from the disk whole — the conversation with the tutor, the route
  and the code of the lessons — and cannot be brought back; while the tutor
  answers, «Тьютор сейчас отвечает — ответ будет прерван.»; «Отмена»,
  outlined, and «Удалить», filled with the colour of «Удалить» with dark
  text, white in the light theme. The cross, «Отмена» and Escape touch
  nothing. The dialog is the browser's own modal dialog, 520 px wide at
  most.
- **After the deletion** the page goes to «Мои курсы», or, on «Мои курсы»,
  the card goes; with the last one, the list with no course.

### The course's chat — `Main.dc.html`

One column of messages under the course's name, with the field «Напишите
тьютору» at the bottom. The learner's messages are bubbles on the right; the
tutor's are plain text on the left. The tutor asks through **widgets**, cards
in the stream of the chat:

- **«Насколько уверенно вы владеете темами»** — six topics, each with a scale
  of five steps: «не знаком», «слышал», «пользуюсь с подсказкой», «пользуюсь
  уверенно», «объясню другому». The tutor's message before it says that the
  answers go to the journal marked «со слов». Once sent, the widget stays in
  the stream with «Ответы отправлены» and the button «Изменить ответы».
- **«Цель курса»**, marked «черновик» — «Предмет», «Зачем», «Срок и время»,
  «Набор» and «Финиш: что вы будете уметь», three abilities. Its buttons are
  «Подтвердить и построить маршрут» and «Изменить»; its last line says the
  goal can change during the course, as the route does.

Over the field are two ready replies: «Хватит вопросов, давайте задачу» and
«Указать срок».

In gradus the widgets are primitives the model fills in, the ready replies
among them, and the model's turn is what offers them: entry 29 of
[docs/DECISIONS.md](../../docs/DECISIONS.md). The line «Набор» of «Цель
курса» names the course's kit by its name (entry 41), as the board draws it
since 2026-12-16: «Go», where it said «Go: инструменты языка и IDE в
браузере» before, a line no file of the kit holds; its `$preview` grew by
the line, to 1440 × 1382. A draft written before the kits names none, and
has no such line.

The tutor's words are drawn by their Markdown since 2026-12-13 (entry 24):
bold, italics, code on its own ground in JetBrains Mono, blocks of code on
the ground of the IDE's editor, lists with muted markers, a heading as a line
of bold, a link to the web in amber; no picture by its address, and HTML as
text; since 2026-12-14 a block of SVG is the picture it holds, an image that
loads nothing, in its own colours — no board draws one. Since
2026-12-14 a block of Go or of the shell is highlighted — since 2026-12-16
a block of any language it names, and none with no name — in the colours of
the IDE's theme, «Default Dark Modern» — «Default Light Modern» in the light
theme of the interface —, and an icon in its top right corner,
seen while the pointer is over the block, copies it. A board
whose words hold markup draws it as gradus's `web/src/markdown.css` does:
each block a `<p>` or a list, ten pixels apart, `<code>` with its padding,
radius and ground, a block of code with a `<span>` of each token's colour
and no icon, which a block at rest does not show. The boards of the lesson draw
it: their theory holds a block of Go and a block of the shell.

Since 2026-12-17, by the owner's remark on a lesson's chat, two turns of
the tutor with no message of the learner between them — the words that
opened a lesson and the verdict of «Проверить» after them — are parted by
a line of the colour of the borders, the second turn as far under it as
the items of the column are apart: 14 pixels beside the lesson, 24 on the
chat's page. The boards of the lesson draw it between the words on the
node «sync.Cond» and the first check. On the chat's page gradus parts the
scale and the tutor's answer to it, which the board leaves out and the
comparison of the screens lays over it: the line makes the conversation
taller, and the board's `$preview`, the window of the comparison, grows by
it, from 1440 × 1382 to 1440 × 1407. In the chat beside the lesson, once
it is in sight again, a line «Новое» in amber stands before the first turn
that came while it was out of sight — those its icon counted —, the
column scrolled to bring it to its top, and goes when the chat is out of
sight; no board draws it.

### The course's page — `CourseHome.dc.html`

- The link «Мои курсы», the course's name and its goal.
- The block «Вы остановились на уроке»: the lesson's name, the task in work
  and the button «Продолжить урок».
- «Маршрут»: a line of counts, «Подтверждено делом: 3 · со слов: 1 · впереди:
  2 узла и 2 крупные темы», a legend of the states, each by its station, and
  the graph.

The graph runs from top to bottom, a node a row, as wide as the column; on
the left of the rows, tracks join the nodes as a graph of commits draws its
lines, each node a station on its track. Two chains of topics end in one
finish:

- «Горутины и планировщик» → «sync: Mutex, WaitGroup» → «Модель памяти и
  гонки данных» → «Проектирование под ограничения»;
- «Каналы и select» → «context и отмена» → «Утечки горутин» → «Паттерны
  конкурентности»;
- «Паттерны конкурентности» → «Проектирование под ограничения»;
- «Проектирование под ограничения» → the finish;
- «sync.Cond» was added from «sync: Mutex, WaitGroup»: a dashed blue track
  leads to it, and none from it to the finish.

A row comes after all its node builds on, by the longest way to it, and the
rows of one step by the mean place of what they build on: «Горутины», «Каналы»,
«sync», «context», «Модель памяти», «sync.Cond», «Утечки», «Паттерны»,
«Проектирование», on three tracks. Each title is whole, and wraps on a
narrow window; under it, what is known of the node, none for a node not
begun. The tracks between nodes known, and to the current one, are amber;
the rest grey. Under the rows, the finish: a dark card, a flag in a circle,
«Финиш», «что вы будете уметь» and the three abilities of «Цель курса»,
side by side. The page follows the window's width with no scroll to the
side; the boards are drawn at 1440 px wide, the page whole, 1240 px high.

The progress is counts, not a percentage: the far topics are not split into
nodes yet, so a percentage would claim a precision the route does not have.

### The states of a node

| Under the title | In the legend | Station | What it says |
|---|---|---|---|
| подтверждено делом | подтверждено делом | filled amber `#F2B866`, a dark check | the learner did it, and it was checked |
| проверено на глаз | проверено на глаз | an amber ring, an eye | the tutor checked it by reading |
| со слов, не проверено | со слов, не проверено | a dashed amber ring | the learner said so; nothing checked it |
| вы здесь | текущий | a larger amber ring of 3 px on `#2E2616`, a halo that pulses; the row on `#2E2616` | the current node |
| — | не начат | a grey ring `#8F98A4`; the title quieter, `#C5CBD3` | a node ahead |
| добавлен | добавлен по вопросу или пробелу | a blue ring `#8DB8FF`, a plus; a dashed blue track from the node it was added from | the tutor added it after a question or a gap |
| крупная тема | крупная тема | a dashed square `#8F98A4` | a far topic, to be split into nodes when the learner comes near |

The finish is a dark card, `#181B20`, a flag in a circle `#2E2616`, with
the abilities of «Цель курса». Once the finish is confirmed the flag
becomes a check on amber, and no node is current: the node of an open
lesson is drawn by what is known of it (entry 34, `FinishHome.dc.html`).
Until 2026-12-13 a node was a box of 64 px in a grid, its title cut, and
the finish a light card: entry 32, "Decided since … by a remark".

Entry 32 of [docs/DECISIONS.md](../../docs/DECISIONS.md) adds a state the
mockup does not draw, «проверено на глаз»: a verdict «верно» reached by
judging, not by running. How it is drawn is a departure agreed with the
owner when the course's page is built: decided on 2026-12-08, entry 32 —
with the verdict, which gives it; until then the legend is the mockup's.
Drawn since, with the check's screen, and by its station since 2026-12-13,
in the table above; in the legend after «подтверждено делом», and in the
counts «проверено на глаз: N» after «Подтверждено делом» while N is more
than 0.

### A lesson — `Course.dc.html`

- **The top line**: an arrow back to the course's page, the course's name,
  the lesson's name and the switch «Чат», which hides and shows the chat.
- **The IDE**, the main area: the files of the task (`task.md`, `counter.go`,
  `counter_test.go`), the editor with its tabs, and a terminal with the
  output of `go test -race ./...`. It is drawn as a placeholder for an IDE in
  the browser, not as a copy of one.
- **The chat**, on the right, the same conversation as at the course's
  creation:
  - the tutor's message that it changed the route and why: «Добавил в маршрут
    узел «sync.Cond»: в задаче с ограниченной очередью вы будили ожидающие
    горутины через time.Sleep»;
  - the widget of the lesson: «Теория», «Задача» and the buttons «Проверить»
    and «Пропустить»;
  - a question of the learner and the tutor's answer;
  - the ready replies «Я застрял» and «Это я знаю», and the field.

The lesson has no graph: by the owner's word, the graph is on the course's
page alone.

The IDE was not built at first: entry 31 of
[docs/DECISIONS.md](../../docs/DECISIONS.md) decided that the learner writes
code in their own editor. Its place on the
lesson's page is a departure from this screen, decided with the owner when
the lesson was built, on 2026-12-08, entry 32: the lesson's folder, its whole
path with «Скопировать путь», «Откройте её в своём редакторе» and its files
with their sizes; the terminal's place holds the runs of the lesson's last
check — «$ command», its output as it is, with no colour, and its code of
exit —, and nothing before the lesson is first checked (decided on
2026-12-09, entry 32). So are the words that promise an IDE: «IDE в браузере» of «Наборы»;
«практика в IDE» of «Мои курсы» with no course says «практика в вашем
редакторе», decided on 2026-12-08, entry 26. The widget of the
lesson, «Проверить» and «Пропустить», and the chat beside it stand: entry 32
decides what they record and call; the chat begins at the lesson, with
«Весь разговор» over it. The verdict, which this screen does not draw, is a
card of the chat after the tutor's words: «Вердикт · проверено запуском» or
«Вердикт · на глаз», «Верно» in amber or «Неверно» in red, and the runs it
rests on; the lesson's card then says «Урок · пройден», or «Урок ·
пропущен» after «Пропустить» (decided on 2026-12-08, entry 32).

Decided since on 2026-12-09, entry 35: the IDE comes back. It is
code-server, Coder's server of VS Code in the browser, in an iframe on the
lesson's page beside the chat, opened on the course's `workspace/`, from a
container of the course that gradus builds on the learner's machine; it is
the only editor, and no lesson is worked without it: its page opens with
the IDE's state in its place, the chat and the lesson's card beside it. This
screen's placeholder is not what it looks like: the frame of the lesson with
the IDE was drawn first, and agreed with the owner, and built on 2026-12-10
— "The lesson with the IDE". Since then `Course.dc.html` is the reference
of nothing gradus has: the folder, the runs of the last check and their
departures above are gone with the screen they were of.

### The lesson with the IDE — `Lesson.dc.html` and the boards of its states

Drawn by entry 35, with what the owner decided on 2026-12-09 for the frame:

1. **Nothing stays beside the IDE.** Neither the lesson's folder, with its
   path, «Скопировать путь» and its files, nor the runs of the last check:
   the IDE takes the whole main area. Its explorer and its terminal show the
   files and the learner's own runs; the model's runs are in the verdict's
   card in the chat (entry 32); and with no editor of the learner's own,
   there is no path to copy.
2. **One board per state**, each a file of its own beside `Course.dc.html`,
   which stays as it is.
3. **The image is built from the lesson's page alone**, in the IDE's place.
   The chat and the lesson's card work while it builds.
4. **The IDE in the working frame is a placeholder** of code-server's
   workbench, drawn in markup as the rest of the mockup is. The comparison
   of the screen puts the same drawing in place of the live IDE for its
   snapshot.

Every board has the top line of `Course.dc.html` — the way back to the
course's page, the course's name, the lesson's name — and on its right, since
the owner's remark of 2026-12-13 (entry 35, "Decided since by the owner, on
2026-12-13"), a **menu of icons** with no words, in place of «Чат»: «Урок»,
«Страница» and «IDE», a group that chooses the main area — «Страница» since
the owner's decision of 2026-12-14 (entry 35, "by the page of a lesson"),
and only while the lesson has a page, by the owner's remark of 2026-12-20:
the boards' lesson has one —;
«Задачи» and «Чат», a group that opens the panel on its tab; and the switch of
the panel, alone. A pressed icon is light. Before the menu, since the owner's
choice of 2026-12-17 (entry 42), **the tokens the lesson took**: an outlined
pill as high as the menu's groups, a token's mark in amber, «8,7 тыс.» and,
in secondary text, «+3,1 тыс.», what the latest call added; then, since the
owner's choice of the same day (entry 42, amended), past a thin line, **the
share of the subscription** Claude Code reports: a gauge in amber and «93
%», the share of the window nearest its limit. Under the
pointer, or with the focus, the pill is filled and its tip opens under it,
its right edge at the pill's, a panel as the menu of a course is: «Открытие
урока» 2 721, «Чат, 1 ответ» 3 137, «Проверки, 1» 2 811, «Всего» 8 669 over
a line, and under them «Из кэша прочитано 14 400, не в сумме»; under one
more line «Подписка», «Неделя» 93 % with «Сброс 20 дек. в 07:00» under it,
and «5 часов» 41 % with «Сброс в 14:00». The board's
script keeps whether the tip is open; the boards of the IDE's states draw
the pill alone. The tokens are those the tutor of the comparison of the
screens reports for the lesson's opening, its first check and the
question; the share, which no API reports, the comparison gives the
lesson's stream itself, in the browser, at the moment of the board. In
gradus the course's chat has the share alone, the same pill 44 px high,
in its header before the link to the route; the boards of the chat are
drawn with a provider that reports no share, and have none. The line of
the share over the chat's field is gone. The screen is held to the window,
1440 × 944, and is in **three areas**:

- **the main area**: the IDE — code-server's workbench, or a state of the
  IDE in its place —, or the **lesson**: «Урок · текущий узел», the node,
  the theory in a column of 720 px for reading, 16/26, and under it, on a
  card, the tutor's words that opened the lesson; or the **lesson's page**,
  «Две горутины и один счётчик», under a line of its title — the tutor's own
  page, in its own ground and colours, at its second step: G1 and G2 have
  both read the counter `n`, 5, the step's buttons and its words under them.
  In gradus it is a frame of gradus's sandbox (entry 24, "the page of a
  lesson"), and the comparison of the screens has its tutor send this very
  drawing as the page, so the frame shows what the board does;
- the scroll bars of its areas as VS Code draws them, by the owner's remark
  of 2026-12-14: no arrows and no track, a grey thumb of 14 px, half seen —
  a rule of the helmet's `<style>` of each board of the lesson;
- **the panel** on the right, 420 px at rest, with two tabs. **«Задачи»**:
  the node, «Об уроке» and the task above them all (entry 40, by the remark
  of 2026-12-15 on the description of each task), the lesson's tasks of
  three given one at a time (entry 40) — the first done, an amber circle with a tick, its words
  muted; the second, the current one, on a card, its number in an amber
  ring; the third hidden, «Ещё 1 задача» in its place —, and under them,
  held to the panel's bottom, «Проверить», «Пропустить» and «Задача 2 из 3».
  **«Чат»**: the course's chat from the lesson on, with «Весь
  разговор» over it — the tutor's words that opened the lesson, the first
  check's words and its verdict «Верно» on the first task, «Вердикт ·
  задача 1 из 3 · на глаз», by reading, the learner's
  question, the answer and the card «Страница урока» of the page it showed,
  with «Открыть», which turns the main area to it, the ready replies and the
  field —, and no card of the lesson, which is the other tab.

The theory, the task, its steps and the tutor's words hold markup — bold
and code —, drawn as "The course's chat" says. The first check found the
first task right, and the second is current (entry 40, decided on
2026-12-15). The code of the first task that names a lesson's file,
`counter.go`, carries a thin dotted line under it, in the colour of
secondary text: a link that shows the file in the IDE (entry 35, "the paths
of the lesson's files", decided on 2026-12-14). The board's script keeps
which area, which tab and
whether the panel is shown, and its icons and tabs switch them. «Весь
разговор» leads to the course's chat. The panel is the same on every board:
a state of the IDE changes the main area alone.

No board of the lesson has the rail or the panel, by the owner's remark of
2026-12-13 (entry 25 of [docs/DECISIONS.md](../../docs/DECISIONS.md)): the
lesson itself needs no menu on its left. The top line begins at the
window's left edge with its arrow, the way back to the course's page, and
the IDE and the panel take the window's whole width. The bar of icons on
the workbench's left is code-server's own and stays. `Course.dc.html`,
the lesson before the IDE, which no comparison draws, keeps its rail.

**The lesson**, `Lesson.dc.html`. The main area is the iframe of
`/ide/`, edge to edge, with no border of its own: what marks it is
code-server's workbench in VS Code's «Default Dark Modern», which differs
from gradus's colours. The workbench is drawn in code-server's own words, in
English, as it shows itself with no language pack:

- the activity bar, the Explorer current;
- the Explorer on the course's `workspace/`, «WORKSPACE»: the folders of the
  earlier lessons, closed, and the lesson's folder, `memory-race`, open, with
  `counter.go`, chosen, `counter_test.go`, `go.mod` and `task.md`;
- the tabs `counter.go`, `counter_test.go` and `task.md`, the breadcrumbs,
  and the editor with the mockup's `counter.go`, the cursor on line 19;
- the panel with the terminal: `cd memory-race`, `go test -race ./...` and
  its output as Go gives it — the data race, «--- FAIL:
  TestCounterConcurrent», `FAIL` —, uncoloured, under the prompt of the
  container's `coder`;
- the status bar: no problems, the line and the column, `Go` and its
  version.

**The states**, each in the IDE's place, as a card in the colours of
gradus: a mark, «Среда курса» over the heading, what happened in a few
lines, and the one action. Their words:

- `LessonNoDocker.dc.html`, Docker missing or its daemon not answering:
  «Нужен Docker»; «IDE урока и проверки тьютора работают в контейнере
  курса, а контейнер запускает Docker. gradus не нашёл Docker на этой
  машине, или его служба не отвечает.»; «Установите Docker и запустите его
  службу. Работает ли он, покажет команда в терминале:» `docker info`;
  «Проверить снова»; «Чат с тьютором работает и без IDE.»
- `LessonNoAccess.dc.html`, Docker there but the learner not in its group:
  «Нет доступа к Docker»; «Docker на этой машине есть, но gradus не может к
  нему обратиться: ваш пользователь не в группе docker.»; «Добавьте себя в
  группу, войдите в систему заново и снова запустите gradus:» `sudo usermod
  -aG docker $USER` — a gradus running keeps the groups it started with;
  «Группа docker даёт права администратора на этой машине — так у любого
  пользователя Docker.»; «Проверить снова». A board of its own, not a line
  of the board without Docker: what the learner is to do differs, and the
  warning that the group is root on the machine (entry 35, "Not covered,
  and known") belongs to this state alone.
- `LessonNoImage.dc.html`, the image not built: «Соберите среду курса»;
  what the environment is — «контейнер с IDE и инструментами Go:
  code-server, Go, gopls, отладчик Delve и gcc для детектора гонок», where the learner
  writes and the tutor checks, with no network while the course runs and,
  of the learner's files, «только папку с кодом курса», its `workspace/` —; «Сборка» once on this
  machine, for every course, and again when a new gradus changes what it is
  built from; «Время» 1–2 minutes on a fast network; «Загрузка» about 600
  MB; «На диске» about 2.4 GB; «Откуда скачивается», the hosts entry 35
  names, by what each gives — gopls and Delve on one line, from the same
  hosts —; «Всё — точных версий и проверяется по
  контрольным суммам и подписям. Скачиваются только программы, ваши данные
  никуда не уходят.»; «Собрать среду»; «Пока среда собирается, чат и
  карточка урока работают.» The figures are the probe's of entry 35: the
  base's 432 MB, Go's archive, gopls's modules, the extension and Debian's
  57 MB to download; 2.03 GB of the image and 217 MB of `gcc` on disk; a
  pull of 22 seconds, a build of 36 and `apt-get` of 35. Delve, since
  2026-12-14, adds about 16 MB to download and 24 MB on disk: 2.37 GB of the
  image, about 2.4 GB.
- `LessonBuilding.dc.html`, the image building: «Среда собирается»; the
  step of the build, «Шаг 4 из 9: Go 1.27.4», the time since it began and a
  bar filled by the steps done, three of nine, read from the `[4/9]` of
  BuildKit's output; «Вывод
  сборки», its last lines in monospace, wrapped; «Сборка идёт один раз.
  Пока она идёт, можно читать урок и спрашивать тьютора в чате; IDE
  откроется сама, когда среда будет готова.» No button: the build goes on
  to the container by itself.
- `LessonBuildFailed.dc.html`, the build failed: «Среда не собралась», its
  mark in red; «Сборка остановилась на шаге 3 из 9. Последние строки её
  вывода:» and the tail of the output, here `snapshot.debian.org` not
  answering; «Чаще всего причина в сети: один из адресов не ответил. Шаги,
  которые уже прошли, Docker сохранил, и новая сборка начнётся с того, на
  котором эта остановилась.»; «Собрать снова». The build keeps BuildKit's
  cache, with no `--no-cache`, so that it does (entry 35, "Decided since …
  by the frame of the lesson").
- `LessonStarting.dc.html`, the container starting: «IDE запускается»;
  «Запускаем контейнер курса и code-server в нём. Обычно это несколько
  секунд.» No button: the workbench replaces the card when code-server
  answers.
- `LessonFallen.dc.html`, the container fallen: «IDE остановилась», its
  mark in red; «Контейнер курса неожиданно завершился, код выхода 137.»;
  «Код урока цел: сохранённые файлы лежат в папке курса. Правки, не
  сохранённые в открытых вкладках, могли пропасть.»; «Перезапустить».
  Not drawn: a container that did not start because Docker does not see
  gradus's temporary folder, as Docker's snap. The same card says so after
  «Контейнер курса не запустился.», and between Docker's words and those on
  the code what to do and the command that starts gradus with a temporary
  folder in the home folder (DECISIONS.md, entry 44).

The buttons lead along the chain, as the boards of the finish lead to each
other: «Проверить снова» of either board of Docker to the image not built;
«Собрать среду» and «Собрать снова» to the building; «Перезапустить» to the
container starting. The building and the starting lead on by themselves in
gradus, and on no board: the next is opened from the list of the screens.
Not drawn: a build cancelled, which is not decided ("What is open", 10).

The panel beside a state is the same as beside the IDE: the tasks with
«Проверить» and «Пропустить» as they are, since the owner decided that the
chat and the lesson's actions work while the IDE is not there. «Проверить» drawn so on a board of a state decides nothing of what it
does with no container, where the model's commands run: that is open
("What is open", 10). No lesson is worked without the IDE, but its page
opens: the state takes the IDE's place.

The words that promise an IDE, «практика в IDE» of «Мои курсы» with no
course and «IDE в браузере» of «Наборы», are right again by entry 35: the
departure of entry 26, which had gradus say «практика в вашем редакторе»,
ended when the screen of the lesson with the IDE was built — «Мои курсы» says
the mockup's words again. «Наборы» says them too: its page of a kit,
built since, says what the IDE is, as `Kit.dc.html` draws it ("«Наборы»").

**Built since**, on 2026-12-10, by the agent on the owner's leave to work
alone, each to be reread and overturned (entry 35 of
[docs/DECISIONS.md](../../docs/DECISIONS.md), "What the lesson's screen
chose"):

- The IDE is code-server of the course's container in an iframe of
  `/ide/{id}/`, in the whole main area, edge to edge; the cards of the
  states are the boards', in their words. The IDE, and so its start, is the
  main area of a lesson that is open: with none open the page says so, as
  before.
- The page starts the container itself each time the state comes to the
  image built — the page opened so, a build that ended —, and shows the card
  of the container starting meanwhile; while nothing is known yet the IDE's
  place is empty. «Проверить снова» starts the container too: with no image
  the server answers with the image's state, which the page shows. A
  container that fell is started again only by «Перезапустить».
- The card of a build: «Шаг k из n: <name>», the name from the Dockerfile,
  the time since it began, a bar of the steps done, k − 1 of n, and the last
  twelve lines of its output, as many as BuildKit wrote, long ones wrapped;
  «Сборка началась» before BuildKit names a step. A failed build with no step
  says «Сборка не удалась.», and with no output its error alone. A container
  that fell with no code of exit — `docker run` refused, or code-server did
  not answer — says «Контейнер курса не запустился.» and what failed, in
  gradus's words. None of these is drawn on a board.
- The mark of the container starting turns, unless the learner's system asks
  for less motion; a snapshot takes it at rest, as the board draws it.
- The chat's width is the learner's to change, by the owner's wish of
  2026-12-10, which no board draws: the border between the IDE and the chat
  is a separator, dragged by the pointer, moved by the arrows, Home and End
  to its bounds — the chat 320 px at least, the IDE 400 px at least —, and
  back to the board's width by a double click. Since 2026-12-13 it sets the
  width of the panel, the chat's and the tasks', as it set the chat's. The width chosen is kept in
  the browser. At rest the separator draws nothing, so the screen is the
  board's and no departure is needed; a line shows under the pointer, with
  the keyboard's focus and while dragged. The chat stands beside the lesson
  alone: no other page of a course has it as a side panel.

The departures of the comparison, laid over the boards
([tools/screens/screens.mjs](../../tools/screens/screens.mjs)): those of the
lesson before — the course's name the subject of the
goal, and, on the chat's tab, «Отправить» muted —; the board holds the
screen to the window itself since the lesson is in three areas; the Go of
gradus's Dockerfile in the step of the build, 1.27.5 for the board's 1.27.4;
and the board's
workbench drawn in a frame of another origin, as gradus draws it since the
IDE has an origin of its own (entry 45), and so laid out a whole number of
pixels wide, as the page of the iframe is, beside the panel — its main area
is 1019.453125 px wide, the window's 1440 but the panel's 420.546875. In the
comparison the iframe
shows the board's drawing of the workbench, which gradus's bridge gives
from a docker of the comparison's own, and the board of the build is
drawn at its moment, a minute and three seconds after the build began.

Where the frame and what is built differ, found when the screen was built:

- The boards of the build draw nine steps; the Dockerfile of entry 35 as
  built had eight until 2026-12-14, when Delve made it nine — the base,
  Copilot and the ways to root removed, `gcc`, Go, gopls, Delve, the
  extension, code-server's settings, the learner's user —, and gradus says
  «из 9», as the boards do.
- The board of the build names its step «Go 1.27.4»; gradus names the Go of
  its Dockerfile, raised since — 1.27.5 —, and the comparison draws that. The
  lines of the build's output, which the comparison's docker gives from the
  board, keep the board's `go1.27.4`: they are the board's text, not gradus's.
- The boards draw code-server's workbench in «Default Dark Modern» with no
  side bar on the right. code-server's settings of entry 35 set no theme and
  left its secondary side bar as it opens: in Chrome Headless Shell, whose
  colour scheme is light, the live IDE was light, with an empty side bar on
  the right. Taken in the same day: the image's settings set the board's
  theme and hide that side bar, whatever the browser prefers (entry 35).
  Since 2026-12-14 the light theme of the interface turns the live IDE to
  «Default Light Modern» (entry 35, "the theme of the IDE"); the boards and
  the comparison stay dark.

### The finish — `FinishChat.dc.html`, `FinishHome.dc.html`, `FinishList.dc.html`

Drawn by entry 34 of [docs/DECISIONS.md](../../docs/DECISIONS.md) and agreed
by the owner on 2026-12-09: the model proposes the finish,
the learner confirms it. The example is the course of the other screens at
its end: of its nine nodes six «подтверждено делом», «Проектирование под
ограничения» «проверено на глаз», «sync.Cond» «со слов», and «Паттерны
конкурентности» a large topic never split. The three boards lead to each
other as the course's chat, page and «Мои курсы» do.

**The chat**, `FinishChat.dc.html`. The header has the course's name and
«Маршрут». The card of a proposal, **«Финиш курса»**, is drawn as «Цель
курса» is:

- the heading «Финиш курса» and its mark: «предложение», «достигнут» in
  amber once confirmed, «заменено» once a later proposal replaced it;
- the tutor's words, the `summary` of `propose_finish`;
- the counts of the course's page, «Подтверждено делом: 6 · проверено на
  глаз: 1 · со слов: 1 · впереди: 1 крупная тема»;
- «Не подтверждено делом» and the nodes not proven by doing, each with the
  swatch of its state from the legend and the state after a dash: «—
  проверено на глаз», «— со слов», «— крупная тема». A node not begun would be
  «— не начат»;
- while it is the proposal, the buttons «Подтвердить финиш» and «Ещё не
  готов», and the line «После финиша курс остаётся открытым: можно
  повторять, спрашивать и поставить новую цель»;
- once confirmed, no buttons: a check and «Финиш достигнут 9 декабря 2026,
  18:40»; replaced, no buttons and no line.

«Ещё не готов» puts «Ещё не готов к финишу: » at the beginning of the field,
before what is typed there unless it begins so already, the cursor at the
end, and sends nothing, as «Изменить» of «Цель курса» does. The
conversation drawn: the tutor's words and a proposal, replaced; the learner's
«Ещё не готов к финишу: Mutex и WaitGroup я знаю только на словах — давайте
проверим.»; the tutor's words that a short lesson checked it by a run; the
proposal again, which «Подтвердить финиш» confirms. A reload draws the
proposal again. No ready replies are drawn: the model offers them.

**The course's page**, `FinishHome.dc.html`, as gradus draws it: the link
«Мои курсы», the name, the goal and «Чат с тьютором»; the block of the
lesson between lessons, «Урок закрыт», «Следующий урок», «Тьютор выберет его
по маршруту» and «Продолжить урок» — the course stays open —; «Маршрут» with
its counts, the legend with «проверено на глаз» and the graph in its states.
No node is current. The finish of the graph has a check on amber, and the
track to it from «Проектирование под ограничения», checked by eye, is
amber. Under the graph, the card of the finish:

- a check and «Финиш достигнут · 9 декабря 2026», in amber;
- the heading, the finish of the goal: «Пишу конкурентный код на Go уверенно»;
- the counts, as over the graph;
- «Что вы умеете», the abilities of «Цель курса»;
- «Не подтверждено делом», the same nodes as in the chat's card;
- «Курс открыт: можно повторять темы или поставить новую цель в чате с
  тьютором».

**«Мои курсы»**, `FinishList.dc.html`: the second line of a course at its
finish is «Финиш достигнут · 9 декабря». With a lesson open it is «Вы здесь:
«…»», as on the card of «Go с нуля»: where the learner is now matters more
than what was reached.

**Built since**, with the departures and the answers the owner delegated on
2026-12-09 and confirms at the end of the epic (entries 26 and 34 of
[docs/DECISIONS.md](../../docs/DECISIONS.md), "Decided since … when the
finish's screen was built"), each to be reread and overturned:

- The card of a proposal shows the route gradus gives for it: one that may
  still be confirmed as the route stands, one replaced — by a later proposal,
  or made before the latest goal confirmed — as the call that showed it left it, as
  the first card of `FinishChat.dc.html` is drawn, and one confirmed as it was
  at its confirmation. No node is current in it. A proposal made before the
  latest goal confirmed, never confirmed, is «заменено», with no buttons.
- «Ещё не готов к финишу: » alone may be sent: it says the learner is not
  ready. «Отправить» is amber then, as the board draws it.
- The page's card of the finish has the goal's «зачем», as it is, for its
  heading — the goal has no line of its own for the finish, and none is added
  to `draft_goal` —, and its last line says nothing of what the goal was for:
  «Курс открыт: можно повторять темы или поставить новую цель в чате с
  тьютором.» The board says it too since 2026-12-14.
- The eye of «проверено на глаз» is drawn with the board's line, 1.75 px, on
  the course's page as in the card.
- Departures of the chat at the finish: the cards of the short lesson, which
  the board tells in the tutor's words alone — a lesson and a verdict are
  cards in gradus (entry 32) —; the conversation before the first proposal,
  the learner's message it answers and, out of sight, the rest of the course;
  the field at the bottom of the window and the conversation followed to its
  end, as in the chat; «Отправить» muted while the field is empty; with the
  finish confirmed, the date and the time of the comparison's run.
- Departures of the page at the finish: those of the course's page — the
  course's name, the goal's «зачем» —; the card's heading, its date and its
  last line, as above. The graph the board draws as gradus does, since
  2026-12-13. Of «Мои курсы» at the finish: those of «Мои курсы» with
  courses, and the date.

### «Наборы» — `Kits.dc.html` and `Kit.dc.html`

Drawn by entry 36 of [docs/DECISIONS.md](../../docs/DECISIONS.md): «Наборы»
only shows the kits built into the binary, and creates, chooses, builds and
launches nothing. Neither board has a button of an action: the buttons of
«Наборы» only filter its tiles (entry 41, "Decided in the task of the
kits' categories"), and «Создать набор», since 2026-12-22 (entry 45; below,
"«Наборы» with the learner's own"), and «Начать курс» of an example of a course on a kit
only opens the start screen with its request (entry 41, "Decided in the
task of the examples of courses").

**«Наборы»**, `Kits.dc.html`, at `/kits`. «Наборы» is lit on the rail and in
the panel, as «Мои курсы» is on the list of courses. The title, a line that
says what a kit is — «Набор — готовая среда для предмета: инструменты, IDE и
настройки тьютора. Курс под вашу цель тьютор строит поверх набора», on one
line, neither cut nor wrapped, by the owner's remark of 2026-12-14: wider than
the column of the tiles, it reaches past its right edge as far as the page's,
and only a window narrower than that wraps it —, and the
kits as tiles, as many as `kits/` holds, in the order of their ids, as
many in a row as the column holds at 300 pixels or more each, one in a row
on a narrow screen. The board holds the markup of one tile, which the
mockup's runtime repeats for each kit of `kits/`, from its `kit.yaml` and
`kit.svg` (entry 41), each tile leading to `Kit.dc.html`, the one page of
a kit drawn. Each tile is its picture — for «Go» the word «Go», bold, in
the blue of the language, `#00ADD8`, which the owner chose on 2026-12-13 in
place of the id, `go`, large, drawn first (entry 36) — and under it what
the kit is for, «Изучать Go: от синтаксиса до горутин, каналов и модели
памяти — с тестами и детектором гонок.», with no name between them: the
picture writes the name, and the picture's text, the kit's name, is what a
reader of the screen hears (the owner, 2026-12-17). The whole tile is a link
to the kit's page, `Kit.dc.html`. The
button «Новый курс на этом наборе» and the chips of what the kit held, «go
test с детектором гонок», «go vet» and «IDE в браузере», are gone: the
model chooses the kit, and what the kit holds is its page's.

**The filter by category**, drawn on 2026-12-17 by the owner's choice of
four looks drawn in Claude Artifacts (entry 41, "Decided in the task of the
kits' categories"). Between the line under the title and the tiles, a row
of buttons, each rounded, its edge in the colour of the edges, its number
of kits beside its name in the secondary colour: «Все» and the number of
all the kits, then a button for each category the kits name — the
categories of `kit.yaml`, which the mockup's runtime gives the board as it
gives the tiles —, the category of the most kits first, then by name. The
one shown is filled with the colour of the text, its words in the colour of
the page; «Все» on the board's opening. A button pressed shows the kits of
its category alone, a kit of two categories under both. Over what a kit is
for, its tile has its categories, each a mark of the secondary colour in a
rounded edge of the outline's colour, one colour whatever the category: the
board names no category. Rejected: the tiles in sections by category, a
list of the categories to the left of the tiles, and a field of search with
a list of the categories.

**Built since**, on 2026-12-17, by the agent: the address of «Наборы» names
the category shown, `/kits?category=` and its key, replaced at each button
pressed, so that the browser's back from a kit returns to it, as does the
way back of a kit's page, «Наборы», when the learner came from «Наборы»;
an address of a category no kit names shows them all.

**An open kit**, `Kit.dc.html`, at `/kits/go`. «Наборы» is lit on the rail
alone, as «Мои курсы» is on a course's page: the panel lights no item of its
own there, and no course is open. From the top:

- the way back, «Наборы», as «Мои курсы» on a course's page; the name, «Go»,
  and under it what the kit is for, the tile's line;
- its description: «Набор для курсов по языку Go — от основ до
  конкурентности и модели памяти. Код уроков вы пишете в IDE в браузере, а
  тьютор проверяет решения запуском: тестами, детектором гонок, go vet. И
  IDE, и проверки работают в контейнере курса на этой машине, без сети.»;
- «Курсы с этим набором», a card, drawn on 2026-12-20 by the owner's
  choice of 2026-12-17 of four looks drawn in Claude Artifacts (entry 41,
  "Decided in the task of the examples of courses"): under the heading
  «Примеры запросов. Тьютор уточнит цель в чате и составит маршрут под
  вас.», and the kit's examples of courses, its `examples`, three cards in
  a row, each of the page's ground in an edge of the edges' colour: its
  level in capitals, in the colour of what the tutor added on its ground,
  «До продвинутого», «С нуля», «Средний»; its title, «Конкурентность в
  Go», «Go с нуля: свой HTTP-сервис», «Быстрый код на Go»; its request in
  full, in quotes, in the secondary colour, taking the room left so that
  the actions of the row stand on one line; its topics, each in a rounded
  edge; and «Начать курс», amber, a link to `Start.dc.html`. In gradus the
  link opens the start screen with the request in its field, the focus
  there and the caret at its end, for the learner to edit and send; no
  course is created from the page. Rejected: rows, as the examples of the
  start screen; the learner's messages as bubbles of the chat; the start
  of the conversation, the request and the tutor's first answer in tabs;
- «Среда», a card with the state of the image to the right of its heading,
  in a chip, drawn built — «Образ собран на этой машине», with the mark of a
  check —, which the owner placed there on 2026-12-16 (entry 41); under the
  heading, «Образ контейнера курса gradus собирает на этой машине — один раз
  для всех курсов набора, на странице урока, по вашему действию.» Under it,
  the kit's own description of its environment (entry 41): the Go kit's is
  a diagram of the environment's layers, which the owner chose on
  2026-12-13 from drawings at the page's size, in place of the cards «Среда»
  and «IDE» first drawn (entry 36), and which the kit holds as HTML,
  `kits/go/image/README.ru.html`. From the top: «Браузер, страница урока»,
  with an arrow down into the frames; «Эта машина», a dashed frame; in it
  «Docker», a frame of the cards' fill; in it «Контейнер курса», a
  frame in the accent, with «без сети», «только чтение» and «без прав root»
  by its name, each with an icon; in it the layers, each a band of a colour
  of its own, its icon and name on the left and its steps as blocks on the
  right, in the Dockerfile's order: «IDE» — «code-server 4.149.1»,
  «Настройки code-server»; «Инструменты» — «gopls 0.24.0», «Delve 1.27.2»,
  «Расширение Go 0.58.0»; «Go», the kit's name — «Go 1.27.5», «gcc 14.2.0 и libc6-dev
  2.41»; «Система» — «Без Copilot, sudo и fixuid», «Пользователь ученика»;
  under the layers, in the container, «/workspace ← workspace/ курса» and
  «/cache ← кэш Go»; under Docker, in the machine's frame, «gradus» and
  «workspace/ курса». Every block on a layer is a step's name: the versions
  are drawn once. The words of the diagram, its layers, their colours in
  both themes and its versions are the kit's description's, not the
  interface's;
- «Что запускает тьютор», a card: «Тьютор запускает в контейнере курса
  только эти команды, с этими флагами. Другую команду или другой флаг gradus
  не запустит.»; a block drawn as a terminal, a line for each command of
  `kits/go/teacher.yaml` — `$`, its words, its flags in brackets in the
  list's order, a flag that takes a value as `[-run=…]`, and `[пути…]` —:
  `go test` with its fourteen flags, `go vet`, `go build [-race]`, `go run
  [-race]`, `gofmt -l`; under them «# каждая — в контейнере курса, без
  сети, не больше 2 минут», the `limit` of `teacher.yaml`; and under the
  block «[ ] — можно не писать», «=… — со значением: -count=1», «пути —
  папки, файлы и пакеты внутри папки, где запущена команда».

A command that only reads (entry 32), which no command of the boards' kits
is, has «# только читает» after its paths, in the colour of the block's
comment: `excalidraw-outline [пути…] # только читает` on the page of
«System Design». The card that confirms a kit writes it so too.

The commands are those of the binary as the boards were drawn: the page
takes them from `teacher.yaml` (entry 36), and the board follows them by
hand. The diagram is the kit's description, `kits/go/image/README.ru.html`,
which the board follows by hand too. The words of the tile's line and of
the description are the kit's own, `kits/go/kit.yaml`, and these are what
it is to hold.

The board draws the image built. Not built — any other state of
`/api/environment/{kit}` of the page's kit, a build under way among them —
the chip reads «Образ ещё не собран», with no mark, and the page is otherwise
the same: the sentence on where the image is built already says how. No board draws it:
the state is one chip, not a frame of its own as a state of the lesson's IDE
is.

A kit whose `kit.yaml` widens the boundary of its container (entry 44, a
name of gradus's short list in `widen`) has, in «Среда», under the sentence
on where the image is built, gradus's own line for each name — for
`namespaces` «Внутри контейнера можно создавать свои сети: интерфейсы,
мосты, задержки и потери, захват трафика, правила фильтра. Сети наружу у
контейнера по-прежнему нет.», for `tun` «Внутри своих сетей можно создавать
устройства TUN и TAP.», for `aslr` «Программа внутри контейнера может
отключить у себя случайное размещение адресов в памяти, ASLR, — так
работают ThreadSanitizer, MemorySanitizer и отладчик gdb.», for `perf`
«Программа внутри контейнера может считать аппаратные события процессов
контейнера — такты, инструкции, промахи кэша, — как это делает perf.
Счётчики всей машины и программ вне контейнера ей по-прежнему
недоступны.» —, and so has the card of the build of its image, by
gradus's words on the boundary. The board draws the Go kit, which widens
nothing, and no board draws such a line; its look is the code's task, in
the secondary colour of the sentence above it.

**Built since**, on 2026-12-13, by the agent, each to be reread and
overturned:

- The pages are gradus's, `/kits` and `/kits/{id}`. The page of a kit that is
  not there is not found, 404, as the page of a course that is not there: the
  server answers so before the interface is loaded.
- The tiles are a list, each a link to its kit's page, drawn as the board's
  tile. The picture is the kit's file `kits/go/kit.svg`, which gradus gives at
  `/api/kits/{id}/picture` and the board takes from the mockup's runtime. The name, what
  the kit is for, its description and its examples of courses are its
  file's, `kits/go/kit.yaml`, which the board follows by hand; the
  description of its environment, its `image/README.ru.html` — `README.html`
  in English —; the commands and their limit, `kits/go/teacher.yaml`'s. The
  other words — the line under the title of «Наборы», the heading of the
  examples and its line, «Начать курс» and the quotes of a request, the
  heading «Среда», the chip and the sentence under it, the line over the
  commands and the note under them — are the interface's, as the boards
  write them.
- The kit's description of its environment, since 2026-12-16 (entry 41):
  in Markdown, `README.md` and `README.ru.md`, drawn as the chat draws the
  tutor's words; in HTML, `README.html` and `README.ru.html`, in a frame of
  its own with no script, as wide as the card and as tall as the document,
  dressed by the page in the theme and the colours of the interface, again
  when the theme changes. A kit with none has the heading, the chip and the
  sentence alone.
- While the state of the image is read, and when `/api/environment/{kit}`
  cannot be read, the chip is not there: neither built nor not built is known.
- The limit is said in minutes when it is whole minutes, else in seconds, in
  the form that follows «не больше»: «не больше 2 минут», «не больше 1
  минуты», «не больше 90 секунд».
- A command after which no path may follow has no `[пути…]` in its line, as
  a command with no flag has no brackets of flags; no command of
  `teacher.yaml` takes no path today.
- A list of kits that cannot be read says «Не удалось загрузить наборы.
  Обновите страницу.», and a kit, «Не удалось открыть набор. Обновите
  страницу.», as «Мои курсы» and a course's page do. No board draws them.

The comparison of the screens: «Наборы» — the kits, as many as `kits/`
holds, the tooltip of «Наборы», the panel open, with no departure — and the
page of the kit «Go» — the image built, the page and the panel open; the
image not built, the board's chip drawn by a step of the mockup's in the
words above, since no board draws it. The page of the kit has one
departure since 2026-12-16: the board's diagram put into a frame of its own
before the snapshot, as gradus frames the kit's description, since an edge
drawn in a frame differs by a shade from one drawn on the page (entry 41). The departures of the other screens that drew «Наборы» on
the rail and in the panel in the secondary colour, and with no highlight
under the pointer, while it had no screen, are gone with them.

### A kit of the learner's own — `KitOwn.dc.html`

Drawn on 2026-12-22 by entry 45 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
chosen by the agent from drawings of each place at its size. The board is the
page of a kit whose folder the learner put into `kits/` by hand, «Haskell»,
which they confirmed before and which has changed since. From the top:

- the way back, as on the page of any kit; the kit's picture on the ground of a
  tile's picture, 112 by 72; its name, and beside it «Пользовательский», a
  filled mark with a figure of a person in the accent, and «Ждёт
  подтверждения» in the accent, with the mark of a warning; under them what
  the kit is for. The mark is filled, and a category is outlined, so that one
  is not taken for the other. Rejected: a line in the accent, the colour of
  «Ждёт подтверждения»; a blue strip, the colour of what the tutor added;
- «Проверьте набор», a card of one column, whose parts are: where the kit lies
  and that gradus does nothing with it yet; «Набор изменился после прошлого
  подтверждения», on the ground of what is added, with the files changed, new
  and removed, only for a kit confirmed before; «Что сможет запускать тьютор»,
  the synopsis of its commands, a long line going on under its words; «Что
  скачает сборка», the hosts, the time and the size, and «Так говорит сам
  набор.»; «Граница контейнера», in gradus's words, with those of each name of
  `widen` beside a line of the accent; «Файлы набора»; the warning, on the
  ground of the accent, right over the action, the last thing read before it;
  the action, «Подтвердить и собрать», and what exactly it confirms. Rejected:
  two columns, which part in height once a file is open, and are one in the
  chat all the same;
- a file is a line: an arrow, its path, its marks — «изменён» and «новый» in the
  colour of what is added, «невидимые знаки» in red, «не текст» — and its size
  at the right. The whole line opens the contents under it, on the console's
  ground, 360 pixels high at most, scrolled inside. A character that is not
  seen is drawn by its code, `U+202E`, on red, with a line over the contents
  that says so. In a narrow place the marks wrap under the path. A file that is
  not text does not open.

The page of a kit that waits has nothing else: no example with «Начать курс»
and no description of its environment, the kit's own words.

The kit's words — its name, what it is for, the hosts, the time and the size,
its paths and its files — are drawn as text alone, and its picture as an image,
where no script of it runs and nothing outside it loads.

**What no board draws**, in words:

- the warning says, of a kit that names no hosts, «Откуда она скачивает, набор
  не говорит.», and of one that says there are none, «Набор говорит, что она
  ничего не скачивает, но gradus этого не проверяет.»; and «Что скачает сборка»
  has one line for each, «Набор не говорит, что и откуда скачивает сборка.» and
  «Набор говорит, что сборка ничего не скачивает.» A kit of no command has
  «Тьютор ничего не запускает: команд в наборе нет.»;
- files changed while the learner read the card: the card is drawn anew, with
  «Файлы набора изменились, пока вы читали. Карточка обновлена: посмотрите её
  ещё раз.» under its heading, in the look of the warning, and the page goes
  there, whether the confirmation was refused or the learner came back to the
  page: the action confirms no card they were not led to;
- `kits.json` gradus cannot read: the same look over the card, what follows
  from it, and the reason;
- a kit gradus cannot read: its name is that of its folder, «Не читается» in
  red in the place of «Ждёт подтверждения», no picture, and a card with a red
  edge, «gradus не может прочитать набор», with the reason as the output of a
  build is drawn, in English, and where to mend it;
- a kit confirmed is the page of a kit, `Kit.dc.html`, with the mark beside
  its name. Until its image is built, «Среда» stands first, and the page scrolls
  to it once the learner confirmed. Its chip and what is under it: «Образ
  собирается», the step, the time, the bar and the output as
  `LessonBuilding.dc.html` draws them, and «Сборка идёт и без этой страницы. Её
  можно закрыть.»; «Образ не собрался», with the last lines and «Собрать
  снова»; «Образ ещё не собран», with «Собрать среду», or, with Docker missing
  or refusing, what `LessonNoDocker.dc.html` or `LessonNoAccess.dc.html` says
  and «Проверить снова». Built, the example of the kit stands under the line on the
  image, in the words and the look of the card in the chat, `ChatKit.dc.html`, but for
  their end, since no tutor is there: «…покажите эти строки тьютору в чате курса на этом
  наборе.» Passed, the chip says it: «Образ собран на этой машине, пример набора прошёл».
  An action that takes itself away leaves the focus at «Среда». Built, it stays where it is until the page is opened
  again, and then stands in its usual place.

The comparison of the screens: the card, and a file with a character not seen
opened. The kit is that of [tools/screens/ownkit.mjs](../../tools/screens/ownkit.mjs),
which the board follows by hand. No departure.

### The card of a kit in the chat — `ChatKit.dc.html`

Drawn on 2026-12-22 by entry 45 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
chosen by the agent from drawings of each state. The tutor shows the learner the
kit it wrote as a card in its turn, in the chat of the course and in that of the
lesson. The board is a sheet of the card's states, each at 772 and at 388 px, the
widths of the two chats, and not a screen: the chat around it is `Main.dc.html`'s
and the lesson's.

- **The head**, in every state: the picture of the kit, on the ground of a tile's
  picture; «Набор», and at the right what the card is now — «ждёт подтверждения»,
  «подтверждён», «заменён», «устарел» —, where «Цель курса» has its mark; the name
  and what the kit is for.
- **It waits.** The parts of the page of a kit, `KitOwn.dc.html`, in its words and
  look: what the tutor will run, what the build downloads, the container's boundary,
  the files, the warning over the action, «Подтвердить и собрать» and what it
  confirms. Every command is in sight, never folded. Of the files,
  `image/Dockerfile` stands by itself, with those that hold characters not seen; the
  others are under one line, «Ещё 8 файлов», with their size. Beside the action is
  «Попросить изменить», which opens the field with «Изменить в наборе: ».
- **A new version** of a kit confirmed before says so in the look of what is added,
  with the files changed, new and removed, and that every course on the kit gets it;
  **a kit over files the learner never confirmed** names the folder it replaces and
  where those files go.
- **Confirmed**, the card is its head and the build: the step, the time and the bar,
  with the output under «Вывод сборки», closed; «Образ не собрался», with the last
  lines and the actions of "A kit of the learner's own that failed"; or that
  Docker is missing, with «Проверить снова».
- **Its image built**, «Образ собран» and «Открыть набор» stand in one line, and under
  it the example of the kit, which gradus runs by itself: that it runs, muted; that it
  did not pass, that it did not end within the kit's limit, or that the container did
  not start, each in red, with the lines, what follows from it, «Отдать тьютору» and «Проверить снова»;
  that it has not run, muted, with «Проверить»; or that gradus could not run it, which
  is no fault of the kit. Passed, it is told in the one line, «Образ собран, пример
  набора прошёл», under which the link goes at 388 px. The actions are outlined, not
  filled: what the card is for is done. The lines are in the look of a failed build's,
  the last twelve. Rejected: the failure in the accent, the colour of what waits for the
  learner.
- **Replaced** by a later card of the same kit, it is its head alone, muted, and a
  line that says the last card is the one confirmed; **out of date**, the draft
  changed after it, it says so on the ground of the warning, with «Попросить показать
  снова», which opens the field with «Покажи набор ещё раз. ».
- **While the tutor works on the kit**, the skeleton of the card stands in its place:
  "Waiting for the tutor".

Rejected: the commands folded past the first ones, since the learner would confirm
what they did not see; every file in a line of its own, twice the height for a kit of
32 files; a board of a whole screen for each state.

**What no board draws**, in words:

- a card confirmed once, when the kit in the learner's folder is another version by
  now, or a later card of the course was confirmed: its head and «Открыть набор»,
  with nothing of an image. A card whose image is not built has «Образ ещё не собран» and «Собрать среду», and Docker that
  refuses the learner, what the page of the kit says;
- the files not read: «Не удалось прочитать файлы набора, поэтому подтвердить его
  пока нельзя. Обновите страницу.», the action muted; until they are read it is muted
  too, and while the tutor answers both actions are;
- with the state of the image not learnt, «Не удалось узнать, собран ли образ.» under
  the head and «Открыть набор», with «Проверить снова»;
- after an action that takes itself away the focus goes to the name of the kit, and
  the state of the image is a `status`, and so is what is said first of the example;
- gradus started again keeps how the example ended, not its lines: «Последние строки
  вывода:» goes, and «Проверьте снова, чтобы увидеть вывод.» stands in the place of the
  sentence on the tutor. Of a command that wrote nothing there are no lines either, and
  that sentence stays;
- a kit of no command has no example, and gradus starts its container alone: «Образ
  собран, контейнер набора запускается», «gradus проверяет набор: запускает его
  контейнер.» and «Контейнер набора ещё не проверен.»;
- the limit is that of the kit, in minutes where they are whole: «в 1 минуту», «в 5
  минут», «в 90 секунд»;
- a check that could not be asked for: «Не удалось проверить. Попробуйте ещё раз.»
  under the action.

The comparison of the screens takes the card alone, cut out of the chat it stands
in: at 772 px waiting, its files opened, out of date, replaced, confirmed with the
image building, with the output shown and not, and with no Docker, and built, with the
example passed, running, failed, given to the tutor, with no container, not run and not to be run;
a new version, its build failed, the return of the earlier one asked for, the failure given and
the earlier version put back; at 388 px, in the lesson, a new version, its build failed, the
return asked for and the failure given, and its example passed and failed; and at both the kit
deleted. The kits are those of
[tools/screens/ownkit.mjs](../../tools/screens/ownkit.mjs), which the board follows
by hand. No departure. It does not take the kit over files never confirmed, whose
look is the new version's, nor
an example past its limit, for which it would wait the two minutes of the kit.

### «Наборы» with the learner's own — `KitsOwn.dc.html`

Drawn on 2026-12-22 by entry 45 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
chosen by the agent from drawings of the variants. It is `Kits.dc.html` with
three kits of the learner's own among those of `kits/`, each by the name of its
folder: «Elixir», confirmed, its example not passed; «Haskell», which waits; and a folder, «Мой набор»,
gradus cannot read. With no kit of the learner's own «Наборы» is `Kits.dc.html`.

- **The mark** «Пользовательский», with the figure of a person in the accent,
  lies over the upper left corner of the picture, on the ground of the page: a
  category is outlined and stands under the picture, so one is not taken for the
  other. Rejected: a line in the accent over the categories, the colour of «Ждёт
  подтверждения»; a blue strip under the picture, the colour of what the tutor
  added.
- **What the kit waits for** is a line under what it is for, with the mark of a
  warning: «Ждёт подтверждения» in the accent, «Не читается» in red. A kit
  confirmed has none, but one whose example did not pass: «Пример не прошёл», in red
  too, chosen over the accent, which is of what the learner is asked for. One that cannot be read has, in the place of its picture,
  a folder with a cross and `kits/` with the folder's name, no category, and
  «gradus не может прочитать этот набор. Причина — на его странице.»: the reason
  is long, and in English but for a fault of the YAML.
- **The filter** has «Пользовательские», with the same figure, right after «Все»,
  only where there are such kits. «Все» and the categories count them too, and a
  category only they name has its button. Pressed, the figure takes the colour of
  the button's words.
- **«Создать набор»**, on this board and on `Kits.dc.html`, stands to the right
  of the title, in the look of «Новый курс» of «Мои курсы», and opens the start
  screen. Rejected: a tile at the end of the grid, which has to be scrolled to,
  and which the filter would hide or mix with the kits.

**What no board draws**, in words:

- the start screen after «Создать набор» is `Start.dc.html` with «Создай новый
  набор и курс на нём. Хочу изучить » in its field, the caret at the end and
  nothing sent. The address forgets it at once, so a reload opens the field empty
  and the browser's back returns to the kits;
- `kits.json` gradus cannot read, over the filter: the same words, in the same
  look, as on the page of a kit; and the folder of the kits it cannot read, so
  too: «gradus не смог прочитать папку `kits` с вашими наборами. Пока она не
  читается, их нет в списке: IDE курсов на них не запускается, а тьютор не
  выполняет команды.», with the reason;
- the long name of a folder is cut after its third line;
- «Контейнер не запустился», in the place of «Пример не прошёл», of a kit whose
  container did not start. An example past its limit is one that did not pass; one that
  passed, runs or has not run has no line;
- the kits are read anew when the learner comes back to the page; what it shows
  stays until the answer, and where there is none.

The comparison of the screens: all the kits, and the learner's own alone, their
button pressed. The kits are those of
[tools/screens/ownkit.mjs](../../tools/screens/ownkit.mjs), which the board
follows by hand. No departure.

### The lesson on a Docker that does not hold the limits — `LessonNoLimits.dc.html`, `LessonNoSwapLimit.dc.html`

Drawn on 2026-12-23 by entry 44 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
"Decided in the task of the limits that hold", by the agent, in the look of the
boards beside them; they are of this folder, not of the owner's canvas. All but
the main area is the boards' of the lesson with the IDE.

- **`LessonNoLimits.dc.html`**, the card of `LessonNoDocker.dc.html` in other
  words: «Docker не ограничивает контейнеры»; «Docker на этой машине не может
  ограничить ни память контейнера, ни число процессов в нём. Без этих пределов
  программа урока, вышедшая из-под контроля, заняла бы всю машину, поэтому gradus
  не запускает контейнер курса.»; «Пределы Docker ставит через cgroup, и
  контроллеры memory и pids ему здесь недоступны. Строки о cgroup и
  предупреждения покажет команда в терминале:», `docker info`; «Проверить
  снова»; «Чат с тьютором работает и без IDE.»
- **`LessonNoSwapLimit.dc.html`**, the strip of `LessonKitLives.dc.html` with no
  link: «Docker на этой машине не ограничивает swap: программа, которой не
  хватит памяти контейнера, займёт его и может замедлить всю машину.»

**What no board draws**: a Docker that lacks one of the two limits, whose card
names that one alone; both strips, of the kit and of swap, one under the other;
and a kit with no web interface, whose container runs with no word of swap on the
page.

### The lesson on Podman, and on a rootless Docker — `LessonPodman.dc.html`

Drawn on 2026-12-23 by entry 35 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
"Decided in the task of Podman", by the agent; it is of this folder, not of the
owner's canvas. It is `LessonNoDocker.dc.html` in other words: «Вместо Docker
здесь Podman»; «За командой docker на этой машине стоит Podman. IDE урока и
проверки тьютора работают в контейнере курса, а gradus запускает его только в
Docker.»; «Установите Docker и запустите его службу. Что стоит за командой
docker, покажет она сама:», `docker version`; «Проверить снова»; «Чат с тьютором
работает и без IDE.»

**What no board draws**, in words: the same card on a rootless Docker. «Docker
работает без прав root»; «Docker на этой машине запущен без прав root
(rootless). Программы контейнера получают в нём номер другого пользователя и не
могут записать файлы в папку курса, поэтому gradus не запускает контейнер
курса.»; «Запустите службу обычного Docker и переключитесь на неё командой ниже.
Если Docker выбран переменной DOCKER_HOST, уберите её и снова запустите
gradus.», `docker context use default`. And both on the page of a kit of the
learner's own and on its card in the chat, before a build: the text, what to do,
the command and «Проверить снова», with no heading.

### The lesson on a kit gradus may not use now — `LessonKitWaits.dc.html`, `LessonKitLives.dc.html`

Drawn on 2026-12-22 by entry 45 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
chosen by the agent from drawings of the places. The course's goal names a kit
of the learner's own, the folder `kits/haskell`, whose files have changed. All
but the main area is the boards' of the lesson with the IDE; the panel's tasks,
«Проверить» and the chat work.

- **`LessonKitWaits.dc.html`**, no container of the kit: a card in the IDE's
  place, as those of its other states. «Набор курса ждёт подтверждения»; «Набор
  `kits/haskell` сейчас не подтверждён: обычно потому, что его файлы
  изменились. Пока вы его не подтвердите, IDE не запускается, а тьютор не
  выполняет команды.»; «Открыть набор», the page of the kit; «Чат с тьютором
  работает и без IDE. Код урока цел: его файлы лежат в папке курса.» The words
  do not say that the files did change: a `kits.json` that cannot be read
  leaves a kit not confirmed too. The code of a task that names a file has no
  line under it: nothing shows a file then.
- **`LessonKitLives.dc.html`**, the container of the version confirmed earlier
  still running: the IDE stays, and over it a strip on the ground of the accent,
  «Набор курса ждёт подтверждения. IDE работает на версии, подтверждённой
  раньше, а тьютор пока не выполняет команды.», with «Открыть набор» at its
  right. Rejected: the card in the place of a living IDE, which would take the
  learner's code from under their hands.

**What no board draws**, in words:

- the image of a kit of the learner's own not built, the card of
  `LessonNoImage.dc.html`, but for its promise of exact versions and checks, which
  gradus does not make of such a kit: in its place stand the words over the
  action of the kit's own card («Сборка выполнит Dockerfile набора с доступом в
  интернет и в вашу локальную сеть. …»), and the hosts are listed only where the
  kit names them;
- a kit gradus cannot read, the same card, its mark and «Среда курса» in red, as
  of a state that stops the IDE through a fault: «Набор курса не читается»;
  «gradus не может прочитать набор `kits/haskell`. Причина — на его странице.
  Когда набор прочитается, курс продолжится.»; «Открыть набор»;
- a kit that is gone, in red too: «Набора курса больше нет»; «Папки
  `kits/haskell` нет среди ваших наборов. Верните её на место, и курс
  продолжится. Или попросите тьютора в чате пересмотреть цель: он выберет другой
  набор.»; «Открыть «Наборы»», for it has no page. Of a kit of the binary, which
  another version of gradus had, by its id: «В этой версии gradus нет набора
  `forth`. Запустите версию, где он есть, и курс продолжится. …»;
- the strip of either, its mark in red: the card's heading, then the same words
  on the version confirmed earlier;
- while the container starts, the card of `LessonStarting.dc.html`, with no
  strip: a few seconds later the IDE runs, and the strip comes;
- in a narrow place the strip's link stands under its words;
- the link opens in a tab of its own, with a hint that says so: the lesson keeps
  its IDE, the edits in it and what is typed in the chat;
- the frame of the IDE is not loaded again as the strip comes and goes. Once
  another version is confirmed, the page starts its container as it starts any —
  after its build, if it needs one —, and the IDE of the earlier version goes;
- the lesson asks for the kit when the learner comes back to it, as the page of a
  kit does. It is not told of a change of the folder while the learner stays in
  the lesson, nor where they come back from another window right into the IDE's
  frame, whose focus is not the page's: the strip comes with their next return to
  the page.

The comparison of the screens: the card, and the strip. The course is had on a
copy of the kit «Go» under the name of the boards
([tools/screens/ownkit.mjs](../../tools/screens/ownkit.mjs)). The departures are
the lesson's: the course's name, and the workbench in a frame of another origin.

### A kit of the learner's own that failed — `ChatKit.dc.html`, `LessonKitFailed.dc.html`, `LessonKitFallen.dc.html`, `KitOwnFailed.dc.html`

Drawn on 2026-12-22 by entry 45 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
chosen by the orchestrator of the work from drawings of each place. What the learner does
about a failure is on the card of the kit in the chat, in the IDE's place in the lesson
and on the page of the kit, in the same words.

- **The image did not build**, on the card and in the lesson: under the lines «Причина
  может быть в Dockerfile набора. Тьютор получит шаг, код выхода и конец вывода, поправит
  набор и покажет новую карточку. Если не ответил один из адресов, соберите снова: пройденные
  шаги Docker сохранил.»; then «Отдать тьютору», filled, «Собрать снова», outlined, and, as
  a link, «Вернуть прежнюю версию», only where the version replaced has its image still.
- **The return asks once more** in its place, under the other actions, by a line of the accent at its left:
  «Вернуть прежнюю версию?», «Вернётся прежняя версия набора, собирать её не нужно. Та, что
  не собралась, удалится.», «Вернуть» and «Отмена». The other actions stay over it. Rejected:
  a dialog over the page, since nothing is lost that the tutor could not write again.
- **Put back**, the card in the chat has «Открыть набор» and «Прежняя версия снова на месте,
  неудачная удалена.»; the lesson goes on with its IDE, and the page of the kit shows the
  image that is there.
- **Given to the tutor**, the sentence and the action give way to «Эта ошибка у тьютора.
  Поправленный набор придёт в чат новой карточкой, её нужно будет подтвердить.»; «Собрать
  снова» and the return stay.
- **The example did not pass**, or passed its limit, or its container did not start:
  «Отдать тьютору» beside «Проверить снова», both outlined, and the same sentence once given.
  They stand in a row, and one under another where the words do not fit.
- **In the lesson, the container ends as it starts**, `LessonKitFallen.dc.html`, as it did
  for the example: «Код урока цел: сохранённые файлы лежат в папке курса. Контейнер не
  запустился и при проверке набора. Тьютор получит код и конец вывода, поправит набор и
  покажет новую карточку в чате.»; «Отдать тьютору», filled, and «Перезапустить», outlined.
- **On the page of the kit**, `KitOwnFailed.dc.html`, no tutor is there: «Собрать снова»,
  filled, and the return.

**What no board draws**, in words:

- «Отдать тьютору» is not there, nor its sentence, where gradus would refuse it: the build
  ended with no code of a step, the tutor of the course does not write kits, as in a course on
  a kit of the binary, or the lines went with an earlier gradus. «Собрать снова» is filled then;
- while the tutor answers, «Отдать тьютору» is muted. Refused for that all the same:
  «Сейчас не отдать: тьютор ещё отвечает.»; not given for another reason: «Не удалось отдать
  ошибку. Попробуйте ещё раз.»; not put back: «Не удалось вернуть прежнюю версию. Попробуйте
  ещё раз.», each under the actions, in red. Where the kit is another by now, the place asks
  what it is, and shows that;
- one of the actions at a time: while one is on its way all are muted;
- the second step takes the focus as it opens; «Отмена» and Escape close it, and the focus
  goes back to «Вернуть прежнюю версию». An action that takes itself away leaves the focus at
  the name of the kit, at «Среда», or at the heading of the card in the IDE's place;
- in the lesson a failure given opens the chat in the panel, where the tutor answers;
- the card says that the earlier version is back until the page is opened again; then it is
  a card whose kit is another version by now: its head and «Открыть набор»;
- a container of such a kit that had started and ended later, or whose example had passed, is the card of
  `LessonFallen.dc.html`, with «Перезапустить» alone: nothing says the kit is at fault.

The comparison of the screens: the states of the card as "The card of a kit in the chat"
lists them; the two boards of the lesson, whose course is had on a copy of the kit «Go»
under the name of the boards, the first with the kit of
[tools/screens/ownkit.mjs](../../tools/screens/ownkit.mjs) confirmed in its place; and the page.
The departure of the lesson's boards is the lesson's: the course's name.

### The deletion of a kit of the learner's own — `KitDeletion.dc.html`, `KitsOwn.dc.html`, `KitOwn.dc.html`, `ChatKit.dc.html`

Drawn on 2026-12-22 by entry 45 of [docs/DECISIONS.md](../../docs/DECISIONS.md),
chosen by the agent from drawings of each state in both themes. The learner deletes a kit
of their own by the menu a course has ("«Мои курсы», with courses"), and a dialog of the same
look asks first. A kit of gradus has no menu.

- **On the tile** the button «…» stands under the picture, at the right end of the line of the
  categories, which ends before it, 8 px from the edge of the tile (until 2026-12-23 in the upper right
  corner of the picture, which it hid). It is no part of the link the tile is. The
  menu opens under it, at its right edge, over the tiles below. **On the page** it stands at
  the right end of the line of the name. Every kit of the learner's own has it: one that waits,
  one gradus cannot read, one whose image did not build.
- **The dialog**, 520 px, says what goes: the kit's name, its folder in the code font and, in
  Docker, its image and cache; of a kit Docker holds nothing of, the folder alone; the files of it
  gradus kept, never confirmed; and that the build of its image is interrupted. Then the
  courses on it, five at most, those changed last first, each a line on a ground that is cut, «и ещё
  7 курсов» under them; and what becomes of them: they stay, with no IDE and no commands until a
  goal with another kit. «Отмена», outlined, and «Удалить», filled with the colour of a deletion.
- **What goes with it is asked as the dialog opens**: until the answer two lines of a
  skeleton stand there, and «Удалить» is muted. Not learnt: «Не удалось узнать, что уйдёт
  вместе с набором. Попробуйте ещё раз.» in red, with «Попробовать ещё раз», outlined, in the place
  of «Удалить».
- **Under way**, a ring in «Удалить», and nothing closes the dialog. **Not deleted**, a line in
  red over the actions, and «Удалить» may be pressed again.
- **Deleted, but Docker did not answer, or refused**: the same dialog, «Набор удалён», with the names
  in Docker of what may be left, in a block of code, and what gradus does about it. «Закрыть» and
  «Попробовать ещё раз», both outlined: nothing here is of danger any more.
- **The card of the kit in the chat** is then the head of a card replaced, pale, with no mark, and
  «Набора больше нет» in the place of the state of its image: no «Открыть набор», no action.

**What no board draws**, in words:

- the focus is on «Отмена» as the dialog opens, and at its title once an action of it is over; closed
  with nothing deleted, it is on «…» again; after a deletion, on the tile in the place of the one
  that went, or on the last;
- «Наборы» drop the tile at once. With the last kit of the learner's own the filter goes to «Все»;
- the page of the kit leaves for «Наборы», with the filter it was opened from;
- what was left asked for again and not removed: «Не удалось убрать остальное. Попробуйте ещё раз.»;
- «Удалить» of the menu is muted while the earlier version is put back, or the kit is confirmed;
- in a low window the dialog scrolls within itself; a long name of a kit goes on to the next line.

The comparison of the screens: the menu open on a tile and on the page of the kit that waits; the
dialog alone in each state but that of the skeleton, a moment, gradus's answers given by the
comparison; and the card at 772 and at 388 px, its kit deleted by the gradus of the comparison. No
departure.

### «Настройки» — `Settings.dc.html`

Drawn on 2026-12-14 by the owner's remark: one more item of the menu, at
the bottom left, the settings of the application — the language, the theme
and the model. Of three looks drawn in Claude Artifacts, the owner chose the
cards of a kit's page; of two icons, the gear (DECISIONS.md, entries 25 and
27). The page holds the model and, since the same day, the language and the
theme of the interface (entry 24).

- The title «Настройки», and the card «Модель» in the column and the colours
  of a kit's page.
- A tile for each provider, four in a row, a ring on its right filled with
  amber once chosen, the chosen tile edged in amber: «Claude Code» — «Ваш
  Claude Code, по вашей подписке»; «Codex» — «Ваш Codex, по вашей
  подписке»; «API OpenAI» — «OpenAI, OpenRouter, Ollama, llama.cpp»; «API
  Anthropic» — «Anthropic или Ollama».
- Under them, two fields, «Модель» and «Адрес API», in the font of code.
  Empty, the model says what the provider takes without one — «модель Claude
  Code по умолчанию», «название модели у OpenAI», «название модели у
  провайдера» —, and the address says the API's own, or «только для API»,
  dimmed, for an engine.
- A line under them: «Пусто — модель Claude Code по умолчанию.» for Claude
  Code, then for every provider «Новый выбор — со следующего ответа
  тьютора.» For the API kept, a chip: «Ключ — из переменной GRADUS_API_KEY»,
  or «Запросы — без ключа: GRADUS_API_KEY не задана или оставлена API, с
  которым запущен gradus».
- One choice is sent at a time: one made while another is on its way waits,
  and only the last of those is sent after it.
- No button: a tile is kept when it is chosen, a field when it is left or by
  Enter, and the head of the card says «Сохранено» with an amber check. A
  provider that needs a model waits for it: «Укажите модель: без неё Codex
  не позвать, и выбор не сохранён.» A choice gradus refuses: «Не сохранено:»
  and what gradus said; one it cannot keep: «Не удалось сохранить.
  Попробуйте ещё раз.»; settings that cannot be read: «Не удалось загрузить
  настройки. Обновите страницу.» No board draws these.
- Under the card of the model, the card «Язык», of its look: «English» and
  «Русский», each in its own words, two segments in a frame of the page's
  colour, the one in use filled with amber, its words dark and bold. A choice
  is kept at once, the head of the card saying «Сохранено», and every screen
  turns to it; one gradus cannot keep: «Не удалось сохранить язык.
  Попробуйте ещё раз.», the language as it was.
- Under the card of the language, the card «Тема»: two small screens of
  168 × 96, each in its own theme's colours whatever the page's — a rail, a
  line, a card and a shorter line —, with its name under it, «Тёмная» and
  «Светлая», the one in use edged with amber and its name bold; under them
  «В ней же IDE урока и код в чате.» A choice is kept at once, the head of
  the card saying «Сохранено», and every screen turns to it, and the IDE of a
  lesson as it loads; one gradus cannot keep: «Не удалось сохранить
  тему. Попробуйте ещё раз.», the theme as it was.

The board draws Claude Code chosen with no model, as a gradus started with
no flag has it, Russian chosen, the language the boards are drawn in, and the dark theme,
the one they are drawn in. The comparison of the screens: the page, the tooltip of
«Настройки» and the panel open, with no departure.

### Waiting for the tutor — `Waiting.dc.html`

Drawn on 2026-12-15 by the owner's remark on the stand: while the tutor
worked, the screens wrote a line — «Тьютор пишет…», «Тьютор готовит
урок…», «Тьютор проверяет решение…», «Схема рисуется…», «Удаляется…».
Of three looks drawn in Claude Artifacts — three dots everywhere, a look of
its own for each place, a shine over the words — the owner chose a look of
its own for each place, with no counter of the time (DECISIONS.md, entry
39).

- **The tutor's answer in the chat**, from a call's start to its first
  words: three amber dots of 7 px where the words will stand, rising and
  brightening one after another, 1.2 s a wave.
- **A lesson being prepared**, in the lesson's area: its skeleton — a bar
  of a title, three lines, the last shorter, and a block of code —, in the
  colour of a hovered item, a shine passing over it every 1.6 s.
- **A check**, in the panel of the tasks and in the card of the lesson in
  the chat: a quarter of a ring turning inside «Проверить», muted as the
  button is, and under the actions a bar of 3 px with an amber piece
  running along it, 1.4 s a run.
- **A picture being drawn**, a block of SVG the tutor still writes: the
  frame of a picture, 16 : 7, with a sketch of two boxes and a link drawn in
  it again and again, the shine passing.
- **A course being deleted**, and a kit of the learner's own since 2026-12-22: the quarter
  of a ring turning in «Удалить», which keeps its width, in the button's colour.
- **A kit being written**, in the chat, since 2026-12-22 (entry 45): the skeleton
  of its card — the picture, the name, a line of its purpose and the rows under
  them —, with the same shine, under the tutor's words from the first time it reads or writes a
  kit until the card stands there or the call ends. `ChatKit.dc.html` draws it,
  beside the card.

Each place is a `status` whose words, the old line, a screen reader reads
and no one sees, given once the status is in the page; the button of the
deletion is named «Удаляется…», and a status of the dialog says it too. With
less motion asked by the system nothing moves: the dots, the bar, the ring
and the skeleton stand, and the sketch is drawn whole. The board draws the
dark theme; the light one takes its colours from `web/src/theme.css`, the
shine there white on the light ground.

The comparison of the screens takes each place alone, as the piece of a
screen the board draws it in, marked there by `data-place`, with no motion,
in a course whose tutor is held at that moment, and with no departure; the
skeleton of a kit's card it takes from `ChatKit.dc.html`, at both widths. For
that the board was drawn anew on 2026-12-23, by gradus as it is: around the
motion, which stayed as the owner chose it, the pieces had been drawn by hand
at the width of a third of the board, and the screens had gone on since. What
changed on it, each as gradus draws it:

- **every piece** at the width it has on its screen: the chat 820 px, its turn
  and its card 772 px, the lesson's area 480 px and the panel of the tasks
  419 px, as in a window of 900 px, the dialog 520 px; two columns, not three,
  and the board is 1322 px high;
- **the answer in the chat**: the chat's own margins, 32 px over the message;
- **the lesson**: the block of code of its skeleton 96 px high, not 72 px;
- **the picture**: 10 px under the words over it, not 14 px; the code in them
  with 5 px at its sides, not 6 px;
- **the check in the tasks**: the whole panel — the mark and the title of the
  lesson, «Об уроке» with its task, and «Ещё 1 задача» after the current one,
  which the board left out —; the words of the tasks 15 px, not 14 px, those of
  the one done muted; its mark with its tick, and the number of the current one
  in an amber ring of 22 px, not a grey one of 20 px; a line over the actions,
  8 px from them to the bar, not 12 px; «Пропустить» in the weight of the
  buttons, 500;
- **the check in the chat**: the card with its edge, its title 17 px, not
  18 px, and the theory, the task and its steps, which the board left out;
- **the deletion**: the dialog's title 24 px, not 20 px, the cross that closes
  it, 22 px between its parts, not 16 px, and 10 px between its buttons, not
  12 px.

### The look

- A dark theme: the page `#0F1114`, the panel and the cards `#181B20`, a
  hovered or current item `#23272E`, borders `#2F353E`.
- Text `#ECEEF1`, secondary text `#A3ABB6`.
- One accent, amber `#F2B866`, with dark text on it; light blue `#8DB8FF` for
  what the tutor added; `#FF9B8F` for «Удалить» and a failed test.
- Inter for the interface, JetBrains Mono for code.
- A light theme, since 2026-12-14 by the owner's choice (entry 24), which no
  board draws: the page `#F7F8FA`, the panel and the cards `#FFFFFF`, a
  hovered or current item `#ECEEF2`, borders `#DADEE4`; text `#1C2024`,
  secondary text `#5C6570`; amber `#F2B866` still for what it fills, with
  dark text on it, and `#A5620C` for amber text and lines; `#2F6FD6` for what
  the tutor added, `#C8382A` for «Удалить» and a failed test. The card of a
  course on «Мои курсы», which the boards draw with no edge, has the edge of
  the other cards there, `#DADEE4`, by the owner's remark of 2026-12-14: white
  on the light ground it all but vanished. The code of the
  tutor's text and the IDE are in «Default Light Modern» then. Every colour
  of both themes is a variable of `web/src/theme.css`.
- The field of the request and the chat's field, by the owner's decisions of
  2026-12-13, which the boards do not draw:
  - no ring of the focus around their text: inside the rounded field the
    browser's ring looked wrong. The caret shows the focus. The boards keep the
    browser's ring, `outline-offset: 6px`, and the comparison of the screens
    takes it off them;
  - each grows downwards with its text, as ChatGPT's does, line by line, as a
    long text wraps or Shift+Enter breaks a line, with its button at the
    bottom, up to 40 % of the window's height for the request and 30 % for a
    message, past which it scrolls; Enter sends, as before. The boards draw a
    field of one line, which scrolls a long request; the comparison draws the
    request of the first example in a field grown to it.
- Every target is at least 44 × 44 px, and every control is a real `button`,
  `a`, `input` or `textarea` with its label.
- The screens are fluid, drawn at 1440 px wide. No narrower width was looked
  at, but for the graph of the course's page, chosen at every width of its
  column (entry 32, 2026-12-13).

The arrangement of the parts follows interfaces the owner showed as samples;
the colours, the icon and the words are gradus's own.

## What the owner decided

Decided on 2026-12-06, in the session that drew the mockup. Of all of it,
[docs/DECISIONS.md](../../docs/DECISIONS.md) holds so far what was put off,
as entry 22, decided since by entry 34, where the IDE stands in the page, as
entry 24, until entry 31 decided otherwise — no kit's container, no IDE, the
learner's own editor — and entry 35 brought the IDE back, from a container
of the course, the rail and a
request that is a subject and a goal, as entry 25, a course's state as a
folder with its journal, as entry 28, the chat with its widgets, the finish
written down and confirmed and the model finding out the starting level, as
entry 29, the route built by the model from the goal and drawn whole to the
finish, the lesson, «Проверить» and «Пропустить», and the states of a node,
as entry 32, and a note that names the entries the rest puts in question.

**The product**

- **The value**: gradus brings one person from their present level to their
  goal by the shortest way, and at every step checks by doing that the skill
  is there. Three parts: a route for this learner and this goal; the tool
  holds the route, not the learner; proof instead of a feeling.
- **A request is a subject and a goal**, and the product has a finish. The
  example, the first one to serve: a course of concurrency in Go from the
  basics to an advanced level.
- **The finish is written down and confirmed** by the learner: what they will
  be able to do. The mockup shows it as the widget «Цель курса». The earlier
  word for it, «договор», is not used.
- **The model decides how to learn what the learner knows**, as it decides
  the rest of the pedagogy: gradus gives it a light contract, and a later
  model may find a better way. The tutor asks in the chat, through widgets.
- **The whole graph to the finish is shown**, its far part as large topics.
  It is an approximate way, which the tutor rebuilds; the learner changes it
  by asking the tutor, not by hand.

**Kits**

- **A kit («набор») is for a subject area; the course is the model's.** A kit
  is what stays the same for an area: the image with the toolchain and the
  IDE, the tutor's prompt, the commands it may run. One kit serves many
  courses.
- **Everything runs in the kit's container**: the core, the toolchain and the
  IDE. The binary is in the container.
- **A course's state is a folder on the learner's machine**, mounted into the
  container.
- **The registry of kits is a list in a file.** The model chooses a kit by
  the request, and the learner confirms it.
- **The first version has one kit, `go`**, with the IDE in the browser. A dev
  container is the format the kit's environment is described in; opening a
  kit in the learner's own editor is for later.
- **No program of gradus on the learner's machine yet**: the container is
  started by one `docker run`. A CLI comes when it is needed.

Decided otherwise on 2026-12-08, entry 31 of
[docs/DECISIONS.md](../../docs/DECISIONS.md): no kit's container and no
image for now. gradus is a binary on the learner's machine, the model's
commands run there in a sandbox of the OS, and the learner writes code in
their own editor; a kit is a folder in the binary. A kit for an area, its
registry and the model choosing it stand as above, for when there is more
than one.

Decided since on 2026-12-09, entry 35: the IDE in the browser comes back,
code-server, from a container of the course that gradus builds on the
learner's machine from a Dockerfile in the binary. The container holds the
IDE and the subject's toolchain, not gradus and not an engine, and the
model's commands run in it, in place of the sandbox of the OS; the core
stays a binary on the machine, and Docker becomes a requirement of it. The
kit's container of the points above, with the core in it, stays rejected.

**The interface**

- A rail of icons with tooltips, which opens into a panel; the application's
  icon opens it.
- A course is created by the dialog — a name, what and why, context — and its
  details are settled in the chat.
- «Мои курсы» lists the courses; a course opens its page, with the graph from
  top to bottom, the progress and «Продолжить урок».
- The lesson is the IDE with a chat that can be hidden, and no graph. Entry
  31 keeps the chat and drops the IDE: the learner's own editor. Entry 35
  brings the IDE back: code-server in an iframe, beside the chat, in the
  whole main area (`Lesson.dc.html`).
- The catalogue of kits is named «Наборы».
- Decided on 2026-12-13, entry 25 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md): the panel holds no
  «Недавние», as the list repeated «Мои курсы»; every board draws the panel
  without it.
- Decided on 2026-12-13, entry 36 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md): a kit's tile shows the
  kit's picture, not its id; the picture of «Go» is the word «Go», bold,
  in the blue of the language, chosen from drawings on the tile itself.
  `Kits.dc.html` draws it; the kit's page shows none.
- Decided on 2026-12-17, by the owner, entry 41 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md): the tile shows no name
  under its picture, which writes it, and its line says what the kit is
  for, a line of each kit's own, not «Курсы по Go: решения тьютор
  проверяет запуском, а не на глаз.» repeated by every kit.
- Decided on 2026-12-13, entry 32 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md): the graph of the course's
  page by lines — a node a row, its title whole, the tracks between the
  nodes on the left, a station a node, the travelled ones amber —, as wide
  as the column at any width of the window, with no scroll to the side; the
  finish a dark card with a flag and the abilities in columns. Chosen from
  drawings at the page's size, a control of its width on them.
  `CourseHome.dc.html` and `FinishHome.dc.html` draw them.
- Decided on 2026-12-13, entry 36 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md), by a second remark: the
  kit's page draws its environment as a diagram of layers — the frames of
  the machine, Docker and the course's container, and in it the layers
  «IDE», «Инструменты», «Go» and «Система», each in a colour of its own,
  with the Dockerfile's steps on them —, in place of the cards «Среда» and
  «IDE»; and what the tutor may run as a terminal's synopsis, in place of
  the table. Both chosen from drawings at the page's size. `Kit.dc.html`
  draws them.
- Decided on 2026-12-13, entry 25 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md), by a remark on the lesson:
  the lesson's page has no rail and no panel; its top line, the IDE and the
  chat take the window from its left edge, and the arrow of the top line
  leads back to the course's page. code-server's own bar of icons in the
  IDE stays. `Lesson.dc.html` and the boards of the IDE's states draw it.
- Decided on 2026-12-13, entries 24, 32 and 35 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md), by a remark on the lesson's
  chat: the tutor's words are drawn by their Markdown, by TanStack Markdown;
  the lesson is in three areas — the lesson or the IDE in the main area, the
  tasks and the chat in a panel that hides —, opened by a menu of icons in
  the top line; «Проверить» is in the tasks, always in sight; the task has
  steps, which the tutor's verdict marks. A ready chat in place of gradus's
  was rejected. The eight boards of the lesson draw it.
- Decided on 2026-12-14, entry 37 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md): a course is deleted —
  its folder erased whole after a dialog — from the menu «…», which has
  that item alone, and there is no archive. A call of the model under way
  is interrupted. No board draws the dialog, nor the menu on the course's
  page and in its chat: "«Мои курсы», with courses".
- Decided on 2026-12-14, entries 24 and 35 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md), by the remark on the
  tutor's diagrams: a mechanism better shown in motion is a page the tutor
  writes, `show_page`, shown in an area of the lesson of its own, «Страница»
  of the menu of icons, and opened from its card in the chat; a frame of
  gradus's sandbox that reaches neither the network nor gradus. Chosen from
  three places drawn at the lesson's size
  (https://claude.ai/artifact/CC3dPgWAWp2W9nwFwUN7VB): the page in the theory
  and a window over the lesson were rejected. The eight boards of the
  lesson draw the icon and the card; `Lesson.dc.html` the page.
- Decided on 2026-12-15, entry 40 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md), by a remark on the stand: a
  lesson gives its tasks, its steps, one at a time — those done or skipped
  and the current one, «Ещё N задач» for the rest, «Задача k из n» —, and
  «Проверить», the verdict and «Пропустить» are on the current task; the
  lesson closes on its last task. The eight boards of the lesson draw the
  second task current and the first check «Верно» on the first; the
  count of `Waiting.dc.html` is «Задача 2 из 3».
- Decided on 2026-12-15, entry 40 of
  [docs/DECISIONS.md](../../docs/DECISIONS.md), "the description of each task
  on its step": on a lesson of steps the task, the lesson's `task` that stands
  above every task, is labelled «Об уроке», and the description of each task
  is on its own step, seen when it is current. The eight boards of the lesson
  label it so; a lesson of no steps keeps «Задача».

**Put off by the owner**: which comes first when the two clash, speed or
proof — for instance when a learner says "I know this, skip it". It is entry
22 of the decision log, decided on 2026-12-09 by entry 34: "What is open", 2.

## Where the documents differ

The table is what was found, not a proof that nothing else differs. A task
that meets a conflict between the mockup and a document that is not in it
stops and asks just the same, and the conflict is added here. A difference
the documents take in leaves the table: on 2026-12-07 entry 25 of the
decision log took the rail and its panel, and a request that is a subject and
a goal; on 2026-12-08 entries 28 and 29 took several courses, each a folder,
the finish written down and confirmed, and the starting level, and narrowed
the rows of the pages and of what the tutor answers to what is left of them;
the same day entry 31 took where code runs and where the learner writes it —
the learner's machine with a sandbox of the OS, their own editor — and with
it the rows of the kit's container, the IDE in the browser, the model's
commands in the container and the IDE of the kit, and narrowed the row of
what is pulled to the clone of a repository; the same day entry 32 took the
route and the lesson — the pages of the course and of a lesson, the whole
graph, the graph built from the request's goal, «Проверить» and «Пропустить»
— and with them four rows, and narrowed the row of the check by doing to the
words that promise it; the same day entry 26 took those words, «Решения
проверяются запуском, где это возможно» of «Мои курсы» with no course, and
the row with them. On 2026-12-09 entry 35 brought the IDE in the browser
back, from a container of the course that holds it and the toolchain, not
the core: the lesson of this mockup stands again, but for how the page holds
the IDE and its states, which the frame of the lesson draws since, in the
boards of the lesson with the IDE ("A lesson", "What is open", 9 and 10).
On 2026-12-13 entry 36 took the
catalogue of kits, «Наборы», as a page that only shows the kits built into
the binary and launches nothing, which entry 8 does not reject, and the row
with it; the registry of kits, a list in a file, stays open with more than
one kit ("What is open", 8). On 2026-12-14 entry 37 took the deletion of a
course — its folder erased whole, its journal with it, and no archive —,
and the row with it; the same day entry 35 put Delve into the image, whose
Dockerfile has nine steps since, as the boards of the build draw, and the
row of the eight steps left.

| The mockup and what was decided with it | The documents | Touches |
|---|---|---|
| The learner gives context: files, a folder, a repository | Nothing | new |
| A repository may be cloned | "Nothing leaves it but the call to the model the learner chose" | AGENTS.md, "No server, no multi-user, no accounts"; entry 8; DESIGN, principle 5 |

A node's «подтверждено делом» and «со слов» are not the verdict's `executed`
and `judged` of entry 6. The verdict's mark says how one answer was checked.
The node's state says where what gradus knows about the learner came from.
Both stay, and entry 32 ties them: a verdict «верно» marked `executed` makes
a node «подтверждено делом»; one marked `judged` makes it «проверено на
глаз», a state the legend of the mockup does not have; `said` of the model's
`change_route` makes it «со слов» while no verdict is on it.

No call on a save or on a timer appears anywhere in the mockup: that part of
entry 7 holds.

## What is open

1. **`Start.dc.html` and the button of a kit.** The start screen is the
   first screen: the owner decided so on 2026-12-07, entry 25 of
   [docs/DECISIONS.md](../../docs/DECISIONS.md), and the recommendation to
   drop it is rejected there.
   - Decided on 2026-12-08, entry 28: sending its request creates a course
     and opens its chat; the dialog «Новый курс» does the same with a name
     and context, and its «Что и зачем хотите изучить?» is the request.
   - The button «Новый курс на этом наборе» of «Наборы», which let the
     learner choose a kit, while the owner decided that the model chooses
     it. The recommendation was to drop it, «Наборы» only showing what kits
     there are.
   - Decided on 2026-12-13, entry 36:
     the recommendation is taken, the button goes. «Наборы» only shows the
     kits built into the binary, and a tile opens its kit on a page of its
     own, `/kits/{id}`.
   - Drawn on 2026-12-13, by entry 36: `Kits.dc.html` redrawn, its tile
     with no button and a link to its kit, and the open kit,
     `Kit.dc.html`, a board of its own ("«Наборы»").
   - Built on 2026-12-13, with no departure and with the choices
     "«Наборы»" lists under "Built since".
   - Drawn and built on 2026-12-20, by entry 41, "Decided in the task of
     the examples of courses": the page of a kit has the kit's examples of
     courses, and the action of each, «Начать курс», opens the start screen
     with its request in the field, `/?request=`, which the learner edits
     and sends there. A button that creates a course at once on the kit
     stays out: the model chooses the kit by the request.
2. **Speed or proof.** Put off by the owner, decided since by entry 34:
   entry 22 of
   [docs/DECISIONS.md](../../docs/DECISIONS.md). The node's state «со слов»
   gives it a place: a skipped node is not blocked and is not proven.
   - Decided on 2026-12-08, entry 32: «Пропустить» closes the lesson, calls
     the model and marks nothing by itself; the projection keeps «со слов»,
     «проверено на глаз» and «подтверждено делом» apart.
   - Decided on 2026-12-09, entry 34: a course may reach its finish with
     such nodes. gradus blocks no finish by the state of the nodes; the
     model proposes the finish and the learner confirms it, and the finish
     shows what is proven by doing, what was judged by eye and what rests
     on the learner's word. «Это я знаю» stays a ready reply the model
     offers, a message: the tutor marks the node «со слов» or checks it by
     a short lesson.
3. **A course that is deleted or archived.** The menu of a course has «В
   архив» and «Удалить», and a course's folder holds its journal, which is
   never deleted.
   - What is left to decide: what each of the two does to the folder and its
     journal, or whether «Удалить» stays at all.
   - Decided on 2026-12-14, entry 37 of
     [docs/DECISIONS.md](../../docs/DECISIONS.md): «Удалить» stays and
     erases the course's folder whole, its journal with it, after a dialog
     that asks; «В архив» is not built. The menu «…» has that one item, on
     every card of «Мои курсы», on the course's page and in its chat.
   - Built on 2026-12-14, with the departures "«Мои курсы», with
     courses" lists under "Built since".
4. **A course whose goal is not confirmed.** It has no route and no lesson
   yet.
   - Decided on 2026-12-08, entry 28: it opens its chat, wherever it is
     opened from, not its page. Entry 29: while there is no route, a course
     whose goal is confirmed opens its chat too, and «Подтвердить и
     построить маршрут» marks the goal «подтверждена» there.
   - Decided on 2026-12-08, entry 32: the page has a link «Чат с тьютором»
     under the goal, the chat of a course with a route a link «Маршрут»; the
     page is at `/courses/{id}`, the chat at `/courses/{id}/chat`.
5. **The widgets.** What the tutor may show in the chat. Decided on
   2026-12-08, entry 29: (a), a set of primitives the model combines — a
   scale, a choice, free text, ready replies and «Цель курса» —, not (b),
   any HTML the model writes. A page that can run commands should not run a
   script a model wrote, and answers of one shape go into the journal as
   they are. The lesson, decided by entry 32, is a card of the same kind,
   `start_lesson`; its task's files go into a folder of the lesson in the
   workspace by `write_file`.
6. **Where what gradus knows came from.** The mockup marks «со слов» and
   «подтверждено делом».
   - Decided on 2026-12-08, entry 29, for the chat: every entry of the
     journal says whose it is, and the learner's entries are «со слов».
   - Decided on 2026-12-08, entry 32, for the route: «со слов» is the
     model's mark, `said` of `change_route`; «подтверждено делом» is a
     verdict «верно» that names runs of the same call, which gradus checked
     ran in the sandbox; a verdict «верно» judged by eye is «проверено на
     глаз», a state the mockup does not draw. The last verdict on a node sets
     its state, and a mark «со слов» never overrides a verdict.
7. **Context.** Where the files and the folder are kept, what the tutor does
   with them, and how a repository is taken: a clone is a network call.
8. **More than one kit.** The model chooses the kit and the learner confirms
   it in «Цель курса».
   - Decided on 2026-12-08, entry 31: a kit is a folder in the binary, not a
     container, and gradus is a program on the learner's machine, so the
     list of courses lives there.
   - Decided on 2026-12-16, entry 41: a kit is a folder `kits/<id>/` of the
     repository, embedded into the binary, with an image wholly its own; the
     model chooses the kit in the draft of the goal, by the field `kit` of
     `draft_goal`, from the list of the kits the prompt holds before the
     goal, and the learner confirms it with the goal, which shows it as
     «Набор» as `Main.dc.html` draws it. The board of «Наборы» takes its
     tiles from the kits' files, and the page of a kit shows the kit's own
     description of its environment. Kits the learner writes are deferred;
     decided since, on 2026-12-22, by entry 45: drawn and built are their tiles
     in the same grid, marked «Пользовательский», the card of a kit on its page
     and in the IDE's place, «Создать набор», and the card in the chat.
   - Built on 2026-12-16: the board's tiles from `kits/`, by the mockup's
     runtime, and the kit's description of its environment on its page,
     the Go kit's in HTML, with the state of the image by «Среда».
   - Built on 2026-12-16: the field `kit` of `draft_goal`, the list of the
     kits in the prompt before the goal, the line «Набор» of «Цель курса»
     by the kit's name, and the course's kit — its part of the prompt and
     its commands — from the goal confirmed last.
9. **The IDE in the browser.** Decided on 2026-12-08, entry 31 of
   [docs/DECISIONS.md](../../docs/DECISIONS.md): none. The learner writes in
   their own editor; the iframe of entry 24 is gone.
   - Decided otherwise on 2026-12-09, entry 35: code-server, in an iframe
     on the lesson's page beside the chat, served by gradus under `/ide/`
     of its own origin from a container of the course; the only editor, and
     no lesson is worked without it. Since 2026-12-22 of an origin of the
     course's own, which no screen shows (entry 45).
   - Drawn on 2026-12-09, the frame of the lesson, with what the owner
     decided for it: the IDE takes the whole main area, and neither the
     lesson's folder nor the runs of the last check stay beside it; its
     states take its place, one board each; the words that promise it are
     right again ("The lesson with the IDE"). Agreed by the owner on
     2026-12-09, the eight boards as drawn.
   - Built on 2026-12-10, with the departures and the choices "The lesson
     with the IDE" lists under "Built since".
10. **The image.** Decided on 2026-12-08, entry 31: none for now. A container
    for the model's commands comes back when a subject needs a toolchain the
    learner cannot install.
    - Decided otherwise on 2026-12-09, entry 35: an image of code-server and
      the subject's toolchain — Go, its extension and gopls, a C compiler for
      `go test -race` —, built on the learner's machine, by the learner's
      explicit action, from a Dockerfile in the binary; no image is
      released. Its container, with no network, runs the IDE and the
      model's commands; gradus and the engines stay on the machine.
    - Drawn on 2026-12-09, with the owner's decision that the image is
      built from the lesson's page alone, in the IDE's place, while the
      chat and the lesson's card work: what the environment is, once, how
      long, how much and from where, and «Собрать среду»; the build's step
      and output; its failure, the tail of its output and «Собрать снова»
      ("The lesson with the IDE").
    - What is left to decide: whether a build may be cancelled, and what
      becomes of a build when the learner leaves the page; what «Проверить»
      does while there is no container — no Docker, no image, a build
      running —, since the model's commands run in it: the boards of the
      states draw it as it is, and decide nothing of it. Both are in
      [docs/DESIGN.md](../../docs/DESIGN.md), "Open questions", 7; and Docker
      Desktop on macOS and Windows, a risk entry 35 accepts. Podman it refuses
      since 2026-12-23: `LessonPodman.dc.html`.
11. **A card's second line** in «Мои курсы» is the current topic. The sample
    the owner showed had the time of the last change.
    - Decided on 2026-12-08, entry 26: until the lesson gives the current
      node, the line says where the course is — «Цель уточняется в чате»
      while it has no route, «Вы ещё не начинали» once it has one.
    - Decided on 2026-12-08, entry 32, when the lesson was built: with a
      lesson open, the mockup's «Вы здесь: «…»», its node; between lessons,
      «Следующий урок — по маршруту».
    - Decided on 2026-12-09, entry 34: once the finish is confirmed, the line
      says the finish is reached, but with a lesson open, which keeps «Вы
      здесь: «…»». Drawn the same day: «Финиш достигнут · 9 декабря»,
      `FinishList.dc.html`.
12. **Not drawn:**
    - the verdict after «Проверить», which entry 32 decides but does not
      draw — drawn since by the owner's decision, a departure: "A lesson";
    - the state «проверено на глаз» of a node (entry 32) — drawn since by
      the owner's decision, a departure: "The states of a node";
    - the finish: how the tutor confirms that the goal is reached — decided
      on 2026-12-09, entry 34, drawn and agreed by the owner the same day:
      "The finish";
    - the dialog with context added;
    - the search and the sorting — the archive is not built, entry 37 —;
      the dialog that deletes a course, built with no board: "«Мои
      курсы», with courses"; «Настройки» is drawn since
      2026-12-14 by the owner's remark, `Settings.dc.html`;
    - a load, an error and a failed call of the model;
    - a width below 1440 px;
    - a light theme — built since 2026-12-14 by the owner's choice, with no
      board: "The look".

## Where the work falls

A sketch for the plan. The owner chooses the order.

- **The documents first.** `docs/DECISIONS.md` and `docs/DESIGN.md` take in
  what the owner decided, entry by entry, with what was rejected kept; the
  table above is the list. Until then nothing here is built.
- **The kit `go`**: the tutor's prompt and the commands it may run, in a
  folder of the binary; no image and no IDE (entry 31), and since entry 35
  the image of the course's container, with code-server and the toolchain.
- **The core**: the journal and the courses' folders, the agent loop, the
  model's contract with its widgets and the mark of where a fact came from,
  the choice of a kit.
- **The interface**: the rail, «Мои курсы», the dialog, the chat with its
  widgets, the course's page with the graph, the lesson, «Наборы».
