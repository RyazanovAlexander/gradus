// A tutor for the comparison of the chat, of the course's page and of the lesson with the mockup:
// an OpenAI-compatible API on 127.0.0.1, which answers the learner with the tutor's words and
// widgets of draft/mockup/Main.dc.html, builds the route of draft/mockup/CourseHome.dc.html once the
// goal is confirmed, opens and checks by a run a lesson on each node the mockup draws as proven by
// a run, then opens the lesson of draft/mockup/Course.dc.html and answers the question in it with a
// page of the lesson, the one draft/mockup/Lesson.dc.html draws; then,
// for the finish of draft/mockup/FinishChat.dc.html, FinishHome.dc.html and FinishList.dc.html,
// checks that lesson and the rest of the route, proposes the finish, checks «sync: Mutex, WaitGroup»
// by a short lesson when the learner is not ready, and proposes it again — one turn after another,
// by how many turns the learner has had. gradus calls
// it as it calls any API of the format, with -provider openai and -base-url (DECISIONS.md, entry
// 27), and runs its tools in its own loop, so what it draws is what a real model would make of the
// same words and calls.
// Where the learner has a kit of their own of ownkit.mjs confirmed, it drafts the goal with that one.
// Asked for a kit in the words of KIT_ASK, in any course and at any turn, it writes the draft of the one
// draft/mockup/ChatKit.dc.html draws and shows it; and it answers its confirmation.
// In a course begun with the words of one of WAITS it comes to a turn it does not end, so that the
// place where the learner waits for it, which draft/mockup/Waiting.dc.html draws, stays as it is.
// It takes no package, and keeps nothing but how many turns of the learner it has answered in each
// course.
//
// Run alone, it listens on the port it is given, 8159 by default, for gradus run by hand:
//
//     node tools/screens/tutor.mjs [port]
//     just run -provider openai -base-url http://127.0.0.1:8159/v1 -model mockup

import { once } from 'node:events';
import fs from 'node:fs';
import http from 'node:http';
import { pathToFileURL } from 'node:url';

import { DRAFT, NOT_TEXT, OWN_KIT } from './ownkit.mjs';

/** The steps of the mockup's scale, and the step it draws for each of its topics. */
export const STEPS = ['не знаком', 'слышал', 'пользуюсь с подсказкой', 'пользуюсь уверенно', 'объясню другому'];
export const TOPICS = [
    'Горутины и планировщик',
    'Каналы и select',
    'sync: Mutex, WaitGroup',
    'context и отмена',
    'Модель памяти и гонки данных',
    'Утечки горутин',
];
export const CHOSEN = [3, 3, 3, 2, 1, 1];

/**
 * The one kit the comparison names (DECISIONS.md, entry 41): the board Kit.dc.html draws its page, and
 * the card of the course's goal on Main.dc.html names it, by its name.
 */
export const DRAWN_KIT = 'go';

/** The draft of the goal, as the mockup's card of the course's goal has it, its kit by its id. */
export const GOAL = {
    subject: 'Конкурентность в Go, от азов до продвинутого уровня',
    why: 'Уверенно писать конкурентный код на Go',
    term: 'Не указаны. Это необязательно: со сроком тьютор расставит приоритеты.',
    finish: [
        'Проектирую конкурентный компонент под ограничения и объясняю компромиссы',
        'Нахожу гонку, дедлок и утечку горутин в чужом коде',
        'Объясняю модель памяти Go и работу планировщика',
    ],
    kit: DRAWN_KIT,
};

/** The ready replies over the field of the mockup. */
export const REPLIES = ['Хватит вопросов, давайте задачу', 'Указать срок'];

/**
 * The route of draft/mockup/CourseHome.dc.html, as the tutor builds it once the goal is confirmed:
 * two chains of topics, the far ones large, and «sync.Cond» added from «sync: Mutex, WaitGroup». What
 * the learner said of «sync: Mutex, WaitGroup» marks it as known from the learner's words; the
 * nodes the mockup draws as proven by a run are so once their lessons are checked by a run
 * (PROVEN), and the lesson's node is where the learner is.
 */
