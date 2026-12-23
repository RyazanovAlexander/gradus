// The course's chat in Chromium, in the frame of the screens: the course's name in its header, cut to
// one line; the conversation as the stream of the course gives it, with the look of
// draft/mockup/Main.dc.html; the field, closed while the tutor answers; what to do about a call that
// ended without an answer; the share of the subscription; and what it says when the course is not
// there or cannot be read. The stream and the server are the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import {
    type Course,
    CourseElsewhere,
    CourseNotFound,
    type Entry,
    type Route,
    ServerError,
    type StreamEvent,
    TutorBusy,
} from './api';
import { Chat, type LessonAct, type Send } from './Chat';
import css from './chat.css?raw';
import { advice } from './conversation';
import { Frame } from './Frame';
import { texts } from './i18n';
import { inEnglish, noRussianWords } from './languages.setup';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

const course: Course = {
    id: '2026-12-08-153012-k7f2',
    name: 'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Хочу разобраться в каналах, мьютексах и модели памяти. И ещё немного, чтобы строка точно не уместилась в шапке.',
    created: '2026-12-08T15:30:12.345+03:00',
};

const at = '2026-12-08T15:30:12.345+03:00';
const entry = (seq: number, type: string, data: Record<string, unknown>, by: Entry['by'] = 'gradus'): Entry => ({
    seq,
    at,
    by,
    type,
    data,
});

const request = 'Составь мне курс по конкурентности в Go от азов до продвинутого уровня.';
const first = 'Чтобы не тратить время на знакомое, оцените, насколько уверенно вы владеете каждой темой.';

/** A stream of the test's own: what the screen watches, and how the test gives it events. */
function stream() {
    let on: ((event: StreamEvent) => void) | null = null;
    const stop = vi.fn();
    const watch = vi.fn((_: string, listener: (event: StreamEvent) => void) => {
        on = listener;
        return stop;
    });
    const say = (...events: StreamEvent[]) => {
        for (const event of events) {
            if (on === null) {
                throw new Error('the screen watches no stream');
            }
            on(event);
        }
    };
    const give = (...events: StreamEvent[]) => act(() => say(...events));
    const entries = (...list: Entry[]) => give(...list.map((each): StreamEvent => ({ kind: 'entry', entry: each })));
    return { watch, stop, say, give, entries };
}

/** The course created and answered, as the stream gives it to a page that comes after. */
const answered: [Entry, Entry, Entry, Entry] = [
    entry(1, 'course.created', { request }, 'learner'),
    entry(2, 'call.started', { cause: 1, provider: 'openai' }),
    entry(3, 'call.message', { call: 2, text: first }, 'model'),
    entry(4, 'call.ended', { call: 2, model: 'm', outcome: 'answered' }),
];

const noRoute: Route = { goal: null, nodes: [], lesson: null, begun: false, finish: null, proposals: [] };

const renderChat = ({
    read = async () => course,
    send = vi.fn<Send>(),
    watch = stream().watch,
    readRoute = async () => noRoute,
    open = vi.fn(),
    check = vi.fn<LessonAct>(),
    skip = vi.fn<LessonAct>(),
    leave = vi.fn(),
    remove = vi.fn(async () => {}),
}: {
    read?: (id: string) => Promise<Course>;
    send?: Send;
    watch?: ReturnType<typeof stream>['watch'];
    readRoute?: (id: string) => Promise<Route>;
    open?: (path: string) => void;
    check?: LessonAct;
    skip?: LessonAct;
    leave?: (path: string) => void;
    remove?: (id: string) => Promise<void>;
} = {}) =>
    render(
        <Frame>
            <Chat
                id={course.id}
                read={read}
                watch={watch}
                send={send}
                readRoute={readRoute}
                open={open}
                check={check}
                skip={skip}
                leave={leave}
                remove={remove}
            />
        </Frame>,
    );

/** The chat of a course, read, with its stream open. */
async function opened(send: Send = vi.fn<Send>()) {
    const s = stream();
    renderChat({ watch: s.watch, send });
    await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
    return s;
}

const title = () => screen.getByRole('heading', { level: 1 });
const field = () => screen.getByRole('textbox', { name: 'Сообщение тьютору' }) as HTMLTextAreaElement;
const sendButton = () => screen.getByRole('button', { name: 'Отправить' });
const isOpen = () => field().getAttribute('aria-disabled') === 'false' && !field().readOnly;

/** A conversation longer than the window: forty turns of the learner's. */
const many = (): Entry[] => [
    answered[0],
    ...Array.from({ length: 39 }, (_, i) => entry(i + 2, 'message.sent', { text: `Сообщение ${i + 2}` }, 'learner')),
];

/** Whether the window is at the end of the page. */
const bottom = () => window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 1;

