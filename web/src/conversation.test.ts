// The conversation of the chat in Node: what each event of a course's stream makes of it, what the
// screen says about each outcome of a call, and the line of the share of the subscription.
import { describe, expect, it } from 'vitest';

import type { Entry, StreamEvent } from './api';
import {
    advice,
    type Conversation,
    empty,
    fromLesson,
    goalOf,
    lessonOf,
    markOf,
    nameOf,
    quotaLine,
    reduce,
} from './conversation';

const at = '2026-12-08T15:30:12.345+03:00';
const entry = (seq: number, type: string, data: Record<string, unknown>, by: Entry['by'] = 'gradus'): StreamEvent => ({
    kind: 'entry',
    entry: { seq, at, by, type, data },
});

const run = (events: StreamEvent[], from: Conversation = empty) => events.reduce(reduce, from);

/** A course created, its call, the tutor's message, the end: as the stream gives it to a page that comes after. */
const answered: [StreamEvent, StreamEvent, StreamEvent, StreamEvent, StreamEvent] = [
    entry(1, 'course.created', { request: 'Конкурентность в Go' }, 'learner'),
    entry(2, 'call.started', { cause: 1, provider: 'openai' }),
    entry(3, 'call.message', { call: 2, text: 'Чтобы не тратить время…' }, 'model'),
    entry(4, 'call.ended', { call: 2, model: 'm', outcome: 'answered' }),
    { kind: 'call', call: 0 },
];