export const ROUTE = {
    reason: 'Маршрут к цели: от основ к проектированию под ограничения',
    add: [
        { node: 'goroutines', title: 'Горутины и планировщик' },
        { node: 'channels', title: 'Каналы и select' },
        { node: 'sync', title: 'sync: Mutex, WaitGroup', after: ['goroutines'] },
        { node: 'context', title: 'context и отмена', after: ['channels'] },
        { node: 'memory', title: 'Модель памяти и гонки данных', after: ['sync'] },
        { node: 'leaks', title: 'Утечки горутин', after: ['context'] },
        { node: 'patterns', title: 'Паттерны конкурентности', area: true, after: ['leaks'] },
        { node: 'design', title: 'Проектирование под ограничения', area: true, after: ['memory', 'patterns'] },
        { node: 'cond', title: 'sync.Cond', after: ['sync'], from: 'sync' },
    ],
    said: ['sync'],
};

/** The tutor's words when it has built the route, which the mockup does not draw. */
export const ROUTE_BUILT = 'Построил маршрут к цели. Он изменится по вашим результатам и вопросам.';

/**
 * The tutor's answer to the scale, which the mockup leaves out: there the learner writes after the
 * scale, while in gradus a scale sent calls the tutor (DECISIONS.md, entry 29).
 */
export const ANSWER_TO_SCALE = 'Спасибо, записал. Расскажите коротко, где вы сейчас пишете конкурентный код на Go.';

/**
 * The lesson of draft/mockup/Lesson.dc.html, as the tutor opens it when the learner asks for one
 * with the action that continues the lesson: on the memory model and data races, its theory, task
 * and three steps the board's, their Markdown drawn there — the theory with a block of Go and one of
 * the shell, each naming its language —, in a folder of its own.
 */
export const LESSON = {
    node: 'memory',
    title: 'тест падает под детектором гонок',
    dir: 'memory-race',
    theory: 'Гонка данных — это **два обращения** к одной переменной из разных горутин без синхронизации, когда хотя бы одно из них запись.\n\nЗащищать нужно и чтение: мьютекс, взятый только при записи, гонку не убирает.\n\n```go\nfunc (c *Counter) Inc() {\n\tc.mu.Lock()\n\tc.n++\n\tc.mu.Unlock()\n}\n```\n\nНайти гонку помогает детектор:\n\n```sh\ngo test -race ./...\n```',
    task: 'Тест `TestCounterConcurrent` падает под детектором гонок.',
    steps: [
        'Запустите `go test -race` и найдите гонку в `counter.go`.',
        'Исправьте её.',
        'В `task.md` объясните, почему без флага `-race` тест проходит.',
    ],
};

/**
 * The files of the lesson's task, which the tutor writes into its folder: the mockup's counter.go,
 * with the race it draws, its test, the task, and a go.mod of its own with no require, as the
 * teacher's contract asks (DECISIONS.md, entry 32).
 */
export const FILES = {
    'counter.go': `package counter

import "sync"

// Counter считает события из многих горутин.
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

// Value возвращает текущее значение.
func (c *Counter) Value() int {
	return c.n
}
`,
    'counter_test.go': `package counter

import (
	"sync"
	"testing"
)

func TestCounterConcurrent(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(2)
		go func() { defer wg.Done(); c.Inc() }()
		go func() { defer wg.Done(); _ = c.Value() }()
	}
	wg.Wait()
	if got := c.Value(); got != 100 {
		t.Fatalf("Value() = %d, want 100", got)
	}
}
`,
    'go.mod': 'module counter\n\ngo 1.27\n',
    'task.md': `# Модель памяти и гонки данных

${LESSON.task}

Запустите тест: \`go test -race ./...\`.

## Почему без -race тест проходит

`,
};

/**
 * The lessons on the nodes the mockup draws as proven by a run, each with a file of its task, which
 * the tutor opens one after another before the mockup's lesson, and checks by a run of gofmt —
 * fast, it builds nothing — with a verdict that the solution is right on it, so that the course's
 * page draws them as the mockup does.
 */
export const PROVEN = [
    { node: 'goroutines', title: 'Горутины и планировщик', dir: 'goroutines' },
    { node: 'channels', title: 'Каналы и select', dir: 'channels' },
    { node: 'context', title: 'context и отмена', dir: 'context' },
].map(({ node, title, dir }) => ({
    title,
    lesson: { node, title: `Задача: ${title}`, dir, theory: `Теория: ${title}.`, task: `Задача: ${title}.` },
    file: { path: `${dir}/${dir}.go`, content: `package ${dir}\n` },
}));