describe('Chat in the browser', () => {
    it('reads the course by its id and shows its name in the header, on one line', async () => {
        const read = vi.fn(async () => course);
        renderChat({ read });
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        expect(read).toHaveBeenCalledWith(course.id);
        const look = getComputedStyle(title());
        expect([look.fontSize, look.lineHeight, look.fontWeight]).toEqual(['17px', '24px', '600']);
        expect(title().getBoundingClientRect().height).toBe(24);
        expect(title().scrollWidth).toBeGreaterThan(title().clientWidth);
        expect(look.textOverflow).toBe('ellipsis');
        expect(screen.getByRole('banner').contains(title())).toBe(true);
        expect(screen.getByRole('main').textContent).toBe('');
    });

    it('says that a course is not there, and watches nothing', async () => {
        const s = stream();
        renderChat({
            read: async () => {
                throw new CourseNotFound('there is no such course');
            },
            watch: s.watch,
        });
        expect((await screen.findByText('Курс не найден.')).checkVisibility()).toBe(true);
        expect(title().textContent).toBe('');
        expect(screen.queryByRole('alert')).toBeNull();
        expect(screen.queryByRole('textbox')).toBeNull();
        expect(s.watch).not.toHaveBeenCalled();
    });

    it('says that the course could not be read', async () => {
        renderChat({
            read: async () => {
                throw new Error('read the journal: line 1');
            },
        });
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть курс. Обновите страницу.');
    });

    it('reads the course from the server by default, and watches its stream', async () => {
        const fetch = vi.fn(async () => Response.json(course));
        vi.stubGlobal('fetch', fetch);
        const opened: string[] = [];
        vi.stubGlobal(
            'EventSource',
            class {
                readyState = 0;
                constructor(url: string) {
                    opened.push(url);
                }
                addEventListener() {}
                close() {}
            },
        );
        render(<Chat id={course.id} />);
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        expect(fetch).toHaveBeenCalledWith(`/api/courses/${course.id}`);
        await vi.waitFor(() => expect(opened).toEqual([`/api/courses/${course.id}/events`]));
    });

    it('does not show a course that came after the page went to another', async () => {
        let resolveFirst = (_: Course) => {};
        const read = vi.fn((id: string) =>
            id === 'first' ? new Promise<Course>((resolve) => (resolveFirst = resolve)) : Promise.resolve(course),
        );
        const { watch } = stream();
        const { rerender } = render(<Chat id="first" read={read} watch={watch} />);
        rerender(<Chat id={course.id} read={read} watch={watch} />);
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        resolveFirst({ ...course, name: 'старый' });
        await new Promise((resolve) => setTimeout(resolve, 10));
        expect(title().textContent).toBe(course.name);
    });

    it('draws the conversation: the learner on the right in bubbles, the tutor on the left as text', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        const bubble = screen.getByText(request);
        const tutor = screen.getByText(first);
        const main = screen.getByRole('main');
        expect(main.contains(bubble) && main.contains(tutor)).toBe(true);
        const look = getComputedStyle(bubble);
        expect([look.maxWidth, look.padding, look.borderRadius, look.backgroundColor]).toEqual([
            '620px',
            '12px 18px',
            '22px',
            'rgb(35, 39, 46)',
        ]);
        expect(bubble.getBoundingClientRect().right).toBeCloseTo(main.getBoundingClientRect().right - 24, 0);
        expect(tutor.getBoundingClientRect().left).toBeCloseTo(main.getBoundingClientRect().left + 24, 0);
        expect(tutor.closest('.chat-tutor')?.className).toBe('md chat-tutor');
        expect(bubble.compareDocumentPosition(tutor) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(s.watch).toHaveBeenCalledWith(course.id, expect.any(Function));
    });

    it('parts two turns of the tutor with no message of the learner between them by a line', async () => {
        const s = await opened();
        await s.entries(
            ...answered,
            entry(5, 'lesson.asked', {}, 'learner'),
            entry(6, 'call.started', { cause: 5, provider: 'openai' }),
            entry(7, 'call.message', { call: 6, text: 'Урок открыт.' }, 'model'),
            entry(8, 'call.ended', { call: 6, model: 'm', outcome: 'answered' }),
            entry(9, 'message.sent', { text: 'Почему так?' }, 'learner'),
            entry(10, 'call.started', { cause: 9, provider: 'openai' }),
            entry(11, 'call.message', { call: 10, text: 'Потому что.' }, 'model'),
            entry(12, 'call.ended', { call: 10, model: 'm', outcome: 'answered' }),
        );
        await s.give({ kind: 'call', call: 0 });
        const turnOf = (text: string) => screen.getByText(text).closest('.chat-turn') as HTMLElement;
        const line = (text: string) => {
            const look = getComputedStyle(turnOf(text));
            return [look.borderTopWidth, look.borderTopStyle, look.borderTopColor, look.paddingTop];
        };
        // After the learner's request and after their question: no line.
        expect(line(first)).toEqual(['0px', 'none', 'rgb(236, 238, 241)', '0px']);
        expect(line('Потому что.')).toEqual(['0px', 'none', 'rgb(236, 238, 241)', '0px']);
        // After the tutor's own turn, the lesson asked for being no message: a line of the borders.
        expect(line('Урок открыт.')).toEqual(['1px', 'solid', 'rgb(47, 53, 62)', '24px']);
        // Nothing marks what is new on the chat's own page.
        expect(document.querySelector('.chat-new')).toBeNull();
    });

    it('draws the tutor’s text by its Markdown, its HTML as text, and the learner’s as text', async () => {
        const s = await opened();
        const text = 'Начните с **list**: `go tool pprof`.\n\n- один\n- два\n\n<b>вторая</b> строка';
        await s.entries(answered[0], answered[1], entry(3, 'call.message', { call: 2, text }, 'model'));
        const tutor = screen.getByText(/Начните с/).closest('.chat-tutor') as HTMLElement;
        expect(tutor.querySelector('strong')?.textContent).toBe('list');
        expect(tutor.querySelector('code')?.textContent).toBe('go tool pprof');
        expect([...tutor.querySelectorAll('li')].map((item) => item.textContent)).toEqual(['один', 'два']);
        expect(tutor.querySelector('b')).toBeNull();
        expect(tutor.textContent).toContain('<b>вторая</b> строка');
        expect(screen.getByText(request).querySelector('strong, code')).toBeNull();
    });

    it('shows the message the model writes as it is written, and the message once written', async () => {
        const s = await opened();
        await s.entries(answered[0], answered[1]);
        await s.give({ kind: 'call', call: 2 });
        // The tutor writing is three dots, its words a screen reader's and not drawn (entry 39).
        const writing = screen.getByRole('status');
        expect(writing.textContent).toBe('Тьютор пишет…');
        expect(writing.querySelectorAll('.waiting-dots-marks > span')).toHaveLength(3);
        expect(screen.getByText('Тьютор пишет…').classList).toContain('visually-hidden');
        await s.give({ kind: 'delta', call: 2, text: 'Чтобы не ' }, { kind: 'delta', call: 2, text: 'тратить' });
        expect(screen.getByText('Чтобы не тратить').checkVisibility()).toBe(true);
        expect(screen.queryByText('Тьютор пишет…')).toBeNull();
        await s.give({ kind: 'partial', call: 2, text: 'Чтобы не тратить время' });
        expect(screen.getByText('Чтобы не тратить время').checkVisibility()).toBe(true);
        await s.entries(answered[2]);
        expect(screen.getAllByText(first)).toHaveLength(1);
        expect(screen.getByRole('status').textContent).toBe('Тьютор пишет…');
        await s.entries(answered[3]);
        expect(screen.queryByText('Тьютор пишет…')).toBeNull();
    });

    it('keeps the field closed while the call runs, and opens it when the call ends', async () => {
        const s = await opened();
        // Until the stream says what runs, the field is closed.
        expect(isOpen()).toBe(false);
        await s.entries(answered[0], answered[1]);
        await s.give({ kind: 'call', call: 2 });
        expect(isOpen()).toBe(false);
        expect(sendButton().getAttribute('aria-disabled')).toBe('true');
        await s.entries(answered[2], answered[3]);
        expect(isOpen()).toBe(true);
    });

    it('keeps the field closed between the learner’s message and the call it starts, and opens it when none started', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await s.entries(entry(5, 'message.sent', { text: 'Ещё' }, 'learner'));
        expect(isOpen()).toBe(false);
        expect(screen.queryByText('Тьютор пишет…')).toBeNull();
        await s.entries(entry(6, 'call.started', { cause: 5, provider: 'openai' }));
        expect(isOpen()).toBe(false);
        await s.entries(
            entry(7, 'call.ended', { call: 6, outcome: 'answered' }),
            entry(8, 'message.sent', { text: 'И ещё' }, 'learner'),
        );
        expect(isOpen()).toBe(false);
        // The call could not start: no entry says so, the stream does.
        await s.give({ kind: 'call', call: 0 });
        expect(isOpen()).toBe(true);
    });

    it('opens the field when the stream says that a call a crash left without its end runs no more', async () => {
        const s = await opened();
        await s.entries(answered[0], answered[1]);
        expect(isOpen()).toBe(false);
        await s.give({ kind: 'call', call: 0 });
        expect(isOpen()).toBe(true);
        expect(screen.queryByText('Тьютор пишет…')).toBeNull();
    });

    it('closes the field while the stream is broken, and says when it is broken for good', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await s.give({ kind: 'lost' });
        expect(isOpen()).toBe(false);
        expect(screen.queryByRole('alert')).toBeNull();
        await s.give({ kind: 'call', call: 0 });
        expect(isOpen()).toBe(true);
        await s.give({ kind: 'closed' });
        expect(isOpen()).toBe(false);
        expect(screen.getByRole('alert').textContent).toBe('Связь с gradus потеряна. Обновите страницу.');
    });

    it('draws an entry given again once, as a stream that comes back may give it', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.entries(answered[0], answered[2]);
        expect(screen.getAllByText(request)).toHaveLength(1);
        expect(screen.getAllByText(first)).toHaveLength(1);
    });

    for (const outcome of [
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
        'something-new',
    ]) {
        it(`says what to do about a call that ended ${outcome}, and what the provider said`, async () => {
            const s = await opened();
            await s.entries(
                answered[0],
                answered[1],
                entry(3, 'call.ended', { call: 2, outcome, detail: 'what the provider said' }),
            );
            const line = screen.getByText(advice(outcome, false, texts.ru.conversation));
            expect(line.checkVisibility()).toBe(true);
            expect(getComputedStyle(line).color).toBe('rgb(163, 171, 182)');
            const detail = screen.getByText('what the provider said');
            expect(line.compareDocumentPosition(detail) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
            expect(getComputedStyle(detail).fontSize).toBe('13px');
            await s.give({ kind: 'call', call: 0 });
            expect(isOpen()).toBe(true);
        });
    }

    it('says of a call cut short that the draft of a kit it wrote is saved, and waits after a kit confirmed', async () => {
        const s = await opened();
        await s.entries(
            answered[0],
            answered[1],
            entry(3, 'call.tool', { call: 2, name: 'write_kit', input: { kit: 'own-haskell' } }, 'model'),
            entry(4, 'call.result', { call: 2, tool: 3, text: 'Written', failed: false }),
            entry(5, 'call.ended', { call: 2, outcome: 'timeout' }),
        );
        await s.give({ kind: 'call', call: 0 });
        expect(screen.getByText(/черновик набора сохранился. Напишите «Продолжай»/).checkVisibility()).toBe(true);
        expect(isOpen()).toBe(true);
        const items = document.querySelectorAll('.chat-learner').length;
        await s.entries(
            entry(6, 'kit.confirmed', { tool: 3, kit: 'own-haskell', hash: '9f86' }, 'learner'),
            entry(7, 'call.started', { cause: 6 }),
        );
        expect(document.querySelectorAll('.chat-learner')).toHaveLength(items);
        expect(isOpen()).toBe(false);
    });

    it('draws no detail where the provider said nothing', async () => {
        const s = await opened();
        await s.entries(answered[0], answered[1], entry(3, 'call.ended', { call: 2, outcome: 'timeout' }));
        const line = screen.getByText(advice('timeout', false, texts.ru.conversation));
        expect(line.parentElement?.childElementCount).toBe(1);
    });

    it('shows the share of the subscription in the header once it comes, as high as the menu, and none before', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        const share = () => screen.queryByRole('button', { name: /^Подписка:/ });
        expect(share()).toBeNull();
        await s.give({ kind: 'quota', quota: { status: 'allowed', windows: [{ name: 'five_hour', used: 0.42 }] } });
        const pill = share() as HTMLElement;
        expect(pill.getAttribute('aria-label')).toBe('Подписка: 5 часов — 42 %');
        expect(pill.textContent).toBe('42 %');
        const head = screen.getByRole('banner');
        expect(head.contains(pill)).toBe(true);
        expect(pill.getBoundingClientRect().height).toBe(44);
        expect(head.getBoundingClientRect().height).toBe(53);
        // Nothing of the share is over the field any more: no line of small words where the learner writes.
        expect(screen.queryByText(/Подписка/, { selector: 'p' })).toBeNull();
        expect(field().closest('form')?.previousElementSibling?.textContent ?? '').not.toMatch(/%/);
        await s.give({ kind: 'quota', quota: { status: 'allowed', windows: [] } });
        expect(share()).toBeNull();
    });

    it('opens the share’s tip under the pointer, each window with when it resets, and says a limit reached', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await s.give({
            kind: 'quota',
            quota: {
                status: 'rejected',
                windows: [
                    { name: 'five_hour', used: 1 },
                    { name: 'seven_day', used: 0.5 },
                ],
            },
        });
        const pill = screen.getByRole('button', { name: /^Подписка:/ });
        const tip = screen.getByRole('tooltip', { hidden: true });
        expect(tip.hidden).toBe(true);
        await userEvent.hover(pill);
        expect(tip.hidden).toBe(false);
        expect(tip.textContent).toBe('Подписка5 часов100 %Неделя50 %Лимит исчерпан');
        const number = pill.querySelector('.lesson-tokens-share') as HTMLElement;
        expect(getComputedStyle(number).color).toBe('rgb(255, 155, 143)');
    });

    it('brings the share back with its tip closed, though it went while its tip was open', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        const some: StreamEvent = {
            kind: 'quota',
            quota: { status: 'allowed', windows: [{ name: 'seven_day', used: 0.9 }] },
        };
        await s.give(some);
        await userEvent.hover(screen.getByRole('button', { name: /^Подписка:/ }));
        expect(screen.getByRole('tooltip').hidden).toBe(false);
        // The pill goes under the pointer: no pointer leaves it, and no focus is taken.
        await s.give({ kind: 'quota', quota: { status: 'allowed', windows: [] } });
        expect(screen.queryByRole('button', { name: /^Подписка:/ })).toBeNull();
        await userEvent.unhover(document.body);
        await s.give(some);
        const pill = screen.getByRole('button', { name: /^Подписка:/ });
        expect(screen.getByRole('tooltip', { hidden: true }).hidden).toBe(true);
        expect(pill.classList.contains('lesson-tokens-shown')).toBe(false);
    });

    it('draws the field as the mockup does, with «Отправить» muted while it is empty', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        expect(field().placeholder).toBe('Напишите тьютору');
        expect(getComputedStyle(field()).fontSize).toBe('16px');
        const box = field().parentElement as HTMLElement;
        const look = getComputedStyle(box);
        expect([look.borderRadius, look.backgroundColor, look.padding]).toEqual([
            '32px',
            'rgb(28, 32, 38)',
            '8px 8px 8px 24px',
        ]);
        // No ring of the focus around the text, and the field's border stays as it is.
        field().focus();
        expect(document.activeElement).toBe(field());
        expect(getComputedStyle(field()).outlineStyle).toBe('none');
        expect(look.borderColor).toBe('rgb(47, 53, 62)');
        expect(sendButton().getAttribute('aria-disabled')).toBe('true');
        expect(getComputedStyle(sendButton()).backgroundColor).toBe('rgb(35, 39, 46)');
        await userEvent.type(field(), '   ');
        expect(sendButton().getAttribute('aria-disabled')).toBe('true');
        await userEvent.type(field(), 'Когда?');
        expect(sendButton().getAttribute('aria-disabled')).toBe('false');
        expect(getComputedStyle(sendButton()).backgroundColor).toBe('rgb(242, 184, 102)');
        expect(sendButton().getBoundingClientRect().width).toBe(48);
    });

    it('sends the message by Enter, empties the field, and keeps it closed until the stream gives the call', async () => {
        let done = (_: Entry) => {};
        const send = vi.fn<Send>(() => new Promise<Entry>((resolve) => (done = resolve)));
        const s = await opened(send);
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await userEvent.type(field(), 'Пишу сервисы на Go{Enter}');
        expect(send).toHaveBeenCalledWith(course.id, 'Пишу сервисы на Go');
        expect(isOpen()).toBe(false);
        // A second press while the message is on its way sends nothing.
        await userEvent.keyboard('{Enter}');
        expect(send).toHaveBeenCalledTimes(1);
        const sent = entry(5, 'message.sent', { text: 'Пишу сервисы на Go' }, 'learner');
        await act(async () => done(sent));
        expect(field().value).toBe('');
        expect(isOpen()).toBe(false);
        // The bubble comes from the stream, not before.
        expect(screen.queryByText('Пишу сервисы на Go')).toBeNull();
        await s.entries(sent, entry(6, 'call.started', { cause: 5, provider: 'openai' }));
        expect(screen.getByText('Пишу сервисы на Go').checkVisibility()).toBe(true);
        expect(isOpen()).toBe(false);
        // The focus stays in the field while it is closed, and the learner writes on once it opens.
        expect(document.activeElement).toBe(field());
        await s.entries(entry(7, 'call.ended', { call: 6, outcome: 'answered' }));
        expect(isOpen()).toBe(true);
        expect(document.activeElement).toBe(field());
    });

    it('breaks the message’s line by Shift+Enter, growing the field downwards, and sends it whole by Enter', async () => {
        const send = vi.fn<Send>(() => new Promise<Entry>(() => {}));
        const s = await opened(send);
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        expect(field().getBoundingClientRect().height).toBe(48);
        await userEvent.type(field(), 'Каналы{Shift>}{Enter}{/Shift}и select');
        expect(send).not.toHaveBeenCalled();
        expect(field().getBoundingClientRect().height).toBe(70);
        const box = (field().parentElement as HTMLElement).getBoundingClientRect();
        expect(box.bottom - sendButton().getBoundingClientRect().bottom).toBe(9);
        await userEvent.keyboard('{Enter}');
        expect(send).toHaveBeenCalledWith(course.id, 'Каналы\nи select');
    });

    it('sends the message by «Отправить», and sends nothing from an empty field', async () => {
        const send = vi.fn<Send>(async () => entry(5, 'message.sent', { text: 'Когда?' }, 'learner'));
        const s = await opened(send);
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await userEvent.click(sendButton(), { force: true });
        await userEvent.type(field(), '{Enter}');
        expect(send).not.toHaveBeenCalled();
        await userEvent.type(field(), 'Когда?');
        await userEvent.click(sendButton());
        expect(send).toHaveBeenCalledWith(course.id, 'Когда?');
    });

    it('lets nothing be typed into the field while the tutor answers', async () => {
        const s = await opened();
        await s.entries(answered[0], answered[1]);
        await s.give({ kind: 'call', call: 2 });
        await userEvent.type(field(), 'Ещё', { skipClick: false });
        expect(field().value).toBe('');
        expect(getComputedStyle(field()).color).toBe('rgb(163, 171, 182)');
    });

    for (const [name, error, said] of [
        ['the tutor still answers', new TutorBusy(409, 'busy'), 'Тьютор ещё отвечает: напишите, когда он закончит.'],
        [
            'another gradus has the course',
            new CourseElsewhere(409, 'elsewhere'),
            'Этот курс занят другим запущенным gradus. Продолжите там или остановите его (Ctrl+C) и попробуйте ещё раз.',
        ],
        ['the message is too long', new ServerError(413, 'long'), 'Сообщение слишком длинное: сократите его.'],
        ['the server fails', new ServerError(500, 'disk'), 'Не удалось отправить сообщение. Попробуйте ещё раз.'],
        ['the network fails', new TypeError('Failed to fetch'), 'Не удалось отправить сообщение. Попробуйте ещё раз.'],
    ] as const) {
        it(`says so under the field when ${name}, keeps the message, and sends again`, async () => {
            const send = vi.fn<Send>(async () => {
                throw error;
            });
            const s = await opened(send);
            await s.entries(...answered);
            await s.give({ kind: 'call', call: 0 });
            await userEvent.type(field(), 'Когда?{Enter}');
            const alert = await screen.findByRole('alert');
            expect(alert.textContent).toBe(said);
            expect(field().compareDocumentPosition(alert) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
            expect(field().value).toBe('Когда?');
            expect(isOpen()).toBe(true);
            send.mockImplementation(async () => entry(5, 'message.sent', { text: 'Когда?' }, 'learner'));
            await userEvent.type(field(), '{Enter}');
            await vi.waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
            expect(send).toHaveBeenCalledTimes(2);
        });
    }

    it('takes a message whose answer was lost for sent once the stream gives it', async () => {
        const send = vi.fn<Send>(async () => {
            throw new TypeError('Failed to fetch');
        });
        const s = await opened(send);
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await userEvent.type(field(), ' Когда? {Enter}');
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Не удалось отправить сообщение. Попробуйте ещё раз.',
        );
        // Another message of the same words, from before, says nothing.
        await s.entries(entry(5, 'message.sent', { text: 'Когда' }, 'learner'));
        expect(field().value).toBe(' Когда? ');
        await s.entries(entry(6, 'message.sent', { text: 'Когда?' }, 'learner'));
        expect(field().value).toBe('');
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('keeps a message the server refused, whatever the stream gives', async () => {
        const send = vi.fn<Send>(async () => {
            throw new CourseNotFound('there is no such course');
        });
        const s = await opened(send);
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await userEvent.type(field(), 'Когда?{Enter}');
        await screen.findByRole('alert');
        await s.entries(entry(5, 'message.sent', { text: 'Когда?' }, 'learner'));
        expect(field().value).toBe('Когда?');
        expect(screen.getByRole('alert').checkVisibility()).toBe(true);
    });

    it('follows the message being written as it grows, unless the learner has scrolled back', async () => {
        const s = await opened();
        await s.entries(...many(), entry(41, 'call.started', { cause: 40, provider: 'openai' }));
        await s.give({ kind: 'call', call: 41 }, { kind: 'delta', call: 41, text: 'Строка' });
        await vi.waitFor(() => expect(window.scrollY).toBeGreaterThan(0));
        await vi.waitFor(() => expect(bottom()).toBe(true));
        await s.give({ kind: 'delta', call: 41, text: '\nещё\nи ещё\nи ещё одна' });
        await vi.waitFor(() => expect(bottom()).toBe(true));
        window.scrollTo({ top: 0 });
        await vi.waitFor(() => expect(window.scrollY).toBe(0));
        await new Promise((resolve) => setTimeout(resolve, 50));
        await s.give({ kind: 'delta', call: 41, text: '\nи последняя' });
        await new Promise((resolve) => setTimeout(resolve, 50));
        expect(window.scrollY).toBe(0);
    });

    it('follows a formula drawn after the words around it', async () => {
        const s = await opened();
        await s.entries(...many(), entry(41, 'call.started', { cause: 40, provider: 'openai' }));
        const rows = Array.from({ length: 12 }, () => '\\frac{a}{b} \\\\').join('\n');
        await s.give(
            { kind: 'call', call: 41 },
            { kind: 'delta', call: 41, text: `$$\\begin{matrix}${rows}\\end{matrix}$$` },
        );
        // Its source first, while what draws it is loaded, then the formula, higher than the source.
        await vi.waitFor(() => expect(document.querySelector('.chat-turn math')).not.toBeNull());
        expect(bottom()).toBe(true);
    });

    it('follows the conversation still when the word of a scroll comes just as a turn is drawn', async () => {
        const s = await opened();
        await s.entries(...many());
        await s.give({ kind: 'call', call: 0 });
        await vi.waitFor(() => expect(window.scrollY > 0 && bottom()).toBe(true));
        // Drawn as in the learner's browser, outside act, which would run every effect before the word comes.
        const long = Array.from({ length: 12 }, (_, i) => `строка ${i}`).join('\n');
        vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', false);
        const drawn = new MutationObserver(() => window.dispatchEvent(new Event('scroll')));
        drawn.observe(document.querySelector('main') as HTMLElement, { childList: true, subtree: true });
        s.say({ kind: 'entry', entry: entry(41, 'message.sent', { text: `Сообщение 41\n${long}` }, 'learner') });
        await vi.waitFor(() => expect(screen.getByText(/^Сообщение 41/)).toBeVisible());
        await vi.waitFor(() => expect(bottom()).toBe(true));
        drawn.disconnect();
        window.scrollTo({ top: 0 });
    });

    it('keeps the field in sight at the bottom of the window, and brings the newest message into sight', async () => {
        const s = await opened();
        await s.entries(...many());
        await s.give({ kind: 'call', call: 0 });
        await vi.waitFor(() => expect(window.scrollY).toBeGreaterThan(0));
        const last = screen.getByText('Сообщение 40').getBoundingClientRect();
        const box = (field().parentElement as HTMLElement).getBoundingClientRect();
        expect(box.bottom).toBeLessThanOrEqual(window.innerHeight);
        expect(last.bottom).toBeLessThanOrEqual(box.top);
        window.scrollTo({ top: 0 });
    });

    it('keeps the newest message in sight over the field as the field grows with the learner’s message', async () => {
        const s = await opened();
        await s.entries(...many());
        await s.give({ kind: 'call', call: 0 });
        await vi.waitFor(() => expect(window.scrollY).toBeGreaterThan(0));
        await userEvent.type(
            field(),
            'один{Shift>}{Enter}{/Shift}два{Shift>}{Enter}{/Shift}три{Shift>}{Enter}{/Shift}четыре',
        );
        const box = (field().parentElement as HTMLElement).getBoundingClientRect();
        expect(box.height).toBeGreaterThan(64);
        expect(box.bottom).toBeLessThanOrEqual(window.innerHeight);
        expect(screen.getByText('Сообщение 40').getBoundingClientRect().bottom).toBeLessThanOrEqual(box.top);
        window.scrollTo({ top: 0 });
    });

    it('stops watching the stream when it goes', async () => {
        const s = stream();
        const { unmount } = renderChat({ watch: s.watch });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        unmount();
        expect(s.stop).toHaveBeenCalled();
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });
});

