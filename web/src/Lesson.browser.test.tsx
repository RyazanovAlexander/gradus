// The lesson's screen in Chromium, in the frame of the screens: the top line and its menu of icons,
// the IDE or the lesson in the main area with the lesson open, what it says while the tutor
// prepares a lesson and when none is open, and the panel beside it — the tasks, and the chat from
// the lesson on —, with the look of draft/mockup/Lesson.dc.html. The cards of the IDE's states are
// IDE.browser.test.tsx's, the tasks' own Tasks.browser.test.tsx's. The stream and the server are
// the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import {
    type Course,
    CourseNotFound,
    type Entry,
    type IDEState,
    KitNotFound,
    type LessonTokens,
    NotShown,
    type OpenLesson,
    type Route,
    ServerError,
    type Started,
    type StreamEvent,
    TutorBusy,
} from './api';
import type { Confirm, LessonAct } from './Chat';
import { CHAT_MIN, IDE_MIN, KEY, STEP } from './chatWidth';
import { Frame } from './Frame';
import type { GiveFailure, PutBackKit } from './KitFailure';
import { Lesson } from './Lesson';
import { inEnglish, noRussianWords } from './languages.setup';
import css from './lesson.css?raw';
import type { Store } from './store';
import tokensCss from './tokens.css?raw';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