/** The tutor's words on a verdict, which the mockup does not draw. */
export const VERDICT_WORDS = 'Решение верное: запуск это подтвердил.';

/** The id of a run, as the result of run says it (internal/workspace/workspace.go). */
export function runID(result) {
    return /^Run (run-[0-9a-f]+):/.exec(result)?.[1] ?? null;
}

/**
 * The turn of the learner's check on the lesson in the folder dir: it runs gofmt there, and, given
 * the run's result, says `words` and gives `verdicts` verdicts that the solution is right that rest
 * on it — one a task left, from the current one, for a lesson of tasks (DECISIONS.md, entry 40); with
 * no id in the result, judged ones, which the comparison then sees —, then makes the calls `after`.
 */
function checked(dir, words = VERDICT_WORDS, after = [], verdicts = 1) {
    return {
        text: '',
        calls: [{ name: 'run', input: { command: ['gofmt', '-l', '.'], dir } }],
        next: (result) => {
            const id = runID(result);
            const verdict = { name: 'give_verdict', input: { passed: true, runs: id === null ? [] : [id] } };
            return { text: words, calls: [...Array.from({ length: verdicts }, () => verdict), ...after] };
        },
    };
}

/**
 * The turns of a lesson on a node of PROVEN: the action that continues the lesson opens it and
 * writes its file; the learner's check checks it by a run.
 */
function proven({ lesson, file }) {
    return [
        {
            text: `Открываю урок «${lesson.title}».`,
            calls: [
                { name: 'start_lesson', input: lesson },
                { name: 'write_file', input: file },
            ],
        },
        checked(lesson.dir),
    ];
}

/** A lesson on the node, of the shape of those of PROVEN, in a folder of its own. */
function short(node, title, dir) {
    return {
        title,
        lesson: { node, title: `Задача: ${title}`, dir, theory: `Теория: ${title}.`, task: `Задача: ${title}.` },
        file: { path: `${dir}/${dir}.go`, content: `package ${dir}\n` },
    };
}

/** The tutor's words when it opens the lesson, the mockup's. */
export const LESSON_OPENED =
    'Добавил в маршрут узел «sync.Cond»: в задаче с ограниченной очередью вы будили ожидающие горутины через `time.Sleep`.';

/**
 * The tutor's words on the first check of the mockup's lesson, by reading: its first task of three
 * right, the second current (DECISIONS.md, entry 40).
 */
export const STEP_VERDICT = 'Гонку вы нашли верно. Теперь исправьте её: тест под детектором пока падает.';

/** The learner's question in the lesson, and the tutor's answer and ready replies, the mockup's. */
export const QUESTION = 'Почему без -race тест проходит?';
export const ANSWER =
    'Гонка не обязана проявиться в каждом запуске: тест сравнивает только итоговое число, а оно обычно сходится. Попробуйте сначала ответить в task.md сами. Если нужно, добавлю в маршрут узел про happens-before.';
export const LESSON_REPLIES = ['Я застрял', 'Это я знаю'];

/**
 * The page of the lesson the tutor shows with its answer (DECISIONS.md, entry 24, "the page of a
 * lesson"): the page draft/mockup/Lesson.dc.html draws in the page's area, as a document of its own
 * that fills its frame, under the board's title of it.
 */
export const PAGE = pageOfBoard();

function pageOfBoard() {
    const markup = fs.readFileSync(new URL('../../draft/mockup/Lesson.dc.html', import.meta.url), 'utf8');
    const title = /<section aria-label="Страница урока"[^>]*>\s*<div[^>]*>\s*<h2[^>]*>([^<]*)<\/h2>/.exec(markup);
    const page = /<div title="Страница урока: страница учителя в iframe"[^>]*>([\s\S]*?)<\/div>\s*<\/section>/.exec(
        markup,
    );
    if (!title || !page) {
        throw new Error('draft/mockup/Lesson.dc.html draws no page in the section «Страница урока»');
    }
    return {
        title: title[1],
        html: `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>${title[1]}</title>
<style>
html, body { height: 100%; }
body { margin: 0; display: flex; flex-direction: column; }
</style>
</head>
<body>${page[1]}</body>
</html>
`,
    };
}

