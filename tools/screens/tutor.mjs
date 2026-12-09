// A tutor for the comparison of the chat, of the course's page and of the lesson with the mockup:
// an OpenAI-compatible API on 127.0.0.1, which answers the learner with the tutor's words and
// widgets of draft/mockup/Main.dc.html, builds the route of draft/mockup/CourseHome.dc.html once the
// goal is confirmed, opens and checks by a run a lesson on each node the mockup draws «подтверждено
// делом», then opens the lesson of draft/mockup/Course.dc.html and answers the question in it, one
// turn after another, by how many turns the learner has had. gradus calls
// it as it calls any API of the format, with -provider openai and -base-url (DECISIONS.md, entry
// 27), and runs its tools in its own loop, so what it draws is what a real model would make of the
// same words and calls.
// It takes no package and keeps nothing.
//
// Run alone, it listens on the port it is given, 8159 by default, for gradus run by hand:
//
//     node tools/screens/tutor.mjs [port]
//     just run -provider openai -base-url http://127.0.0.1:8159/v1 -model mockup

import { once } from 'node:events';
import http from 'node:http';
import { pathToFileURL } from 'node:url';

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

/** The draft of the goal, as the mockup's «Цель курса» has it, the line «Набор» left out. */
export const GOAL = {
    subject: 'Конкурентность в Go, от азов до продвинутого уровня',
    why: 'Пройти собеседование на позицию Staff Golang',
    term: 'Не указаны. Это необязательно: со сроком тьютор расставит приоритеты.',
    finish: [
        'Проектирую конкурентный компонент под ограничения и объясняю компромиссы',
        'Нахожу гонку, дедлок и утечку горутин в чужом коде',
        'Объясняю модель памяти Go и работу планировщика',
    ],
};

/** The ready replies over the field of the mockup. */
export const REPLIES = ['Хватит вопросов, давайте задачу', 'Указать срок собеседования'];

/**
 * The route of draft/mockup/CourseHome.dc.html, as the tutor builds it once the goal is confirmed:
 * two chains of topics, the far ones large, and «sync.Cond» beside the node it was added from. What
 * the learner said of «sync: Mutex, WaitGroup» marks it «со слов»; the nodes the mockup draws
 * «подтверждено делом» are so once their lessons are checked by a run (PROVEN), and the lesson's
 * node is «вы здесь».
 */
export const ROUTE = {
    reason: 'Маршрут к собеседованию на Staff: от основ к проектированию под ограничения',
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
 * The lesson of draft/mockup/Course.dc.html, as the tutor opens it when the learner asks for one
 * with «Продолжить урок»: on «Модель памяти и гонки данных», its theory and task the mockup's, in a
 * folder of its own.
 */
export const LESSON = {
    node: 'memory',
    title: 'тест падает под детектором гонок',
    dir: 'memory-race',
    theory: 'Гонка данных — это два обращения к одной переменной из разных горутин без синхронизации, когда хотя бы одно из них запись. Защищать нужно и чтение: мьютекс, взятый только при записи, гонку не убирает.',
    task: 'Тест TestCounterConcurrent падает под детектором гонок. Найдите причину в counter.go и исправьте её. В task.md объясните, почему без флага -race тест проходит.',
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
 * The lessons on the nodes the mockup draws «подтверждено делом», each with a file of its task, which
 * the tutor opens one after another before the mockup's lesson, and checks by a run of gofmt — fast,
 * it builds nothing — with the verdict «верно» on it, so that the course's page draws them as the
 * mockup does.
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
 * The turns of a lesson on a node of PROVEN: «Продолжить урок» opens it and writes its file;
 * «Проверить» runs gofmt in its folder, and, given the run's result, gives the verdict «верно» that
 * rests on it — with no id in the result, one judged, which the comparison then sees.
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
        {
            text: '',
            calls: [{ name: 'run', input: { command: ['gofmt', '-l', '.'], dir: lesson.dir } }],
            next: (result) => {
                const id = runID(result);
                return {
                    text: VERDICT_WORDS,
                    calls: [{ name: 'give_verdict', input: { passed: true, runs: id === null ? [] : [id] } }],
                };
            },
        },
    ];
}