const course: Course = {
    id: '2026-12-08-153012-k7f2',
    name: 'Конкурентность в Go с нуля',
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

/** A stream of the test's own: what the screen watches, and how the test gives it events. */
function stream() {
    let on: ((event: StreamEvent) => void) | null = null;
    const watch = vi.fn((_: string, listener: (event: StreamEvent) => void) => {
        on = listener;
        return () => {};
    });
    const give = (...events: StreamEvent[]) =>
        act(() => {
            for (const event of events) {
                if (on === null) {
                    throw new Error('the screen watches no stream');
                }
                on(event);
            }
        });
    const entries = (...list: Entry[]) => give(...list.map((each): StreamEvent => ({ kind: 'entry', entry: each })));
    return { watch, give, entries };
}

const input = {
    node: 'memory',
    title: 'тест падает под детектором гонок',
    dir: 'memory-race',
    theory: 'Гонка данных — это два обращения к одной переменной.',
    task: 'Исправьте counter.go.',
};
const lesson: OpenLesson = { seq: 8, ...input, path: '/home/learner/courses/x/workspace/memory-race' };
const nodes = [
    { node: 'sync', title: 'sync: Mutex, WaitGroup' },
    { node: 'memory', title: 'Модель памяти и гонки данных', after: ['sync'] },
];
const withLesson: Route = { goal: null, nodes, lesson, begun: true, finish: null, proposals: [] };
const withNone: Route = { goal: null, nodes, lesson: null, begun: false, finish: null, proposals: [] };

/** The course before the lesson: its request and the tutor's answer. */
const before: Entry[] = [
    entry(1, 'course.created', { request: 'Конкурентность в Go с нуля' }, 'learner'),
    entry(2, 'call.started', { cause: 1, provider: 'openai' }),
    entry(3, 'call.message', { call: 2, text: 'Чтобы не тратить время на знакомое…' }, 'model'),
    entry(4, 'call.ended', { call: 2, outcome: 'answered' }),
];

/** The ask for a lesson and the call, 6, that opens it with start_lesson, 8, and ends. */
const opening: Entry[] = [
    entry(5, 'lesson.asked', {}, 'learner'),
    entry(6, 'call.started', { cause: 5, provider: 'openai' }),
    entry(7, 'call.message', { call: 6, text: 'Добавил в маршрут узел «sync.Cond».' }, 'model'),
    entry(8, 'call.tool', { call: 6, name: 'start_lesson', input }, 'model'),
    entry(9, 'call.result', { call: 6, tool: 8, text: 'open', failed: false }),
];

const renderLesson = ({
    read = async () => course,
    watch = stream().watch,
    readRoute = async () => withLesson,
    ask = vi.fn(async () => entry(20, 'lesson.asked', {}, 'learner')),
    check = vi.fn<LessonAct>(),
    finish = vi.fn<Confirm>(),
    start = vi.fn(async (): Promise<Started> => ({ status: 202, state: { state: 'starting' } })),
    build = vi.fn(),
    readIDE = vi.fn(async (): Promise<IDEState> => ({ state: 'later' })),
    give = vi.fn<GiveFailure>(),
    putBack = vi.fn<PutBackKit>(),
    store = memory(),
    send = vi.fn(),
    readPaths = vi.fn(async () => []),
    showIn = vi.fn(async () => 'ide'),
    leave = vi.fn(),
    page = null,
}: {
    read?: (id: string) => Promise<Course>;
    watch?: ReturnType<typeof stream>['watch'];
    readRoute?: (id: string) => Promise<Route>;
    ask?: (id: string) => Promise<Entry>;
    check?: LessonAct;
    finish?: Confirm;
    start?: (id: string) => Promise<Started>;
    build?: (kit: string) => Promise<Started>;
    readIDE?: (id: string) => Promise<IDEState>;
    give?: GiveFailure;
    putBack?: PutBackKit;
    store?: Store;
    send?: (id: string, text: string) => Promise<Entry>;
    readPaths?: (id: string) => Promise<string[]>;
    showIn?: (id: string, path: string) => Promise<string>;
    leave?: (path: string) => void;
    page?: number | null;
} = {}) =>
    render(
        <Frame screen={{ kind: 'lesson', id: course.id }}>
            <Lesson
                id={course.id}
                read={read}
                watch={watch}
                readRoute={readRoute}
                ask={ask}
                check={check}
                startIDE={start}
                store={store}
                build={build}
                readIDE={readIDE}
                give={give}
                putBack={putBack}
                finish={finish}
                send={send}
                readPaths={readPaths}
                showIn={showIn}
                leave={leave}
                page={page}
            />
        </Frame>,
    );

/** The screen of the open lesson, its journal given and its call ended. */
async function opened(options: Parameters<typeof renderLesson>[0] = {}) {
    const s = stream();
    renderLesson({ ...options, watch: s.watch });
    await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
    await s.entries(...before, ...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
    await s.give({ kind: 'call', call: 0 });
    return s;
}

const ide = () => screen.getByRole('region', { name: 'IDE урока' });
/** The panel's width at rest: 420 px and its share of what the row of 1440 leaves, as the mockup's. */
const PANEL = 420.546875;

/** A storage of the test's own, empty unless given what it holds. */
function memory(items = new Map<string, string>()): Store & { items: Map<string, string> } {
    return {
        items,
        getItem: (key) => items.get(key) ?? null,
        setItem: (key, value) => void items.set(key, value),
        removeItem: (key) => void items.delete(key),
    };
}
/** The chat, while its tab of the panel is in sight; null else. */
const chat = () => screen.queryByRole('tabpanel', { name: 'Чат с тьютором' });
/** The panel of the lesson, while it is shown; null else. */
const panel = () => screen.queryByRole('complementary', { name: 'Панель урока' });
const menu = (name: string | RegExp) => screen.getByRole('button', { name });
/** Opens the panel on the chat by the menu's icon. */
async function showChat() {
    (await screen.findByRole('button', { name: /^Чат/ })).click();
    await vi.waitFor(() => expect(chat()).not.toBeNull());
    return chat() as HTMLElement;
}

describe('Lesson in the browser', () => {
    it('draws the top line as the mockup does: the way back, the course’s name, the node and the menu of icons', async () => {
        await opened();
        const title = await screen.findByRole('heading', { level: 1, name: 'Модель памяти и гонки данных' });
        expect(getComputedStyle(title).fontSize).toBe('17px');
        const name = screen.getByText(course.name);
        expect([getComputedStyle(name).fontSize, getComputedStyle(name).color]).toEqual(['13px', 'rgb(163, 171, 182)']);
        const back = screen.getByRole('link', { name: 'К странице курса' });
        expect(back.getAttribute('href')).toBe(`/courses/${course.id}`);
        expect([back.getBoundingClientRect().width, back.getBoundingClientRect().height]).toEqual([44, 44]);
        // The menu: icons with no words, each named for the reader of the screen and the pointer.
        const nav = screen.getByRole('navigation', { name: 'Области урока' });
        const buttons = within(nav).getAllByRole('button');
        expect(buttons.map((button) => [button.getAttribute('aria-label'), button.title, button.textContent])).toEqual([
            ['Урок', 'Урок', ''],
            ['IDE', 'IDE', ''],
            ['Задачи', 'Задачи', ''],
            ['Чат', 'Чат', ''],
            ['Скрыть панель', 'Скрыть панель', ''],
        ]);
        expect(buttons.map((button) => button.getAttribute('aria-pressed'))).toEqual([
            'false',
            'true',
            'true',
            'false',
            'true',
        ]);
        for (const button of buttons) {
            expect([button.getBoundingClientRect().width, button.getBoundingClientRect().height]).toEqual([44, 44]);
            expect(button.querySelector('svg')).not.toBeNull();
        }
        expect(getComputedStyle(menu('IDE')).backgroundColor).toBe('rgb(236, 238, 241)');
        expect(getComputedStyle(menu('Урок')).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        expect(getComputedStyle(menu('Скрыть панель')).borderTopColor).toBe('rgb(74, 82, 94)');
        const group = menu('Урок').parentElement as HTMLElement;
        expect([getComputedStyle(group).borderTopColor, getComputedStyle(group).borderTopLeftRadius]).toEqual([
            'rgb(47, 53, 62)',
            '24px',
        ]);
        expect(screen.getByRole('banner').getBoundingClientRect().height).toBe(71);
        expect(nav.getBoundingClientRect().right).toBe(1440 - 16);
        // No rail on the lesson: the top line begins at the window's left edge, and its arrow is the way back.
        expect(screen.queryByRole('navigation', { name: 'Разделы' })).toBeNull();
        expect(screen.queryByRole('link', { name: 'Мои курсы' })).toBeNull();
        expect(screen.getByRole('banner').getBoundingClientRect().left).toBe(0);
        expect(back.getBoundingClientRect().left).toBe(16);
    });

    it('puts the IDE in the whole main area, and the whole window with the panel hidden', async () => {
        const s = await opened();
        // Nothing is known of the IDE yet: its place is empty.
        expect(ide().childElementCount).toBe(0);
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        const frame = within(ide()).getByTitle('IDE урока') as HTMLIFrameElement;
        expect(frame.tagName).toBe('IFRAME');
        expect(frame.getAttribute('src')).toBe(`/ide/${course.id}/`);
        // Edge to edge: the main area beside the panel, under the top line, with no border of its own.
        const main = screen.getByRole('main');
        const box = frame.getBoundingClientRect();
        expect([box.left, box.top, box.width, box.height]).toEqual([
            main.getBoundingClientRect().left,
            71,
            main.getBoundingClientRect().width,
            900 - 71,
        ]);
        expect(getComputedStyle(frame).borderTopWidth).toBe('0px');
        expect(screen.queryByText('Папка урока')).toBeNull();
        expect(screen.queryByText('Скопировать путь')).toBeNull();
        // The panel hidden by its switch, the IDE takes the window's whole width.
        menu('Скрыть панель').click();
        await vi.waitFor(() => expect(panel()).toBeNull());
        expect(frame.getBoundingClientRect().right).toBe(1440);
        expect(menu('Показать панель').getAttribute('aria-pressed')).toBe('false');
        expect(menu('Задачи').getAttribute('aria-pressed')).toBe('false');
        menu('Показать панель').click();
        await vi.waitFor(() => expect(panel()).not.toBeNull());
    });

    it('shows the lesson in the main area, its theory by its Markdown and the tutor’s words that opened it, the IDE kept', async () => {
        const s = await opened();
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        const frame = within(ide()).getByTitle('IDE урока');
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        expect(menu('Урок').getAttribute('aria-pressed')).toBe('true');
        expect(menu('IDE').getAttribute('aria-pressed')).toBe('false');
        expect(within(area).getByText('Урок · текущий узел')).not.toBeNull();
        const heading = within(area).getByRole('heading', { level: 2, name: 'Модель памяти и гонки данных' });
        expect([getComputedStyle(heading).fontSize, getComputedStyle(heading).lineHeight]).toEqual(['24px', '32px']);
        const theory = within(area).getByText(/^Гонка данных/);
        expect(theory.closest('.md')).not.toBeNull();
        expect(getComputedStyle(theory).fontSize).toBe('16px');
        expect(within(area).getByText('Тьютор, при открытии урока')).not.toBeNull();
        expect(within(area).getByText('Добавил в маршрут узел «sync.Cond».')).not.toBeNull();
        const column = theory.closest('.lesson-column') as HTMLElement;
        expect(column.getBoundingClientRect().width).toBe(720);
        // The IDE is hidden, not taken away: back to it, it is the same frame, not loaded again.
        expect(screen.queryByRole('region', { name: 'IDE урока' })).toBeNull();
        menu('IDE').click();
        await vi.waitFor(() => expect(screen.queryByRole('region', { name: 'Урок' })).toBeNull());
        expect(within(ide()).getByTitle('IDE урока')).toBe(frame);
    });

    it('scrolls a long lesson to under its last line, the area’s padding below it', async () => {
        const theory = Array.from({ length: 40 }, (_, i) => `Абзац ${i + 1} теории.`).join('\n\n');
        await opened({ readRoute: async () => ({ ...withLesson, lesson: { ...lesson, theory } }) });
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        expect(area.scrollHeight).toBeGreaterThan(area.clientHeight);
        area.scrollTop = area.scrollHeight;
        const last = within(area).getByText('Тьютор, при открытии урока').closest('.lesson-words') as HTMLElement;
        expect(area.getBoundingClientRect().bottom - last.getBoundingClientRect().bottom).toBe(48);
    });

    it('keeps the place the lesson is scrolled to while the IDE is shown, and shows it again', async () => {
        const theory = Array.from({ length: 40 }, (_, i) => `Абзац ${i + 1} теории.`).join('\n\n');
        await opened({ readRoute: async () => ({ ...withLesson, lesson: { ...lesson, theory } }) });
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        area.scrollTop = 300;
        menu('IDE').click();
        await vi.waitFor(() => expect(screen.queryByRole('region', { name: 'Урок' })).toBeNull());
        menu('Урок').click();
        const back = await screen.findByRole('region', { name: 'Урок' });
        expect(back).toBe(area);
        expect(back.scrollTop).toBe(300);
    });

    it('gives the place back though the browser lost it while the lesson was hidden, as Firefox does', async () => {
        const theory = Array.from({ length: 40 }, (_, i) => `Абзац ${i + 1} теории.`).join('\n\n');
        await opened({ readRoute: async () => ({ ...withLesson, lesson: { ...lesson, theory } }) });
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        area.scrollTop = 300;
        area.dispatchEvent(new Event('scroll'));
        menu('IDE').click();
        await vi.waitFor(() => expect(area.hidden).toBe(true));
        // The loss, as a browser that drops the scroll of a box not drawn makes it.
        area.hidden = false;
        area.scrollTop = 0;
        area.hidden = true;
        menu('Урок').click();
        await vi.waitFor(() => expect(area.hidden).toBe(false));
        expect(area.scrollTop).toBe(300);
    });

    it('opens a new lesson at its top, wherever the one before was scrolled to', async () => {
        const theory = Array.from({ length: 40 }, (_, i) => `Абзац ${i + 1} теории.`).join('\n\n');
        let route: Route = { ...withLesson, lesson: { ...lesson, theory } };
        const s = await opened({ readRoute: async () => route });
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        area.scrollTop = 300;
        route = { ...withLesson, lesson: { ...lesson, seq: 20, theory: `${theory}\n\nНовый урок.` } };
        await s.entries(
            entry(11, 'call.started', { cause: 10, provider: 'openai' }),
            entry(12, 'call.ended', { call: 11, outcome: 'answered' }),
        );
        await vi.waitFor(() =>
            expect(screen.getByRole('region', { name: 'Урок' }).textContent).toContain('Новый урок.'),
        );
        expect(screen.getByRole('region', { name: 'Урок' }).scrollTop).toBe(0);
    });

    it('opens the panel on the tasks, with the actions under them, and on the chat by the menu or the tabs', async () => {
        await opened();
        const side = panel() as HTMLElement;
        const look = getComputedStyle(side);
        expect([look.backgroundColor, look.borderLeftColor]).toEqual(['rgb(20, 23, 27)', 'rgb(47, 53, 62)']);
        const tabs = within(side).getAllByRole('tab');
        expect(tabs.map((tab) => [tab.textContent, tab.getAttribute('aria-selected')])).toEqual([
            ['Задачи', 'true'],
            ['Чат', 'false'],
        ]);
        expect(getComputedStyle(tabs[0] as HTMLElement).backgroundColor).toBe('rgb(236, 238, 241)');
        const tasks = within(side).getByRole('tabpanel', { name: 'Задачи' });
        expect(within(tasks).getByRole('heading', { level: 2, name: 'Модель памяти и гонки данных' })).not.toBeNull();
        expect(within(tasks).getByText('Исправьте counter.go.')).not.toBeNull();
        const check = within(tasks).getByRole('button', { name: 'Проверить' });
        expect(Math.round(check.getBoundingClientRect().bottom)).toBe(900 - 16);
        expect(chat()).toBeNull();
        await userEvent.click(tabs[1] as HTMLElement);
        await vi.waitFor(() => expect(chat()).not.toBeNull());
        expect(menu('Чат').getAttribute('aria-pressed')).toBe('true');
        menu('Задачи').click();
        await vi.waitFor(() => expect(chat()).toBeNull());
        // Hidden, the panel opens again on the tab its icon names.
        menu('Скрыть панель').click();
        await vi.waitFor(() => expect(panel()).toBeNull());
        await showChat();
        expect(panel()).not.toBeNull();
    });

    it('starts the IDE once the stream says the image is built, and once again only after another state', async () => {
        const start = vi.fn(async (): Promise<Started> => ({ status: 202, state: { state: 'starting' } }));
        const s = await opened({ start });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'built', image: 'gradus-course:1000-1000-0' },
        });
        await vi.waitFor(() => expect(start).toHaveBeenCalledExactlyOnceWith(course.id));
        expect(within(ide()).getByRole('heading', { level: 2, name: 'IDE запускается' })).not.toBeNull();
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'built', image: 'gradus-course:1000-1000-0' },
        });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'starting', address: `/ide/${course.id}/` },
        });
        expect(start).toHaveBeenCalledTimes(1);
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'built', image: 'gradus-course:1000-1000-0' },
        });
        await vi.waitFor(() => expect(start).toHaveBeenCalledTimes(2));
    });

    it('starts no IDE while no lesson is open', async () => {
        const s = stream();
        const start = vi.fn(async (): Promise<Started> => ({ status: 202, state: { state: 'starting' } }));
        renderLesson({ watch: s.watch, readRoute: async () => withNone, start });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before);
        await s.give({ kind: 'call', call: 0 }, { kind: 'ide', ide: { interface: 'code-server', state: 'built' } });
        await screen.findByRole('region', { name: 'Урок не открыт' });
        expect(screen.queryByRole('region', { name: 'IDE урока' })).toBeNull();
        expect(start).not.toHaveBeenCalled();
    });

    it('draws the chat in the panel from the lesson on, with the way to the whole conversation and no card of the lesson', async () => {
        await opened();
        const aside = await showChat();
        expect(within(aside).getByText('Добавил в маршрут узел «sync.Cond».')).not.toBeNull();
        // The open lesson is the panel's other tab, not a card here.
        expect(within(aside).queryByRole('region', { name: 'Урок' })).toBeNull();
        // What came before the lesson is in the course's chat, not here.
        expect(within(aside).queryByText('Чтобы не тратить время на знакомое…')).toBeNull();
        expect(within(aside).queryByText('Конкурентность в Go с нуля')).toBeNull();
        const whole = within(aside).getByRole('link', { name: 'Весь разговор' });
        expect(whole.getAttribute('href')).toBe(`/courses/${course.id}/chat`);
        expect(whole.getBoundingClientRect().height).toBe(44);
        expect(getComputedStyle(aside).paddingTop).toBe('14px');
        // 420 px and its share of what the row leaves, as the mockup's.
        expect((panel() as HTMLElement).getBoundingClientRect().width).toBe(PANEL);
        const field = within(aside).getByRole('textbox', { name: 'Сообщение тьютору' });
        expect(field.getBoundingClientRect().height).toBe(44);
        const send = within(aside).getByRole('button', { name: 'Отправить' });
        expect([send.getBoundingClientRect().width, send.getBoundingClientRect().height]).toEqual([44, 44]);
        // The field stands at the bottom of the window.
        expect(
            Math.round(within(aside).getByRole('textbox').closest('form')?.getBoundingClientRect().bottom ?? 0),
        ).toBe(900 - 16);
    });

    it('counts the tutor’s turns that come while the chat is out of sight, until it is shown', async () => {
        const s = await opened();
        expect(menu('Чат').querySelector('.lesson-unread')).toBeNull();
        await s.entries(
            entry(11, 'message.sent', { text: 'Почему?' }, 'learner'),
            entry(12, 'call.started', { cause: 11, provider: 'openai' }),
            entry(13, 'call.message', { call: 12, text: 'Потому что `-race` видит гонку.' }, 'model'),
            entry(14, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        const button = await screen.findByRole('button', { name: 'Чат, новых ответов: 1' });
        expect(button.querySelector('.lesson-unread')?.textContent).toBe('1');
        expect(getComputedStyle(button.querySelector('.lesson-unread') as HTMLElement).backgroundColor).toBe(
            'rgb(242, 184, 102)',
        );
        expect(within(panel() as HTMLElement).getByRole('tab', { name: /Чат/ }).textContent).toBe('Чат1');
        const aside = await showChat();
        expect(within(aside).getByText('-race').tagName).toBe('CODE');
        expect(screen.queryByRole('button', { name: /новых ответов/ })).toBeNull();
    });

    it('marks where the turns that came while the chat was out of sight begin, until it is out of sight again', async () => {
        const s = await opened();
        // Taller than the column, so that the column scrolls to the mark.
        const long = ['И ещё одно.', ...Array.from({ length: 40 }, (_, i) => `Строка ${i + 1}.`)].join('\n\n');
        // A turn of the tutor's own, after the one that opened the lesson, while the tasks are in sight.
        await s.entries(
            entry(11, 'call.started', { cause: 10, provider: 'openai' }),
            entry(12, 'call.message', { call: 11, text: long }, 'model'),
            entry(13, 'call.ended', { call: 11, outcome: 'answered' }),
        );
        await screen.findByRole('button', { name: 'Чат, новых ответов: 1' });
        const aside = await showChat();
        const mark = aside.querySelector('.chat-new') as HTMLElement;
        expect(mark.textContent).toBe('Новое');
        // Brought to the top of the column's own box, where the learner reads on from; the window stays.
        const box = aside.querySelector('.chat-messages') as HTMLElement;
        await vi.waitFor(() =>
            expect(mark.getBoundingClientRect().top).toBeCloseTo(box.getBoundingClientRect().top, 0),
        );
        expect(window.scrollY).toBe(0);
        const turn = within(aside).getByText('И ещё одно.').closest('.chat-turn') as HTMLElement;
        expect(mark.nextElementSibling).toBe(turn);
        expect(mark.previousElementSibling?.textContent).toContain('Добавил в маршрут узел');
        // The mark parts the two turns in place of the line.
        expect(getComputedStyle(turn).borderTopStyle).toBe('none');
        expect([getComputedStyle(mark).color, getComputedStyle(mark, '::before').borderTopColor]).toEqual([
            'rgb(242, 184, 102)',
            'rgb(242, 184, 102)',
        ]);
        // A turn that comes while the chat is in sight is seen as it comes: the mark stays where it was.
        await s.entries(
            entry(14, 'call.started', { cause: 13, provider: 'openai' }),
            entry(15, 'call.message', { call: 14, text: 'И последнее.' }, 'model'),
            entry(16, 'call.ended', { call: 14, outcome: 'answered' }),
        );
        await within(aside).findByText('И последнее.');
        expect(aside.querySelectorAll('.chat-new')).toHaveLength(1);
        expect(aside.querySelector('.chat-new')?.nextElementSibling).toBe(turn);
        // Out of sight and back with nothing new: no mark.
        within(panel() as HTMLElement)
            .getByRole('tab', { name: /Задачи/ })
            .click();
        await vi.waitFor(() => expect(chat()).toBeNull());
        await showChat();
        expect(document.querySelector('.chat-new')).toBeNull();
        // The turn is the element it was, with the mark or without it: nothing in it is drawn anew.
        expect(
            within(chat() as HTMLElement)
                .getByText('И ещё одно.')
                .closest('.chat-turn'),
        ).toBe(turn);
    });

    it('keeps the window still while the tutor writes in a long chat beside the lesson', async () => {
        const s = await opened();
        // In sight as the answer comes, so that the column follows its end.
        const aside = await showChat();
        // Taller than the column, so that the column scrolls in its own box.
        const long = ['Длинный ответ.', ...Array.from({ length: 60 }, (_, i) => `Строка ${i + 1}.`)].join('\n\n');
        await s.entries(
            entry(11, 'call.started', { cause: 10, provider: 'openai' }),
            entry(12, 'call.message', { call: 11, text: long }, 'model'),
            entry(13, 'call.ended', { call: 11, outcome: 'answered' }),
        );
        await within(aside).findByText('Длинный ответ.');
        // The next call runs: the dots stand at the end of the column, their words for a screen
        // reader beside them.
        await s.entries(entry(14, 'call.started', { cause: 13, provider: 'openai' }));
        const writing = await within(aside).findByRole('status');
        const box = aside.querySelector('.chat-messages') as HTMLElement;
        expect(box.scrollHeight).toBeGreaterThan(box.clientHeight);
        expect(box.contains(writing)).toBe(true);
        // Nothing of the column reaches past the window's bottom edge: the window has nothing to scroll.
        await vi.waitFor(() => expect(within(writing).getByText('Тьютор пишет…')).not.toBeNull());
        const root = document.scrollingElement as HTMLElement;
        expect(root.scrollHeight).toBeLessThanOrEqual(window.innerHeight);
        // The column follows its end, the dots in sight.
        await vi.waitFor(() => expect(box.scrollTop + box.clientHeight).toBeCloseTo(box.scrollHeight, 0));
    });

    it('closes the actions of the tasks while a message of the chat is on its way', async () => {
        const send = vi.fn(() => new Promise<Entry>(() => {}));
        await opened({ send });
        const aside = await showChat();
        const field = within(aside).getByRole('textbox', { name: 'Сообщение тьютору' });
        await userEvent.fill(field, 'Почему?');
        await userEvent.keyboard('{Enter}');
        await vi.waitFor(() => expect(send).toHaveBeenCalled());
        menu('Задачи').click();
        const tasks = await screen.findByRole('tabpanel', { name: 'Задачи' });
        expect(within(tasks).getByRole('button', { name: 'Проверить' }).getAttribute('aria-disabled')).toBe('true');
    });

    it('hands the solution in from the tasks, the chat’s field waiting for the call it starts', async () => {
        const check = vi.fn<LessonAct>(async () => entry(11, 'lesson.checked', { lesson: 8 }, 'learner'));
        const s = await opened({ check });
        const tasks = screen.getByRole('tabpanel', { name: 'Задачи' });
        await userEvent.click(within(tasks).getByRole('button', { name: 'Проверить' }));
        expect(check).toHaveBeenCalledExactlyOnceWith(course.id, 8, 0);
        expect(within(tasks).getByText('Тьютор проверяет решение…')).not.toBeNull();
        const aside = await showChat();
        const field = within(aside).getByRole('textbox', { name: 'Сообщение тьютору' });
        expect(field.getAttribute('aria-disabled')).toBe('true');
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
        );
        await s.entries(entry(13, 'call.ended', { call: 12, outcome: 'answered' }));
        await s.give({ kind: 'call', call: 0 });
        await vi.waitFor(() => expect(field.getAttribute('aria-disabled')).toBe('false'));
    });

    it('draws the tasks of the lesson up to the current one, as the route gives them, and hands that one in', async () => {
        const check = vi.fn<LessonAct>(async () => entry(11, 'lesson.checked', { lesson: 8, step: 2 }, 'learner'));
        await opened({
            readRoute: async () => ({
                ...withLesson,
                lesson: {
                    ...lesson,
                    steps: ['Запустите `go test -race`.', 'Исправьте гонку.', 'Объясните её.'],
                    done: [true, false, false],
                    skipped: [false, false, false],
                    step: 2,
                },
            }),
            check,
        });
        const tasks = screen.getByRole('tabpanel', { name: 'Задачи' });
        const steps = await within(tasks).findAllByRole('listitem');
        expect(steps.map((step) => step.getAttribute('aria-current'))).toEqual([null, 'step']);
        expect(within(tasks).getByRole('img', { name: 'Сделана' })).not.toBeNull();
        expect(within(tasks).getByText('Ещё 1 задача')).not.toBeNull();
        expect(within(tasks).getByText('Задача 2 из 3')).not.toBeNull();
        await userEvent.click(within(tasks).getByRole('button', { name: 'Проверить' }));
        expect(check).toHaveBeenCalledExactlyOnceWith(course.id, 8, 2);
    });

    it('says that the tutor prepares the lesson while the call runs, and fills the screen once it is opened', async () => {
        const s = stream();
        let route = withNone;
        const readRoute = vi.fn(async () => route);
        renderLesson({ watch: s.watch, readRoute });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before, opening[0] as Entry, opening[1] as Entry);
        await s.give({ kind: 'call', call: 6 });
        // The lesson prepared is its skeleton, the words a screen reader's (entry 39).
        const preparing = (await screen.findByText('Тьютор готовит урок…')).closest('[role="status"]');
        expect(preparing?.querySelectorAll('.waiting-bone')).toHaveLength(5);
        expect(screen.getByRole('heading', { level: 1, name: course.name })).not.toBeNull();
        // The chat begins after the ask: nothing of it yet but the way to the whole conversation.
        expect(within(await showChat()).getByRole('link', { name: 'Весь разговор' })).not.toBeNull();
        route = withLesson;
        await s.entries(...opening.slice(2));
        await screen.findByRole('region', { name: 'IDE урока' });
        expect(screen.queryByText('Тьютор готовит урок…')).toBeNull();
    });

    it('says that no lesson is open once a call ended without one, and asks for one with «Продолжить урок»', async () => {
        const s = stream();
        const ask = vi.fn(async () => entry(11, 'lesson.asked', {}, 'learner'));
        renderLesson({ watch: s.watch, readRoute: async () => withNone, ask });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before);
        await s.give({ kind: 'call', call: 0 });
        const closed = await screen.findByRole('region', { name: 'Урок не открыт' });
        expect(within(closed).getByRole('heading', { level: 2, name: 'Урок не открыт' })).not.toBeNull();
        expect(within(closed).getByText('Тьютор выберет следующий урок по маршруту.')).not.toBeNull();
        // Nothing was left out of the chat: no way to the whole conversation.
        expect(within(await showChat()).queryByRole('link', { name: 'Весь разговор' })).toBeNull();
        expect(document.querySelector('.lesson-tasks')?.textContent).toBe('Урок не открыт.');
        expect(menu('Урок').getAttribute('aria-disabled')).toBe('true');
        const button = within(closed).getByRole('button', { name: 'Продолжить урок' });
        expect(getComputedStyle(button).backgroundColor).toBe('rgb(242, 184, 102)');
        expect(button.getBoundingClientRect().height).toBe(48);
        button.click();
        await vi.waitFor(() => expect(ask).toHaveBeenCalledExactlyOnceWith(course.id));
        await s.entries(entry(11, 'lesson.asked', {}, 'learner'));
        expect(await screen.findByText('Тьютор готовит урок…')).not.toBeNull();
    });

    it('reads the route again when «Продолжить урок» is refused, and says why', async () => {
        const s = stream();
        const readRoute = vi.fn(async () => withNone);
        const ask = vi.fn(async (): Promise<Entry> => {
            throw new TutorBusy(409, 'the tutor is still answering');
        });
        renderLesson({ watch: s.watch, readRoute, ask });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before);
        await s.give({ kind: 'call', call: 0 });
        const closed = () => screen.getByRole('region', { name: 'Урок не открыт' });
        await screen.findByRole('region', { name: 'Урок не открыт' });
        const read = readRoute.mock.calls.length;
        within(closed()).getByRole('button', { name: 'Продолжить урок' }).click();
        // While the ask is on its way the screen says that the tutor prepares the lesson.
        const said = await screen.findByRole('alert');
        expect(closed().contains(said)).toBe(true);
        expect(said.textContent).toBe('Тьютор ещё отвечает: нажмите, когда он закончит.');
        expect(getComputedStyle(said).color).toBe('rgb(255, 155, 143)');
        await vi.waitFor(() => expect(readRoute).toHaveBeenCalledTimes(read + 1));
        ask.mockRejectedValueOnce(new Error('the server answered 502'));
        within(closed()).getByRole('button', { name: 'Продолжить урок' }).click();
        await vi.waitFor(() =>
            expect(within(closed()).getByRole('alert').textContent).toBe(
                'Не удалось попросить урок. Попробуйте ещё раз.',
            ),
        );
    });

    it('says that a course is not there, or cannot be opened', async () => {
        renderLesson({
            read: async () => {
                throw new CourseNotFound('there is no such course');
            },
        });
        expect(await screen.findByText('Курс не найден.')).not.toBeNull();
        cleanup();
        renderLesson({
            read: async () => {
                throw new Error('the server answered 502');
            },
        });
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть курс. Обновите страницу.');
    });

    it('draws the scroll bars of its areas as VS Code does: no arrows, no track, a grey thumb half seen', () => {
        // The browser of the tests hides its scroll bars: the rules are what is checked.
        for (const rule of [
            '.lesson ::-webkit-scrollbar {\n    width: 14px;',
            '.lesson ::-webkit-scrollbar-button {\n    display: none;',
            '.lesson ::-webkit-scrollbar-track,\n.lesson ::-webkit-scrollbar-corner {\n    background: transparent;',
            '.lesson ::-webkit-scrollbar-thumb {\n    background: var(--scroll-thumb);',
        ]) {
            expect(css).toContain(rule);
        }
        // The thumb's grey is the IDE's in each theme: Dark Modern's, and Light Modern's.
        const thumb = () => getComputedStyle(document.documentElement).getPropertyValue('--scroll-thumb').trim();
        expect(thumb()).toBe('rgba(121, 121, 121, 0.4)');
        document.documentElement.dataset.theme = 'light';
        expect(thumb()).toBe('rgba(100, 100, 100, 0.4)');
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        for (const sheet of [css, tokensCss]) {
            expect(sheet).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
        }
    });
});