/** The lessons of the finish: on goroutine leaks and the short one on «sync: Mutex, WaitGroup», checked by a run. */
export const LEAKS = short('leaks', 'Утечки горутин', 'leaks');
export const SYNC = short('sync', 'sync: Mutex, WaitGroup', 'sync');

/** The lesson on design under constraints, checked by reading: a task of design has nothing to run. */
export const DESIGN = short('design', 'Проектирование под ограничения', 'design');

/**
 * The change of the route before it: the large topic split into a node, and «sync.Cond» marked as the
 * learner's word, as draft/mockup/FinishHome.dc.html draws them.
 */
export const SPLIT = {
    reason: 'Проектирование разберём задачей, sync.Cond — с ваших слов',
    change: [{ node: 'design', area: false }],
    said: ['cond'],
};

/** The tutor's words on a verdict judged by reading, which the mockup does not draw. */
export const VERDICT_EYE = 'Решение верное: я прочитал его, запускать здесь нечего.';

/** The learner's message the first proposal of the finish answers, which the mockup does not draw. */
export const FINISH_ASK = 'Что ещё осталось до цели?';

/** The tutor's words before each proposal of the finish, the mockup's. */
export const FINISH_WORDS = [
    'Кажется, цель курса достигнута. Вот что я вижу по маршруту — подтвердите, если согласны.',
    'Проверили коротким уроком: решение с Mutex и WaitGroup верно, тесты прошли под детектором гонок. Узел подтверждён делом. Предлагаю финиш ещё раз.',
];

/** The summary of each proposal of the finish, the mockup's. */
export const SUMMARIES = [
    'Все три умения цели вы показали на задачах: нашли гонку и утечку горутин, спроектировали очередь под ограничения, объяснили модель памяти. На ваших словах держатся «sync: Mutex, WaitGroup» и «sync.Cond», а «Паттерны конкурентности» мы отдельно не разбирали.',
    'Все три умения цели вы показали на задачах: нашли гонку и утечку горутин, спроектировали очередь под ограничения, объяснили модель памяти. На ваших словах держится только «sync.Cond», а «Паттерны конкурентности» остались крупной темой: их можно разобрать и после финиша.',
];

/** What the learner types after the beginning the button of a learner not ready puts in the field, the mockup's. */
export const NOT_READY = 'Mutex и WaitGroup я знаю только на словах — давайте проверим.';

/**
 * What the tutor does on each turn of the learner, in the order of the mockup: its words, and the
 * tools it calls after them; and, for a turn with `next`, what it does once the results of those
 * tools come back, given their text. The first turn is the request, the second the answer to the
 * scale, the third the learner's message, the fourth the goal confirmed, which builds the route;
 * then the ask for a lesson and its check for each lesson of PROVEN; then the ask for a lesson,
 * which opens the mockup's lesson and writes its files, and the learner's question in the lesson.
 * Then the finish: the check of the mockup's lesson; the ask for a lesson and its check on
 * goroutine leaks, and on design under constraints, which the tutor splits into a node and checks
 * by reading; the learner's message, which the first proposal answers; the answer of a learner not
 * ready yet sent, which the short lesson answers; and the check on it, which proposes the finish
 * again.
 */
