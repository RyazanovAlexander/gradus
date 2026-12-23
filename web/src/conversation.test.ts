// The conversation of the chat in Node: what each event of a course's stream makes of it, what the
// screen says about each outcome of a call, and the line of the share of the subscription.
import { describe, expect, it } from 'vitest';

import type { Entry, OwnKitCard, StreamEvent } from './api';
import {
    advice,
    arranged,
    type Conversation,
    cleaned,
    currentTask,
    empty,
    endOf,
    exitOf,
    finishedAt,
    finishMarkOf,
    fromLesson,
    goalOf,
    isGiven,
    keptVerdict,
    kitMarkOf,
    lessonOf,
    markOf,
    nameOf,
    pageFolder,
    pageOf,
    proposalOf,
    readRun,
    reduce,
    runsOf,
    shareOf,
    turnAfter,
    turnsOf,
    verdictExecuted,
    verdictFolder,
    verdictTask,
    writesKits,
} from './conversation';
import { texts } from './i18n';

const { ru, en } = { ru: texts.ru.conversation, en: texts.en.conversation };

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
            { kind: 'outcome', seq: 3, outcome: 'unreachable', detail: 'dial tcp: refused', drafted: false },
            { kind: 'outcome', seq: 6, outcome: 'timeout', detail: '', drafted: false },
        ]);
        expect(state.call).toBe(0);
    });

    it('says of a call that ended whether it wrote a draft of a kit, and not of the call after it', () => {
        const write = (seq: number, call: number, failed: boolean) => [
            entry(seq, 'call.tool', { call, name: 'write_kit', input: { kit: 'own-haskell' } }, 'model'),
            entry(seq + 1, 'call.result', { call, tool: seq, text: 'said', failed }),
        ];
        const state = run([
            ...answered.slice(0, 2),
            ...write(3, 2, false),
            ...write(5, 2, true),
            entry(7, 'call.ended', { call: 2, outcome: 'timeout' }),
            entry(8, 'message.sent', { text: 'Продолжай' }, 'learner'),
            entry(9, 'call.started', { cause: 8 }),
            ...write(10, 9, true),
            entry(12, 'call.tool', { call: 9, name: 'write_kit', input: { kit: 'own-haskell' } }, 'model'),
            entry(13, 'call.ended', { call: 9, outcome: 'turns' }),
        ]);
        expect(state.items.filter((item) => item.kind === 'outcome')).toMatchObject([
            { seq: 7, drafted: true },
            { seq: 13, drafted: false },
        ]);
        expect(state.items).toHaveLength(4);
    });

    it('waits for the call a kit confirmed starts, and draws no message of it', () => {
        const before = run([
            ...answered.slice(0, 2),
            entry(3, 'call.tool', { call: 2, name: 'offer_replies', input: { replies: ['Да'] } }, 'model'),
            entry(4, 'call.result', { call: 2, tool: 3, failed: false }),
            entry(5, 'call.tool', { call: 2, name: 'show_kit', input: { kit: 'own-haskell' } }, 'model'),
            entry(6, 'call.result', { call: 2, tool: 5, text: 'shown', failed: false, card: { id: 'own-haskell' } }),
            entry(7, 'call.ended', { call: 2, outcome: 'answered' }),
        ]);
        expect(before).toMatchObject({ call: 0, replies: { texts: ['Да'] } });
        const confirmed = run(
            [entry(8, 'kit.confirmed', { tool: 5, kit: 'own-haskell', hash: '9f86' }, 'learner')],
            before,
        );
        expect(confirmed).toMatchObject({ last: 8, call: null, replies: null });
        expect(confirmed.items).toEqual(before.items);
        expect(run([entry(9, 'call.started', { cause: 8 })], confirmed).call).toBe(9);
    });

    it('waits for the call a failure of a kit given starts, keeps what was given, and draws no message of it', () => {
        const before = run([
            ...answered.slice(0, 2),
            entry(3, 'call.tool', { call: 2, name: 'offer_replies', input: { replies: ['Да'] } }, 'model'),
            entry(4, 'call.result', { call: 2, tool: 3, failed: false }),
            entry(5, 'call.ended', { call: 2, outcome: 'answered' }),
        ]);
        const failure = { kit: 'own-haskell', hash: '9f86', stage: 'build', at: '2026-12-22T12:00:00.123456789Z' };
        const given = run([entry(6, 'kit.failed', { ...failure, code: 1, output: 'wrong' }, 'learner')], before);
        expect(given).toMatchObject({ last: 6, call: null, replies: null, kitFailures: [failure] });
        expect(given.items).toEqual(before.items);
        const again = run(
            [entry(7, 'call.started', { cause: 6 }), entry(8, 'kit.failed', { kit: 'own-x', later: {} }, 'learner')],
            given,
        );
        const bare = { kit: 'own-x', hash: '', stage: '', at: '' };
        expect(again.kitFailures).toEqual([failure, bare]);
        // It is that very one, not another of the same files, nor one of the same moment at another stage.
        const next = { ...failure, at: '2026-12-22T12:05:00Z' };
        expect(isGiven(given, failure)).toBe(true);
        const others = [
            next,
            { ...failure, stage: 'example' },
            { ...failure, hash: 'a' },
            { ...failure, kit: 'own-x' },
        ];
        expect(others.map((other) => isGiven(given, other))).toEqual([false, false, false, false]);
        // The next failure of the kit takes the place of the one before; a card confirmed, and a lesson
        // opened, end them.
        expect(run([entry(9, 'kit.failed', next, 'learner')], again).kitFailures).toEqual([bare, next]);
        const confirmed = entry(9, 'kit.confirmed', { tool: 5, kit: 'own-haskell', hash: 'aa' }, 'learner');
        expect(run([confirmed], again).kitFailures).toEqual([bare]);
        const start = { node: 'a', title: 'A', dir: '01-a', theory: 'T', task: 'T' };
        const opened = run(
            [
                entry(9, 'call.tool', { call: 7, name: 'start_lesson', input: start }, 'model'),
                entry(10, 'call.result', { call: 7, tool: 9, text: 'opened', failed: false }),
            ],
            again,
        );
        expect(opened).toMatchObject({ lessons: [9], kitFailures: [] });
    });

    it('knows whether the tutor writes kits: until a goal is confirmed, and of one of the learner’s own', () => {
        const goal = (kit?: string) => {
            const input = { subject: 'Go', why: 'a', term: 'b', finish: ['c'], ...(kit === undefined ? {} : { kit }) };
            return run([
                ...answered.slice(0, 2),
                entry(3, 'call.tool', { call: 2, name: 'draft_goal', input }, 'model'),
                entry(4, 'call.result', { call: 2, tool: 3, text: 'shown', failed: false }),
                entry(5, 'call.ended', { call: 2, outcome: 'answered' }),
            ]);
        };
        const confirmed = entry(6, 'goal.confirmed', { tool: 3 }, 'learner');
        expect(writesKits(empty)).toBe(true);
        expect(writesKits(goal('go'))).toBe(true);
        expect(writesKits(run([confirmed], goal('go')))).toBe(false);
        expect(writesKits(run([confirmed], goal('own-haskell')))).toBe(true);
        expect(writesKits(run([confirmed], goal()))).toBe(true);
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
const goal = (subject: string) => ({
    subject,
    why: 'Писать конкурентный код',
    term: 'Месяц',
    finish: ['Нахожу гонку'],
});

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
            'interrupted',
            'failed',
        ];
        const said = outcomes.map((outcome) => advice(outcome, false, ru));
        expect(new Set(said).size).toBe(outcomes.length);
        expect(advice('something-new', false, ru)).toBe(advice('failed', false, ru));
        expect(advice('toString', true, ru)).toBe(advice('failed', false, ru));
        expect(advice('unauthorized', false, ru)).toContain('GRADUS_API_KEY');
        expect(advice('unreachable', false, ru)).toContain('-base-url');
        // In English, as many words, each its own.
        expect(new Set(outcomes.map((outcome) => advice(outcome, false, en))).size).toBe(outcomes.length);
        expect(advice('unauthorized', false, en)).toBe(
            'The provider did not accept the key. Set the key in GRADUS_API_KEY or check the one set, and restart gradus.',
        );
    });

    it('says of a call cut short that what it did is saved, the draft of a kit by its name, and how to go on', () => {
        for (const [say, shorter, saved, goOn] of [
            [ru, 'короче', 'сохранилось', '«Продолжай»'],
            [en, 'shorter', 'is saved', '“Go on”'],
        ] as const) {
            for (const outcome of ['turns', 'timeout']) {
                for (const drafted of [false, true]) {
                    expect(advice(outcome, drafted, say)).not.toContain(shorter);
                    expect(advice(outcome, drafted, say)).toContain(goOn);
                }
                expect(advice(outcome, false, say)).toContain(saved);
                expect(advice(outcome, true, say)).not.toBe(advice(outcome, false, say));
            }
            expect(advice('turns', true, say)).not.toBe(advice('timeout', true, say));
            // Another end is said as it is without a draft.
            expect(advice('unreachable', true, say)).toBe(advice('unreachable', false, say));
        }
    });
});