describe('Lesson, after the review', () => {
    it('says that the tutor prepares the lesson from the press on, before the stream gives the ask', async () => {
        const s = stream();
        let answered: (entry: Entry) => void = () => {};
        const ask = vi.fn(() => new Promise<Entry>((resolve) => (answered = resolve)));
        renderLesson({ watch: s.watch, readRoute: async () => withNone, ask });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before);
        await s.give({ kind: 'call', call: 0 });
        (await screen.findByRole('button', { name: 'Продолжить урок' })).click();
        expect(await screen.findByText('Тьютор готовит урок…')).not.toBeNull();
        await act(async () => answered(entry(5, 'lesson.asked', {}, 'learner')));
        // Answered, but the stream has not given the ask yet: still preparing.
        expect(screen.getByText('Тьютор готовит урок…')).not.toBeNull();
        await s.entries(entry(5, 'lesson.asked', {}, 'learner'), entry(6, 'call.started', { cause: 5 }));
        expect(screen.getByText('Тьютор готовит урок…')).not.toBeNull();
        await s.entries(entry(7, 'call.ended', { call: 6, outcome: 'failed' }));
        expect(await screen.findByRole('region', { name: 'Урок не открыт' })).not.toBeNull();
    });

    it('does not say that a lesson is prepared while the tutor answers a message, nor once the stream is closed', async () => {
        const s = stream();
        renderLesson({ watch: s.watch, readRoute: async () => withNone });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before);
        await s.give({ kind: 'call', call: 0 });
        await screen.findByRole('region', { name: 'Урок не открыт' });
        await s.entries(
            entry(5, 'message.sent', { text: 'Вопрос' }, 'learner'),
            entry(6, 'call.started', { cause: 5 }),
        );
        expect(screen.queryByText('Тьютор готовит урок…')).toBeNull();
        await s.entries(entry(7, 'lesson.asked', {}, 'learner'));
        expect(screen.getByText('Тьютор готовит урок…')).not.toBeNull();
        await s.give({ kind: 'closed' });
        expect(screen.queryByText('Тьютор готовит урок…')).toBeNull();
    });

    it('confirms the finish the tutor proposes in the chat beside the lesson, by the screen’s own', async () => {
        const finish = vi.fn<Confirm>(async () => entry(14, 'finish.confirmed', { tool: 12 }, 'learner'));
        const s = await opened({
            finish,
            readRoute: async () => ({ ...withLesson, proposals: [{ tool: 12, nodes }] }),
        });
        await s.entries(
            entry(
                12,
                'call.tool',
                { call: 0, name: 'propose_finish', input: { summary: 'Цель достигнута.' } },
                'model',
            ),
            entry(13, 'call.result', { call: 0, tool: 12, text: 'shown', failed: false }),
        );
        const card = await within(await showChat()).findByRole('region', { name: 'Финиш курса' });
        await userEvent.click(within(card).getByRole('button', { name: 'Подтвердить финиш' }));
        expect(finish).toHaveBeenCalledWith(course.id, 12);
    });

    it('keeps what is typed in the chat when the panel hides it, or the tasks take its place, and shows it again', async () => {
        await opened();
        const aside = await showChat();
        await userEvent.fill(within(aside).getByRole('textbox', { name: 'Сообщение тьютору' }), 'Черновик вопроса');
        menu('Скрыть панель').click();
        await vi.waitFor(() => expect(panel()).toBeNull());
        menu('Показать панель').click();
        await vi.waitFor(() => expect(chat()).not.toBeNull());
        menu('Задачи').click();
        await vi.waitFor(() => expect(chat()).toBeNull());
        await showChat();
        expect((screen.getByRole('textbox', { name: 'Сообщение тьютору' }) as HTMLInputElement).value).toBe(
            'Черновик вопроса',
        );
    });
});

