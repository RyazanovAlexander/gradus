// The conversation of the chat in Node: what each event of a course's stream makes of it, what the
// screen says about each outcome of a call, and the line of the share of the subscription.
import { describe, expect, it } from 'vitest';

import type { Entry, StreamEvent } from './api';
import { advice, type Conversation, empty, quotaLine, reduce } from './conversation';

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
            { kind: 'tutor', seq: 3, text: 'Чтобы не тратить время…' },
            { kind: 'learner', seq: 5, text: 'Пишу сервисы на Go' },
            { kind: 'tutor', seq: 7, text: 'Вот как я понял задачу.' },
        ]);
        expect(state).toMatchObject({ last: 8, call: 0, writing: null });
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
        expect(written.items.at(-1)).toEqual({ kind: 'tutor', seq: 3, text: 'Чтобы не тратить время…' });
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