export const TURNS = [
    {
        text: 'Чтобы не тратить время на знакомое, оцените, насколько уверенно вы владеете каждой темой. Это ваша оценка: в журнал она попадёт с пометкой «со слов».',
        calls: [
            {
                name: 'ask_scale',
                input: { title: 'Насколько уверенно вы владеете темами', steps: STEPS, topics: TOPICS },
            },
        ],
    },
    { text: ANSWER_TO_SCALE, calls: [] },
    {
        text: 'Вот как я понял задачу. Проверьте и поправьте, если что-то не так: от этого зависит маршрут.',
        calls: [
            { name: 'draft_goal', input: GOAL },
            { name: 'offer_replies', input: { replies: REPLIES } },
        ],
    },
    { text: ROUTE_BUILT, calls: [{ name: 'change_route', input: ROUTE }] },
    ...PROVEN.flatMap(proven),
    {
        text: LESSON_OPENED,
        calls: [
            { name: 'start_lesson', input: LESSON },
            ...Object.entries(FILES).map(([name, content]) => ({
                name: 'write_file',
                input: { path: `${LESSON.dir}/${name}`, content },
            })),
        ],
    },
    // The first check of the mockup's lesson, by reading: its first task right, the second current.
    {
        text: STEP_VERDICT,
        calls: [{ name: 'give_verdict', input: { passed: true, runs: [] } }],
    },
    {
        text: ANSWER,
        calls: [
            { name: 'offer_replies', input: { replies: LESSON_REPLIES } },
            { name: 'show_page', input: PAGE },
        ],
    },
    // The finish: the mockup's lesson checked by a run, its two tasks left right, and the lesson on
    // goroutine leaks opened and checked.
    checked(LESSON.dir, VERDICT_WORDS, [], 2),
    ...proven(LEAKS),
    // The lesson on design under constraints split into a node and checked by reading, and
    // «sync.Cond» the learner's word: the route of draft/mockup/FinishChat.dc.html at the first proposal.
    {
        text: `Открываю урок «${DESIGN.lesson.title}».`,
        calls: [
            { name: 'change_route', input: SPLIT },
            { name: 'start_lesson', input: DESIGN.lesson },
            { name: 'write_file', input: DESIGN.file },
        ],
    },
    { text: VERDICT_EYE, calls: [{ name: 'give_verdict', input: { passed: true, runs: [] } }] },
    // The learner asks what is left, and the tutor proposes the finish.
    { text: FINISH_WORDS[0], calls: [{ name: 'propose_finish', input: { summary: SUMMARIES[0] } }] },
    // The learner is not ready: the short lesson on «sync: Mutex, WaitGroup», with no words.
    {
        text: '',
        calls: [
            { name: 'start_lesson', input: SYNC.lesson },
            { name: 'write_file', input: SYNC.file },
        ],
    },
    // The check on it: the verdict, and the finish proposed again.
    checked(SYNC.lesson.dir, FINISH_WORDS[1], [{ name: 'propose_finish', input: { summary: SUMMARIES[1] } }]),
];

/** The tutor's words in the chat of the mockup, turn by turn, to the draft of the goal. */
export const ANSWERS = TURNS.slice(0, 3).map((turn) => turn.text);

/** The learner's message of the mockup, after the scale. */
export const MESSAGE = 'Пишу сервисы на Go, но детектор гонок запускаю редко.';

/** The name of the model the tutor says it is. */
export const MODEL = 'mockup';

/**
 * The tokens a request takes, as the stream's last chunk says them (DECISIONS.md, entry 42): the
 * input, CACHED of it read from the cache, which grows with the messages, and the output, which grows
 * with the words and the calls of the turn. gradus counts the input not read from the cache and the
 * output; the header of the lesson's boards draws what they add up to. Once a lesson was asked for,
 * the messages before it count as BEFORE, whatever they are: how gradus gives the lessons before the
 * current one changes with its decisions (DECISIONS.md, entries 33 and 43), and the boards' numbers
 * stay those the mockup draws.
 */
export function usageOf(messages, { text, calls }) {
    const asked = messages.findLastIndex((m) => typeof m?.content === 'string' && m.content.includes(ASKED));
    const fresh = 300 + 17 * (asked < 0 ? messages.length : BEFORE + messages.length - asked);
    return {
        prompt_tokens: CACHED + fresh,
        completion_tokens: 60 + 9 * pieces(text).length + 45 * calls.length,
        prompt_tokens_details: { cached_tokens: CACHED },
    };
}

/** How gradus tells the learner's ask for the next lesson, which opens the messages of the lesson. */
const ASKED = 'Asked for the next lesson';

/**
 * The messages before the lesson of the boards, as gradus gave them when the mockup's tokens were
 * drawn: its two lessons before it shortened, as entry 33 gave them.
 */
const BEFORE = 44;

/** The tokens of each request read from the cache: the system prompt and the tools. */
export const CACHED = 2400;

/** The pieces an answer is streamed in: its words, each with the space after it. */
export function pieces(text) {
    return text.match(/\S+\s*/g) ?? [];
}

/**
 * The chunks of the format that stream a turn: the text in pieces, then each call of a tool, its
 * arguments in two pieces, then why the turn ended, unless it is held.
 */