describe('Lesson, the panel’s width', () => {
    const separator = () => screen.getByRole('separator', { name: 'Ширина панели' });
    const width = () => (panel() as HTMLElement).getBoundingClientRect().width;
    // The row of the lesson, which has no rail: the window's whole width.
    const row = 1440;
    const pointer = (type: string, x: number) =>
        act(() => {
            separator().dispatchEvent(
                new PointerEvent(type, {
                    bubbles: true,
                    clientX: x,
                    button: 0,
                    buttons: 1,
                    pointerId: 1,
                    isPrimary: true,
                }),
            );
        });

    it('stands between the main area and the panel, unseen at rest, the mockup’s width its own', async () => {
        await opened();
        const line = separator();
        expect(line.getAttribute('aria-orientation')).toBe('vertical');
        expect(line.tabIndex).toBe(0);
        expect(width()).toBe(PANEL);
        expect(line.getAttribute('aria-valuenow')).toBe('421');
        expect([line.getAttribute('aria-valuemin'), line.getAttribute('aria-valuemax')]).toEqual([
            String(CHAT_MIN),
            String(row - IDE_MIN),
        ]);
        expect(line.getBoundingClientRect().width).toBe(0);
        expect(getComputedStyle(line, '::after').backgroundColor).toBe('rgba(0, 0, 0, 0)');
        expect(getComputedStyle(line, '::before').cursor).toBe('col-resize');
        // With the panel hidden there is nothing to set.
        menu('Скрыть панель').click();
        await vi.waitFor(() => expect(screen.queryByRole('separator')).toBeNull());
    });

    it('widens and narrows the panel as it is dragged, within its bounds, the IDE’s frame taking no pointer meanwhile', async () => {
        const store = memory();
        const s = await opened({ store });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        const frame = screen.getByTitle('IDE урока');
        const right = 1440;
        await pointer('pointerdown', right - 421);
        expect(getComputedStyle(frame).pointerEvents).toBe('none');
        expect(getComputedStyle(separator(), '::after').backgroundColor).toBe('rgb(242, 184, 102)');
        await pointer('pointermove', right - 600);
        expect(width()).toBe(600);
        expect(separator().getAttribute('aria-valuenow')).toBe('600');
        // Nothing kept until the pointer lets go.
        expect(store.items.has(KEY)).toBe(false);
        await pointer('pointermove', 100);
        expect(width()).toBe(row - IDE_MIN);
        await pointer('pointermove', right - 10);
        expect(width()).toBe(CHAT_MIN);
        await pointer('pointerup', right - 10);
        expect(store.items.get(KEY)).toBe(String(CHAT_MIN));
        expect(getComputedStyle(frame).pointerEvents).toBe('auto');
        // A move with no press moves nothing.
        await pointer('pointermove', right - 700);
        expect(width()).toBe(CHAT_MIN);
    });

    it('moves by the arrows, goes to its bounds by Home and End, and back to the mockup’s width by a double click', async () => {
        const store = memory();
        await opened({ store });
        const line = separator();
        line.focus();
        await userEvent.keyboard('{ArrowLeft}');
        expect(width()).toBe(421 + STEP);
        await userEvent.keyboard('{ArrowRight}{ArrowRight}');
        expect(width()).toBe(421 - STEP);
        expect(getComputedStyle(line, '::after').backgroundColor).toBe('rgb(242, 184, 102)');
        await userEvent.keyboard('{End}');
        expect(width()).toBe(row - IDE_MIN);
        expect(store.items.get(KEY)).toBe(String(row - IDE_MIN));
        await userEvent.keyboard('{Home}');
        expect(width()).toBe(CHAT_MIN);
        // The separator has no width of its own: the double click is the browser's, at its border.
        act(() => {
            line.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
        });
        expect(width()).toBe(PANEL);
        expect(store.items.has(KEY)).toBe(false);
    });

    it('takes the width kept, holds it to the window as it changes, and works with no storage', async () => {
        await opened({ store: memory(new Map([[KEY, '700']])) });
        expect(width()).toBe(700);
        await page.viewport(1000, 900);
        await vi.waitFor(() => expect(width()).toBe(1000 - IDE_MIN));
        await page.viewport(1440, 900);
        await vi.waitFor(() => expect(width()).toBe(700));
        cleanup();
        const refusing: Store = {
            getItem: () => {
                throw new Error('SecurityError');
            },
            setItem: () => {
                throw new Error('SecurityError');
            },
            removeItem: () => {
                throw new Error('SecurityError');
            },
        };
        await opened({ store: refusing });
        expect(width()).toBe(PANEL);
        separator().focus();
        await userEvent.keyboard('{ArrowLeft}');
        expect(width()).toBe(421 + STEP);
        cleanup();
        await opened({ store: null });
        expect(width()).toBe(PANEL);
    });

    it('keeps the width in the browser’s own storage by default', async () => {
        try {
            window.localStorage.removeItem(KEY);
        } catch {
            // No storage: the test has nothing to clear.
        }
        const s = stream();
        render(
            <Frame screen={{ kind: 'lesson', id: course.id }}>
                <Lesson id={course.id} read={async () => course} watch={s.watch} readRoute={async () => withLesson} />
            </Frame>,
        );
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before, ...opening, entry(10, 'call.ended', { call: 6, outcome: 'answered' }));
        separator().focus();
        await userEvent.keyboard('{End}');
        expect(window.localStorage.getItem(KEY)).toBe(String(row - IDE_MIN));
        window.localStorage.removeItem(KEY);
    });
});