describe('shareOf', () => {
    const now = new Date(2026, 11, 8, 15, 30);
    const nb = ' ';

    it('gives the window nearest its limit first, then the others in their order, each with when it resets', () => {
        const share = shareOf(
            {
                status: 'allowed',
                windows: [
                    { name: 'five_hour', used: 0.424, resetsAt: new Date(2026, 11, 8, 18, 0).toISOString() },
                    { name: 'seven_day', used: 0.93, resetsAt: new Date(2026, 11, 12, 9, 5).toISOString() },
                    { name: 'seven_day_opus', used: 0.1 },
                ],
            },
            ru,
            now,
        );
        expect(share).toEqual({
            number: `93${nb}%`,
            windows: [
                { name: 'Неделя', share: `93${nb}%`, resets: 'Сброс 12 дек. в 09:05' },
                { name: '5 часов', share: `42${nb}%`, resets: 'Сброс в 18:00' },
                { name: 'seven_day_opus', share: `10${nb}%`, resets: null },
            ],
            exhausted: false,
            label: `Подписка: неделя — 93${nb}%`,
        });
    });

    it('keeps the first of two windows as near their limit', () => {
        const share = shareOf(
            {
                status: 'allowed',
                windows: [
                    { name: 'five_hour', used: 0.5 },
                    { name: 'seven_day', used: 0.5 },
                ],
            },
            ru,
            now,
        );
        expect(share?.windows.map((w) => w.name)).toEqual(['5 часов', 'Неделя']);
    });

    it('says that the subscription refuses calls, and nothing when it has nothing to say', () => {
        expect(shareOf({ status: 'rejected', windows: [] }, ru, now)).toEqual({
            number: 'лимит',
            windows: [],
            exhausted: true,
            label: 'Подписка: лимит исчерпан',
        });
        expect(shareOf({ status: 'allowed', windows: [] }, ru, now)).toBeNull();
        expect(
            shareOf({ status: 'allowed', windows: [{ name: 'five_hour', used: 0.5, resetsAt: 'никогда' }] }, ru, now)
                ?.windows,
        ).toEqual([{ name: '5 часов', share: `50${nb}%`, resets: null }]);
    });

    it('takes the time of now by default', () => {
        expect(shareOf({ status: 'allowed', windows: [{ name: 'five_hour', used: 0 }] }, ru)?.number).toBe(`0${nb}%`);
    });

    it('says the windows in English', () => {
        const share = shareOf(
            {
                status: 'rejected',
                windows: [
                    { name: 'five_hour', used: 0.424, resetsAt: new Date(2026, 11, 8, 18, 0).toISOString() },
                    { name: 'seven_day', used: 1, resetsAt: new Date(2026, 11, 12, 9, 5).toISOString() },
                    { name: 'constructor', used: 0.1 },
                ],
            },
            en,
            now,
        );
        expect(share).toEqual({
            number: '100%',
            windows: [
                { name: 'Week', share: '100%', resets: 'Resets 12 Dec at 09:05' },
                { name: '5 hours', share: '42%', resets: 'Resets at 18:00' },
                { name: 'constructor', share: '10%', resets: null },
            ],
            exhausted: true,
            label: 'Subscription: week — 100%, limit reached',
        });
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

    it('draw a page shown as a card of its turn, on the lesson whose folder its result names', () => {
        const page = { title: 'Две горутины', html: '<p>шаг</p>' };
        const shown = (seq: number, folder: string, failed = false): StreamEvent[] => [
            entry(seq, 'call.tool', { call: 14, name: 'show_page', input: page }, 'model'),
            entry(seq + 1, 'call.result', {
                call: 14,
                tool: seq,
                text: failed
                    ? 'No page is shown: no lesson is open.'
                    : `The page is shown in the lesson in the folder ${folder}: …`,
                failed,
            }),
        ];
        const state = run([
            ...opened,
            entry(13, 'message.sent', { text: 'Покажите' }, 'learner'),
            entry(14, 'call.started', { cause: 13, provider: 'openai' }),
            ...shown(15, '"lessons/01/"'),
            ...shown(17, '"lessons/09"'),
            ...shown(19, 'lessons/01'),
            ...shown(21, '"lessons/01"', true),
        ]);
        expect(pageOf(state, 15)).toEqual({ title: 'Две горутины', lesson: 8, latest: 15 });
        // A folder of no lesson, or none named: a page the screen cannot tie to its lesson, which stands for itself.
        expect(pageOf(state, 17)).toEqual({ title: 'Две горутины', lesson: 0, latest: 17 });
        expect(pageOf(state, 19)).toEqual({ title: 'Две горутины', lesson: 0, latest: 19 });
        // Refused, or no page: none.
        expect(pageOf(state, 21)).toBeNull();
        expect(pageOf(state, 8)).toBeNull();
        expect(state.items.at(-1)).toMatchObject({
            kind: 'turn',
            call: 14,
            parts: [
                { kind: 'widget', seq: 15 },
                { kind: 'widget', seq: 17 },
                { kind: 'widget', seq: 19 },
                { kind: 'widget', seq: 21 },
            ],
        });
        // A page sent again under its title in its lesson stands for the earlier one; another title does not.
        const again = run(
            [
                ...shown(23, '"lessons/01"'),
                entry(
                    25,
                    'call.tool',
                    { call: 14, name: 'show_page', input: { title: 'Канал', html: '<p>к</p>' } },
                    'model',
                ),
                entry(26, 'call.result', {
                    call: 14,
                    tool: 25,
                    text: 'The page is shown in the lesson in the folder "lessons/01": …',
                    failed: false,
                }),
            ],
            state,
        );
        expect(pageOf(again, 15)).toEqual({ title: 'Две горутины', lesson: 8, latest: 23 });
        expect(pageOf(again, 25)).toEqual({ title: 'Канал', lesson: 8, latest: 25 });
        expect(pageOf(again, 17)?.latest).toBe(17);
        expect(pageFolder('The page is shown in the lesson in the folder "a/\\"b\\"": x')).toBe('a/"b"');
        expect(pageFolder('The verdict is kept on the lesson in the folder "a": x')).toBeNull();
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

    it('count the tutor’s turns, and give the one after the first n', () => {
        const state = run([
            ...answered,
            entry(5, 'message.sent', { text: 'Почему?' }, 'learner'),
            entry(6, 'call.started', { cause: 5, provider: 'openai' }),
            entry(7, 'call.message', { call: 6, text: 'Потому что.' }, 'model'),
            entry(8, 'call.ended', { call: 6, model: 'm', outcome: 'answered' }),
        ]);
        expect(turnsOf(state)).toBe(2);
        // The learner’s message between them is no turn of the tutor.
        expect([turnAfter(state, 0), turnAfter(state, 1), turnAfter(state, 2)]).toEqual([3, 7, null]);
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

describe('a check of a lesson', () => {
    /** A lesson opened, 8, by the call 6, and its folder's solution handed in, 13, with the call it started, 14. */
    const opened: StreamEvent[] = [
        ...answered,
        entry(5, 'lesson.asked', {}, 'learner'),
        entry(6, 'call.started', { cause: 5, provider: 'openai' }),
        ...tool(7, 6, 'start_lesson', lesson),
        entry(9, 'call.ended', { call: 6, outcome: 'answered' }),
    ];
    const checked: StreamEvent[] = [
        ...opened,
        entry(13, 'lesson.checked', { lesson: 7, files: [], omitted: [], more: 0 }, 'learner'),
        entry(14, 'call.started', { cause: 13, provider: 'openai' }),
    ];
    const race = ['go', 'test', '-race', './...'];
    const ranRace = (seq: number, call: number, text: string, failed = false): StreamEvent[] => [
        entry(seq, 'call.tool', { call, name: 'run', input: { command: race, dir: 'lessons/01' } }, 'model'),
        entry(seq + 1, 'call.result', { call, tool: seq, text, failed }),
    ];
    const verdict = (seq: number, call: number, input: unknown, failed = false): StreamEvent[] => [
        entry(seq, 'call.tool', { call, name: 'give_verdict', input }, 'model'),
        entry(seq + 1, 'call.result', { call, tool: seq, text: 'The verdict is kept', failed }),
    ];

    it('keeps a verdict whose result names no folder, of an older gradus, only on the last lesson while it is open', () => {
        const passed = run([...checked, ...verdict(19, 14, { passed: true, runs: [] })]);
        expect(keptVerdict(passed, 19)?.lesson).toBe(7);
        // The lesson is passed: a later verdict is on no lesson, as gradus reads it (lesson.Read).
        const again = run(verdict(21, 14, { passed: false, runs: [] }), passed);
        expect(keptVerdict(again, 21)).toBeNull();
        expect(again.passed).toEqual([7]);
        const skipped = run([
            ...opened,
            entry(13, 'lesson.skipped', { lesson: 7 }, 'learner'),
            entry(14, 'call.started', { cause: 13, provider: 'openai' }),
            ...verdict(19, 14, { passed: true, runs: [] }),
        ]);
        expect(keptVerdict(skipped, 19)).toBeNull();
        expect(skipped.passed).toEqual([]);
    });

    /** A lesson of three tasks opened, 7, by the call 6, in the folder lessons/01 (DECISIONS.md, entry 40). */
    const withTasks: StreamEvent[] = [
        ...answered,
        entry(5, 'lesson.asked', {}, 'learner'),
        entry(6, 'call.started', { cause: 5, provider: 'openai' }),
        ...tool(7, 6, 'start_lesson', { ...lesson, steps: ['один', 'два', 'три'] }),
        entry(9, 'call.ended', { call: 6, outcome: 'answered' }),
    ];
    const onTask = (seq: number, call: number, passed: boolean, text: string): StreamEvent[] => [
        entry(seq, 'call.tool', { call, name: 'give_verdict', input: { passed, runs: [] } }, 'model'),
        entry(seq + 1, 'call.result', {
            call,
            tool: seq,
            text: `The verdict is kept on the lesson in the folder "lessons/01", ${text}`,
            failed: false,
        }),
    ];

    it('keeps a verdict on a task, which closes the lesson only when its result says so', () => {
        const first = run([
            ...withTasks,
            ...onTask(
                19,
                14,
                true,
                'on its task 1 of 3: the solution is right, judged. The task is done; the task 2 is current.',
            ),
        ]);
        expect(keptVerdict(first, 19)).toMatchObject({ lesson: 7, task: 1, of: 3, passed: true });
        expect(first.passed).toEqual([]);
        expect(endOf(first, 7)).toBe('closed');
        const last = run(
            onTask(
                21,
                15,
                true,
                'on its task 3 of 3: the solution is right, judged. The task is done, and so is every task of the lesson: the lesson is closed.',
            ),
            first,
        );
        expect(last.passed).toEqual([7]);
        expect(endOf(last, 7)).toBe('passed');
        const skipped = run(
            onTask(
                21,
                15,
                true,
                'on its task 3 of 3: the solution is right, judged. The task is done; every task is done or skipped, and the lesson is closed.',
            ),
            first,
        );
        expect([skipped.passed, endOf(skipped, 7)]).toEqual([[], 'skipped']);
    });

    it('closes a lesson of tasks by a skip of its last task alone', () => {
        const second = run([
            ...withTasks,
            entry(13, 'lesson.skipped', { lesson: 7, step: 1 }, 'learner'),
            entry(14, 'lesson.skipped', { lesson: 7, step: 2 }, 'learner'),
        ]);
        expect([second.skipped, currentTask(second, 7)]).toEqual([[], 2]);
        expect(second.handed[7]).toBe(14);
        const third = run([entry(15, 'lesson.skipped', { lesson: 7, step: 3 }, 'learner')], second);
        expect(third.skipped).toEqual([7]);
        // As gradus reads it: the lesson closes once no task is left neither done nor skipped, whichever
        // the skip names — here after an earlier gradus marked the third done and a verdict the first.
        const marked = run([
            ...withTasks,
            entry(
                13,
                'call.tool',
                { call: 12, name: 'give_verdict', input: { passed: false, runs: [], steps: [false, false, true] } },
                'model',
            ),
            entry(14, 'call.result', {
                call: 12,
                tool: 13,
                text: 'The verdict is kept on the lesson in the folder "lessons/01": the solution is wrong, judged. The lesson stays open.',
                failed: false,
            }),
            ...onTask(
                15,
                12,
                true,
                'on its task 1 of 3: the solution is right, judged. The task is done; the task 2 is current.',
            ),
        ]);
        expect([currentTask(marked, 7), marked.skipped]).toEqual([1, []]);
        const closed = run([entry(17, 'lesson.skipped', { lesson: 7, step: 2 }, 'learner')], marked);
        expect([currentTask(closed, 7), closed.skipped, endOf(closed, 7)]).toEqual([3, [7], 'skipped']);
        // A skip that names no task skips the lesson whole, as an earlier gradus wrote it.
        expect(run([...withTasks, entry(13, 'lesson.skipped', { lesson: 7 }, 'learner')]).skipped).toEqual([7]);
    });

    it('reads whether a verdict was checked by a run from its result, and by its runs when it does not say', () => {
        const head = 'The verdict is kept on the lesson in the folder ';
        expect(verdictExecuted(`${head}"a": the solution is right, executed. The lesson is closed.`)).toBe(true);
        expect(verdictExecuted(`${head}"a \\" b", on its task 1 of 2: the solution is wrong, judged. The`)).toBe(false);
        expect(verdictExecuted('The verdict is kept: the solution is right, executed. The lesson is closed.')).toBe(
            true,
        );
        expect(verdictExecuted(`${head}": the solution is right, executed.": the solution is right, judged. T`)).toBe(
            false,
        );
        for (const none of ['The verdict is kept', `${head}a: the solution is right, judged.`, 'No verdict is given']) {
            expect(verdictExecuted(none)).toBeNull();
        }
        const named = (runs: string[], text: string) =>
            keptVerdict(
                run([
                    ...checked,
                    entry(19, 'call.tool', { call: 14, name: 'give_verdict', input: { passed: true, runs } }, 'model'),
                    entry(20, 'call.result', { call: 14, tool: 19, text, failed: false }),
                ]),
                19,
            )?.executed;
        // A run of a command that only reads is named, and checks nothing.
        expect(named(['run-0a'], `${head}"lessons/01": the solution is right, judged. The lesson is closed.`)).toBe(
            false,
        );
        expect(named(['run-0a'], `${head}"lessons/01": the solution is right, executed. The lesson is closed.`)).toBe(
            true,
        );
        expect([named(['run-0a'], 'The verdict is kept'), named([], 'The verdict is kept')]).toEqual([true, false]);
    });

    it('reads the task of a verdict from its result', () => {
        const head = 'The verdict is kept on the lesson in the folder ';
        expect(verdictTask(`${head}"a", on its task 2 of 3: the solution is right, executed.`)).toEqual({
            task: 2,
            of: 3,
        });
        expect(verdictTask(`${head}"a \\" b", on its task 1 of 2: the solution is wrong.`)).toEqual({ task: 1, of: 2 });
        expect(verdictTask(`${head}"a": the solution is right, executed. The lesson is closed.`)).toBeNull();
        expect(verdictTask(`${head}"a", on its task 4 of 3: right.`)).toBeNull();
        expect(verdictTask('The verdict is kept')).toBeNull();
    });

    it('takes «Проверить» as a turn of the learner, not drawn, and checks until its call ends', () => {
        const before = run(opened);
        const state = run([entry(13, 'lesson.checked', { lesson: 7 }, 'learner')], before);
        expect(state).toMatchObject({ call: null, replies: null, checking: true });
        expect(state.checks).toEqual([{ seq: 13, lesson: 7, call: null }]);
        expect(state.items).toEqual(before.items);
        const started = run([entry(14, 'call.started', { cause: 13 })], state);
        expect(started.checks).toEqual([{ seq: 13, lesson: 7, call: 14 }]);
        expect(started.checking).toBe(true);
        expect(run([entry(20, 'call.ended', { call: 14, outcome: 'answered' })], started).checking).toBe(false);
        expect(run([{ kind: 'call', call: 0 }], state).checking).toBe(false);
        expect(run([{ kind: 'closed' }], started).checking).toBe(false);
        // A call another turn caused is not the check's.
        expect(run([entry(14, 'call.started', { cause: 12 })], state).checks).toEqual([
            { seq: 13, lesson: 7, call: null },
        ]);
    });

    it('takes «Пропустить» as a turn of the learner, not drawn, which ends the lesson skipped', () => {
        const before = run(opened);
        const state = run([entry(13, 'lesson.skipped', { lesson: 7 }, 'learner')], before);
        expect(state).toMatchObject({ call: null, replies: null, skipped: [7], checking: false });
        expect(state.items).toEqual(before.items);
        expect(endOf(state, 7)).toBe('skipped');
        expect(endOf(before, 7)).toBe('closed');
    });

    it('keeps the runs of the tutor and what each gave, and leaves those refused out of the check', () => {
        const state = run([
            ...checked,
            ...ranRace(15, 14, 'go: the command is not on the teacher’s list', true),
            ...ranRace(
                17,
                14,
                'Run run-0a1b: go test -race ./... exited with code 1. Its output:\nWARNING: DATA RACE\nFAIL',
            ),
            entry(
                19,
                'call.tool',
                { call: 14, name: 'run', input: { command: ['go', 'vet', '.'], dir: 'lessons/01' } },
                'model',
            ),
        ]);
        expect(state.runs[15]).toMatchObject({ refused: true, ran: null });
        expect(state.runs[17]).toEqual({
            call: 14,
            command: race,
            dir: 'lessons/01',
            refused: false,
            ran: { id: 'run-0a1b', code: 1, killed: false, output: 'WARNING: DATA RACE\nFAIL', truncated: false },
        });
        expect(state.checks).toEqual([{ seq: 13, lesson: 7, call: 14 }]);
        // The run still running is there, with nothing it gave yet.
        expect(state.runs[19]).toMatchObject({ command: ['go', 'vet', '.'], ran: null, refused: false });
        // A run's input not of its shape is no run.
        const other = run(
            [entry(21, 'call.tool', { call: 14, name: 'run', input: { command: [], dir: 'x' } }, 'model')],
            state,
        );
        expect(other.runs[21]).toBeUndefined();
    });

    it('keeps the last state of the course’s IDE the stream gave', () => {
        const building = { state: 'building', step: { n: 4, of: 8, name: 'Go 1.27.4' } };
        const state = run([...answered, { kind: 'ide', ide: building }]);
        expect(state.ide).toEqual(building);
        expect(state.items).toEqual(run(answered).items);
        const running = run([{ kind: 'ide', ide: { state: 'running', address: '/ide/x/' } }, { kind: 'lost' }], state);
        expect(running.ide).toEqual({ state: 'running', address: '/ide/x/' });
        expect(empty.ide).toBeNull();
    });

    it('reads what a run gave from its result', () => {
        const ok = readRun(race, 'Run run-ff: go test -race ./... exited with code 0, with no output.');
        expect(ok).toEqual({ id: 'run-ff', code: 0, killed: false, output: '', truncated: false });
        const killed = readRun(
            race,
            'Run run-ff: go test -race ./... was killed at its limit of 2m0s. Its output:\nok',
        );
        expect(killed).toEqual({ id: 'run-ff', code: null, killed: true, output: 'ok', truncated: false });
        const long = readRun(
            race,
            'Run run-ff: go test -race ./... exited with code 2. The last 65536 bytes of its output:\na\nb',
        );
        expect(long).toEqual({ id: 'run-ff', code: 2, killed: false, output: 'a\nb', truncated: true });
        // A command whose words say what a result says is read by the command the call gave.
        const odd = ['go', 'run', 'exited with code 9'];
        expect(readRun(odd, 'Run run-ff: go run exited with code 9 exited with code -1, with no output.').code).toBe(
            -1,
        );
        // Another shape is all output.
        const other = { id: '', code: null, killed: false, output: 'something else', truncated: false };
        expect(readRun(race, 'something else')).toEqual(other);
        expect(readRun(race, 'Run run-ff: go vet exited with code 0')).toMatchObject({
            id: '',
            output: 'Run run-ff: go vet exited with code 0',
        });
        expect(readRun(race, 'Run run-ff: go test -race ./... ended')).toMatchObject({ id: '', code: null });
        expect(exitOf(ok, ru)).toBe('код выхода 0');
        expect(exitOf(ok, en)).toBe('exit code 0');
        expect(exitOf(killed, en)).toBe('stopped at the time limit');
        expect(exitOf(killed, ru)).toBe('остановлен по пределу времени');
        expect(exitOf(other, ru)).toBeNull();
    });

    it('draws a verdict gradus kept in the turn of its call, on the open lesson, with the runs it names', () => {
        const state = run([
            ...checked,
            ...ranRace(15, 14, 'Run run-0a: go test -race ./... exited with code 1. Its output:\nFAIL'),
            ...ranRace(17, 14, 'Run run-0b: go test -race ./... exited with code 0, with no output.'),
            ...verdict(19, 14, { passed: true, runs: ['run-0b', 'run-0a'] }),
            entry(21, 'call.message', { call: 14, text: 'Теперь верно.' }, 'model'),
        ]);
        const kept = keptVerdict(state, 19);
        expect(kept).toEqual({
            call: 14,
            passed: true,
            runs: ['run-0b', 'run-0a'],
            kept: true,
            executed: true,
            lesson: 7,
            task: 0,
            of: 0,
        });
        expect(runsOf(state, kept ?? (null as never)).map((each) => each.ran?.id)).toEqual(['run-0b', 'run-0a']);
        expect(state.passed).toEqual([7]);
        expect(endOf(state, 7)).toBe('passed');
        expect(state.items.at(-1)).toMatchObject({
            kind: 'turn',
            call: 14,
            parts: [
                { kind: 'verdict', seq: 19 },
                { kind: 'text', seq: 21 },
            ],
        });
    });

    it('draws no verdict gradus refused, nor one not of its shape, and «неверно» passes no lesson', () => {
        const refused = run([...checked, ...verdict(15, 14, { passed: true, runs: ['run-zz'] }, true)]);
        expect(keptVerdict(refused, 15)).toBeNull();
        expect(refused.passed).toEqual([]);
        expect(refused.items).toEqual(run(checked).items);
        const shapeless = run([...checked, ...verdict(15, 14, { passed: 'yes', runs: [] })]);
        expect(shapeless.verdicts[15]).toBeUndefined();
        const wrong = run([...checked, ...verdict(15, 14, { passed: false, runs: [] })]);
        expect(keptVerdict(wrong, 15)).toMatchObject({ passed: false, runs: [], lesson: 7 });
        expect(wrong.passed).toEqual([]);
        expect(endOf(wrong, 7)).toBe('closed');
        // A result given again changes nothing.
        expect(
            run([entry(17, 'call.result', { call: 14, tool: 15, text: 'again', failed: false })], wrong).items,
        ).toEqual(wrong.items);
        // With no lesson shown, a verdict is kept on none.
        const none = run([...calling, ...verdict(3, 2, { passed: true, runs: [] })]);
        expect(keptVerdict(none, 3)).toBeNull();
    });

    it('keeps a verdict on the lesson its result names by its folder, whatever the order of the results', () => {
        const keptOn = (seq: number, call: number, dir: string, passed: boolean): StreamEvent[] => [
            entry(seq, 'call.tool', { call, name: 'give_verdict', input: { passed, runs: [] } }, 'model'),
            entry(seq + 1, 'call.result', {
                call,
                tool: seq,
                text: `The verdict is kept on the lesson in the folder ${JSON.stringify(dir)}: the solution is right, judged.`,
                failed: false,
            }),
        ];
        const next = { ...lesson, dir: 'lessons/02/' };
        // A verdict on the lesson the same call opens, whose result comes after the verdict's.
        const first = run([
            ...checked,
            entry(15, 'call.tool', { call: 14, name: 'start_lesson', input: next }, 'model'),
            ...keptOn(16, 14, 'lessons/02', true),
            entry(18, 'call.result', { call: 14, tool: 15, text: 'The lesson is open', failed: false }),
        ]);
        expect(keptVerdict(first, 16)).toMatchObject({ lesson: 15 });
        expect(first.passed).toEqual([15]);
        expect(first.lessons).toEqual([7, 15]);
        // A verdict on the open lesson, whose result comes after that of the next lesson the call opens.
        const last = run([...checked, ...tool(15, 14, 'start_lesson', next), ...keptOn(17, 14, 'lessons/01', true)]);
        expect(keptVerdict(last, 17)).toMatchObject({ lesson: 7 });
        expect(last.passed).toEqual([7]);
        // A folder no lesson has keeps it on none; a result of an earlier gradus, on the last lesson shown.
        expect(keptVerdict(run([...checked, ...keptOn(15, 14, 'lessons/09', true)]), 15)).toBeNull();
        expect(
            keptVerdict(
                run([
                    ...checked,
                    ...tool(15, 14, 'start_lesson', next),
                    ...verdict(17, 14, { passed: true, runs: [] }),
                ]),
                17,
            ),
        ).toMatchObject({ lesson: 15 });
    });

    it('keeps no verdict on a lesson gradus refused, though it names the same folder', () => {
        const next = { ...lesson, dir: 'lessons/02' };
        // The lesson 15 opened, the lesson 17 in its folder refused; the results come 17, 19, 15.
        const state = run([
            ...checked,
            entry(15, 'call.tool', { call: 14, name: 'start_lesson', input: next }, 'model'),
            entry(17, 'call.tool', { call: 14, name: 'start_lesson', input: next }, 'model'),
            entry(18, 'call.result', { call: 14, tool: 17, text: 'No lesson is opened', failed: true }),
            entry(19, 'call.tool', { call: 14, name: 'give_verdict', input: { passed: true, runs: [] } }, 'model'),
            entry(20, 'call.result', {
                call: 14,
                tool: 19,
                text: 'The verdict is kept on the lesson in the folder "lessons/02": the solution is right, judged.',
                failed: false,
            }),
            entry(21, 'call.result', { call: 14, tool: 15, text: 'The lesson is open', failed: false }),
        ]);
        expect(state.widgets[17]?.refused).toBe(true);
        expect(keptVerdict(state, 19)).toMatchObject({ lesson: 15 });
        expect(state.passed).toEqual([15]);
        expect(state.lessons).toEqual([7, 15]);
    });

    it('keeps the lessons in the order of their calls, whatever the order of their results', () => {
        const state = run([
            ...checked,
            entry(
                15,
                'call.tool',
                { call: 14, name: 'start_lesson', input: { ...lesson, dir: 'lessons/02' } },
                'model',
            ),
            entry(
                16,
                'call.tool',
                { call: 14, name: 'start_lesson', input: { ...lesson, dir: 'lessons/03' } },
                'model',
            ),
            entry(17, 'call.result', { call: 14, tool: 16, text: 'The lesson is open', failed: false }),
            entry(18, 'call.result', { call: 14, tool: 15, text: 'The lesson is open', failed: false }),
            ...verdict(19, 14, { passed: true, runs: [] }),
        ]);
        expect(state.lessons).toEqual([7, 15, 16]);
        // A result of an earlier gradus, which names no folder, is on the last lesson, of the latest call.
        expect(keptVerdict(state, 19)).toMatchObject({ lesson: 16 });
    });

    it('reads a backslash in a folder as a slash, wherever gradus runs', () => {
        const state = run([
            ...checked,
            ...tool(15, 14, 'start_lesson', { ...lesson, dir: 'lessons\\02\\' }),
            entry(17, 'call.tool', { call: 14, name: 'give_verdict', input: { passed: true, runs: [] } }, 'model'),
            entry(18, 'call.result', {
                call: 14,
                tool: 17,
                text: 'The verdict is kept on the lesson in the folder "lessons/02": the solution is right, judged.',
                failed: false,
            }),
        ]);
        expect(keptVerdict(state, 17)).toMatchObject({ lesson: 15 });
        expect(cleaned('a\\b')).toBe('a/b');
    });

    it('reads the folder of a verdict kept as gradus writes it', () => {
        expect(
            verdictFolder(
                'The verdict is kept on the lesson in the folder "a/\\"b\\" «в»": the solution is right, judged.',
            ),
        ).toBe('a/"b" «в»');
        expect(verdictFolder('The verdict is kept: the solution is right, judged.')).toBeNull();
        expect(verdictFolder('The verdict is kept on the lesson in the folder a: x')).toBeNull();
        expect(verdictFolder('The verdict is kept on the lesson in the folder "\\x": x')).toBeNull();
        expect(verdictFolder('The verdict is kept on the lesson in the folder 7: x')).toBeNull();
        const cases: [string, string][] = [
            ['a/', 'a'],
            ['./a//b/.', 'a/b'],
            ['a/../b', 'b'],
            ['a/..', '.'],
            ['../../a', '../../a'],
        ];
        for (const [dir, want] of cases) {
            expect(cleaned(dir)).toBe(want);
        }
    });

    it('draws a verdict after the tutor’s words that follow it, up to the next card drawn', () => {
        const text = (seq: number) => ({ kind: 'text' as const, seq, text: '' });
        // The widget 5 is shown, the widget 7 refused: it draws nothing, and holds back no verdict.
        const state = run([
            ...calling,
            ...tool(5, 2, 'ask_text', { title: 'Где?' }),
            ...tool(7, 2, 'ask_text', { title: 'Почему?' }, true),
        ]);
        expect(
            arranged(state, [
                text(1),
                { kind: 'verdict', seq: 2 },
                text(3),
                text(4),
                { kind: 'widget', seq: 5 },
                text(6),
            ]),
        ).toEqual([text(1), text(3), text(4), { kind: 'verdict', seq: 2 }, { kind: 'widget', seq: 5 }, text(6)]);
        expect(arranged(state, [{ kind: 'verdict', seq: 2 }, { kind: 'widget', seq: 7 }, text(3)])).toEqual([
            text(3),
            { kind: 'verdict', seq: 2 },
        ]);
        expect(arranged(state, [{ kind: 'verdict', seq: 2 }, text(3)])).toEqual([text(3), { kind: 'verdict', seq: 2 }]);
        expect(arranged(state, [text(1), { kind: 'verdict', seq: 2 }])).toEqual([text(1), { kind: 'verdict', seq: 2 }]);
        // The message being written is the last words, seq 0, with the verdict after it.
        expect(arranged(state, [{ kind: 'verdict', seq: 2 }], 'Пишу…')).toEqual([
            { kind: 'text', seq: 0, text: 'Пишу…' },
            { kind: 'verdict', seq: 2 },
        ]);
    });

    it('names each run of a verdict once, and keeps the learner’s last «Проверить» or «Пропустить» of each lesson', () => {
        const state = run([
            ...checked,
            ...ranRace(15, 14, 'Run run-0a: go test -race ./... exited with code 0, with no output.'),
            ...verdict(17, 14, { passed: false, runs: ['run-0a', 'run-0a'] }),
        ]);
        const kept = keptVerdict(state, 17);
        expect(kept).not.toBeNull();
        expect(runsOf(state, kept ?? (null as never))).toHaveLength(1);
        expect(state.handed).toEqual({ 7: 13 });
        expect(run([entry(20, 'lesson.skipped', { lesson: 7 }, 'learner')], state).handed).toEqual({ 7: 20 });
    });
});

describe('the finish', () => {
    const goal = { subject: 'Go', why: 'Писать конкурентный код', term: 'Месяц', finish: ['Нахожу гонку'] };
    const tool = (seq: number, call: number, name: string, input: unknown): StreamEvent[] => [
        entry(seq, 'call.tool', { call, name, input }, 'model'),
        entry(seq + 1, 'call.result', { call, tool: seq, text: 'shown', failed: false }),
    ];
    const opening: StreamEvent[] = [
        entry(1, 'course.created', { request: 'Go' }, 'learner'),
        entry(2, 'call.started', { cause: 1 }),
        ...tool(3, 2, 'draft_goal', goal),
        entry(5, 'call.ended', { call: 2, outcome: 'answered' }),
        entry(6, 'goal.confirmed', { tool: 3 }, 'learner'),
        entry(7, 'call.started', { cause: 6 }),
        ...tool(8, 7, 'propose_finish', { summary: 'Готово.' }),
        // A proposal refused is not shown, and one not of its shape is not drawn.
        entry(10, 'call.tool', { call: 7, name: 'propose_finish', input: { summary: 'Нет.' } }, 'model'),
        entry(11, 'call.result', { call: 7, tool: 10, text: 'refused', failed: true }),
        ...tool(12, 7, 'propose_finish', { summary: ' ' }),
        ...tool(14, 7, 'propose_finish', { summary: 'Теперь готово.' }),
        entry(16, 'call.ended', { call: 7, outcome: 'answered' }),
        { kind: 'call', call: 0 },
    ];

    it('draws each proposal shown as a card of its turn, the latest the one to confirm', () => {
        const state = run(opening);
        expect(state.proposals).toEqual([8, 14]);
        expect(proposalOf(state, 8)).toEqual({ summary: 'Готово.' });
        expect(proposalOf(state, 10)).toBeNull();
        expect(proposalOf(state, 12)).toBeNull();
        expect(proposalOf(state, 3)).toBeNull();
        expect(finishMarkOf(state, 8)).toBe('replaced');
        expect(finishMarkOf(state, 14)).toBe('proposed');
        expect(finishedAt(state, 14)).toBeNull();
        const turn = state.items.at(-1);
        expect(turn?.kind === 'turn' && turn.parts.map((part) => part.seq)).toEqual([8, 10, 14]);
    });

    it('takes a confirmation as the learner’s turn that calls no model, and marks the finish reached', () => {
        const replied = run([
            ...opening.slice(0, -2),
            ...tool(16, 7, 'offer_replies', { replies: ['Ещё не готов'] }),
            entry(18, 'call.ended', { call: 7, outcome: 'answered' }),
            { kind: 'call', call: 0 },
        ]);
        expect(replied.replies?.texts).toEqual(['Ещё не готов']);
        const state = run([entry(19, 'finish.confirmed', { tool: 14 }, 'learner')], replied);
        // No call follows: the field stays open.
        expect(state.call).toBe(0);
        expect(state.replies).toBeNull();
        expect(state.finishes).toEqual([{ tool: 14, seq: 19, at }]);
        expect(finishMarkOf(state, 14)).toBe('reached');
        expect(finishedAt(state, 14)).toBe(at);
        expect(state.items.at(-1)?.kind).toBe('turn');
        // A confirmation of no proposal shown is passed over.
        expect(run([entry(20, 'finish.confirmed', { tool: 3 }, 'learner')], state).finishes).toHaveLength(1);
    });

    it('takes a proposal made before the latest goal confirmed for replaced: it was about another goal', () => {
        const state = run(
            [
                ...tool(17, 7, 'draft_goal', { ...goal, why: 'Другое' }),
                entry(19, 'goal.confirmed', { tool: 17 }, 'learner'),
            ],
            run(opening),
        );
        expect(state.goal).toBe(19);
        expect(finishMarkOf(state, 14)).toBe('replaced');
    });
});

describe('reduce, the drafts of kits', () => {
    const words = { en: 'a', ru: 'б' };
    const card = (id: string, hash = 'aa'): OwnKitCard => ({
        id,
        hash,
        name: 'Haskell',
        purpose: words,
        picture: '<svg/>',
        commands: [],
        limitSeconds: 120,
        hosts: null,
        build: { contents: words, time: words, download: words, disk: words },
        widen: [],
        files: [],
        replaces: null,
    });
    const calling = [
        entry(1, 'course.created', { request: 'Haskell' }, 'learner'),
        entry(2, 'call.started', { cause: 1, provider: 'openai' }),
    ];
    const shows = (seq: number, call: number, of: unknown, failed = false) => [
        entry(seq, 'call.tool', { call, name: 'show_kit', input: { kit: 'own-haskell' } }, 'model'),
        entry(seq + 1, 'call.result', { call, tool: seq, text: 'x', failed, ...(of === null ? {} : { card: of }) }),
    ];

    it('draws a card once its result has brought it, among the words of the turn', () => {
        const state = run([
            ...calling,
            ...shows(3, 2, card('own-haskell')),
            entry(5, 'call.message', { call: 2, text: 'Посмотрите набор.' }, 'model'),
        ]);
        expect(state.kits[3]).toEqual(card('own-haskell'));
        const turn = state.items.at(-1);
        expect(turn?.kind === 'turn' && arranged(state, turn.parts, null)).toEqual([
            { kind: 'kit', seq: 3 },
            { kind: 'text', seq: 5, text: 'Посмотрите набор.' },
        ]);
        // One refused, one with no card and one of another shape are none.
        for (const none of [
            shows(3, 2, card('own-haskell'), true),
            shows(3, 2, null),
            shows(3, 2, { id: 'own-haskell' }),
        ]) {
            const other = run([...calling, ...none]);
            expect(other.kits).toEqual({});
            const parts = other.items.at(-1);
            expect(parts?.kind === 'turn' && arranged(other, parts.parts, null)).toEqual([]);
        }
    });

    it('tells the latest card of each kit, those replaced, and those confirmed, which stay so', () => {
        const state = run([
            ...calling,
            ...shows(3, 2, card('own-haskell')),
            ...shows(5, 2, card('own-elixir')),
            ...shows(7, 2, card('own-haskell', 'bb')),
        ]);
        expect([3, 5, 7].map((seq) => kitMarkOf(state, seq))).toEqual(['replaced', 'waits', 'waits']);
        const confirmed = run(
            [
                entry(9, 'call.ended', { call: 2, outcome: 'answered' }),
                entry(10, 'kit.confirmed', { tool: 7, kit: 'own-haskell', hash: 'bb' }, 'learner'),
                entry(11, 'call.started', { cause: 10, provider: 'openai' }),
                ...shows(12, 11, card('own-haskell', 'cc')),
            ],
            state,
        );
        expect(confirmed.kitsConfirmed).toEqual([7]);
        expect([3, 5, 7, 12].map((seq) => kitMarkOf(confirmed, seq))).toEqual([
            'replaced',
            'waits',
            'confirmed',
            'waits',
        ]);
        // The confirmation is a turn of the learner that a call follows; one of no card is none.
        const turned = run([entry(10, 'kit.confirmed', { tool: 7 }, 'learner')], state);
        expect(turned).toMatchObject({ call: null, items: state.items });
        expect(run([entry(10, 'kit.confirmed', { tool: 4 }, 'learner')], state).kitsConfirmed).toEqual([]);
    });

    it('tells that the tutor works on a kit from its first read or write until the card or the end of the call', () => {
        const uses = (seq: number, name: string) => entry(seq, 'call.tool', { call: 2, name, input: {} }, 'model');
        expect(run(calling).kitting).toBe(0);
        const reads = run([...calling, uses(3, 'read_kit')]);
        expect(reads.kitting).toBe(2);
        expect(run([...calling, uses(3, 'write_kit')]).kitting).toBe(2);
        // A draft refused to be shown is worked on still.
        const refused = run(shows(4, 2, null, true), reads);
        expect(refused.kitting).toBe(2);
        expect(run([entry(6, 'call.ended', { call: 2, outcome: 'interrupted' })], refused).kitting).toBe(0);
        const shown = run(shows(4, 2, card('own-haskell')), reads);
        expect(shown.kitting).toBe(0);
        // Once the card stands, a read more in the call is not waited for.
        expect(run([uses(6, 'read_kit')], shown).kitting).toBe(0);
    });
});