export function chunks({ text, calls, held = false }, turn) {
    const chunk = (delta, finish = null) => ({ model: MODEL, choices: [{ index: 0, delta, finish_reason: finish }] });
    const out = pieces(text).map((piece) => chunk({ content: piece }));
    calls.forEach((call, index) => {
        const id = `call_${turn}_${index}`;
        const args = JSON.stringify(call.input);
        const half = Math.ceil(args.length / 2);
        out.push(
            chunk({ tool_calls: [{ index, id, type: 'function', function: { name: call.name, arguments: '' } }] }),
            chunk({ tool_calls: [{ index, function: { arguments: args.slice(0, half) } }] }),
            chunk({ tool_calls: [{ index, function: { arguments: args.slice(half) } }] }),
        );
    });
    if (!held) {
        out.push(chunk({}, calls.length > 0 ? 'tool_calls' : 'stop'));
    }
    return out;
}

/** The messages of the tutor's call after the learner's last turn, the last `user`. */
function afterLearner(messages) {
    return messages.slice(messages.findLastIndex((m) => m?.role === 'user') + 1);
}

/** Whether the messages begin a call on a turn of the learner: no message of the tutor after it yet. */
export function isNewTurn(messages) {
    return !afterLearner(messages).some((m) => m?.role === 'assistant');
}

/**
 * What the tutor answers to the messages of a request: the turn of the learner's numbered `turns`,
 * by default the number of the messages `user`, of the turns `all`, by default the mockup's; once the results of its tools come back — messages
 * `tool` after it —, the turn's `next` given their text, the first time, or else the end of the turn,
 * with no more words. Undefined past the turns there are.
 */
export function answerTo(messages, turns = messages.filter((m) => m?.role === 'user').length, all = TURNS) {
    const turn = all[turns - 1];
    if (turn === undefined) {
        return undefined;
    }
    const after = afterLearner(messages);
    const steps = after.filter((m) => m?.role === 'assistant').length;
    if (steps === 0) {
        return turn;
    }
    if (steps === 1 && turn.next && after.at(-1)?.role === 'tool') {
        const results = after.slice(after.findLastIndex((m) => m?.role === 'assistant') + 1);
        return turn.next(results.map((m) => m.content).join('\n'));
    }
    return { text: '', calls: [] };
}

/** The node of the lesson of the courses that wait, the board's, by its title. */
const WAITED_NODE = 'Горутины, go и sync.WaitGroup';

/** The turns of a course that waits, from its request to the goal confirmed: its goal, named as the board names the course, and a route of one node. */
const TO_LESSON = [
    {
        text: 'Вот как я понял задачу.',
        calls: [{ name: 'draft_goal', input: { ...GOAL, subject: 'Конкурентность в Go' } }],
    },
    {
        text: ROUTE_BUILT,
        calls: [
            {
                name: 'change_route',
                input: { reason: 'Маршрут к цели', add: [{ node: 'goroutines', title: WAITED_NODE }] },
            },
        ],
    },
];

/** The lesson of the board of the waiting: three tasks, the first right, the second handed in. */
const WAITED_LESSON = {
    node: 'goroutines',
    title: 'ParallelMap',
    dir: 'parallel-map',
    theory: 'Горутина — это функция, которую планировщик Go выполняет рядом с остальными.',
    task: 'Напишите ParallelMap: каждый элемент обрабатывает своя горутина.',
    steps: [
        'ParallelMap: результат по порядку входа',
        'Ошибка первой горутины останавливает остальные',
        'Одновременно работают не больше восьми горутин',
    ],
};

/** A turn that says `text` and does not end: its stream stays open until gradus goes away. */
const held = (text = '') => ({ text, calls: [], held: true });

/**
 * The courses that wait (DECISIONS.md, entry 39), by the place where the learner does: the request that
 * begins one, whose words tell the tutor which it is, and its turns, the last of which is held where the
 * place is on the screen — before the first words, inside a picture, after the tutor began to work on a kit,
 * before a lesson, before the verdict on its second task. The last course waits for nothing: it has a goal
 * drafted, and is there to be deleted.
 */