describe('Lesson in the browser, the paths of the lesson’s files', () => {
    /** The lesson whose texts name its files: `counter.go` and `task.md` are, `counter` is a package. */
    const named: Route = {
        ...withLesson,
        lesson: {
            ...lesson,
            theory: 'Код урока лежит в `memory-race/counter.go`, тесты запускает `go test -race`.',
            task: 'Исправьте гонку в `counter.go` пакета `counter` и ответьте в `task.md`.',
        },
    };
    const files = ['memory-race/counter.go', 'memory-race/counter_test.go', 'memory-race/task.md'];
    /** The link of the path in the element, by the code's text. */
    const link = (within_: HTMLElement, text: string) => within(within_).getByRole('button', { name: text });
    const tasks = () => screen.getByRole('tabpanel', { name: 'Задачи' });

    it('makes the code that names a file of the lesson a link, dotted at rest, in the lesson, its tasks and the chat', async () => {
        const readPaths = vi.fn(async () => files);
        const s = await opened({ readRoute: async () => named, readPaths });
        await s.entries(
            entry(11, 'message.sent', { text: 'Где ответ?' }, 'learner'),
            entry(12, 'call.started', { cause: 11, provider: 'openai' }),
            entry(13, 'call.message', { call: 12, text: 'Ответ пишите в `task.md`, а не в `counter`.' }, 'model'),
            entry(14, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        await vi.waitFor(() => expect(link(tasks(), 'counter.go')).not.toBeNull());
        expect(link(tasks(), 'task.md').getAttribute('title')).toBe('Показать в IDE');
        // A package and a command are code, not links.
        expect(within(tasks()).queryByRole('button', { name: 'counter' })).toBeNull();
        expect(within(tasks()).getByText('counter').tagName).toBe('CODE');
        const code = within(link(tasks(), 'counter.go')).getByText('counter.go');
        const style = getComputedStyle(code);
        expect([style.textDecorationLine, style.textDecorationStyle, style.textUnderlineOffset]).toEqual([
            'underline',
            'dotted',
            '4px',
        ]);
        expect(style.textDecorationColor).toBe('rgb(163, 171, 182)');

        const talk = await showChat();
        expect(link(talk, 'task.md')).not.toBeNull();
        expect(within(talk).queryByRole('button', { name: 'counter' })).toBeNull();

        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        expect(link(area, 'memory-race/counter.go')).not.toBeNull();
        expect(within(area).queryByRole('button', { name: 'go test -race' })).toBeNull();
    });

    it('has no IDE in a course whose goal names no kit: no area, no item of the menu, no link to a file', async () => {
        const start = vi.fn(async (): Promise<Started> => ({ status: 409, state: { state: 'no-kit' } }));
        const s = await opened({ start, readRoute: async () => named, readPaths: async () => files });
        await s.give({ kind: 'ide', ide: { state: 'no-kit' } });
        await screen.findByRole('region', { name: 'Урок' });
        expect(screen.queryByRole('region', { name: 'IDE урока' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'IDE' })).toBeNull();
        expect(within(screen.getByRole('region', { name: 'Урок' })).queryByRole('link')).toBeNull();
        expect(start).not.toHaveBeenCalled();
    });

    it('has the area of the IDE in a course of a kit with no web interface only while the learner has to act', async () => {
        const start = vi.fn(async (): Promise<Started> => ({ status: 202, state: { state: 'starting' } }));
        const s = await opened({ start });
        // The image to build: the area is there, with the card of the build.
        await s.give({ kind: 'ide', ide: { state: 'not-built', kit: 'abacus' } });
        menu('IDE').click();
        await vi.waitFor(() =>
            expect(within(ide()).getByRole('heading', { level: 2 }).textContent).toBe('Соберите среду курса'),
        );
        // Built, the tutor's commands start the container: no area, no item, and the page starts nothing.
        await s.give({ kind: 'ide', ide: { state: 'built', kit: 'abacus' } });
        await vi.waitFor(() => expect(screen.queryByRole('region', { name: 'IDE урока' })).toBeNull());
        expect(screen.queryByRole('button', { name: 'IDE' })).toBeNull();
        expect(await screen.findByRole('region', { name: 'Урок' })).not.toBeNull();
        await s.give({ kind: 'ide', ide: { state: 'running', kit: 'abacus' } });
        expect(screen.queryByRole('region', { name: 'IDE урока' })).toBeNull();
        expect(start).not.toHaveBeenCalled();
        // A fallen container is the learner's to start again: the area comes back.
        await s.give({ kind: 'ide', ide: { state: 'crashed', kit: 'abacus', exitCode: 1 } });
        await vi.waitFor(() => expect(menu('IDE')).not.toBeNull());
        menu('IDE').click();
        await vi.waitFor(() =>
            expect(within(ide()).getByRole('heading', { level: 2 }).textContent).toBe('Контейнер курса остановился'),
        );
    });

    it('shows the file in the IDE: the main area turns to it, and the environment is asked by the path of the workspace', async () => {
        const showIn = vi.fn(async () => 'ide');
        const s = await opened({ readRoute: async () => named, readPaths: async () => files, showIn });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        await vi.waitFor(() => expect(link(area, 'memory-race/counter.go')).not.toBeNull());
        link(area, 'memory-race/counter.go').click();
        await vi.waitFor(() => expect(screen.queryByRole('region', { name: 'Урок' })).toBeNull());
        expect(menu('IDE').getAttribute('aria-pressed')).toBe('true');
        expect(within(ide()).getByTitle('IDE урока')).not.toBeNull();
        expect(showIn).toHaveBeenCalledWith(course.id, 'memory-race/counter.go');
        // From the tasks, by its name in the lesson's folder: the panel stays as it is.
        link(tasks(), 'task.md').click();
        await vi.waitFor(() => expect(showIn).toHaveBeenLastCalledWith(course.id, 'memory-race/task.md'));
        expect(panel()).not.toBeNull();
    });

    it('waits for the IDE that does not run, saying which file opens, and shows the last one asked once it runs', async () => {
        let running = false;
        const showIn = vi.fn(async (): Promise<string> => {
            if (!running) {
                throw new NotShown({ state: 'starting', address: `/ide/${course.id}/` });
            }
            return 'ide';
        });
        const s = await opened({ readRoute: async () => named, readPaths: async () => files, showIn });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'starting', address: `/ide/${course.id}/` },
        });
        await vi.waitFor(() => expect(link(tasks(), 'counter.go')).not.toBeNull());
        link(tasks(), 'counter.go').click();
        await vi.waitFor(() => expect(within(ide()).getByText('counter.go')).not.toBeNull());
        expect(within(ide()).getByText(/^Откроется/)).not.toBeNull();
        link(tasks(), 'task.md').click();
        await vi.waitFor(() => expect(within(ide()).getByText('task.md')).not.toBeNull());
        expect(showIn).toHaveBeenCalledTimes(2);

        running = true;
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        await vi.waitFor(() => expect(showIn).toHaveBeenCalledTimes(3));
        expect(showIn).toHaveBeenLastCalledWith(course.id, 'memory-race/task.md');
        // Shown, it waits no more: a state that comes again shows nothing again.
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'starting', address: `/ide/${course.id}/` },
        });
        expect(screen.queryByText(/^Откроется/)).toBeNull();
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        expect(showIn).toHaveBeenCalledTimes(3);
    });

    it('lets go of a file that the environment failed to show otherwise', async () => {
        const showIn = vi.fn(async (): Promise<string> => {
            throw new Error('no window of the course’s IDE took the file');
        });
        const s = await opened({ readRoute: async () => named, readPaths: async () => files, showIn });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'starting', address: `/ide/${course.id}/` },
        });
        await vi.waitFor(() => expect(link(tasks(), 'counter.go')).not.toBeNull());
        link(tasks(), 'counter.go').click();
        await vi.waitFor(() => expect(showIn).toHaveBeenCalledTimes(1));
        expect(screen.queryByText(/^Откроется/)).toBeNull();
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        expect(showIn).toHaveBeenCalledTimes(1);
    });

    it('reads the paths again on each entry and when the window takes the focus back, and keeps them when a read fails', async () => {
        let paths = ['memory-race/counter.go'];
        const readPaths = vi.fn(async () => paths);
        const s = await opened({ readRoute: async () => named, readPaths });
        await vi.waitFor(() => expect(link(tasks(), 'counter.go')).not.toBeNull());
        expect(within(tasks()).queryByRole('button', { name: 'task.md' })).toBeNull();

        paths = files;
        const calls = readPaths.mock.calls.length;
        window.dispatchEvent(new Event('focus'));
        await vi.waitFor(() => expect(link(tasks(), 'task.md')).not.toBeNull());
        expect(readPaths.mock.calls.length).toBe(calls + 1);

        readPaths.mockImplementation(async () => {
            throw new Error('the server is gone');
        });
        await s.entries(entry(11, 'message.sent', { text: 'Готово' }, 'learner'));
        await vi.waitFor(() => expect(readPaths.mock.calls.length).toBe(calls + 2));
        expect(link(tasks(), 'task.md')).not.toBeNull();
    });

    it('reads no paths while no lesson is open', async () => {
        const readPaths = vi.fn(async () => files);
        await opened({ readRoute: async () => withNone, readPaths });
        await screen.findByRole('region', { name: 'Урок не открыт' });
        expect(readPaths).not.toHaveBeenCalled();
    });
});