/** The tutor's words when it opens the lesson, the mockup's. */
export const LESSON_OPENED =
    'Добавил в маршрут узел «sync.Cond»: в задаче с ограниченной очередью вы будили ожидающие горутины через time.Sleep.';

/** The learner's question in the lesson, and the tutor's answer and ready replies, the mockup's. */
export const QUESTION = 'Почему без -race тест проходит?';
export const ANSWER =
    'Гонка не обязана проявиться в каждом запуске: тест сравнивает только итоговое число, а оно обычно сходится. Попробуйте сначала ответить в task.md сами. Если нужно, добавлю в маршрут узел про happens-before.';
export const LESSON_REPLIES = ['Я застрял', 'Это я знаю'];

/**
 * What the tutor does on each turn of the learner, in the order of the mockup: its words, and the
 * tools it calls after them; and, for a turn with `next`, what it does once the results of those
 * tools come back, given their text. The first turn is the request, the second the answer to the
 * scale, the third the learner's message, the fourth the goal confirmed, which builds the route; then
 * «Продолжить урок» and «Проверить» for each lesson of PROVEN; then «Продолжить урок», which opens
 * the mockup's lesson and writes its files, and last the learner's question in the lesson.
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
    { text: ANSWER, calls: [{ name: 'offer_replies', input: { replies: LESSON_REPLIES } }] },
];

/** The tutor's words in the chat of the mockup, turn by turn, to the draft of the goal. */
export const ANSWERS = TURNS.slice(0, 3).map((turn) => turn.text);

/** The learner's message of the mockup, after the scale. */
export const MESSAGE = 'Пишу сервисы на Go, но детектор гонок запускаю редко.';

/** The name of the model the tutor says it is. */
export const MODEL = 'mockup';

/** The pieces an answer is streamed in: its words, each with the space after it. */
export function pieces(text) {
    return text.match(/\S+\s*/g) ?? [];
}

/**
 * The chunks of the format that stream a turn: the text in pieces, then each call of a tool, its
 * arguments in two pieces, then why the turn ended.
 */
export function chunks({ text, calls }, turn) {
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
    out.push(chunk({}, calls.length > 0 ? 'tool_calls' : 'stop'));
    return out;
}

/**
 * What the tutor answers to the messages of a request: the turn of the learner's last, by the number
 * of the turns, `user`; once the results of its tools come back — messages `tool` after it —, the
 * turn's `next` given their text, the first time, or else the end of the turn, with no more words.
 * Undefined past the turns there are.
 */
export function answerTo(messages) {
    const turns = messages.filter((m) => m?.role === 'user').length;
    const turn = TURNS[turns - 1];
    if (turn === undefined) {
        return undefined;
    }
    const last = messages.findLastIndex((m) => m?.role === 'user');
    const after = messages.slice(last + 1);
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

/**
 * The server of the tutor. POST /v1/chat/completions answers the learner's turn, as answerTo says,
 * as a stream of the format's chunks. A request of no stream, with no turn of the learner, or past
 * the turns there are, is refused, 400; any other path is 404.
 */
export function createTutor() {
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
        const turns = messages.filter((m) => m?.role === 'user').length;
        const turn = answerTo(messages);
        if (body?.stream !== true || turn === undefined) {
            response.writeHead(400, { 'Content-Type': 'application/json' });
            response.end(
                JSON.stringify({ error: { message: `no answer to ${turns} turns of the learner, streamed` } }),
            );
            return;
        }
        response.writeHead(200, { 'Content-Type': 'text/event-stream' });
        const send = (data) => response.write(`data: ${typeof data === 'string' ? data : JSON.stringify(data)}\n\n`);
        // The ids of the calls are of the turn and of its step: a step after results is another message.
        for (const each of chunks(turn, `${turns}_${messages.length}`)) {
            send(each);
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