export const WAITS = {
    words: { ask: 'Где здесь гонка данных?', turns: [held()] },
    picture: {
        ask: 'Нарисуйте, где здесь гонка данных.',
        turns: [held('Две горутины делят `counter` без замка:\n\n```svg\n<svg viewBox="0 0 200 80"> ')],
    },
    kit: {
        ask: 'Собери мне набор для Haskell.',
        turns: [{ text: '', calls: [{ name: 'read_kit', input: {} }], next: () => held() }],
    },
    lesson: { ask: 'Научи меня горутинам.', turns: [...TO_LESSON, held()] },
    check: {
        ask: 'Дай мне задачи на горутины.',
        turns: [
            ...TO_LESSON,
            { text: '', calls: [{ name: 'start_lesson', input: WAITED_LESSON }] },
            { text: STEP_VERDICT, calls: [{ name: 'give_verdict', input: { passed: true, runs: [] } }] },
            held(),
        ],
    },
    deletion: { ask: 'Этот курс я удалю.', turns: TO_LESSON },
};

/** The learner's own words of a message: the last of those gradus joined, each under the time it was written, with no text of gradus's. */
const wordsOf = (content) => content.split(GRADUS)[0].split(WRITTEN).at(-1);

/** The turns of the course of the messages if it is one of WAITS, by its request, the first message `user`; undefined for any other. */
export function waitOf(messages) {
    const content = messages.find((m) => m?.role === 'user')?.content;
    const asked = typeof content === 'string' ? wordsOf(content) : null;
    return Object.values(WAITS).find(({ ask }) => ask === asked)?.turns;
}

/** The name of the kit of the learner's own in gradus's list of the kits, which the tutor drafts a goal with where it is there. */
const OWN = `own-${OWN_KIT}`;

/** What the learner writes for a kit, on no board: as the request of a course, and once they have confirmed one before. */
export const KIT_ASK = 'Хочу выучить Haskell с нуля.';
export const KIT_AGAIN = 'Обнови GHC в наборе Haskell.';

/** The tutor's words with the card of a kit, and on its confirmation, on no board either. */
export const KIT_WORDS = 'Готового набора для Haskell нет, поэтому я написал его. Посмотрите карточку.';
export const KIT_TAKEN = 'Набор подтверждён.';

/** The tutor's words on a failure of the kit given, on no board either: no card follows them, so the one given stays. */
export const KIT_LOOKS = 'Смотрю, что пошло не так.';

/** What opens a text of gradus's own joined to a message of the learner's, as gradus joins it. */
const GRADUS = '\n\n[gradus]\n';

/** The line of the time a message of the learner was written, which opens it. */
const WRITTEN = /^\d{4}-\d{2}-\d{2} \d{2}:\d{2} [+-]\d{2}:\d{2}\n/m;

/** How gradus tells the learner's confirmation of a draft of a kit. */
const CONFIRMED = 'Confirmed the draft of the kit ';

/** How gradus tells that the learner gave a failure of the kit to the tutor. */
const GAVE = 'Gave the failure of ';

/**
 * What the tutor answers to a message on a kit of the learner's own, by its words, whatever the turn: the
 * draft written whole and shown, begun of nothing or as the kit in the learner's folder is, its file that is
 * no text taken away; the confirmation, and a failure given, a few words. Undefined for any other message.
 */
export function onKit(messages) {
    const content = messages.findLast((m) => m?.role === 'user')?.content;
    if (typeof content !== 'string') {
        return undefined;
    }
    const last = wordsOf(content);
    const done = !isNewTurn(messages);
    if (last.startsWith(CONFIRMED)) {
        return { text: done ? '' : KIT_TAKEN, calls: [] };
    }
    if (last.startsWith(GAVE)) {
        return { text: done ? '' : KIT_LOOKS, calls: [] };
    }
    const again = last.startsWith(KIT_AGAIN);
    if (!again && !last.startsWith(KIT_ASK)) {
        return undefined;
    }
    const files = Object.entries(DRAFT).map(([path, content]) => ({ path, content }));
    return done
        ? { text: '', calls: [] }
        : {
              text: KIT_WORDS,
              calls: [
                  { name: 'write_kit', input: { kit: OWN, ...(again ? { remove: [NOT_TEXT] } : {}), files } },
                  { name: 'show_kit', input: { kit: OWN } },
              ],
          };
}

/**
 * The turn in the course of the messages: where the learner has a kit of their own confirmed, which the
 * system prompt lists then, the goal is drafted with it; else the turn as it is.
 */