describe('Chat and the course’s route', () => {
    const routed: Route = {
        goal: null,
        nodes: [{ node: 'a', title: 'Горутины' }],
        lesson: null,
        begun: false,
        finish: null,
        proposals: [],
    };

    it('leads to the course’s page from its header once the course has a route, the name still on one line', async () => {
        renderChat({ readRoute: async () => routed });
        const link = await screen.findByRole('link', { name: 'Маршрут' });
        expect(link.getAttribute('href')).toBe(`/courses/${course.id}`);
        expect(screen.getByRole('banner').contains(link)).toBe(true);
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        expect(title().scrollWidth).toBeGreaterThan(title().clientWidth);
        expect(link.getBoundingClientRect().height).toBe(44);
        expect(screen.getByRole('banner').getBoundingClientRect().height).toBe(53);
    });

    it('has no link to the page while the course has no route, or its route cannot be read', async () => {
        renderChat();
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        expect(screen.queryByRole('link', { name: 'Маршрут' })).toBeNull();
        cleanup();
        renderChat({
            readRoute: async () => {
                throw new Error('read the journal: line 1');
            },
        });
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        expect(screen.queryByRole('link', { name: 'Маршрут' })).toBeNull();
    });

    it('opens the course’s page once a call ends with the first route', async () => {
        const s = stream();
        const open = vi.fn();
        let route = noRoute;
        const readRoute = vi.fn(async () => route);
        renderChat({ watch: s.watch, readRoute, open });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(1));
        // The calls of the journal the page is given first ended before it came.
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        expect(readRoute).toHaveBeenCalledTimes(1);
        // A call that ends with no route yet leaves the chat where it is.
        await s.entries(entry(5, 'goal.confirmed', { tool: 9 }, 'learner'), entry(6, 'call.started', { cause: 5 }));
        await s.entries(entry(7, 'call.ended', { call: 6, outcome: 'failed' }));
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(2));
        expect(open).not.toHaveBeenCalled();
        route = routed;
        await s.entries(
            entry(8, 'message.sent', { text: 'Ещё раз' }, 'learner'),
            entry(9, 'call.started', { cause: 8 }),
        );
        await s.entries(entry(10, 'call.ended', { call: 9, outcome: 'answered' }));
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}`));
    });

    it('opens the course’s page once a call ends with a route, though the route could not be read at first', async () => {
        const s = stream();
        const open = vi.fn();
        let failing = true;
        const readRoute = vi.fn(async () => {
            if (failing) {
                throw new Error('the server answered 502');
            }
            return routed;
        });
        renderChat({ watch: s.watch, readRoute, open });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(1));
        failing = false;
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await s.entries(entry(5, 'goal.confirmed', { tool: 9 }, 'learner'), entry(6, 'call.started', { cause: 5 }));
        await s.entries(entry(7, 'call.ended', { call: 6, outcome: 'answered' }));
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}`));
    });

    it('does not open the page by itself when the chat was opened with a route', async () => {
        const s = stream();
        const open = vi.fn();
        const readRoute = vi.fn(async () => routed);
        renderChat({ watch: s.watch, readRoute, open });
        await screen.findByRole('link', { name: 'Маршрут' });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await s.entries(
            entry(5, 'message.sent', { text: 'Вопрос' }, 'learner'),
            entry(6, 'call.started', { cause: 5 }),
        );
        await s.entries(entry(7, 'call.ended', { call: 6, outcome: 'answered' }));
        // The route is read again at the end of the call, for the cards of the lessons, and the chat
        // stays where it is.
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(2));
        expect(open).not.toHaveBeenCalled();
    });
});