describe('reduce', () => {
    it('draws the learner’s request and messages and the tutor’s, and no line for an answer', () => {
        const state = run([
            ...answered,
            entry(5, 'message.sent', { text: 'Пишу сервисы на Go' }, 'learner'),
            entry(6, 'call.started', { cause: 5, provider: 'openai' }),
            entry(7, 'call.message', { call: 6, text: 'Вот как я понял задачу.' }, 'model'),
            entry(8, 'call.ended', { call: 6, outcome: 'answered' }),
        ]);
        expect(state.items).toEqual([
            { kind: 'learner', seq: 1, text: 'Конкурентность в Go' },
            { kind: 'turn', call: 2, seq: 3, parts: [{ kind: 'text', seq: 3, text: 'Чтобы не тратить время…' }] },
            { kind: 'learner', seq: 5, text: 'Пишу сервисы на Go' },
            { kind: 'turn', call: 6, seq: 7, parts: [{ kind: 'text', seq: 7, text: 'Вот как я понял задачу.' }] },
        ]);
        expect(state).toMatchObject({ last: 8, call: 0, writing: null });
    });

    it('counts the calls that end after the page came, not those of the journal it was given first', () => {
        expect(run(answered.slice(0, 4))).toMatchObject({ live: false, settled: 0 });
        expect(run(answered)).toMatchObject({ live: true, settled: 0 });
        const state = run([
            ...answered,
            entry(5, 'message.sent', { text: 'Пишу сервисы на Go' }, 'learner'),
            entry(6, 'call.started', { cause: 5, provider: 'openai' }),
            entry(7, 'call.ended', { call: 6, outcome: 'failed' }),
            { kind: 'lost' },
            entry(8, 'message.sent', { text: 'Ещё раз' }, 'learner'),
            entry(9, 'call.started', { cause: 8, provider: 'openai' }),
            entry(10, 'call.ended', { call: 9, outcome: 'answered' }),
        ]);
        expect(state.settled).toBe(2);
    });

    it('does not know whether a call runs until the stream says it', () => {
        expect(empty.call).toBeNull();
        expect(run(answered.slice(0, 2)).call).toBe(2);
        expect(run(answered).call).toBe(0);
    });

    it('does not know whether a call runs after a turn of the learner, until the call begins or the stream says none did', () => {
        const sent = run([...answered, entry(5, 'message.sent', { text: 'Ещё' }, 'learner')]);
        expect(sent.call).toBeNull();
        expect(run([entry(6, 'call.started', { cause: 5, provider: 'openai' })], sent).call).toBe(6);
        expect(run([{ kind: 'call', call: 0 }], sent).call).toBe(0);
        expect(run([answered[0]]).call).toBeNull();
    });

    it('takes a call that a crash left without its end for no call, once the stream says none runs', () => {
        const state = run([answered[0], answered[1], { kind: 'call', call: 0 }]);
        expect(state.call).toBe(0);
        expect(state.items).toHaveLength(1);
    });

    it('grows the message being written by its pieces, and replaces it by the message written', () => {
        const started = run([...answered.slice(0, 2), { kind: 'call', call: 2 }]);
        const pieces = run(
            [
                { kind: 'delta', call: 2, text: 'Чтобы ' },
                { kind: 'delta', call: 2, text: 'не' },
            ],
            started,
        );
        expect(pieces.writing).toEqual({ call: 2, text: 'Чтобы не' });
        expect(run([{ kind: 'partial', call: 2, text: 'Чтобы не тратить' }], pieces).writing).toEqual({
            call: 2,
            text: 'Чтобы не тратить',
        });
        const written = run([answered[2]], pieces);
        expect(written.writing).toBeNull();
        expect(written.items.at(-1)).toEqual({
            kind: 'turn',
            call: 2,
            seq: 3,
            parts: [{ kind: 'text', seq: 3, text: 'Чтобы не тратить время…' }],
        });
        expect(written.call).toBe(2);
    });

    it('passes over the pieces of a call that is not the one under way', () => {
        const started = run([...answered.slice(0, 2), { kind: 'call', call: 2 }]);
        expect(run([{ kind: 'delta', call: 9, text: 'x' }], started)).toBe(started);
        expect(run([{ kind: 'partial', call: 9, text: 'x' }], started)).toBe(started);
        expect(run([{ kind: 'delta', call: 2, text: 'x' }]).writing).toBeNull();
    });

    it('keeps the message being written when the stream comes back during its call, and drops it after', () => {
        const writing = run(
            [...answered.slice(0, 2), { kind: 'call', call: 2 }, { kind: 'delta', call: 2, text: 'Чтобы' }],
            empty,
        );
        const lost = run([{ kind: 'lost' }], writing);
        expect(lost.call).toBeNull();
        expect(run([{ kind: 'call', call: 2 }], lost).writing).toEqual({ call: 2, text: 'Чтобы' });
        expect(run([{ kind: 'call', call: 0 }], lost).writing).toBeNull();
        expect(run([{ kind: 'closed' }], writing)).toMatchObject({ call: null, writing: null });
    });

    it('passes over an entry given again, as a stream that comes back may', () => {
        const state = run(answered);
        expect(run([answered[0], answered[2]], state)).toBe(state);
    });

    it('takes an entry of a type it does not draw, and draws nothing of it', () => {
        const state = run([...answered, entry(5, 'goal.drafted', { subject: 'Go' }, 'model')]);
        expect(state.last).toBe(5);
        expect(state.items).toHaveLength(2);
    });

    it('draws a call that ended without an answer as a line of what to do, with what the provider said', () => {
        const state = run([
            ...answered.slice(0, 2),
            entry(3, 'call.ended', { call: 2, outcome: 'unreachable', detail: 'dial tcp: refused' }),
            entry(4, 'message.sent', { text: 'Ещё раз' }, 'learner'),
            entry(5, 'call.started', { cause: 4, provider: 'openai' }),
            entry(6, 'call.ended', { call: 5, outcome: 'timeout' }),
        ]);
        expect(state.items.filter((item) => item.kind === 'outcome')).toEqual([
            { kind: 'outcome', seq: 3, outcome: 'unreachable', detail: 'dial tcp: refused' },
            { kind: 'outcome', seq: 6, outcome: 'timeout', detail: '' },
        ]);
        expect(state.call).toBe(0);
    });

    it('drops the message being written when its call ends without writing it', () => {
        const state = run([
            ...answered.slice(0, 2),
            { kind: 'call', call: 2 },
            { kind: 'delta', call: 2, text: 'Чтобы' },
            entry(3, 'call.ended', { call: 2, outcome: 'failed', detail: 'the stream ended before the answer did' }),
        ]);
        expect(state.writing).toBeNull();
        expect(state.call).toBe(0);
    });

    it('leaves the call under way to the end of another', () => {
        const state = run([...answered.slice(0, 2), entry(3, 'call.ended', { call: 1, outcome: 'answered' })]);
        expect(state.call).toBe(2);
    });

    it('draws a field of the wrong type as no text', () => {
        const state = run([entry(1, 'course.created', { request: 5 }, 'learner')]);
        expect(state.items).toEqual([{ kind: 'learner', seq: 1, text: '' }]);
    });

    it('keeps the last share of the subscription', () => {
        const quota = { status: 'allowed', windows: [{ name: 'five_hour', used: 0.5 }] };
        expect(run([{ kind: 'quota', quota }]).quota).toEqual(quota);
    });
});

