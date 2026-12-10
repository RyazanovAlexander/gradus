// The lesson's screen in Chromium, in the frame of the screens: the top line and the switch of the
// chat, the lesson's folder — its path to copy and its files, read again at the end of a call and
// when the window takes the focus back —, what it says while the tutor prepares a lesson and when
// none is open, and the chat beside it from the lesson on, with the look of
// draft/mockup/Course.dc.html. The stream and the server are the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import {
    type Course,
    CourseNotFound,
    type Entry,
    type LessonFiles,
    NoLesson,
    type OpenLesson,
    type Route,
    type StreamEvent,
    TutorBusy,
} from './api';
import type { Confirm, LessonAct } from './Chat';
import { Frame } from './Frame';
import { type Copy, Lesson, type ReadFiles, sizeOf } from './Lesson';
import css from './lesson.css?raw';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

const course: Course = {
    id: '2026-12-08-153012-k7f2',
    name: 'Конкурентность в Go',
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
    entry(1, 'course.created', { request: 'Конкурентность в Go' }, 'learner'),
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

const files: LessonFiles = {
    lesson: 8,
    files: [
        { path: 'counter.go', size: 312 },
        { path: 'counter_test.go', size: 1290 },
        { path: 'task.md', size: 3 * 1024 * 1024 },
    ],
    more: 0,
    missing: false,
};

const renderLesson = ({
    read = async () => course,
    watch = stream().watch,
    readRoute = async () => withLesson,
    readFiles = vi.fn<ReadFiles>(async () => files),
    ask = vi.fn(async () => entry(20, 'lesson.asked', {}, 'learner')),
    copy = vi.fn<Copy>(async () => {}),
    check = vi.fn<LessonAct>(),
    finish = vi.fn<Confirm>(),
}: {
    read?: (id: string) => Promise<Course>;
    watch?: ReturnType<typeof stream>['watch'];
    readRoute?: (id: string) => Promise<Route>;
    readFiles?: ReadFiles;
    ask?: (id: string) => Promise<Entry>;
    copy?: Copy;
    check?: LessonAct;
    finish?: Confirm;
} = {}) =>
    render(
        <Frame screen={{ kind: 'lesson', id: course.id }}>
            <Lesson
                id={course.id}
                read={read}
                watch={watch}
                readRoute={readRoute}
                readFiles={readFiles}
                ask={ask}
                copy={copy}
                check={check}
                finish={finish}
                send={vi.fn()}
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

const folder = () => screen.getByRole('region', { name: 'Папка урока' });
const chat = () => screen.queryByRole('complementary', { name: 'Чат с тьютором' });

describe('Lesson in the browser', () => {
    it('draws the top line as the mockup does: the way back, the course’s name, the node and «Чат»', async () => {
        await opened();
        const title = await screen.findByRole('heading', { level: 1, name: 'Модель памяти и гонки данных' });
        expect(getComputedStyle(title).fontSize).toBe('17px');
        const name = screen.getByText(course.name);
        expect([getComputedStyle(name).fontSize, getComputedStyle(name).color]).toEqual(['13px', 'rgb(163, 171, 182)']);
        const back = screen.getByRole('link', { name: 'К странице курса' });
        expect(back.getAttribute('href')).toBe(`/courses/${course.id}`);
        expect([back.getBoundingClientRect().width, back.getBoundingClientRect().height]).toEqual([44, 44]);
        const toggle = screen.getByRole('button', { name: 'Чат' });
        expect(toggle.getAttribute('aria-pressed')).toBe('true');
        expect(getComputedStyle(toggle).backgroundColor).toBe('rgb(236, 238, 241)');
        expect(toggle.getBoundingClientRect().height).toBe(44);
        expect(screen.getByRole('banner').getBoundingClientRect().height).toBe(65);
        // The item of the courses on the rail is lit, as the mockup draws it on the lesson.
        expect(getComputedStyle(screen.getByRole('link', { name: 'Мои курсы' })).backgroundColor).toBe(
            'rgb(35, 39, 46)',
        );
    });

    it('shows the lesson’s folder: its whole path, to copy, and its files with their sizes', async () => {
        const copy = vi.fn<Copy>(async () => {});
        const readFiles = vi.fn<ReadFiles>(async () => ({ ...files, more: 3 }));
        await opened({ copy, readFiles });
        await within(folder()).findByRole('list', { name: 'Файлы урока' });
        expect(readFiles).toHaveBeenCalledWith(course.id);
        expect(within(folder()).getByText('Папка урока')).not.toBeNull();
        const path = within(folder()).getByText(lesson.path);
        expect(getComputedStyle(path).fontSize).toBe('13px');
        expect(within(folder()).getByText('Откройте её в своём редакторе.')).not.toBeNull();
        const rows = within(folder())
            .getAllByRole('listitem')
            .map((row) => row.textContent);
        expect(rows).toEqual(['counter.go312 Б', 'counter_test.go1,3 КБ', 'task.md3 МБ', 'и ещё 3 файла']);
        const button = within(folder()).getByRole('button', { name: 'Скопировать путь' });
        expect(button.getBoundingClientRect().height).toBe(44);
        button.click();
        await within(folder()).findByRole('button', { name: 'Скопировано' });
        expect(copy).toHaveBeenCalledExactlyOnceWith(lesson.path);
        // The terminal of the mockup is not drawn: its place is empty.
        expect(screen.queryByText('Терминал')).toBeNull();
    });

    it('says when the path could not be copied', async () => {
        await opened({ copy: async () => Promise.reject(new Error('denied')) });
        (await within(folder()).findByRole('button', { name: 'Скопировать путь' })).click();
        expect(
            await within(folder()).findByText('Не удалось скопировать: выделите путь и скопируйте его сами.'),
        ).not.toBeNull();
    });

    it('reads the files again at the end of a call and when the window takes the focus back', async () => {
        const readFiles = vi.fn<ReadFiles>(async () => files);
        const s = await opened({ readFiles });
        await vi.waitFor(() => expect(readFiles).toHaveBeenCalled());
        const read = readFiles.mock.calls.length;
        await s.entries(
            entry(11, 'message.sent', { text: 'Почему?' }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
        );
        await s.entries(entry(13, 'call.ended', { call: 12, outcome: 'answered' }));
        await vi.waitFor(() => expect(readFiles).toHaveBeenCalledTimes(read + 1));
        act(() => {
            window.dispatchEvent(new FocusEvent('focus'));
        });
        await vi.waitFor(() => expect(readFiles).toHaveBeenCalledTimes(read + 2));
    });

    it('says when the folder is empty, is not there, or cannot be read; and passes over another lesson’s files', async () => {
        for (const [answer, says] of [
            [async () => ({ ...files, files: [] }), 'Папка пуста.'],
            [async () => ({ ...files, files: [], missing: true }), 'Папки нет на диске.'],
            [async () => Promise.reject(new Error('the server answered 500')), 'Не удалось прочитать папку.'],
        ] as [ReadFiles, string][]) {
            await opened({ readFiles: answer });
            expect(await within(folder()).findByText(says)).not.toBeNull();
            cleanup();
        }
        await opened({ readFiles: async () => ({ ...files, lesson: 99 }) });
        await within(folder()).findByText(lesson.path);
        expect(within(folder()).queryByRole('list')).toBeNull();
    });

    it('draws the chat beside the lesson from the lesson on, with the way to the whole conversation', async () => {
        await opened();
        const aside = chat() as HTMLElement;
        const card = await within(aside).findByRole('region', { name: 'Урок' });
        expect(within(card).getByText('Урок · текущий узел')).not.toBeNull();
        expect(within(aside).getByText('Добавил в маршрут узел «sync.Cond».')).not.toBeNull();
        // What came before the lesson is in the course's chat, not here.
        expect(within(aside).queryByText('Чтобы не тратить время на знакомое…')).toBeNull();
        expect(within(aside).queryByText('Конкурентность в Go')).toBeNull();
        const whole = within(aside).getByRole('link', { name: 'Весь разговор' });
        expect(whole.getAttribute('href')).toBe(`/courses/${course.id}/chat`);
        expect(whole.getBoundingClientRect().height).toBe(44);
        const look = getComputedStyle(aside);
        expect([look.backgroundColor, look.paddingTop, look.borderLeftColor]).toEqual([
            'rgb(20, 23, 27)',
            '16px',
            'rgb(47, 53, 62)',
        ]);
        // 400 px and its share of what the row leaves, as the mockup's.
        expect(aside.getBoundingClientRect().width).toBe(400.5);
        const field = within(aside).getByRole('textbox', { name: 'Сообщение тьютору' });
        expect(field.getBoundingClientRect().height).toBe(44);
        const send = within(aside).getByRole('button', { name: 'Отправить' });
        expect([send.getBoundingClientRect().width, send.getBoundingClientRect().height]).toEqual([44, 44]);
        // The field stands at the bottom of the window.
        expect(
            Math.round(within(aside).getByRole('textbox').closest('form')?.getBoundingClientRect().bottom ?? 0),
        ).toBe(900 - 16);
    });

    it('hides the chat with «Чат», and shows it again', async () => {
        await opened();
        const toggle = await screen.findByRole('button', { name: 'Чат' });
        toggle.click();
        await vi.waitFor(() => expect(chat()).toBeNull());
        expect(toggle.getAttribute('aria-pressed')).toBe('false');
        expect(getComputedStyle(toggle).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        toggle.click();
        await vi.waitFor(() => expect(chat()).not.toBeNull());
    });

    it('says that the tutor prepares the lesson while the call runs, and fills the screen once it is opened', async () => {
        const s = stream();
        let route = withNone;
        const readRoute = vi.fn(async () => route);
        renderLesson({ watch: s.watch, readRoute });
        await vi.waitFor(() => expect(s.watch).toHaveBeenCalled());
        await s.entries(...before, opening[0] as Entry, opening[1] as Entry);
        await s.give({ kind: 'call', call: 6 });
        expect((await screen.findByText('Тьютор готовит урок…')).checkVisibility()).toBe(true);
        expect(screen.getByRole('heading', { level: 1, name: course.name })).not.toBeNull();
        // The chat begins after the ask: nothing of it yet but the way to the whole conversation.
        expect(within(chat() as HTMLElement).getByRole('link', { name: 'Весь разговор' })).not.toBeNull();
        route = withLesson;
        await s.entries(...opening.slice(2));
        await within(await screen.findByRole('region', { name: 'Папка урока' })).findByText(lesson.path);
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
        expect(within(chat() as HTMLElement).queryByRole('link', { name: 'Весь разговор' })).toBeNull();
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

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });
});

describe('Lesson, the check', () => {
    const terminal = () => screen.queryByRole('region', { name: 'Терминал' });
    const race = ['go', 'test', '-race', './...'];
    const run = (seq: number, call: number, command = race): Entry =>
        entry(seq, 'call.tool', { call, name: 'run', input: { command, dir: 'memory-race' } }, 'model');
    const result = (seq: number, call: number, tool: number, text: string, failed = false): Entry =>
        entry(seq, 'call.result', { call, tool, text, failed });

    it('draws no terminal before the lesson is first checked', async () => {
        await opened();
        await within(folder()).findByText('counter.go');
        expect(terminal()).toBeNull();
    });

    it('draws the runs of the check in the place of the terminal, as they come, as the mockup draws its terminal', async () => {
        const check = vi.fn<LessonAct>(async () => entry(11, 'lesson.checked', { lesson: 8 }, 'learner'));
        const s = await opened({ check });
        const card = await within(chat() as HTMLElement).findByRole('region', { name: 'Урок' });
        const button = within(card).getByRole('button', { name: 'Проверить' });
        await vi.waitFor(() => expect(button.getAttribute('aria-disabled')).toBe('false'));
        button.click();
        await vi.waitFor(() => expect(check).toHaveBeenCalledExactlyOnceWith(course.id, 8));
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
        );
        await s.give({ kind: 'call', call: 12 });
        const box = await screen.findByRole('region', { name: 'Терминал' });
        expect(within(box).getByText('Терминал')).not.toBeNull();
        expect(within(box).getByText('Тьютор проверяет решение…')).not.toBeNull();
        const look = getComputedStyle(box);
        expect([look.backgroundColor, look.borderTopColor, look.fontSize, look.lineHeight]).toEqual([
            'rgb(11, 13, 16)',
            'rgb(47, 53, 62)',
            '13px',
            '20px',
        ]);
        // The terminal spans the main area at its foot.
        const main = box.parentElement as HTMLElement;
        expect(box.getBoundingClientRect().width).toBe(main.getBoundingClientRect().width);
        expect(Math.round(box.getBoundingClientRect().bottom)).toBe(Math.round(main.getBoundingClientRect().bottom));
        // A run still running: its command alone.
        await s.entries(run(13, 12));
        expect(within(box).queryByText('Тьютор проверяет решение…')).toBeNull();
        expect(within(box).getByText('$ go test -race ./...')).not.toBeNull();
        await s.entries(
            result(
                14,
                12,
                13,
                'Run run-0a: go test -race ./... exited with code 1. Its output:\nWARNING: DATA RACE\n--- FAIL: TestCounterConcurrent\nFAIL',
            ),
            run(15, 12, ['go', 'vet', '.']),
            result(16, 12, 15, 'go vet: refused', true),
            run(17, 12, ['go', 'test', './...']),
            result(
                18,
                12,
                17,
                'Run run-0b: go test ./... was killed at its limit of 2m0s. The last 65536 bytes of its output:\nok',
            ),
        );
        expect(box.querySelector('pre')?.textContent).toBe('WARNING: DATA RACE\n--- FAIL: TestCounterConcurrent\nFAIL');
        expect(within(box).getByText('код выхода 1')).not.toBeNull();
        // A run gradus refused is no run.
        expect(within(box).queryByText('$ go vet .')).toBeNull();
        expect(within(box).getByText('$ go test ./...')).not.toBeNull();
        expect(within(box).getByText('остановлен по пределу времени')).not.toBeNull();
        expect(within(box).getByText('…')).not.toBeNull();
        expect(getComputedStyle(within(box).getByText('код выхода 1')).color).toBe('rgb(163, 171, 182)');
        await s.entries(entry(19, 'call.ended', { call: 12, outcome: 'answered' }));
        // The runs stay once the call has ended, the lesson still open.
        expect(within(box).getByText('$ go test -race ./...')).not.toBeNull();
        expect(within(card).queryByText('Тьютор проверяет решение…')).toBeNull();
    });

    it('says when the check ran nothing, and draws the runs of the last check alone', async () => {
        const s = await opened();
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
            run(13, 12),
            result(14, 12, 13, 'Run run-0a: go test -race ./... exited with code 1, with no output.'),
            entry(15, 'call.ended', { call: 12, outcome: 'answered' }),
            entry(16, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(17, 'call.started', { cause: 16 }),
            entry(18, 'call.ended', { call: 17, outcome: 'answered' }),
        );
        const box = await screen.findByRole('region', { name: 'Терминал' });
        expect(within(box).getByText('Проверка ничего не запускала.')).not.toBeNull();
        expect(within(box).queryByText('$ go test -race ./...')).toBeNull();
    });

    it('does not say that the tutor checks once the stream is lost', async () => {
        const s = await opened();
        await s.entries(
            entry(11, 'lesson.checked', { lesson: 8 }, 'learner'),
            entry(12, 'call.started', { cause: 11 }),
        );
        const box = await screen.findByRole('region', { name: 'Терминал' });
        expect(within(box).getByText('Тьютор проверяет решение…')).not.toBeNull();
        await s.give({ kind: 'closed' });
        expect(within(box).queryByText('Тьютор проверяет решение…')).toBeNull();
        // Nor that the check ran nothing: what runs is not known.
        expect(within(box).queryByText('Проверка ничего не запускала.')).toBeNull();
    });
});

describe('sizeOf', () => {
    it('says a size in bytes, then in kilobytes and on, with one decimal at most', () => {
        expect(sizeOf(0)).toBe('0 Б');
        expect(sizeOf(1023)).toBe('1023 Б');
        expect(sizeOf(1024)).toBe('1 КБ');
        expect(sizeOf(1290)).toBe('1,3 КБ');
        expect(sizeOf(5 * 1024 * 1024 + 1)).toBe('5 МБ');
        expect(sizeOf(2 * 1024 ** 3)).toBe('2 ГБ');
        expect(sizeOf(3 * 1024 ** 4)).toBe('3072 ГБ');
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

    it('reads the route again when the folder answers for another lesson, and shows that one', async () => {
        let route = withLesson;
        const readFiles = vi.fn<ReadFiles>(async () => {
            // The tutor has opened another lesson since the route was read.
            route = { ...withLesson, lesson: { ...lesson, seq: 99, path: '/home/learner/next' } };
            return { ...files, lesson: 99 };
        });
        await opened({ readRoute: async () => route, readFiles });
        expect(await within(folder()).findByText('/home/learner/next')).not.toBeNull();
        expect(await within(folder()).findByRole('list', { name: 'Файлы урока' })).not.toBeNull();
    });

    it('reads the route again when the folder answers that no lesson is open, and says so', async () => {
        let route = withLesson;
        const readFiles = vi.fn<ReadFiles>(async () => {
            route = { ...withNone, begun: true };
            throw new NoLesson(409, 'no lesson is open');
        });
        await opened({ readRoute: async () => route, readFiles });
        expect(await screen.findByRole('region', { name: 'Урок не открыт' })).not.toBeNull();
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('says that the path could not be copied where the browser has no clipboard', async () => {
        const clipboard = Object.getOwnPropertyDescriptor(Navigator.prototype, 'clipboard');
        Object.defineProperty(Navigator.prototype, 'clipboard', { configurable: true, get: () => undefined });
        try {
            const s = stream();
            render(
                <Frame screen={{ kind: 'lesson', id: course.id }}>
                    <Lesson
                        id={course.id}
                        read={async () => course}
                        watch={s.watch}
                        readRoute={async () => withLesson}
                        readFiles={async () => files}
                    />
                </Frame>,
            );
            (await screen.findByRole('button', { name: 'Скопировать путь' })).click();
            expect(
                await screen.findByText('Не удалось скопировать: выделите путь и скопируйте его сами.'),
            ).not.toBeNull();
        } finally {
            if (clipboard) {
                Object.defineProperty(Navigator.prototype, 'clipboard', clipboard);
            }
        }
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
        const card = await within(chat() as HTMLElement).findByRole('region', { name: 'Финиш курса' });
        await userEvent.click(within(card).getByRole('button', { name: 'Подтвердить финиш' }));
        expect(finish).toHaveBeenCalledWith(course.id, 12);
    });

    it('keeps what is typed in the chat when «Чат» hides it and shows it again', async () => {
        await opened();
        const field = (await screen.findByRole('textbox', { name: 'Сообщение тьютору' })) as HTMLInputElement;
        await userEvent.fill(field, 'Черновик вопроса');
        const toggle = screen.getByRole('button', { name: 'Чат' });
        toggle.click();
        await vi.waitFor(() => expect(chat()).toBeNull());
        toggle.click();
        await vi.waitFor(() => expect(chat()).not.toBeNull());
        expect((screen.getByRole('textbox', { name: 'Сообщение тьютору' }) as HTMLInputElement).value).toBe(
            'Черновик вопроса',
        );
    });
});