describe('Chat and the lessons', () => {
    const lesson = {
        node: 'memory',
        title: 'тест падает под детектором гонок',
        dir: 'lessons/01',
        theory: 'Гонка данных — это два обращения к одной переменной.\nЗащищать нужно и чтение.',
        task: 'Исправьте counter.go.',
    };
    const nodes = [{ node: 'memory', title: 'Модель памяти и гонки данных' }];
    /** The course answered, the learner's ask for a lesson, and the call, 6, that opens it with the call of start_lesson 8. */
    const opening: Entry[] = [
        ...answered,
        entry(5, 'lesson.asked', {}, 'learner'),
        entry(6, 'call.started', { cause: 5, provider: 'openai' }),
        entry(7, 'call.message', { call: 6, text: 'Добавил в маршрут узел.' }, 'model'),
        entry(8, 'call.tool', { call: 6, name: 'start_lesson', input: lesson }, 'model'),
        entry(9, 'call.result', { call: 6, tool: 8, text: 'open', failed: false }),
    ];
    const openOn = (seq: number): Route => ({
        goal: null,
        nodes,
        lesson: { seq, ...lesson, path: '/home/l/workspace/lessons/01' },
        begun: true,
        finish: null,
        proposals: [],
    });

    it('draws the open lesson as the mockup does: the node, the theory, the task, and the buttons closed while the call runs', async () => {
        const s = stream();
        const readRoute = vi.fn(async () => openOn(8));
        renderChat({ watch: s.watch, readRoute });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening);
        await s.give({ kind: 'call', call: 6 });
        // The route is read again once the tutor has opened the lesson, the stream live.
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(2));
        const card = await screen.findByRole('region', { name: 'Урок' });
        const mark = await within(card).findByText('Урок · текущий узел');
        expect(getComputedStyle(mark).color).toBe('rgb(242, 184, 102)');
        expect(getComputedStyle(mark).fontSize).toBe('13px');
        expect(within(card).getByRole('heading', { level: 2, name: 'Модель памяти и гонки данных' })).not.toBeNull();
        expect(card.textContent).toContain(`Теория${lesson.theory}`);
        expect(card.textContent).toContain(`Задача${lesson.task}`);
        const label = within(card).getByText('Теория');
        expect([getComputedStyle(label).fontSize, getComputedStyle(label).color]).toEqual([
            '13px',
            'rgb(163, 171, 182)',
        ]);
        const theory = within(card).getByText(/^Гонка данных/);
        expect(theory.closest('.md')).not.toBeNull();
        const look = getComputedStyle(card);
        expect([look.paddingTop, look.rowGap, look.borderTopLeftRadius, look.backgroundColor]).toEqual([
            '16px',
            '12px',
            '16px',
            'rgb(24, 27, 32)',
        ]);
        const check = within(card).getByRole('button', { name: 'Проверить' });
        const skip = within(card).getByRole('button', { name: 'Пропустить' });
        for (const button of [check, skip]) {
            expect(button.getAttribute('aria-disabled')).toBe('true');
            expect(button.getBoundingClientRect().height).toBe(44);
            expect(getComputedStyle(button).color).toBe('rgb(163, 171, 182)');
        }
        expect(getComputedStyle(check).backgroundColor).toBe('rgb(35, 39, 46)');
        expect(getComputedStyle(skip).borderTopColor).toBe('rgb(74, 82, 94)');
        // The ask for the lesson is the learner's turn, not drawn.
        expect(screen.queryByText('Продолжить урок')).toBeNull();
    });

    it('says that a lesson no longer open is closed, with no buttons, and names it by its task once its node is gone', async () => {
        const s = stream();
        renderChat({
            watch: s.watch,
            readRoute: async () => ({ goal: null, nodes: [], lesson: null, begun: true, finish: null, proposals: [] }),
        });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening);
        const card = await screen.findByRole('region', { name: 'Урок' });
        const mark = within(card).getByText('Урок · закрыт');
        expect(getComputedStyle(mark).color).toBe('rgb(163, 171, 182)');
        expect(within(card).getByRole('heading', { level: 2, name: lesson.title })).not.toBeNull();
        expect(within(card).queryByRole('button')).toBeNull();
    });

    it('draws a page of the lesson as a card that opens it: on the lesson’s screen while the lesson is open, else in a tab', async () => {
        const page: Entry[] = [
            entry(
                10,
                'call.tool',
                { call: 6, name: 'show_page', input: { title: 'Две горутины', html: '<p>шаг</p>' } },
                'model',
            ),
            entry(11, 'call.result', {
                call: 6,
                tool: 10,
                text: 'The page is shown in the lesson in the folder "lessons/01": the learner opens «Две горутины».',
                failed: false,
            }),
            entry(12, 'call.ended', { call: 6, outcome: 'answered' }),
        ];
        const s = stream();
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, ...page);
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Страница урока' });
        expect(within(card).getByText('Страница урока', { selector: 'div' })).not.toBeNull();
        expect(within(card).getByRole('heading', { level: 2 }).textContent).toBe('Две горутины');
        const open = await within(card).findByRole('link', { name: 'Открыть' });
        await vi.waitFor(() => expect(open.getAttribute('href')).toBe(`/courses/${course.id}/lesson?page=10`));
        expect(open.getAttribute('target')).toBeNull();
        expect(getComputedStyle(card).paddingTop).toBe('16px');
        expect(getComputedStyle(open).borderTopColor).toBe('rgb(74, 82, 94)');
        cleanup();

        // The lesson closed since: the page in a tab of its own, which gradus's sandbox holds.
        const t = stream();
        renderChat({
            watch: t.watch,
            readRoute: async () => ({ goal: null, nodes, lesson: null, begun: true, finish: null, proposals: [] }),
        });
        await vi.waitFor(() => expect(t.watch).toHaveBeenCalled());
        await t.entries(...opening, ...page);
        const closed = await screen.findByRole('link', { name: 'Открыть' });
        expect(closed.getAttribute('href')).toBe(`/pages/${course.id}/10`);
        expect([closed.getAttribute('target'), closed.getAttribute('rel')]).toEqual(['_blank', 'noopener noreferrer']);
        cleanup();

        // The route not read yet: the lesson may be open, and the card leads to the lesson's screen, not a tab.
        const u = stream();
        renderChat({ watch: u.watch, readRoute: () => new Promise<Route>(() => {}) });
        await vi.waitFor(() => expect(u.watch).toHaveBeenCalled());
        await u.entries(...opening, ...page);
        const unread = await screen.findByRole('link', { name: 'Открыть' });
        expect(unread.getAttribute('href')).toBe(`/courses/${course.id}/lesson?page=10`);
        expect(unread.getAttribute('target')).toBeNull();
    });

    it('opens the page that took a card’s place, sent again under its title', async () => {
        const shown = (seq: number, html: string): Entry[] => [
            entry(seq, 'call.tool', { call: 6, name: 'show_page', input: { title: 'Канал', html } }, 'model'),
            entry(seq + 1, 'call.result', {
                call: 6,
                tool: seq,
                text: 'The page is shown in the lesson in the folder "lessons/01": …',
                failed: false,
            }),
        ];
        const s = stream();
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, ...shown(10, '<p>с ошибкой</p>'), ...shown(12, '<p>исправлено</p>'));
        await s.entries(entry(14, 'call.ended', { call: 6, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        const links = await screen.findAllByRole('link', { name: 'Открыть' });
        expect(links.map((link) => link.getAttribute('href'))).toEqual([
            `/courses/${course.id}/lesson?page=12`,
            `/courses/${course.id}/lesson?page=12`,
        ]);
    });

    it('opens «Проверить» and «Пропустить» once the call ended, drawn as the mockup draws them', async () => {
        const s = stream();
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Урок' });
        const check = await within(card).findByRole('button', { name: 'Проверить' });
        const skip = within(card).getByRole('button', { name: 'Пропустить' });
        await vi.waitFor(() => expect(check.getAttribute('aria-disabled')).toBe('false'));
        expect(skip.getAttribute('aria-disabled')).toBe('false');
        expect([getComputedStyle(check).backgroundColor, getComputedStyle(check).color]).toEqual([
            'rgb(242, 184, 102)',
            'rgb(15, 17, 20)',
        ]);
        expect([getComputedStyle(skip).color, getComputedStyle(skip).backgroundColor]).toEqual([
            'rgb(236, 238, 241)',
            'rgba(0, 0, 0, 0)',
        ]);
    });

    it('hands the solution in with «Проверить», says that the tutor checks it until its call ends, and draws the verdict', async () => {
        const s = stream();
        const check = vi.fn<LessonAct>(async () => entry(11, 'lesson.checked', { lesson: 8 }, 'learner'));
        let route = openOn(8);
        renderChat({ watch: s.watch, readRoute: async () => route, check });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Урок' });
        const button = await within(card).findByRole('button', { name: 'Проверить' });
        await vi.waitFor(() => expect(button.getAttribute('aria-disabled')).toBe('false'));
        button.click();
        await vi.waitFor(() => expect(check).toHaveBeenCalledExactlyOnceWith(course.id, 8, 0));
        expect(await within(card).findByText('Тьютор проверяет решение…')).not.toBeNull();
        // The check is a ring in the button and a bar under it, the words a screen reader's (entry 39).
        expect(within(card).getByRole('status').querySelector('.waiting-bar-track')).not.toBeNull();
        expect(button.querySelector('.waiting-ring')).not.toBeNull();
        expect(button.getAttribute('aria-disabled')).toBe('true');
        expect(isOpen()).toBe(false);
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
        );
        expect(within(card).getByText('Тьютор проверяет решение…')).not.toBeNull();
        // The verdict comes before the tutor's words, and is drawn after them.
        await s.entries(
            entry(
                13,
                'call.tool',
                { call: 12, name: 'run', input: { command: ['go', 'test', '-race', './...'], dir: 'lessons/01' } },
                'model',
            ),
            entry(14, 'call.result', {
                call: 12,
                tool: 13,
                text: 'Run run-0a: go test -race ./... exited with code 0, with no output.',
                failed: false,
            }),
            entry(
                15,
                'call.tool',
                { call: 12, name: 'give_verdict', input: { passed: true, runs: ['run-0a'] } },
                'model',
            ),
            entry(16, 'call.result', { call: 12, tool: 15, text: 'The verdict is kept', failed: false }),
            entry(17, 'call.message', { call: 12, text: 'Гонки больше нет.' }, 'model'),
        );
        const verdict = await screen.findByRole('region', { name: 'Вердикт' });
        const words = screen.getByText('Гонки больше нет.');
        expect(words.compareDocumentPosition(verdict) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(within(verdict).getByText('Вердикт · проверено запуском')).not.toBeNull();
        const right = within(verdict).getByText('Верно');
        expect([getComputedStyle(right).color, getComputedStyle(right).fontSize]).toEqual([
            'rgb(242, 184, 102)',
            '28px',
        ]);
        const runs = within(verdict).getByRole('list', { name: 'Запуски' });
        expect(runs.textContent).toBe('go test -race ./...код выхода 0');
        // The call ends, the route is read again: the lesson is passed.
        route = { ...openOn(8), lesson: null };
        await s.entries(entry(18, 'call.ended', { call: 12, outcome: 'answered' }));
        expect(await within(card).findByText('Урок · пройден')).not.toBeNull();
        expect(within(card).queryByRole('button')).toBeNull();
        expect(within(card).queryByText('Тьютор проверяет решение…')).toBeNull();
    });

    it('draws the tasks of a lesson up to the current one, hands that one in, and draws the verdict on it', async () => {
        const s = stream();
        const steps = ['Найдите гонку.', 'Исправьте её.', 'Объясните её.'];
        const check = vi.fn<LessonAct>(async () => entry(11, 'lesson.checked', { lesson: 8, step: 1 }, 'learner'));
        const route = (step: number): Route => {
            const open = openOn(8);
            return {
                ...open,
                lesson: {
                    ...(open.lesson as NonNullable<Route['lesson']>),
                    steps,
                    done: [step > 1, false, false],
                    skipped: [false, false, false],
                    step,
                },
            };
        };
        let current = 1;
        renderChat({ watch: s.watch, readRoute: async () => route(current), check });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(
            ...opening.slice(0, 4),
            entry(8, 'call.tool', { call: 6, name: 'start_lesson', input: { ...lesson, steps } }, 'model'),
            entry(9, 'call.result', { call: 6, tool: 8, text: 'open', failed: false }),
            entry(10, 'call.ended', { call: 6, outcome: 'answered' }),
        );
        // The stream has given the journal and says that nothing runs: each call ended after reads the route.
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Урок' });
        await vi.waitFor(() =>
            expect(
                within(within(card).getByRole('list', { name: 'Задачи урока' }))
                    .getAllByRole('listitem')
                    .map((item) => item.textContent),
            ).toEqual(['Найдите гонку.']),
        );
        expect(within(card).getByText('Ещё 2 задачи')).not.toBeNull();
        await userEvent.click(within(card).getByRole('button', { name: 'Проверить' }));
        await vi.waitFor(() => expect(check).toHaveBeenCalledExactlyOnceWith(course.id, 8, 1));
        current = 2;
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8, step: 1 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            entry(13, 'call.tool', { call: 12, name: 'give_verdict', input: { passed: true, runs: [] } }, 'model'),
            entry(14, 'call.result', {
                call: 12,
                tool: 13,
                text: 'The verdict is kept on the lesson in the folder "lessons/01", on its task 1 of 3: the solution is right, judged. The task is done; the task 2 is current.',
                failed: false,
            }),
            entry(15, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        const verdict = await screen.findByRole('region', { name: 'Вердикт' });
        expect(within(verdict).getByText('Вердикт · задача 1 из 3 · на глаз')).not.toBeNull();
        expect(within(verdict).getByText('Верно')).not.toBeNull();
        // The lesson stays open, its second task now current.
        expect(within(card).getByText('Урок · текущий узел')).not.toBeNull();
        await vi.waitFor(() => expect(within(card).getAllByRole('listitem')).toHaveLength(2));
        expect(within(card).getByText('Ещё 1 задача')).not.toBeNull();
    });

    it('hides the tasks after the current one while the route is not read', async () => {
        const s = stream();
        const steps = ['Найдите гонку.', 'Исправьте её.', 'Объясните её.'];
        renderChat({ watch: s.watch, readRoute: () => new Promise<Route>(() => {}) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(
            ...opening.slice(0, 4),
            entry(8, 'call.tool', { call: 6, name: 'start_lesson', input: { ...lesson, steps } }, 'model'),
            entry(9, 'call.result', { call: 6, tool: 8, text: 'open', failed: false }),
            entry(10, 'call.ended', { call: 6, outcome: 'answered' }),
        );
        const card = await screen.findByRole('region', { name: 'Урок' });
        expect(
            within(within(card).getByRole('list', { name: 'Задачи урока' }))
                .getAllByRole('listitem')
                .map((item) => item.textContent),
        ).toEqual(['Найдите гонку.']);
        expect(within(card).getByText('Ещё 2 задачи')).not.toBeNull();
    });

    it('draws a verdict on a run that only reads as judged by eye, with the run under it', async () => {
        const s = stream();
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        const command = ['excalidraw-outline', 'design.excalidraw'];
        await s.entries(
            ...opening,
            entry(10, 'call.ended', { call: 6, outcome: 'answered' }),
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            entry(13, 'call.tool', { call: 12, name: 'run', input: { command, dir: 'lessons/01' } }, 'model'),
            entry(14, 'call.result', {
                call: 12,
                tool: 13,
                text: `Run run-0a: ${command.join(' ')} exited with code 0, with no output.`,
                failed: false,
            }),
            entry(
                15,
                'call.tool',
                { call: 12, name: 'give_verdict', input: { passed: true, runs: ['run-0a'] } },
                'model',
            ),
            entry(16, 'call.result', {
                call: 12,
                tool: 15,
                text: 'The verdict is kept on the lesson in the folder "lessons/01": the solution is right, judged. The lesson is closed.',
                failed: false,
            }),
            entry(17, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        const verdict = await screen.findByRole('region', { name: 'Вердикт' });
        expect(within(verdict).getByText('Вердикт · на глаз')).not.toBeNull();
        expect(within(verdict).getByRole('list', { name: 'Запуски' }).textContent).toBe(
            `${command.join(' ')}код выхода 0`,
        );
    });

    it('draws a verdict judged by eye, «Неверно», with no runs; and none gradus refused', async () => {
        const s = stream();
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(
            ...opening,
            entry(10, 'call.ended', { call: 6, outcome: 'answered' }),
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            entry(
                13,
                'call.tool',
                { call: 12, name: 'give_verdict', input: { passed: true, runs: ['run-zz'] } },
                'model',
            ),
            entry(14, 'call.result', { call: 12, tool: 13, text: 'No verdict is given', failed: true }),
            entry(15, 'call.tool', { call: 12, name: 'give_verdict', input: { passed: false, runs: [] } }, 'model'),
            entry(16, 'call.result', { call: 12, tool: 15, text: 'The verdict is kept', failed: false }),
            entry(17, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        const verdicts = await screen.findAllByRole('region', { name: 'Вердикт' });
        expect(verdicts).toHaveLength(1);
        const verdict = verdicts[0] as HTMLElement;
        expect(within(verdict).getByText('Вердикт · на глаз')).not.toBeNull();
        expect(getComputedStyle(within(verdict).getByText('Неверно')).color).toBe('rgb(255, 155, 143)');
        expect(within(verdict).queryByRole('list')).toBeNull();
        // A verdict that the solution is wrong leaves the lesson open.
        expect(within(screen.getByRole('region', { name: 'Урок' })).getByText('Урок · текущий узел')).not.toBeNull();
    });

    it('draws the verdict after the words the tutor is still writing, where it stays once they are written', async () => {
        const s = stream();
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(
            ...opening,
            entry(10, 'call.ended', { call: 6, outcome: 'answered' }),
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            entry(13, 'call.tool', { call: 12, name: 'give_verdict', input: { passed: false, runs: [] } }, 'model'),
            entry(14, 'call.result', { call: 12, tool: 13, text: 'The verdict is kept', failed: false }),
        );
        await s.give({ kind: 'call', call: 12 }, { kind: 'delta', call: 12, text: 'Гонка осталась' });
        const verdict = await screen.findByRole('region', { name: 'Вердикт' });
        const follows = (text: string) =>
            Boolean(screen.getByText(text).compareDocumentPosition(verdict) & Node.DOCUMENT_POSITION_FOLLOWING);
        expect(follows('Гонка осталась')).toBe(true);
        await s.entries(entry(15, 'call.message', { call: 12, text: 'Гонка осталась в Value.' }, 'model'));
        expect(follows('Гонка осталась в Value.')).toBe(true);
    });

    it('says that a lesson passed or skipped is no longer open before the route is read again', async () => {
        const s = stream();
        // The route the chat has still holds the lesson open.
        renderChat({ watch: s.watch, readRoute: async () => openOn(8) });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Урок' });
        await within(card).findByRole('button', { name: 'Проверить' });
        await s.entries(entry(11, 'lesson.skipped', { lesson: 8 }, 'learner'));
        expect(await within(card).findByText('Урок · пропущен')).not.toBeNull();
        expect(within(card).queryByRole('button')).toBeNull();
    });

    it('takes «Проверить» whose answer was lost for sent once the stream gives it, and clears its failure', async () => {
        const s = stream();
        const check = vi.fn<LessonAct>(async () => {
            throw new Error('the server answered 502');
        });
        renderChat({ watch: s.watch, readRoute: async () => openOn(8), check });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Урок' });
        const button = await within(card).findByRole('button', { name: 'Проверить' });
        await vi.waitFor(() => expect(button.getAttribute('aria-disabled')).toBe('false'));
        button.click();
        expect((await within(card).findByRole('alert')).textContent).toBe(
            'Не удалось сдать решение. Попробуйте ещё раз.',
        );
        await s.entries(entry(11, 'lesson.checked', { lesson: 8 }, 'learner'));
        await vi.waitFor(() => expect(within(card).queryByRole('alert')).toBeNull());
        expect(within(card).getByText('Тьютор проверяет решение…')).not.toBeNull();
    });

    it('skips the lesson with «Пропустить», which then says it was skipped', async () => {
        const s = stream();
        const skip = vi.fn<LessonAct>(async () => entry(11, 'lesson.skipped', { lesson: 8 }, 'learner'));
        let route = openOn(8);
        renderChat({ watch: s.watch, readRoute: async () => route, skip });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        const card = await screen.findByRole('region', { name: 'Урок' });
        const button = await within(card).findByRole('button', { name: 'Пропустить' });
        await vi.waitFor(() => expect(button.getAttribute('aria-disabled')).toBe('false'));
        button.click();
        await vi.waitFor(() => expect(skip).toHaveBeenCalledExactlyOnceWith(course.id, 8, 0));
        // Skipping is no check.
        expect(within(card).queryByText('Тьютор проверяет решение…')).toBeNull();
        route = { ...openOn(8), lesson: null };
        await s.entries(
            entry(11, 'lesson.skipped', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            entry(13, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        expect(await within(card).findByText('Урок · пропущен')).not.toBeNull();
    });

    for (const [name, act, said] of [
        [
            'Проверить',
            'check',
            'Решение сейчас не сдать: тьютор ещё отвечает, урок закрыт или перешёл к другой задаче, или папку урока не прочитать.',
        ],
        ['Пропустить', 'skip', 'Сейчас не пропустить: тьютор ещё отвечает, урок закрыт или перешёл к другой задаче.'],
    ] as const) {
        it(`says why «${name}» was refused, reads the route again, and lets it be pressed again`, async () => {
            const s = stream();
            const refused = vi.fn<LessonAct>(async () => {
                throw new TutorBusy(409, 'the lesson named is not the open one');
            });
            const readRoute = vi.fn(async () => openOn(8));
            renderChat({ watch: s.watch, readRoute, [act]: refused });
            await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
            await s.entries(...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
            await s.give({ kind: 'call', call: 0 });
            const card = await screen.findByRole('region', { name: 'Урок' });
            const button = await within(card).findByRole('button', { name });
            await vi.waitFor(() => expect(button.getAttribute('aria-disabled')).toBe('false'));
            const read = readRoute.mock.calls.length;
            button.click();
            expect((await within(card).findByRole('alert')).textContent).toBe(said);
            await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(read + 1));
            expect(button.getAttribute('aria-disabled')).toBe('false');
            refused.mockRejectedValueOnce(new Error('the server answered 502'));
            button.click();
            await vi.waitFor(() =>
                expect(within(card).getByRole('alert').textContent).toBe(
                    act === 'check'
                        ? 'Не удалось сдать решение. Попробуйте ещё раз.'
                        : 'Не удалось пропустить. Попробуйте ещё раз.',
                ),
            );
        });
    }

    it('closes the field after an ask for a lesson, until the stream says what runs', async () => {
        const s = await opened();
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await vi.waitFor(() => expect(isOpen()).toBe(true));
        await s.entries(entry(5, 'lesson.asked', {}, 'learner'));
        expect(isOpen()).toBe(false);
        await s.entries(entry(6, 'call.started', { cause: 5 }));
        expect(isOpen()).toBe(false);
        await s.entries(entry(7, 'call.ended', { call: 6, outcome: 'answered' }));
        await vi.waitFor(() => expect(isOpen()).toBe(true));
    });
});

describe('Chat, the route and a lesson in one call', () => {
    it('opens the page once the call that built the route ends, though it opened a lesson and the first read failed', async () => {
        const s = stream();
        const open = vi.fn();
        let failing = true;
        const routed: Route = {
            goal: null,
            nodes: [{ node: 'a', title: 'Горутины' }],
            lesson: null,
            begun: true,
            finish: null,
            proposals: [],
        };
        const readRoute = vi.fn(async () => {
            if (failing) {
                throw new Error('the server answered 502');
            }
            return routed;
        });
        renderChat({ watch: s.watch, readRoute, open });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(1));
        failing = false;
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await s.entries(entry(5, 'goal.confirmed', { tool: 9 }, 'learner'), entry(6, 'call.started', { cause: 5 }));
        const lesson = { node: 'a', title: 'T', dir: 'd', theory: 'Т', task: 'З' };
        await s.entries(
            entry(7, 'call.tool', { call: 6, name: 'start_lesson', input: lesson }, 'model'),
            entry(8, 'call.result', { call: 6, tool: 7, text: 'open', failed: false }),
        );
        // The lesson shown reads the route mid-call: the chat does not take it for the route it opened with.
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(2));
        expect(screen.queryByRole('link', { name: 'Маршрут' })).toBeNull();
        await s.entries(entry(9, 'call.ended', { call: 6, outcome: 'answered' }));
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}`));
    });
});

describe('Chat in English', () => {
    it('is drawn in English on a page given in English: the field, the cards of the tutor and its advice', async () => {
        inEnglish();
        const s = stream();
        const lesson = { node: 'memory', title: 'тест падает', dir: 'lessons/01', theory: 'Т.', task: 'З.' };
        const route: Route = {
            ...noRoute,
            nodes: [{ node: 'memory', title: 'Модель памяти' }],
            lesson: { seq: 13, ...lesson, path: '/home/l/workspace/lessons/01' },
            begun: true,
            proposals: [{ tool: 21, nodes: [{ node: 'memory', title: 'Модель памяти', known: 'said' }] }],
        };
        renderChat({ watch: s.watch, readRoute: async () => route });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        const tool = (seq: number, call: number, name: string, input: unknown): Entry[] => [
            entry(seq, 'call.tool', { call, name, input }, 'model'),
            entry(seq + 1, 'call.result', { call, tool: seq, text: 'shown', failed: false }),
        ];
        const goal = { subject: 'Go', why: 'Писать конкурентный код', term: 'Месяц', finish: ['Нахожу гонку'] };
        await s.entries(
            ...answered,
            entry(5, 'message', { text: 'Начнём' }, 'learner'),
            entry(6, 'call.started', { cause: 5, provider: 'openai' }),
            ...tool(7, 6, 'ask_scale', { title: 'Шкала', steps: ['мало', 'много'], topics: ['Каналы'] }),
            ...tool(9, 6, 'ask_choice', { title: 'Выбор', options: ['А', 'Б'], multiple: true }),
            ...tool(11, 6, 'draft_goal', goal),
            ...tool(13, 6, 'start_lesson', lesson),
            entry(
                15,
                'call.tool',
                { call: 6, name: 'run', input: { command: ['go', 'vet'], dir: 'lessons/01' } },
                'model',
            ),
            entry(16, 'call.result', {
                call: 6,
                tool: 15,
                text: 'Run run-0a: go vet exited with code 1, with no output.',
                failed: false,
            }),
            entry(
                17,
                'call.tool',
                { call: 6, name: 'give_verdict', input: { passed: false, runs: ['run-0a'] } },
                'model',
            ),
            entry(18, 'call.result', { call: 6, tool: 17, text: 'The verdict is kept', failed: false }),
            entry(19, 'call.ended', { call: 6, outcome: 'answered' }),
            entry(20, 'call.started', { cause: 19, provider: 'openai' }),
            ...tool(21, 20, 'propose_finish', { summary: 'Готово.' }),
            entry(23, 'call.ended', { call: 20, outcome: 'timeout' }),
        );
        await s.give({ kind: 'call', call: 0 });
        expect(await screen.findByRole('region', { name: 'The course’s goal' })).not.toBeNull();
        const verdict = screen.getByRole('region', { name: 'Verdict' });
        expect(verdict.textContent).toContain('Verdict · checked by a run');
        expect(verdict.textContent).toContain('Wrong');
        expect(within(verdict).getByRole('list', { name: 'Runs' }).textContent).toBe('go vetexit code 1');
        expect(await screen.findByText('You may choose several')).not.toBeNull();
        expect(screen.getByRole('region', { name: 'Lesson' }).textContent).toContain('Lesson · current node');
        expect(screen.getByText(texts.en.conversation.advice.timeout as string)).not.toBeNull();
        expect(await screen.findByRole('button', { name: 'Confirm the finish' })).not.toBeNull();
        expect(screen.getByRole('textbox', { name: 'A message to the tutor' }).getAttribute('placeholder')).toBe(
            'Write to the tutor',
        );
        noRussianWords();
    });
});

describe('Chat and the deletion of the course', () => {
    const menu = () => screen.getByRole('button', { name: `Действия с курсом «${course.name}»` });

    it('has the menu of the course’s actions at the header’s end, which keeps its height, with a route or none', async () => {
        for (const readRoute of [
            async () => noRoute,
            async () => ({ ...noRoute, nodes: [{ node: 'a', title: 'Горутины' }] }),
        ]) {
            renderChat({ readRoute });
            await vi.waitFor(() => expect(title().textContent).toBe(course.name));
            const banner = screen.getByRole('banner');
            expect(banner.contains(menu())).toBe(true);
            expect(banner.getBoundingClientRect().height).toBe(53);
            expect(banner.getBoundingClientRect().right - menu().getBoundingClientRect().right).toBe(24);
            expect(title().scrollWidth).toBeGreaterThan(title().clientWidth);
            cleanup();
        }
    });

    it('deletes the course from its menu, saying that the tutor’s answer is interrupted, and leaves for the list', async () => {
        const s = stream();
        const leave = vi.fn();
        const remove = vi.fn(async () => {});
        renderChat({ watch: s.watch, leave, remove });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...answered.slice(0, 3));
        await s.give({ kind: 'call', call: 2 });

        await userEvent.click(menu());
        await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
        const dialog = screen.getByRole('dialog', { name: 'Удалить курс?' });
        expect(dialog.textContent).toContain('Тьютор сейчас отвечает — ответ будет прерван.');
        await userEvent.click(within(dialog).getByRole('button', { name: 'Удалить' }));
        expect(remove).toHaveBeenCalledWith(course.id);
        await vi.waitFor(() => expect(leave).toHaveBeenCalledWith('/courses'));
    });

    it('says nothing of an answer while the tutor does not answer', async () => {
        const s = stream();
        renderChat({ watch: s.watch });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...answered);
        await s.give({ kind: 'call', call: 0 });
        await userEvent.click(menu());
        await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
        expect(screen.getByRole('dialog').textContent).not.toContain('Тьютор сейчас отвечает');
    });

    it('leaves for the list once its stream says that the course is deleted elsewhere', async () => {
        const s = stream();
        const leave = vi.fn();
        renderChat({ watch: s.watch, leave });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...answered);
        await s.give({ kind: 'deleted' });
        expect(leave).toHaveBeenCalledWith('/courses');
    });
});

describe('Chat and a deletion it did not hear of', () => {
    it('leaves for the list once its stream is broken for good and the course is found gone', async () => {
        const s = stream();
        const leave = vi.fn();
        let gone = false;
        const read = vi.fn(async () => {
            if (gone) {
                throw new CourseNotFound('there is no such course');
            }
            return course;
        });
        renderChat({ watch: s.watch, leave, read });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...answered);

        // Broken for another reason: the chat stays.
        await s.give({ kind: 'closed' });
        await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2));
        expect(leave).not.toHaveBeenCalled();

        gone = true;
        await s.give({ kind: 'closed' });
        await vi.waitFor(() => expect(leave).toHaveBeenCalledWith('/courses'));
    });

    // The course is read once, and then refused for want of gradus's token.
    const refused = async () => {
        const s = stream();
        const leave = vi.fn();
        const read = vi
            .fn(async (): Promise<Course> => {
                throw new ServerError(401, 'gradus answers whoever has its token');
            })
            .mockResolvedValueOnce(course);
        renderChat({ watch: s.watch, leave, read });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...answered);
        return { s, leave, read };
    };

    it('loads its page anew, once, when gradus takes its token no more, and the page says what to open', async () => {
        const { s, leave } = await refused();
        await s.give({ kind: 'closed' });
        await vi.waitFor(() => expect(leave).toHaveBeenCalledWith(window.location.pathname + window.location.search));
        expect(leave).toHaveBeenCalledTimes(1);
    });

    it('stays with a text not sent, which would go with the page, and says that the connection is lost', async () => {
        const { s, leave, read } = await refused();
        await userEvent.fill(field(), 'Длинный ответ');
        await s.give({ kind: 'closed' });
        await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2));
        await screen.findByText(/Обновите страницу/);
        expect(leave).not.toHaveBeenCalled();
        expect(field().value).toBe('Длинный ответ');
    });

    // The text a card asked for, sent.
    const sentCard = [
        entry(91, 'call.started', { cause: 1, provider: 'openai' }),
        entry(92, 'call.tool', { call: 91, name: 'ask_text', input: { title: 'Где вы пишете на Go?' } }, 'model'),
        entry(93, 'call.result', { call: 91, tool: 92, text: 'shown', failed: false }),
        entry(94, 'call.ended', { call: 91, outcome: 'answered' }),
        entry(95, 'widget.answered', { tool: 92, answer: { text: 'В сервисах' } }, 'learner'),
    ];

    it('takes the answer of a card that is sent for no text to lose, and the same answer being changed for one', async () => {
        const { s, leave, read } = await refused();
        await s.entries(...sentCard);
        await s.give({ kind: 'call', call: 0 });
        const text = screen.getByRole('textbox', { name: 'Где вы пишете на Go?' }) as HTMLTextAreaElement;
        expect(text.value).toBe('В сервисах');
        await userEvent.click(screen.getByRole('button', { name: texts.ru.widgets.change }));
        await s.give({ kind: 'closed' });
        await vi.waitFor(() => expect(read).toHaveBeenCalledTimes(2));
        await screen.findByText(/Обновите страницу/);
        expect(leave).not.toHaveBeenCalled();
        expect(text.value).toBe('В сервисах');

        cleanup();
        const again = await refused();
        await again.s.entries(...sentCard);
        await again.s.give({ kind: 'closed' });
        await vi.waitFor(() => expect(again.leave).toHaveBeenCalledTimes(1));
    });
});