const scale = { title: 'Насколько уверенно', steps: ['не знаком', 'слышал'], topics: ['Каналы', 'context'] };
const choice = { title: 'Что применяли', options: ['Mutex', 'Cond', 'errgroup'], multiple: true };
const goal = (subject: string) => ({ subject, why: 'Собеседование', term: 'Месяц', finish: ['Нахожу гонку'] });

/** A call of a tool numbered seq in the call, and its result: the model's entry and gradus's. */
const tool = (seq: number, call: number, name: string, input: unknown, failed = false): StreamEvent[] => [
    entry(seq, 'call.tool', { call, name, input }, 'model'),
    entry(seq + 1, 'call.result', { call, tool: seq, text: 'shown', failed }),
];

/** The course created and its call under way, 2. */
const calling: StreamEvent[] = [answered[0], answered[1]];

describe('reduce, the tools of the tutor', () => {
    it('puts all that one call said and showed into one turn, in the order of the journal', () => {
        const state = run([
            ...calling,
            entry(3, 'call.message', { call: 2, text: 'Сначала два вопроса.' }, 'model'),
            ...tool(4, 2, 'ask_choice', choice),
            ...tool(6, 2, 'ask_scale', scale),
            ...tool(8, 2, 'offer_replies', { replies: ['Хватит вопросов'] }),
            entry(10, 'call.message', { call: 2, text: 'Ответьте, когда будете готовы.' }, 'model'),
            entry(11, 'call.ended', { call: 2, outcome: 'answered' }),
        ]);
        expect(state.items).toEqual([
            { kind: 'learner', seq: 1, text: 'Конкурентность в Go' },
            {
                kind: 'turn',
                call: 2,
                seq: 3,
                parts: [
                    { kind: 'text', seq: 3, text: 'Сначала два вопроса.' },
                    { kind: 'widget', seq: 4 },
                    { kind: 'widget', seq: 6 },
                    { kind: 'text', seq: 10, text: 'Ответьте, когда будете готовы.' },
                ],
            },
        ]);
        expect(state.widgets[4]).toEqual({
            widget: { name: 'ask_choice', input: choice },
            shown: true,
            answer: null,
            answered: 0,
        });
        expect(state.widgets[6]?.shown).toBe(true);
        expect(state.replies).toEqual({ call: 2, texts: ['Хватит вопросов'] });
    });

    it('begins a turn with a card, when the call says nothing before it', () => {
        const state = run([...calling, ...tool(3, 2, 'ask_text', { title: 'Где вы пишете на Go?' })]);
        expect(state.items.at(-1)).toEqual({ kind: 'turn', call: 2, seq: 3, parts: [{ kind: 'widget', seq: 3 }] });
    });

    it('shows a widget only once its result says so, and its input is of the shape of its schema', () => {
        const waiting = run([...calling, entry(3, 'call.tool', { call: 2, name: 'ask_scale', input: scale }, 'model')]);
        expect(waiting.widgets[3]?.shown).toBe(false);
        const failed = run([...calling, ...tool(3, 2, 'ask_scale', scale, true)]);
        expect(failed.widgets[3]?.shown).toBe(false);
        const wrong = run([...calling, ...tool(3, 2, 'ask_scale', { ...scale, steps: ['один'] })]);
        expect(wrong.widgets[3]).toEqual({ widget: null, shown: false, answer: null, answered: 0 });
        expect(wrong.items).toHaveLength(1);
        const unknown = run([...calling, ...tool(3, 2, 'run_command', { command: 'ls' })]);
        expect(unknown.items).toHaveLength(1);
        // A second result of the same call changes nothing.
        const twice = run([
            ...calling,
            ...tool(3, 2, 'draft_goal', goal('Go')),
            entry(5, 'call.result', { call: 2, tool: 3, failed: false }),
        ]);
        expect(twice.drafts).toEqual([3]);
        expect(run([entry(9, 'call.result', { call: 2, tool: 8, failed: false })], twice)).toMatchObject({
            drafts: [3],
        });
    });

    it('keeps the last answer to a widget, and the seq of its entry, and waits for the call it starts', () => {
        const shown = run([
            ...calling,
            ...tool(3, 2, 'ask_scale', scale),
            entry(5, 'call.ended', { call: 2, outcome: 'answered' }),
        ]);
        const answered = run([entry(6, 'widget.answered', { tool: 3, answer: { steps: [1, 0] } }, 'learner')], shown);
        expect(answered.widgets[3]).toMatchObject({ answer: { steps: [1, 0] }, answered: 6 });
        expect(answered.call).toBeNull();
        expect(answered.items).toHaveLength(2);
        const again = run(
            [
                entry(7, 'call.started', { cause: 6, provider: 'openai' }),
                entry(8, 'call.ended', { call: 7, outcome: 'answered' }),
                entry(9, 'widget.answered', { tool: 3, answer: { steps: [0, 1] } }, 'learner'),
            ],
            answered,
        );
        expect(again.widgets[3]).toMatchObject({ answer: { steps: [0, 1] }, answered: 9 });
        // An answer that does not fit its widget, or names none, is not kept.
        const misfit = run([entry(10, 'widget.answered', { tool: 3, answer: { steps: [5, 0] } }, 'learner')], again);
        expect(misfit.widgets[3]).toMatchObject({ answer: { steps: [0, 1] }, answered: 9 });
        expect(run([entry(10, 'widget.answered', { tool: 42, answer: {} }, 'learner')], again).widgets).toBe(
            again.widgets,
        );
    });

    it('offers the ready replies of the tutor’s last call, until the learner sends something or another call begins', () => {
        const offered = run([
            ...calling,
            ...tool(3, 2, 'offer_replies', { replies: ['Хватит', 'Срок'] }),
            ...tool(5, 2, 'offer_replies', { replies: ['Срок', 'Задачу'] }),
            ...tool(7, 2, 'ask_scale', scale),
            entry(9, 'call.ended', { call: 2, outcome: 'answered' }),
        ]);
        expect(offered.replies).toEqual({ call: 2, texts: ['Хватит', 'Срок', 'Задачу'] });
        expect(run([entry(10, 'message.sent', { text: 'Хватит' }, 'learner')], offered).replies).toBeNull();
        expect(
            run([entry(10, 'widget.answered', { tool: 7, answer: { steps: [0, 0] } }, 'learner')], offered).replies,
        ).toBeNull();
        expect(run([entry(10, 'call.started', { cause: 1, provider: 'openai' })], offered).replies).toBeNull();
    });

    it('names the course by the latest draft of its goal, or the one confirmed last, and marks each draft', () => {
        expect(nameOf(run(answered))).toBeNull();
        const drafted = run([
            ...calling,
            ...tool(3, 2, 'draft_goal', goal('Go')),
            entry(5, 'call.ended', { call: 2, outcome: 'answered' }),
        ]);
        expect(nameOf(drafted)).toBe('Go');
        expect(goalOf(drafted, 3)).toEqual(goal('Go'));
        expect(goalOf(drafted, 4)).toBeNull();
        expect(markOf(drafted, 3)).toBe('draft');

        const confirmed = run([entry(6, 'goal.confirmed', { tool: 3 }, 'learner')], drafted);
        // A call of the model follows the confirmation, which builds the route.
        expect(confirmed.call).toBeNull();
        expect(markOf(confirmed, 3)).toBe('confirmed');

        const redrafted = run(
            [
                entry(7, 'message.sent', { text: 'Поменяй предмет' }, 'learner'),
                entry(8, 'call.started', { cause: 7, provider: 'openai' }),
                ...tool(9, 8, 'draft_goal', goal('Go и Rust')),
                entry(11, 'call.ended', { call: 8, outcome: 'answered' }),
            ],
            confirmed,
        );
        expect(nameOf(redrafted)).toBe('Go');
        expect(markOf(redrafted, 3)).toBe('confirmed');
        expect(markOf(redrafted, 9)).toBe('draft');

        const reconfirmed = run([entry(12, 'goal.confirmed', { tool: 9 }, 'learner')], redrafted);
        expect(nameOf(reconfirmed)).toBe('Go и Rust');
        expect(markOf(reconfirmed, 3)).toBe('replaced');
        expect(markOf(reconfirmed, 9)).toBe('confirmed');

        // A confirmation of no draft confirms nothing.
        expect(run([entry(13, 'goal.confirmed', { tool: 1 }, 'learner')], reconfirmed).confirmed).toEqual([3, 9]);
    });
});

