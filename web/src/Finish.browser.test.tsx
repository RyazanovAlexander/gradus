// The finish of a course in Chromium (DECISIONS.md, entry 34): the card of a proposal in the chat —
// the route it counts and names, the confirmation of the finish, which calls no model, the button
// for a learner not ready yet, a proposal replaced and the finish reached —, and the card of the
// finish on the course's page. The stream and the server are the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type Course, type Entry, type Route, type RouteNode, ServerError, type StreamEvent, TutorBusy } from './api';
import { Chat, type Confirm, type ReadRoute, type Send } from './Chat';
import { CoursePage } from './CoursePage';
import { Frame } from './Frame';
import { finishDate, finishTime } from './finish';
import { texts } from './i18n';

const { amend: AMEND, notReady: NOT_READY } = texts.ru.chat;
const locale = texts.ru.finish.locale;

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
});

const course: Course = { id: 'c', name: 'Конкурентность в Go', created: '2026-12-08T15:30:12Z' };
const at = '2026-12-09T18:40:12.345+03:00';
const entry = (seq: number, type: string, data: Record<string, unknown>, by: Entry['by'] = 'gradus'): Entry => ({
    seq,
    at,
    by,
    type,
    data,
});
const tool = (seq: number, call: number, name: string, input: unknown): Entry[] => [
    entry(seq, 'call.tool', { call, name, input }, 'model'),
    entry(seq + 1, 'call.result', { call, tool: seq, text: 'shown', failed: false }),
];

const goal = {
    subject: 'Конкурентность в Go',
    why: 'Пройти собеседование на позицию Staff Golang',
    term: 'Месяц',
    finish: ['Нахожу гонку в чужом коде', 'Объясняю модель памяти Go'],
};

/** The route at the first proposal: «sync» on the learner's word. */
const before: RouteNode[] = [
    { node: 'go', title: 'Горутины', known: 'proven' },
    { node: 'sync', title: 'sync: Mutex, WaitGroup', said: true, known: 'said' },
    { node: 'design', title: 'Проектирование', known: 'judged' },
    { node: 'patterns', title: 'Паттерны', area: true },
];
/** The route at the second: «sync» proven by a short lesson. */
const after: RouteNode[] = before.map((node) => (node.node === 'sync' ? { ...node, known: 'proven' } : node));

const route = (proposals: Route['proposals'], finish: Route['finish'] = null): Route => ({
    goal,
    nodes: after,
    lesson: null,
    begun: true,
    finish,
    proposals,
});

/** The chat of a course with a goal and a route, whose call 2 proposed the finish twice, ended. */
async function proposed({
    finish = vi.fn<Confirm>(),
    send = vi.fn<Send>(),
    readRoute = vi.fn<ReadRoute>(async () =>
        route([
            { tool: 6, nodes: before },
            { tool: 9, nodes: after },
        ]),
    ),
}: {
    finish?: Confirm;
    send?: Send;
    readRoute?: ReadRoute;
} = {}) {
    let on: ((event: StreamEvent) => void) | null = null;
    const watch = vi.fn((_: string, listener: (event: StreamEvent) => void) => {
        on = listener;
        return () => {};
    });
    render(
        <Frame>
            <Chat
                id={course.id}
                read={async () => course}
                watch={watch}
                send={send}
                finish={finish}
                readRoute={readRoute}
                open={() => {}}
            />
        </Frame>,
    );
    await vi.waitFor(() => expect(watch).toHaveBeenCalled());
    const give = (...events: StreamEvent[]) =>
        act(() => {
            for (const event of events) {
                on?.(event);
            }
        });
    const entries = (...list: Entry[]) => give(...list.map((each): StreamEvent => ({ kind: 'entry', entry: each })));
    await entries(
        entry(1, 'course.created', { request: course.name }, 'learner'),
        ...tool(2, 0, 'draft_goal', goal),
        entry(4, 'goal.confirmed', { tool: 2 }, 'learner'),
        entry(5, 'call.started', { cause: 4, provider: 'openai' }),
        ...tool(6, 5, 'propose_finish', { summary: 'Кажется, цель достигнута.' }),
        entry(8, 'call.message', { call: 5, text: 'Предлагаю ещё раз.' }, 'model'),
        ...tool(9, 5, 'propose_finish', { summary: 'Теперь цель достигнута.' }),
        entry(11, 'call.ended', { call: 5, outcome: 'answered' }),
    );
    await give({ kind: 'call', call: 0 });
    await vi.waitFor(() => expect(screen.getAllByRole('region', { name: 'Финиш курса' })).toHaveLength(2));
    return { give, entries, readRoute };
}