describe('Lesson of a course on a kit of the learner’s own', () => {
    const runs: IDEState = {
        state: 'running',
        kit: 'own-haskell',
        interface: 'code-server',
        address: `/ide/${course.id}/`,
    };
    const waits: IDEState = { state: 'no-kit', kit: 'own-haskell', why: 'unconfirmed' };
    const returns = () => act(async () => void window.dispatchEvent(new Event('focus')));
    const title = () => within(ide()).getByRole('heading', { level: 2 }).textContent;

    it('keeps the IDE’s area for a kit gradus may not use, and goes on once the stream says it is confirmed', async () => {
        const start = vi.fn(async (): Promise<Started> => ({ status: 202, state: { ...runs, state: 'starting' } }));
        const s = await opened({ start });
        await s.give({ kind: 'ide', ide: waits });
        expect(title()).toBe('Набор курса ждёт подтверждения');
        expect(menu('IDE').getAttribute('aria-pressed')).toBe('true');
        expect(start).not.toHaveBeenCalled();
        await s.give({ kind: 'ide', ide: { state: 'building', kit: 'own-haskell' } });
        expect(title()).toBe('Среда собирается');
        await s.give({ kind: 'ide', ide: { state: 'built', kit: 'own-haskell', interface: 'code-server' } });
        await vi.waitFor(() => expect(start).toHaveBeenCalledExactlyOnceWith(course.id));
        await s.give({ kind: 'ide', ide: runs });
        expect(within(ide()).getByTitle('IDE урока')).not.toBeNull();
    });

    it('asks for the kit when the learner is back, says what changed over the IDE, and no longer once it is mended', async () => {
        const readIDE = vi.fn(async (): Promise<IDEState> => ({ ...runs, why: 'unconfirmed' }));
        const s = await opened({ readIDE });
        await s.give({ kind: 'ide', ide: runs });
        const frame = within(ide()).getByTitle('IDE урока');
        expect(readIDE).not.toHaveBeenCalled();
        await returns();
        await vi.waitFor(() =>
            expect(within(ide()).getByRole('status').textContent).toMatch(/^Набор курса ждёт подтверждения/),
        );
        expect(readIDE).toHaveBeenCalledExactlyOnceWith(course.id);
        // The container has ended meanwhile, and the folder is gone.
        readIDE.mockResolvedValueOnce({ ...waits, why: 'gone' });
        await returns();
        await vi.waitFor(() => expect(title()).toBe('Набора курса больше нет'));
        // Not answered: what is shown stays.
        readIDE.mockRejectedValueOnce(new Error('the server is gone'));
        await returns();
        await vi.waitFor(() => expect(readIDE).toHaveBeenCalledTimes(3));
        expect(title()).toBe('Набора курса больше нет');
        // The files as they were confirmed: the IDE again, though the stream has said nothing.
        readIDE.mockResolvedValueOnce(runs);
        await returns();
        await vi.waitFor(() => expect(within(ide()).getByTitle('IDE урока')).not.toBeNull());
        expect(within(ide()).getByRole('status').textContent).toBe('');
        expect(frame.isConnected).toBe(false);
    });

    it('leaves to the stream what it says while the page asks, and every state that is not of the kit', async () => {
        const answers: ((state: IDEState) => void)[] = [];
        const readIDE = vi.fn(() => new Promise<IDEState>((resolve) => answers.push(resolve)));
        const s = await opened({ readIDE });
        await s.give({ kind: 'ide', ide: waits });
        await returns();
        await vi.waitFor(() => expect(answers).toHaveLength(1));
        // Confirmed while the page asked: the answer is older.
        await s.give({ kind: 'ide', ide: { state: 'building', kit: 'own-haskell' } });
        await act(async () => answers[0]?.(waits));
        expect(title()).toBe('Среда собирается');
        await returns();
        await vi.waitFor(() => expect(answers).toHaveLength(2));
        await act(async () => answers[1]?.({ state: 'no-docker', kit: 'own-haskell' }));
        expect(title()).toBe('Среда собирается');
    });

    it('asks nothing when the learner is back to a course on a kit of the binary, or on none', async () => {
        const readIDE = vi.fn(async (): Promise<IDEState> => ({ state: 'later' }));
        const readPaths = vi.fn(async () => []);
        const s = await opened({ readIDE, readPaths });
        for (const state of [{ ...runs, kit: 'go' }, { state: 'no-kit' }]) {
            await s.give({ kind: 'ide', ide: state });
            const reads = readPaths.mock.calls.length;
            await returns();
            await vi.waitFor(() => expect(readPaths.mock.calls.length).toBeGreaterThan(reads));
            await new Promise((resolve) => setTimeout(resolve, 100));
        }
        expect(readIDE).not.toHaveBeenCalled();
    });

    const broken: IDEState = {
        state: 'failed',
        kit: 'own-haskell',
        interface: 'code-server',
        version: 'aa',
        startedAt: '2026-12-22T12:00:00Z',
        output: ['no such file'],
        exitCode: 1,
        previous: { hash: 'bb', standing: 'ready' },
    };
    const failure = { kit: 'own-haskell', hash: 'aa', stage: 'build', at: broken.startedAt };
    const action = (name: string) => within(ide()).getByRole('button', { name });

    it('gives the failure of its build, the panel opened on the chat, its field closed until the entry comes', async () => {
        let answer: (entry: Entry) => void = () => {};
        const give = vi.fn<GiveFailure>(() => new Promise((resolve) => (answer = resolve)));
        const s = await opened({ give });
        await s.give({ kind: 'ide', ide: broken });
        menu('Скрыть панель').click();
        await vi.waitFor(() => expect(panel()).toBeNull());
        await userEvent.click(action('Отдать тьютору'));
        expect(give).toHaveBeenCalledExactlyOnceWith(course.id, failure);
        const field = () => screen.getByLabelText('Сообщение тьютору');
        expect(field().getAttribute('aria-disabled')).toBe('true');
        expect(chat()).toBeNull();
        const given = entry(11, 'kit.failed', failure, 'learner');
        await act(async () => answer(given));
        await vi.waitFor(() => expect(chat()).not.toBeNull());
        expect(field().getAttribute('aria-disabled')).toBe('true');
        await s.entries(given);
        expect(within(ide()).getByText(/^Эта ошибка у тьютора\./)).not.toBeNull();
        expect(within(ide()).queryByRole('button', { name: 'Отдать тьютору' })).toBeNull();
        await s.entries(
            entry(12, 'call.started', { cause: 11 }),
            entry(13, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        expect(field().getAttribute('aria-disabled')).toBe('false');
    });

    it('opens the field once the entry has come, though the server has not answered', async () => {
        const s = await opened({ give: vi.fn<GiveFailure>(() => new Promise(() => {})) });
        await s.give({ kind: 'ide', ide: broken });
        await userEvent.click(action('Отдать тьютору'));
        await s.entries(
            entry(11, 'kit.failed', failure, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            entry(13, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        expect(screen.getByLabelText('Сообщение тьютору').getAttribute('aria-disabled')).toBe('false');
    });

    it('says that the failure was not given, and leaves the panel as it was', async () => {
        const give = vi.fn<GiveFailure>().mockRejectedValueOnce(new TutorBusy(409, 'busy'));
        const s = await opened({ give });
        await s.give({ kind: 'ide', ide: broken });
        await userEvent.click(action('Отдать тьютору'));
        expect((await within(ide()).findByRole('alert')).textContent).toBe('Сейчас не отдать: тьютор ещё отвечает.');
        expect(chat()).toBeNull();
        expect(screen.getByLabelText('Сообщение тьютору').getAttribute('aria-disabled')).toBe('false');
        // The tutor answers another turn, of the chat: nothing is given meanwhile.
        await s.entries(entry(11, 'message.sent', { text: 'Да' }, 'learner'));
        expect(action('Отдать тьютору').getAttribute('aria-disabled')).toBe('true');
    });

    it('asks for the state itself where the earlier version is not put back, until the stream speaks again', async () => {
        const { previous: _, ...alone } = broken;
        const readIDE = vi.fn(async (): Promise<IDEState> => ({ ...alone, output: ['another'] }));
        const putBack = vi.fn<PutBackKit>(() => Promise.reject(new ServerError(409, 'no version', 'none')));
        const s = await opened({ readIDE, putBack });
        await s.give({ kind: 'ide', ide: broken });
        await userEvent.click(action('Вернуть прежнюю версию'));
        await userEvent.click(action('Вернуть'));
        expect(putBack).toHaveBeenCalledExactlyOnceWith('own-haskell', 'bb', 'aa');
        await vi.waitFor(() => expect(within(ide()).getByText('another')).not.toBeNull());
        expect(within(ide()).queryByRole('button', { name: 'Вернуть прежнюю версию' })).toBeNull();
        await s.give({ kind: 'ide', ide: runs });
        expect(within(ide()).getByTitle('IDE урока')).not.toBeNull();
    });

    it('asks for the kit where its start or its build is refused for it', async () => {
        const readIDE = vi.fn(async (): Promise<IDEState> => waits);
        const start = vi.fn(async (): Promise<Started> => ({ status: 409, state: waits }));
        const s = await opened({ readIDE, start });
        await s.give({ kind: 'ide', ide: { state: 'built', kit: 'own-haskell', interface: 'code-server' } });
        await vi.waitFor(() => expect(title()).toBe('Набор курса ждёт подтверждения'));
        // The refusal says it all: nothing more is asked, and the next return starts the container of a
        // kit that may be used again.
        expect(readIDE).not.toHaveBeenCalled();
        readIDE.mockResolvedValueOnce({ state: 'built', kit: 'own-haskell', interface: 'code-server' });
        start.mockResolvedValueOnce({ status: 202, state: { ...runs, state: 'starting' } });
        await returns();
        await vi.waitFor(() => expect(start).toHaveBeenCalledTimes(2));
        expect(title()).toBe('IDE запускается');
        cleanup();

        for (const refused of [new ServerError(409, 'not confirmed', 'unconfirmed'), new KitNotFound('no kit')]) {
            const build = vi.fn(async (): Promise<Started> => {
                throw refused;
            });
            const again = await opened({ readIDE, build });
            await again.give({ kind: 'ide', ide: { state: 'not-built', kit: 'own-haskell' } });
            within(ide()).getByRole('button', { name: 'Собрать среду' }).click();
            await vi.waitFor(() => expect(title()).toBe('Набор курса ждёт подтверждения'));
            expect(build).toHaveBeenCalledExactlyOnceWith('own-haskell');
            expect(within(ide()).queryByRole('alert')).toBeNull();
            cleanup();
        }
    });
});

describe('Lesson in the browser, the answers to the shows of the lesson’s files', () => {
    const named: Route = {
        ...withLesson,
        lesson: { ...lesson, task: 'Исправьте `counter.go` и ответьте в `task.md`.' },
    };
    const files = ['memory-race/counter.go', 'memory-race/task.md'];
    const tasks = () => screen.getByRole('tabpanel', { name: 'Задачи' });

    it('waits for the last file asked though the answer to an earlier one comes after it', async () => {
        const answers: Array<{ path: string; refuse: () => void }> = [];
        const showIn = vi.fn(
            (_: string, path: string) =>
                new Promise<string>((_resolve, reject) => {
                    answers.push({ path, refuse: () => reject(new NotShown({ state: 'starting' })) });
                }),
        );
        const s = await opened({ readRoute: async () => named, readPaths: async () => files, showIn });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'starting', address: `/ide/${course.id}/` },
        });
        await vi.waitFor(() => expect(within(tasks()).getByRole('button', { name: 'task.md' })).not.toBeNull());
        within(tasks()).getByRole('button', { name: 'counter.go' }).click();
        within(tasks()).getByRole('button', { name: 'task.md' }).click();
        await vi.waitFor(() => expect(answers).toHaveLength(2));
        await act(async () => answers[1]?.refuse());
        await act(async () => answers[0]?.refuse());
        await vi.waitFor(() => expect(screen.getByText(/^Откроется/).textContent).toBe('Откроется task.md'));
    });

    it('forgets the paths and the file waiting of a lesson that is closed', async () => {
        let route = named;
        const showIn = vi.fn(async (): Promise<string> => {
            throw new NotShown({ state: 'starting' });
        });
        const s = await opened({ readRoute: async () => route, readPaths: async () => files, showIn });
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'starting', address: `/ide/${course.id}/` },
        });
        await vi.waitFor(() => expect(within(tasks()).getByRole('button', { name: 'counter.go' })).not.toBeNull());
        within(tasks()).getByRole('button', { name: 'counter.go' }).click();
        await vi.waitFor(() => expect(screen.getByText(/^Откроется/)).not.toBeNull());

        // The lesson is skipped: the route reads it closed, and the chat's code is code again.
        route = withNone;
        await s.entries(
            entry(11, 'lesson.skipped', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11, provider: 'openai' }),
            entry(13, 'call.message', { call: 12, text: 'Хорошо, `counter.go` оставим.' }, 'model'),
            entry(14, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        await screen.findByRole('region', { name: 'Урок не открыт' });
        const talk = await showChat();
        await vi.waitFor(() => expect(within(talk).getByText('counter.go').tagName).toBe('CODE'));
        expect(within(talk).queryByRole('button', { name: 'counter.go' })).toBeNull();
        await s.give({
            kind: 'ide',
            ide: { interface: 'code-server', state: 'running', address: `/ide/${course.id}/` },
        });
        expect(showIn).toHaveBeenCalledTimes(1);
    });
});