describe('advice', () => {
    it('says something of its own for each outcome of a call but an answer, and of one it does not know as of a failure', () => {
        const outcomes = [
            'not-found',
            'not-signed-in',
            'too-old',
            'locked',
            'turns',
            'timeout',
            'unauthorized',
            'rate-limited',
            'unreachable',
            'stopped',
            'failed',
        ];
        const said = outcomes.map(advice);
        expect(new Set(said).size).toBe(outcomes.length);
        expect(advice('something-new')).toBe(advice('failed'));
        expect(advice('unauthorized')).toContain('GRADUS_API_KEY');
        expect(advice('unreachable')).toContain('-base-url');
    });
});

describe('quotaLine', () => {
    const now = new Date(2026, 11, 8, 15, 30);

    it('says each window by its name, with its share and when it resets', () => {
        const line = quotaLine(
            {
                status: 'allowed',
                windows: [
                    { name: 'five_hour', used: 0.424, resetsAt: new Date(2026, 11, 8, 18, 0).toISOString() },
                    { name: 'seven_day', used: 0.1, resetsAt: new Date(2026, 11, 12, 9, 5).toISOString() },
                    { name: 'seven_day_opus', used: 1 },
                ],
            },
            now,
        );
        expect(line).toBe(
            'Подписка: 5 часов — 42 %, сброс в 18:00; неделя — 10 %, сброс 12 дек. в 09:05; seven_day_opus — 100 %',
        );
    });

    it('says that the subscription refuses calls, and nothing when it has nothing to say', () => {
        expect(quotaLine({ status: 'rejected', windows: [] }, now)).toBe('Подписка: лимит исчерпан');
        expect(quotaLine({ status: 'allowed', windows: [] }, now)).toBeNull();
        expect(
            quotaLine({ status: 'allowed', windows: [{ name: 'five_hour', used: 0.5, resetsAt: 'никогда' }] }, now),
        ).toBe('Подписка: 5 часов — 50 %');
    });

    it('takes the time of now by default', () => {
        expect(quotaLine({ status: 'allowed', windows: [{ name: 'five_hour', used: 0 }] })).toBe(
            'Подписка: 5 часов — 0 %',
        );
    });
});