const button = (name: string) => screen.getByRole('button', { name });
const unavailable = (name: string) => button(name).getAttribute('aria-disabled') === 'true';
const field = () => screen.getByRole('textbox', { name: 'Сообщение тьютору' }) as HTMLInputElement;
const cards = () => screen.getAllByRole('region', { name: 'Финиш курса' });

describe('the card of a proposal of the finish', () => {
    it('counts and names the route gradus gives for each card, the replaced one as it was', async () => {
        await proposed();
        const [replaced, latest] = cards() as [HTMLElement, HTMLElement];
        await vi.waitFor(() =>
            expect(replaced.textContent).toContain(
                'Подтверждено делом: 1 · проверено на глаз: 1 · со слов: 1 · впереди: 1 крупная тема',
            ),
        );
        expect(replaced.textContent).toContain('заменено');
        expect(replaced.textContent).toContain('Кажется, цель достигнута.');
        expect(replaced.querySelector('button')).toBeNull();
        expect(
            within(replaced)
                .getAllByRole('listitem')
                .map((item) => item.textContent),
        ).toEqual([
            'Проектирование — проверено на глаз',
            'sync: Mutex, WaitGroup — со слов',
            'Паттерны — крупная тема',
        ]);
        expect(latest.textContent).toContain('предложение');
        expect(latest.textContent).toContain('Подтверждено делом: 2 · проверено на глаз: 1 · со слов: 0');
        expect(within(latest).getAllByRole('listitem')).toHaveLength(2);
        expect(latest.textContent).toContain(
            'После финиша курс остаётся открытым: можно повторять, спрашивать и поставить новую цель.',
        );
        const look = getComputedStyle(button('Подтвердить финиш'));
        expect([look.backgroundColor, look.color]).toEqual(['rgb(242, 184, 102)', 'rgb(15, 17, 20)']);
        const swatch = within(latest).getAllByRole('listitem')[0]?.firstElementChild as HTMLElement;
        expect(getComputedStyle(swatch).borderTopStyle).toBe('solid');
    });

    it('draws the route as it stands until gradus gives the card’s, and no counts for a replaced one', async () => {
        await proposed({ readRoute: async () => route([]) });
        const [replaced, latest] = cards() as [HTMLElement, HTMLElement];
        await vi.waitFor(() => expect(latest.textContent).toContain('Подтверждено делом: 2'));
        expect(replaced.textContent).not.toContain('Подтверждено делом');
    });

    it('names no node when every node is proven', async () => {
        const proven: RouteNode[] = [{ node: 'go', title: 'Горутины', known: 'proven' }];
        await proposed({ readRoute: async () => route([{ tool: 9, nodes: proven }]) });
        const latest = cards()[1] as HTMLElement;
        await vi.waitFor(() => expect(latest.textContent).toContain('Подтверждено делом: 1 · со слов: 0'));
        expect(within(latest).queryByRole('list')).toBeNull();
        expect(latest.textContent).not.toContain('Не подтверждено делом');
    });

    it('confirms the latest, which calls no model, reads the route again and says when the finish was reached', async () => {
        const finish = vi.fn<Confirm>(async () => entry(12, 'finish.confirmed', { tool: 9 }, 'learner'));
        const s = await proposed({ finish });
        const reads = vi.mocked(s.readRoute).mock.calls.length;
        await userEvent.click(button('Подтвердить финиш'));
        expect(finish).toHaveBeenCalledWith(course.id, 9);
        expect(unavailable('Подтвердить финиш')).toBe(true);
        await s.entries(entry(12, 'finish.confirmed', { tool: 9 }, 'learner'));
        const latest = cards()[1] as HTMLElement;
        expect(latest.textContent).toContain('достигнут');
        expect(latest.textContent).toContain(`Финиш достигнут ${finishTime(at, locale)}`);
        expect(within(latest).queryByRole('button')).toBeNull();
        expect(latest.textContent).not.toContain('После финиша');
        // No call follows: the field stays open, and the route is read again.
        expect(field().readOnly).toBe(false);
        await vi.waitFor(() => expect(vi.mocked(s.readRoute).mock.calls.length).toBeGreaterThan(reads));
    });

    for (const [name, error, said, again] of [
        [
            'refused while the tutor answers',
            new TutorBusy(409, 'busy'),
            'Финиш сейчас не подтвердить: тьютор ещё отвечает.',
            true,
        ],
        [
            'refused as replaced',
            new TutorBusy(409, 'replaced', 'replaced'),
            'Это предложение уже заменено: тьютор предложил финиш позже.',
            true,
        ],
        ['refused as confirmed already', new TutorBusy(409, 'confirmed', 'confirmed'), 'Финиш уже подтверждён.', true],
        [
            'refused as before a later goal',
            new TutorBusy(409, 'before', 'before-goal'),
            'Это предложение было о прежней цели: после него подтверждена новая.',
            true,
        ],
        ['failed', new ServerError(500, 'disk'), 'Не удалось подтвердить финиш. Попробуйте ещё раз.', false],
    ] as const) {
        it(`says so when the confirmation is ${name}, and lets it be sent again`, async () => {
            const finish = vi.fn<Confirm>(async () => {
                throw error;
            });
            const s = await proposed({ finish });
            const reads = vi.mocked(s.readRoute).mock.calls.length;
            await userEvent.click(button('Подтвердить финиш'));
            expect((await screen.findByRole('alert')).textContent).toBe(said);
            expect(unavailable('Подтвердить финиш')).toBe(false);
            // A refusal reads the route again: a later proposal or goal may have come.
            if (again) {
                await vi.waitFor(() => expect(vi.mocked(s.readRoute).mock.calls.length).toBeGreaterThan(reads));
            }
        });
    }

    it('opens the field with «Ещё не готов к финишу: » by «Ещё не готов», which may be sent alone', async () => {
        const send = vi.fn<Send>(async () => entry(12, 'message.sent', {}, 'learner'));
        await proposed({ send });
        await userEvent.click(button('Ещё не готов'));
        expect(field().value).toBe(NOT_READY);
        expect(document.activeElement).toBe(field());
        expect(field().selectionStart).toBe(NOT_READY.length);
        await userEvent.keyboard('давайте проверим');
        await userEvent.click(button('Ещё не готов'));
        expect(field().value).toBe(`${NOT_READY}давайте проверим`);
        await userEvent.clear(field());
        await userEvent.click(button('Ещё не готов'));
        // Alone it says that the learner is not ready: it may be sent.
        expect(unavailable('Отправить')).toBe(false);
        await userEvent.click(button('Отправить'));
        expect(send).toHaveBeenCalledWith(course.id, NOT_READY);
    });

    it('takes back what a failure said once the call that refused it ends, or the proposal is confirmed', async () => {
        const finish = vi.fn<Confirm>(async () => {
            throw new TutorBusy(409, 'busy');
        });
        const s = await proposed({ finish });
        await userEvent.click(button('Подтвердить финиш'));
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Финиш сейчас не подтвердить: тьютор ещё отвечает.',
        );
        // While the call runs, it still holds.
        await s.entries(entry(12, 'call.started', { cause: 0, provider: 'openai' }));
        expect(screen.queryByRole('alert')).not.toBeNull();
        await s.entries(entry(13, 'call.ended', { call: 12, outcome: 'answered' }));
        expect(screen.queryByRole('alert')).toBeNull();

        finish.mockImplementation(async () => {
            throw new TutorBusy(409, 'confirmed', 'confirmed');
        });
        await userEvent.click(button('Подтвердить финиш'));
        expect((await screen.findByRole('alert')).textContent).toBe('Финиш уже подтверждён.');
        // Confirmed from another page: the stream says so, and the card says when.
        await s.entries(entry(14, 'finish.confirmed', { tool: 9 }, 'learner'));
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('puts one beginning in place of the other, not before it', async () => {
        const s = await proposed();
        // A new draft of the goal, not confirmed: the proposal may still be confirmed, and the draft changed.
        await s.entries(...tool(12, 0, 'draft_goal', { ...goal, why: 'Другое' }));
        await userEvent.click(button('Изменить'));
        await userEvent.keyboard('срок');
        await userEvent.click(button('Ещё не готов'));
        expect(field().value).toBe(`${NOT_READY}срок`);
        await userEvent.click(button('Изменить'));
        expect(field().value).toBe(`${AMEND}срок`);
    });

    it('confirms nothing and opens nothing while a call runs', async () => {
        const finish = vi.fn<Confirm>();
        const s = await proposed({ finish });
        await s.entries(
            entry(12, 'message.sent', { text: 'Ещё' }, 'learner'),
            entry(13, 'call.started', { cause: 12, provider: 'openai' }),
        );
        expect(unavailable('Подтвердить финиш')).toBe(true);
        expect(unavailable('Ещё не готов')).toBe(true);
        await userEvent.click(button('Подтвердить финиш'), { force: true });
        await userEvent.click(button('Ещё не готов'), { force: true });
        expect(finish).not.toHaveBeenCalled();
        expect(field().value).toBe('');
    });

    it('marks a proposal made before the latest goal confirmed replaced', async () => {
        const s = await proposed();
        await s.entries(
            ...tool(12, 0, 'draft_goal', { ...goal, why: 'Другое' }),
            entry(14, 'goal.confirmed', { tool: 12 }, 'learner'),
        );
        expect(cards()[1]?.textContent).toContain('заменено');
        expect(screen.queryByRole('button', { name: 'Подтвердить финиш' })).toBeNull();
    });
});

describe('the course’s page at the finish', () => {
    const finished = (lesson: Route['lesson'] = null): Route => ({
        ...route([], { at, nodes: before }),
        lesson,
    });

    it('draws the card of the finish under the graph, with what was known then', async () => {
        render(<CoursePage id={course.id} readCourse={async () => course} readRoute={async () => finished()} />);
        const card = await screen.findByRole('region', { name: 'Финиш курса' });
        expect(card.textContent).toContain(`Финиш достигнут · ${finishDate(at, locale)}`);
        expect(within(card).getByRole('heading', { level: 2 }).textContent).toBe(goal.why);
        // The counts and the nodes as they were at the finish; the graph draws the route as it stands.
        expect(card.textContent).toContain('Подтверждено делом: 1 · проверено на глаз: 1 · со слов: 1');
        expect(within(card).getAllByRole('list')[0]?.textContent).toBe(goal.finish.join(''));
        expect(within(card).getByRole('list', { name: 'Не подтверждено делом' }).children).toHaveLength(3);
        expect(card.textContent).toContain(
            'Курс открыт: можно повторять темы или поставить новую цель в чате с тьютором.',
        );
        const counts = screen.getByRole('region', { name: 'Маршрут курса' });
        expect(counts.textContent).toContain('Подтверждено делом: 2');
        // The finish of the graph has a check on amber in place of its flag.
        expect(document.querySelector('.course-finish-reached .icon-check')).not.toBeNull();
        expect(document.querySelector('.course-finish .icon-flag')).toBeNull();
    });

    it('draws no node current at the finish: the open lesson’s is drawn by what is known of it', async () => {
        const open = {
            seq: 20,
            node: 'design',
            title: 'Очередь',
            dir: 'queue',
            theory: 'Т',
            task: 'З',
            path: '/home/l/workspace/queue',
        };
        render(<CoursePage id={course.id} readCourse={async () => course} readRoute={async () => finished(open)} />);
        await screen.findByRole('region', { name: 'Финиш курса' });
        expect(screen.queryByText('вы здесь')).toBeNull();
        expect(screen.getByRole('region', { name: 'Текущий урок' }).textContent).toContain('Вы остановились на уроке');
    });

    it('draws no card and no check without a finish', async () => {
        render(<CoursePage id={course.id} readCourse={async () => course} readRoute={async () => route([])} />);
        await screen.findByRole('region', { name: 'Маршрут курса' });
        expect(screen.queryByRole('region', { name: 'Финиш курса' })).toBeNull();
        expect(document.querySelector('.course-finish-reached')).toBeNull();
        expect(document.querySelector('.course-finish .icon-flag')).not.toBeNull();
    });
});