export function inItsKit(turn, messages) {
    const listed = messages.some((m) => m?.role === 'system' && String(m.content).includes(OWN));
    if (turn === undefined || !listed) {
        return turn;
    }
    return {
        ...turn,
        calls: turn.calls.map((call) =>
            call.name === 'draft_goal' ? { ...call, input: { ...call.input, kit: OWN } } : call,
        ),
    };
}

/**
 * The server of the tutor. POST /v1/chat/completions answers the learner's turn, as answerTo says,
 * as a stream of the format's chunks. A request of no stream, with no turn of the learner, or past
 * the turns there are, is refused, 400; any other path is 404.
 *
 * The turns are counted by the server, for each course by its request, the first message `user`:
 * a call that begins on a turn of the learner is the next one. A long course gives its older lessons
 * in short (DECISIONS.md, entry 33), without their checks and asks for a lesson, so the messages of
 * a call no longer count the learner's turns. A text of gradus's in the same message — today's
 * date, which ends the last message of a call, and the route — is not the course's: the first
 * message is read up to it. A course of WAITS is short: its turns are counted by its messages, so that
 * the comparison may make it anew for each snapshot in one gradus.
 *
 * A turn held is streamed up to its end, which never comes: the stream is open until gradus closes it, as it
 * does when it stops.
 */
export function createTutor() {
    const counted = new Map();
    return http.createServer(async (request, response) => {
        if (request.method !== 'POST' || request.url !== '/v1/chat/completions') {
            response.writeHead(404, { 'Content-Type': 'application/json' });
            response.end(JSON.stringify({ error: { message: `no ${request.method} ${request.url}` } }));
            return;
        }
        let body;
        try {
            const parts = [];
            for await (const part of request) {
                parts.push(part);
            }
            body = JSON.parse(Buffer.concat(parts).toString('utf8'));
        } catch {
            body = null;
        }
        const messages = Array.isArray(body?.messages) ? body.messages : [];
        // A request with no turn of the learner is none of a course's.
        const first = messages.find((m) => m?.role === 'user');
        const course = JSON.stringify(
            typeof first?.content === 'string' ? first.content.split(GRADUS)[0] : (first?.content ?? null),
        );
        // A turn on a kit is none of the mockup's conversation, and is not counted.
        const waits = waitOf(messages);
        const kit = waits === undefined ? onKit(messages) : undefined;
        const next = isNewTurn(messages) && kit === undefined ? 1 : 0;
        const turns = first === undefined ? 0 : (counted.get(course) ?? 0) + next;
        const turn =
            waits === undefined
                ? (kit ?? inItsKit(answerTo(messages, turns), messages))
                : answerTo(messages, undefined, waits);
        if (body?.stream !== true || turn === undefined) {
            response.writeHead(400, { 'Content-Type': 'application/json' });
            response.end(
                JSON.stringify({ error: { message: `no answer to ${turns} turns of the learner, streamed` } }),
            );
            return;
        }
        // Only a turn answered is counted: a request refused uses none up.
        counted.set(course, turns);
        response.writeHead(200, { 'Content-Type': 'text/event-stream' });
        const send = (data) => response.write(`data: ${typeof data === 'string' ? data : JSON.stringify(data)}\n\n`);
        // The ids of the calls are of the turn and of its step: a step after results is another message.
        for (const each of chunks(turn, `${turns}_${messages.length}`)) {
            send(each);
        }
        if (turn.held) {
            response.flushHeaders();
            return;
        }
        // The tokens of the request, in a chunk of no choice, as OpenAI gives them when asked.
        if (body.stream_options?.include_usage === true) {
            send({ model: MODEL, choices: [], usage: usageOf(messages, turn) });
        }
        send('[DONE]');
        response.end();
    });
}

/** The tutor on a port of 127.0.0.1, 0 for a free one: its base URL, for -base-url, and how to stop it. */
export async function serveTutor(port = 0) {
    const server = createTutor();
    server.listen(port, '127.0.0.1');
    await once(server, 'listening');
    return {
        baseURL: `http://127.0.0.1:${server.address().port}/v1`,
        close: () => {
            server.closeAllConnections();
            return new Promise((resolve) => server.close(() => resolve()));
        },
    };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
    const { baseURL } = await serveTutor(Number(process.argv[2] ?? 8159));
    console.log(`the tutor of the mockup is at ${baseURL}`);
}