const lesson = { node: 'memory', title: 'тест падает', dir: 'lessons/01', theory: 'Гонка — это…', task: 'Исправьте' };

describe('the lessons', () => {
    /** A course answered, the learner's ask for a lesson, and the call that opens one, 5. */
    const opened: StreamEvent[] = [
        ...answered,
        entry(5, 'lesson.asked', {}, 'learner'),
        entry(6, 'call.started', { cause: 5, provider: 'openai' }),
        entry(7, 'call.message', { call: 6, text: 'Добавил в маршрут узел.' }, 'model'),
        ...tool(8, 6, 'start_lesson', lesson),
        ...tool(10, 6, 'write_file', { path: 'lessons/01/task.md', content: '#' }),
        entry(12, 'call.ended', { call: 6, outcome: 'answered' }),
    ];

    it('take an ask for a lesson as a turn of the learner, not drawn, which a call follows', () => {
        const before = run([...answered, ...tool(5, 2, 'offer_replies', { replies: ['Ещё'] })]);
        const state = run([entry(7, 'lesson.asked', {}, 'learner')], before);
        expect(state).toMatchObject({ call: null, replies: null, asked: [7] });
        expect(state.items).toEqual(before.items);
    });

    it('draw a lesson shown as a card of its turn, and keep its input', () => {
        const state = run(opened);
        expect(state.lessons).toEqual([8]);
        expect(lessonOf(state, 8)).toEqual(lesson);
        expect(lessonOf(state, 10)).toBeNull();
        expect(state.items.at(-1)).toMatchObject({
            kind: 'turn',
            call: 6,
            parts: [
                { kind: 'text', seq: 7 },
                { kind: 'widget', seq: 8 },
            ],
        });
        // A lesson refused is not shown, and one not of the shape of its schema is no card.
        const refused = run([...answered, ...tool(5, 2, 'start_lesson', lesson, true)]);
        expect(refused.lessons).toEqual([]);
        expect(lessonOf(refused, 5)).toBeNull();
        const other = run([...answered, ...tool(5, 2, 'start_lesson', { ...lesson, node: ' ' })]);
        expect(other.lessons).toEqual([]);
    });

    it('begin the chat of the lesson at the turn that opened it, else after the last ask, else at the first item', () => {
        const state = run([...opened, entry(13, 'message.sent', { text: 'Почему?' }, 'learner')]);
        expect(fromLesson(state, 8)).toBe(2);
        // Not shown yet, or not there: after the last ask.
        expect(fromLesson(state, 99)).toBe(2);
        expect(fromLesson(state, null)).toBe(2);
        const asked = run([...answered, entry(5, 'lesson.asked', {}, 'learner')]);
        expect(fromLesson(asked, null)).toBe(asked.items.length);
        expect(fromLesson(run(answered), null)).toBe(0);
        expect(fromLesson(run(answered), 3)).toBe(0);
    });
});

describe('an ask for a lesson', () => {
    it('waits for its call to end, or for the stream to say that none runs', () => {
        const asked = run([...answered, entry(5, 'lesson.asked', {}, 'learner')]);
        expect(asked.preparing).toBe(true);
        const started = run([entry(6, 'call.started', { cause: 5 })], asked);
        expect(started.preparing).toBe(true);
        expect(run([entry(7, 'call.ended', { call: 6, outcome: 'answered' })], started).preparing).toBe(false);
        expect(run([{ kind: 'call', call: 0 }], asked).preparing).toBe(false);
        expect(run([{ kind: 'call', call: 6 }], asked).preparing).toBe(true);
        expect(run([{ kind: 'closed' }], asked).preparing).toBe(false);
        expect(run(answered).preparing).toBe(false);
    });
});