describe('Lesson in the browser, the lesson’s page', () => {
    /** The route with the lesson open and its pages. */
    const withPages = (...pages: { seq: number; title: string }[]): Route => ({
        ...withLesson,
        lesson: { ...lesson, pages },
    });
    // The page's area, hidden or not: a hidden one is not among the roles of the screen.
    const pageArea = () => document.querySelector<HTMLElement>('section.lesson-page');
    const frame = () => pageArea()?.querySelector('iframe') ?? null;
    /** A call of show_page in the call `call`, numbered seq, with the result that names the lesson's folder. */
    const shownPage = (call: number, seq: number, title: string): Entry[] => [
        entry(seq, 'call.tool', { call, name: 'show_page', input: { title, html: '<p>шаг</p>' } }, 'model'),
        entry(seq + 1, 'call.result', {
            call,
            tool: seq,
            text: `The page is shown in the lesson in the folder "memory-race": the learner opens «${title}».`,
            failed: false,
        }),
    ];

    it('leaves the page’s icon out of the menu while the lesson has none, and adds it as one comes', async () => {
        let route = withLesson;
        const s = await opened({ readRoute: async () => route });
        await vi.waitFor(() => expect(menu('IDE').getAttribute('aria-pressed')).toBe('true'));
        const group = () =>
            within(screen.getByRole('navigation', { name: 'Области урока' }))
                .getAllByRole('button')
                .map((button) => button.getAttribute('aria-label'))
                .slice(0, 3);
        expect(group()).toEqual(['Урок', 'IDE', 'Задачи']);
        expect(screen.queryByRole('button', { name: 'Страница' })).toBeNull();
        expect(pageArea()).toBeNull();
        // The tutor shows a page; the route, read again as the call ends, lists it.
        route = withPages({ seq: 34, title: 'Канал' });
        await s.entries(
            entry(31, 'course.message', { text: 'Покажите канал' }, 'learner'),
            entry(32, 'call.started', { cause: 31, provider: 'openai' }),
            ...shownPage(32, 34, 'Канал'),
            entry(36, 'call.ended', { call: 32, outcome: 'answered' }),
        );
        await screen.findByRole('button', { name: 'Страница' });
        expect(group()).toEqual(['Урок', 'Страница', 'IDE']);
        expect(menu('Страница').getAttribute('aria-disabled')).toBe('false');
        // A page that comes does not take the area from the IDE the learner works in.
        expect(menu('IDE').getAttribute('aria-pressed')).toBe('true');
    });

    it('shows the page in a frame of gradus’s sandbox, edge to edge under its title', async () => {
        await opened({ readRoute: async () => withPages({ seq: 30, title: 'Две горутины и счётчик' }) });
        await screen.findByRole('button', { name: 'Страница' });
        // It does not take the main area from the IDE, which the screen opens on.
        expect(pageArea()?.hidden).toBe(true);
        menu('Страница').click();
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(false));
        expect(menu('Страница').getAttribute('aria-pressed')).toBe('true');
        expect(screen.queryByRole('region', { name: 'IDE урока' })).toBeNull();
        const area = pageArea() as HTMLElement;
        expect(within(area).getByRole('heading', { level: 2 }).textContent).toBe('Две горутины и счётчик');
        // One page: no choice.
        expect(within(area).queryByRole('group')).toBeNull();
        const iframe = frame() as HTMLIFrameElement;
        expect(iframe.getAttribute('src')).toBe(`/pages/${course.id}/30`);
        expect(iframe.getAttribute('sandbox')).toBe('allow-scripts');
        expect(iframe.getAttribute('referrerpolicy')).toBe('no-referrer');
        expect(iframe.title).toBe('Две горутины и счётчик');
        // The frame takes the area under the line of its title, edge to edge.
        const main = area.getBoundingClientRect();
        const box = iframe.getBoundingClientRect();
        expect([box.left, box.right, box.bottom]).toEqual([main.left, main.right, main.bottom]);
        expect(getComputedStyle(iframe).borderTopWidth).toBe('0px');
        // The IDE and the lesson's text are a click away, and the page stays in its place meanwhile.
        menu('IDE').click();
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(true));
        expect(frame()).not.toBeNull();
    });

    it('chooses a page by its title, the one made last at first', async () => {
        await opened({
            readRoute: async () => withPages({ seq: 40, title: 'Канал' }, { seq: 30, title: 'Две горутины' }),
            page: null,
        });
        await screen.findByRole('button', { name: 'Страница' });
        menu('Страница').click();
        const choice = await screen.findByRole('group', { name: 'Страницы урока' });
        const chips = within(choice).getAllByRole('button');
        expect(chips.map((chip) => [chip.textContent, chip.getAttribute('aria-pressed')])).toEqual([
            ['Канал', 'true'],
            ['Две горутины', 'false'],
        ]);
        expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/40`);
        chips[1]?.click();
        await vi.waitFor(() => expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/30`));
        expect(within(choice).getByRole('button', { name: 'Две горутины' }).getAttribute('aria-pressed')).toBe('true');
    });

    it('chooses a page that comes, and leaves the learner in the area they look at', async () => {
        let route = withPages({ seq: 30, title: 'Две горутины' });
        const s = await opened({ readRoute: async () => route });
        await screen.findByRole('button', { name: 'Страница' });
        menu('Страница').click();
        await vi.waitFor(() => expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/30`));
        menu('IDE').click();
        // The tutor makes another page in a call of its own; the route is read again as it ends.
        route = withPages({ seq: 30, title: 'Две горутины' }, { seq: 34, title: 'Канал' });
        await s.entries(
            entry(31, 'course.message', { text: 'Покажите канал' }, 'learner'),
            entry(32, 'call.started', { cause: 31, provider: 'openai' }),
            ...shownPage(32, 34, 'Канал').map((each) => each),
            entry(36, 'call.ended', { call: 32, outcome: 'answered' }),
        );
        await vi.waitFor(() => expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/34`));
        expect(menu('IDE').getAttribute('aria-pressed')).toBe('true');
        expect(pageArea()?.hidden).toBe(true);
    });

    it('opens the page its card in the chat names, before the route is read again', async () => {
        const s = await opened();
        await s.entries(
            entry(31, 'course.message', { text: 'Покажите, как теряется инкремент' }, 'learner'),
            entry(32, 'call.started', { cause: 31, provider: 'openai' }),
            entry(33, 'call.message', { call: 32, text: 'Покажу по шагам.' }, 'model'),
            ...shownPage(32, 34, 'Две горутины и счётчик'),
        );
        const column = await showChat();
        const card = await within(column).findByRole('region', { name: 'Страница урока' });
        expect(within(card).getByRole('heading', { level: 2 }).textContent).toBe('Две горутины и счётчик');
        within(card).getByRole('button', { name: 'Открыть' }).click();
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(false));
        expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/34`);
        expect(menu('Страница').getAttribute('aria-pressed')).toBe('true');
    });

    it('opens, from the card of a page sent again since, the page that took its place', async () => {
        // The route lists the page sent again, 36, and not the first, 34, whose place it took.
        let route = withLesson;
        const s = await opened({ readRoute: async () => route });
        route = withPages({ seq: 36, title: 'Канал' }, { seq: 40, title: 'Другая' });
        await s.entries(
            entry(31, 'course.message', { text: 'Покажите канал' }, 'learner'),
            entry(32, 'call.started', { cause: 31, provider: 'openai' }),
            ...shownPage(32, 34, 'Канал'),
            ...shownPage(32, 36, 'Канал'),
            ...shownPage(32, 40, 'Другая'),
            entry(42, 'call.ended', { call: 32, outcome: 'answered' }),
        );
        await s.give({ kind: 'call', call: 0 });
        await screen.findByRole('button', { name: 'Страница' });
        const column = await showChat();
        const cards = await within(column).findAllByRole('region', { name: 'Страница урока' });
        within(cards[0] as HTMLElement)
            .getByRole('button', { name: 'Открыть' })
            .click();
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(false));
        expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/36`);
        expect(
            within(pageArea() as HTMLElement)
                .getByRole('button', { name: 'Канал' })
                .getAttribute('aria-pressed'),
        ).toBe('true');
    });

    it('keeps the place the lesson is scrolled to while the page is shown, and shows it again', async () => {
        const theory = Array.from({ length: 40 }, (_, i) => `Абзац ${i + 1} теории.`).join('\n\n');
        await opened({
            readRoute: async () => ({ ...withLesson, lesson: { ...lesson, theory, pages: [{ seq: 30, title: 'А' }] } }),
        });
        await screen.findByRole('button', { name: 'Страница' });
        menu('Урок').click();
        const area = await screen.findByRole('region', { name: 'Урок' });
        area.scrollTop = 300;
        menu('Страница').click();
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(false));
        expect(screen.queryByRole('region', { name: 'Урок' })).toBeNull();
        menu('Урок').click();
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(true));
        expect(screen.getByRole('region', { name: 'Урок' })).toBe(area);
        expect(area.scrollTop).toBe(300);
    });

    it('opens on the page the address asks for, else on the one made last, and on the IDE with none', async () => {
        await opened({ readRoute: async () => withPages({ seq: 30, title: 'А' }, { seq: 40, title: 'Б' }), page: 30 });
        await vi.waitFor(() => expect(pageArea()?.hidden).toBe(false));
        expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/30`);
        cleanup();

        // A page that is not the lesson's: the one made last.
        await opened({ readRoute: async () => withPages({ seq: 30, title: 'А' }), page: 99 });
        await vi.waitFor(() => expect(frame()?.getAttribute('src')).toBe(`/pages/${course.id}/30`));
        expect(pageArea()?.hidden).toBe(false);
        cleanup();

        // A lesson with no page: the IDE.
        await opened({ page: 30 });
        await vi.waitFor(() => expect(menu('IDE').getAttribute('aria-pressed')).toBe('true'));
        expect(pageArea()).toBeNull();
    });
});

describe('Lesson in English', () => {
    it('is drawn in English on a page given in English: the menu, the lesson, its tasks and its chat', async () => {
        inEnglish();
        await opened();
        const areas = await screen.findByRole('navigation', { name: 'The lesson’s areas' });
        expect(within(areas).getByRole('button', { name: 'Lesson' })).not.toBeNull();
        expect(within(areas).getByRole('button', { name: 'Tasks' })).not.toBeNull();
        expect(within(areas).getByRole('button', { name: 'Hide the panel' })).not.toBeNull();
        expect(screen.getByRole('link', { name: 'To the course’s page' })).not.toBeNull();
        const tasks = screen.getByRole('tabpanel', { name: 'Tasks' });
        expect(within(tasks).getByRole('button', { name: 'Check' })).not.toBeNull();
        expect(within(tasks).getByRole('button', { name: 'Skip' })).not.toBeNull();
        expect(tasks.textContent).toContain('Lesson · current node');
        within(areas).getByRole('button', { name: 'Lesson' }).click();
        const text = await screen.findByRole('region', { name: 'Lesson' });
        expect(text.textContent).toContain('The tutor, on opening the lesson');
        noRussianWords();
        (await screen.findByRole('button', { name: /^Chat/ })).click();
        await screen.findByRole('tabpanel', { name: 'Chat with the tutor' });
        noRussianWords();
        cleanup();

        const s = stream();
        renderLesson({ watch: s.watch, readRoute: async () => withNone });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before);
        await s.give({ kind: 'call', call: 0 });
        await screen.findByRole('region', { name: 'The lesson is not open' });
        expect(screen.getByRole('button', { name: 'Continue the lesson' })).not.toBeNull();
        noRussianWords();
    });
});

describe('Lesson and the deletion of the course', () => {
    it('leaves for the list once its stream says that the course is deleted', async () => {
        const leave = vi.fn();
        const s = await opened({ leave });
        expect(leave).not.toHaveBeenCalled();
        await s.give({ kind: 'deleted' });
        expect(leave).toHaveBeenCalledWith('/courses');
    });
});

describe('Lesson in the browser, the tokens of the lesson', () => {
    const part = (calls: number, tokens: number) => ({ calls, tokens });
    const none = {
        opening: part(0, 0),
        chat: part(0, 0),
        checks: part(0, 0),
        skips: part(0, 0),
        cache_read: 0,
        last: 0,
        unknown: 0,
    };
    const opened6840 = { ...none, opening: part(1, 6840), cache_read: 50000, last: 6840 };
    const withTokens = (tokens: LessonTokens): Route => ({ ...withLesson, lesson: { ...lesson, tokens } });
    const count = () => screen.getByRole('button', { name: /^Токены урока/ });

    it('shows the tokens the lesson took beside the menu, and grows them as each call ends', async () => {
        let route = withTokens(opened6840);
        const s = await opened({ readRoute: async () => route });
        await vi.waitFor(() => expect(count().getAttribute('aria-label')).toBe('Токены урока: 6\u00a0840'));
        // Short, in the language of the interface; the latest call's part shows once there are two.
        expect(count().textContent).toBe('6,8\u00a0тыс.');
        // Before the menu of the areas, in the top line.
        const head = screen.getByRole('banner');
        const menu = within(head).getByRole('navigation', { name: 'Области урока' });
        expect(count().compareDocumentPosition(menu) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        // A part of no call is named with no count, and has a dash.
        const tip = document.getElementById(count().getAttribute('aria-describedby') ?? '');
        expect([...(tip?.children ?? [])].slice(2, 6).map((cell) => cell.textContent)).toEqual([
            'Чат',
            '—',
            'Проверки',
            '—',
        ]);

        route = withTokens({ ...opened6840, checks: part(1, 9405), cache_read: 120000, last: 9405 });
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8, step: 0, files: [] }, 'learner'),
            entry(12, 'call.started', { cause: 11, provider: 'openai' }),
            entry(13, 'call.message', { call: 12, text: 'Верно.' }, 'model'),
            entry(14, 'call.ended', { call: 12, outcome: 'answered' }),
        );
        await vi.waitFor(() => expect(count().getAttribute('aria-label')).toBe('Токены урока: 16\u00a0245'));
        expect(count().textContent).toBe('16,2\u00a0тыс.+9,4\u00a0тыс.');
    });

    it('says under the pointer what the number is made of, and the cache apart', async () => {
        const tokens = {
            opening: part(1, 6840),
            chat: part(4, 12105),
            checks: part(3, 29269),
            skips: part(1, 730),
            cache_read: 180000,
            last: 730,
            unknown: 2,
        };
        await opened({ readRoute: async () => withTokens(tokens) });
        const tip = await vi.waitFor(() => {
            const id = count().getAttribute('aria-describedby');
            const found = id === null ? null : document.getElementById(id);
            expect(found).not.toBeNull();
            return found as HTMLElement;
        });
        expect(tip.hidden).toBe(true);
        await userEvent.hover(count());
        expect(tip.hidden).toBe(false);
        expect(tip.getAttribute('role')).toBe('tooltip');
        const rows = [...tip.children].map((cell) => cell.textContent);
        expect(rows).toEqual([
            'Открытие урока',
            '6\u00a0840',
            'Чат, 4 ответа',
            '12\u00a0105',
            'Проверки, 3',
            '29\u00a0269',
            'Пропуски, 1',
            '730',
            'Всего',
            '48\u00a0944',
            'Из кэша прочитано 180\u00a0000, не в сумме',
            'Без счёта: 2 вызова',
        ]);
        await userEvent.unhover(count());
        expect(tip.hidden).toBe(true);
        // The focus shows it too, and Escape hides it.
        count().focus();
        await vi.waitFor(() => expect(tip.hidden).toBe(false));
        await userEvent.keyboard('{Escape}');
        expect(tip.hidden).toBe(true);
        count().blur();
        // A tap, or a click, shows it and leaves it shown: the pointer comes, then the focus.
        await userEvent.click(count());
        expect(tip.hidden).toBe(false);
    });

    it('shows no number while no call of the lesson was counted', async () => {
        await opened({ readRoute: async () => withTokens({ ...none, unknown: 3 }) });
        await screen.findByRole('region', { name: 'IDE урока' });
        expect(screen.queryByRole('button', { name: /^Токены урока/ })).toBeNull();
    });

    it('draws the number in English as English writes it', async () => {
        inEnglish();
        await opened({ readRoute: async () => withTokens({ ...opened6840, chat: part(1, 1100), last: 1100 }) });
        const english = await screen.findByRole('button', { name: /^The lesson’s tokens/ });
        expect(english.getAttribute('aria-label')).toBe('The lesson’s tokens: 7,940');
        expect(english.textContent).toBe('7.9K+1.1K');
    });

    // The share of the subscription, which only Claude Code reports, is the pill's second part
    // (DECISIONS.md, entry 42, amended on 2026-12-17).
    const week = new Date(2026, 11, 20, 7, 0);
    const quota = {
        status: 'allowed',
        windows: [
            { name: 'five_hour', used: 0.41 },
            { name: 'seven_day', used: 0.93, resetsAt: week.toISOString() },
        ],
    };

    it('shows the share of the subscription past a line in the tokens’ pill, the window nearest its limit', async () => {
        const s = await opened({ readRoute: async () => withTokens(opened6840) });
        await vi.waitFor(() => count());
        await s.give({ kind: 'quota', quota });
        await vi.waitFor(() =>
            expect(count().getAttribute('aria-label')).toBe('Токены урока: 6 840; Подписка: неделя — 93 %'),
        );
        expect(count().textContent).toBe('6,8 тыс.93 %');
        const line = count().querySelector('.lesson-tokens-line') as HTMLElement;
        expect(line.getBoundingClientRect().width).toBe(1);
        const share = count().querySelector('.lesson-tokens-share') as HTMLElement;
        expect(line.compareDocumentPosition(share) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(count().getBoundingClientRect().height).toBe(48);
        // One line in the top line, no line of the share over the chat's field.
        expect(screen.getAllByRole('button', { name: /Подписка/ })).toHaveLength(1);
        expect(screen.queryByText(/^Подписка:/)).toBeNull();
    });

    it('says the windows and their reset in the same tip, under the tokens, by the pointer and by the focus', async () => {
        const s = await opened({ readRoute: async () => withTokens(opened6840) });
        await vi.waitFor(() => count());
        await s.give({ kind: 'quota', quota });
        await vi.waitFor(() => expect(count().getAttribute('aria-label')).toMatch(/Подписка/));
        const tip = document.getElementById(count().getAttribute('aria-describedby') ?? '') as HTMLElement;
        await userEvent.hover(count());
        expect(tip.hidden).toBe(false);
        const said = (tip.textContent ?? '').slice((tip.textContent ?? '').indexOf('Подписка'));
        const resets = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short' }).format(week);
        const today = week.toDateString() === new Date().toDateString();
        expect(said).toBe(`ПодпискаНеделя93 %${today ? 'Сброс в 07:00' : `Сброс ${resets} в 07:00`}5 часов41 %`);
        const head = tip.querySelector('.lesson-tokens-head') as HTMLElement;
        expect(getComputedStyle(head).borderTopWidth).toBe('1px');
        await userEvent.unhover(count());
        expect(tip.hidden).toBe(true);
        count().focus();
        await vi.waitFor(() => expect(tip.hidden).toBe(false));
    });

    it('shows the share alone while no call of the lesson was counted, and none once a provider says none', async () => {
        const s = await opened({ readRoute: async () => withTokens(none) });
        await screen.findByRole('region', { name: 'IDE урока' });
        await s.give({ kind: 'quota', quota });
        const pill = await screen.findByRole('button', { name: 'Подписка: неделя — 93 %' });
        expect(pill.textContent).toBe('93 %');
        expect(pill.querySelector('.lesson-tokens-line')).toBeNull();
        await userEvent.hover(pill);
        const tip = screen.getByRole('tooltip');
        expect(tip.firstElementChild?.textContent).toBe('Подписка');
        expect(getComputedStyle(tip.firstElementChild as HTMLElement).borderTopWidth).toBe('0px');
        await s.give({ kind: 'quota', quota: { status: 'allowed', windows: [] } });
        expect(screen.queryByRole('button', { name: /Подписка/ })).toBeNull();
    });

    it('draws a limit reached in the colour of an error, and says so in the tip', async () => {
        const s = await opened({ readRoute: async () => withTokens(opened6840) });
        await vi.waitFor(() => count());
        await s.give({ kind: 'quota', quota: { status: 'rejected', windows: [{ name: 'five_hour', used: 1 }] } });
        await vi.waitFor(() => expect(count().getAttribute('aria-label')).toMatch(/лимит исчерпан$/));
        const share = count().querySelector('.lesson-tokens-share') as HTMLElement;
        expect(getComputedStyle(share).color).toBe('rgb(255, 155, 143)');
        expect(getComputedStyle(share.querySelector('svg') as SVGElement).color).toBe('rgb(255, 155, 143)');
        await userEvent.hover(count());
        expect(screen.getByRole('tooltip').lastElementChild?.textContent).toBe('Лимит исчерпан');
    });
});
