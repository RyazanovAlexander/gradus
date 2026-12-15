// The course's page in Chromium, in the frame of the screens: the way back, the name and the goal,
// the way to the chat, the block of the lesson in each of its states and the action that continues
// the lesson, and the route — its counts, its legend and its graph, each node a row and each link a
// track where graph.ts puts it, with the look of draft/mockup/CourseHome.dc.html, at any width with
// no scroll to the side; and what it says when the course is not there, cannot be read or has no
// route. The server is the test's own.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type Course, CourseNotFound, type Entry, type Route, TutorBusy } from './api';
import { CoursePage } from './CoursePage';
import css from './course.css?raw';
import { Frame } from './Frame';
import { inEnglish, noRussianWords } from './languages.setup';

beforeEach(async () => {
    await page.viewport(1440, 1060);
});

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

const course: Course = {
    id: '2026-12-08-153012-k7f2',
    name: 'Конкурентность в Go, от азов до продвинутого уровня',
    created: '2026-12-08T15:30:12.345+03:00',
};

const route: Route = {
    goal: {
        subject: course.name,
        why: 'Уверенно писать конкурентный код на Go',
        term: 'Не указаны',
        finish: ['Нахожу гонку', 'Объясняю модель памяти', 'Проектирую под ограничения'],
    },
    nodes: [
        { node: 'goroutines', title: 'Горутины и планировщик' },
        { node: 'sync', title: 'sync: Mutex, WaitGroup', after: ['goroutines'], said: true, known: 'said' },
        {
            node: 'design',
            title: 'Проектирование под ограничения, нагрузку, отказы и всё, что встречается в настоящих сервисах',
            area: true,
            after: ['sync'],
        },
        { node: 'cond', title: 'sync.Cond', after: ['sync'], from: 'sync' },
    ],
    lesson: null,
    begun: false,
    finish: null,
    proposals: [],
};

/** The open lesson, on the node «sync: Mutex, WaitGroup». */
const open = {
    seq: 12,
    node: 'sync',
    title: 'тест падает под детектором гонок',
    dir: 'lessons/01',
    theory: 'Т',
    task: 'З',
    path: '/home/l/courses/x/workspace/lessons/01',
};

/** The entry the server writes for the action that continues the lesson. */
const asked: Entry = { seq: 20, at: course.created, by: 'learner', type: 'lesson.asked', data: {} };

const renderPage = ({
    readCourse = async () => course,
    readRoute = async () => route,
    open = vi.fn(),
    ask = vi.fn(async () => asked),
    go = vi.fn(),
    remove = vi.fn(async () => {}),
}: {
    readCourse?: (id: string) => Promise<Course>;
    readRoute?: (id: string) => Promise<Route>;
    open?: (path: string) => void;
    ask?: (id: string) => Promise<Entry>;
    go?: (path: string) => void;
    remove?: (id: string) => Promise<void>;
} = {}) =>
    render(
        <Frame>
            <CoursePage
                id={course.id}
                readCourse={readCourse}
                readRoute={readRoute}
                open={open}
                ask={ask}
                go={go}
                remove={remove}
            />
        </Frame>,
    );

/** The row of the graph with the title. */
const node = (title: string) => screen.getByText(title, { selector: '.course-row-title' }).closest('li') as HTMLElement;

/** The graph's frame. */
const graph = () => document.querySelector('.course-graph') as HTMLElement;

/** The station of the row at the index, in the frame. */
const station = (i: number) => graph().querySelectorAll('svg[aria-hidden="true"] > g')[i] as SVGGElement;

/** Where an element stands in the graph's frame: its left and top edges, its width and its height. */
const at = (element: Element) => {
    const box = element.getBoundingClientRect();
    const origin = graph().getBoundingClientRect();
    return [box.left - origin.left, box.top - origin.top, box.width, box.height];
};

/** The middle of an element in the graph's frame. */
const middle = (element: Element) => {
    const [left = 0, top = 0, width = 0, height = 0] = at(element);
    return [left + width / 2, top + height / 2];
};

/** Nothing of the page or of its graph scrolls to the side. */
const noScroll = () => {
    expect(graph().scrollWidth).toBeLessThanOrEqual(graph().clientWidth);
    expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
};

describe('CoursePage in the browser', () => {
    it('shows the course’s name, its goal, the way back and the way to its chat', async () => {
        renderPage();
        const title = await screen.findByRole('heading', { level: 1, name: course.name });
        expect(screen.getByRole('main').contains(title)).toBe(true);
        expect(screen.getByText('Цель: Уверенно писать конкурентный код на Go').checkVisibility()).toBe(true);
        const back = within(screen.getByRole('main')).getByRole('link', { name: 'Мои курсы' });
        expect(back.getAttribute('href')).toBe('/courses');
        expect(back.getBoundingClientRect().height).toBe(44);
        expect(getComputedStyle(back).color).toBe('rgb(163, 171, 182)');
        expect(getComputedStyle(back).textDecorationLine).toBe('none');
        const chat = screen.getByRole('link', { name: 'Чат с тьютором' });
        expect(chat.getAttribute('href')).toBe(`/courses/${course.id}/chat`);
        expect(chat.getBoundingClientRect().height).toBe(44);
        expect(getComputedStyle(chat).color).toBe('rgb(242, 184, 102)');
    });

    it('has the menu of the course’s actions at the right of its name, which deletes it and leaves for the list', async () => {
        const open = vi.fn();
        const remove = vi.fn(async () => {});
        renderPage({ open, remove });
        const title = await screen.findByRole('heading', { level: 1, name: course.name });
        const button = screen.getByRole('button', { name: `Действия с курсом «${course.name}»` });
        // The line of the name keeps its height, the button at the column's right edge.
        expect(title.getBoundingClientRect().height).toBe(40);
        expect((title.parentElement as HTMLElement).getBoundingClientRect().height).toBe(40);
        const column = document.querySelector('.course-column') as HTMLElement;
        expect(button.getBoundingClientRect().right).toBe(column.getBoundingClientRect().right);

        await userEvent.click(button);
        await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
        await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Удалить' }));
        expect(remove).toHaveBeenCalledWith(course.id);
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith('/courses'));
    });

    it('leaves for the list when, read again as its window takes the focus back, the course is gone', async () => {
        const open = vi.fn();
        let gone: Error | null = null;
        const readCourse = vi.fn(async () => {
            if (gone !== null) {
                throw gone;
            }
            return course;
        });
        renderPage({ open, readCourse });
        await screen.findByRole('heading', { level: 1, name: course.name });

        // A read that fails otherwise keeps the page.
        gone = new Error('the network is down');
        window.dispatchEvent(new FocusEvent('focus'));
        await vi.waitFor(() => expect(readCourse).toHaveBeenCalledTimes(2));
        expect(open).not.toHaveBeenCalled();

        gone = new CourseNotFound('there is no such course');
        window.dispatchEvent(new FocusEvent('focus'));
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith('/courses'));
    });

    it('says that there is no lesson yet, and «Продолжить урок» asks the tutor for one and opens the lesson', async () => {
        const ask = vi.fn(async () => asked);
        const go = vi.fn();
        renderPage({ ask, go });
        const lesson = await screen.findByRole('region', { name: 'Текущий урок' });
        expect(within(lesson).getByText('Вы ещё не начинали').checkVisibility()).toBe(true);
        expect(within(lesson).getByRole('heading', { level: 2, name: 'Первый урок' }).checkVisibility()).toBe(true);
        expect(within(lesson).getByText('Тьютор выберет его по маршруту').checkVisibility()).toBe(true);
        const button = within(lesson).getByRole('button', { name: 'Продолжить урок' });
        expect(button.getAttribute('aria-disabled')).toBeNull();
        const look = getComputedStyle(button);
        expect([look.backgroundColor, look.color]).toEqual(['rgb(242, 184, 102)', 'rgb(15, 17, 20)']);
        expect(button.getBoundingClientRect().height).toBe(48);
        button.click();
        await vi.waitFor(() => expect(go).toHaveBeenCalledWith(`/courses/${course.id}/lesson`));
        expect(ask).toHaveBeenCalledExactlyOnceWith(course.id);
    });

    it('says between lessons that the last one is closed, and asks for the next', async () => {
        const go = vi.fn();
        renderPage({ readRoute: async () => ({ ...route, begun: true }), go });
        const lesson = await screen.findByRole('region', { name: 'Текущий урок' });
        expect(within(lesson).getByText('Урок закрыт').checkVisibility()).toBe(true);
        expect(within(lesson).getByRole('heading', { level: 2, name: 'Следующий урок' }).checkVisibility()).toBe(true);
        expect(within(lesson).getByText('Тьютор выберет его по маршруту').checkVisibility()).toBe(true);
        within(lesson).getByRole('button', { name: 'Продолжить урок' }).click();
        await vi.waitFor(() => expect(go).toHaveBeenCalledWith(`/courses/${course.id}/lesson`));
    });

    it('opens the lesson that was opened since the page was read, and says that the tutor is still answering', async () => {
        const go = vi.fn();
        let lesson: Route['lesson'] = null;
        const readRoute = vi.fn(async () => ({ ...route, lesson, begun: lesson !== null }));
        const ask = vi.fn(async (): Promise<Entry> => {
            throw new TutorBusy(409, 'the tutor is still answering');
        });
        renderPage({ readRoute, ask, go });
        const block = await screen.findByRole('region', { name: 'Текущий урок' });
        within(block).getByRole('button', { name: 'Продолжить урок' }).click();
        const said = await within(block).findByRole('alert');
        expect(said.textContent).toBe('Тьютор ещё отвечает в чате: нажмите, когда он закончит.');
        expect(getComputedStyle(said).color).toBe('rgb(255, 155, 143)');
        expect(go).not.toHaveBeenCalled();
        lesson = open;
        within(block).getByRole('button', { name: 'Продолжить урок' }).click();
        await vi.waitFor(() => expect(go).toHaveBeenCalledWith(`/courses/${course.id}/lesson`));
        expect(within(block).queryByRole('alert')).toBeNull();
    });

    it('says that the lesson could not be asked for', async () => {
        const go = vi.fn();
        renderPage({
            ask: async () => {
                throw new Error('the server answered 502');
            },
            go,
        });
        const block = await screen.findByRole('region', { name: 'Текущий урок' });
        within(block).getByRole('button', { name: 'Продолжить урок' }).click();
        expect((await within(block).findByRole('alert')).textContent).toBe(
            'Не удалось попросить урок. Попробуйте ещё раз.',
        );
        expect(go).not.toHaveBeenCalled();
    });

    it('shows the open lesson, leads to it, and draws its node «вы здесь», counted in none', async () => {
        const ask = vi.fn(async () => asked);
        renderPage({ readRoute: async () => ({ ...route, lesson: open, begun: true }), ask });
        const block = await screen.findByRole('region', { name: 'Текущий урок' });
        expect(within(block).getByText('Вы остановились на уроке').checkVisibility()).toBe(true);
        expect(within(block).getByRole('heading', { level: 2, name: 'sync: Mutex, WaitGroup' }).checkVisibility()).toBe(
            true,
        );
        expect(within(block).getByText('Задача в работе: тест падает под детектором гонок').checkVisibility()).toBe(
            true,
        );
        const link = within(block).getByRole('link', { name: 'Продолжить урок' });
        expect(link.getAttribute('href')).toBe(`/courses/${course.id}/lesson`);
        const look = getComputedStyle(link);
        expect([look.backgroundColor, look.color, look.textDecorationLine]).toEqual([
            'rgb(242, 184, 102)',
            'rgb(15, 17, 20)',
            'none',
        ]);
        expect(link.getBoundingClientRect().height).toBe(48);
        expect(ask).not.toHaveBeenCalled();
        const here = node('sync: Mutex, WaitGroup');
        expect(here.textContent).toBe('sync: Mutex, WaitGroupвы здесь');
        expect(getComputedStyle(here).backgroundColor).toBe('rgb(46, 38, 22)');
        expect(getComputedStyle(within(here).getByText('вы здесь')).color).toBe('rgb(242, 184, 102)');
        // Its station is the large one with a halo, in the second row.
        expect(station(1).querySelector('.course-station-halo')?.getAttribute('r')).toBe('16');
        expect(graph().querySelectorAll('.course-station-halo')).toHaveLength(1);
        expect(
            screen.getByText('Подтверждено делом: 0 · со слов: 0 · впереди: 2 узла и 1 крупная тема'),
        ).not.toBeNull();
    });

    it('names the open lesson by its task when its node is not in the route', async () => {
        renderPage({ readRoute: async () => ({ ...route, lesson: { ...open, node: 'gone' }, begun: true }) });
        const block = await screen.findByRole('region', { name: 'Текущий урок' });
        expect(
            within(block).getByRole('heading', { level: 2, name: 'тест падает под детектором гонок' }),
        ).not.toBeNull();
    });

    it('counts the route and draws the legend of the mockup', async () => {
        renderPage();
        const section = await screen.findByRole('region', { name: 'Маршрут курса' });
        expect(within(section).getByRole('heading', { level: 2, name: 'Маршрут' }).checkVisibility()).toBe(true);
        expect(
            within(section).getByText('Подтверждено делом: 0 · со слов: 1 · впереди: 2 узла и 1 крупная тема'),
        ).not.toBeNull();
        // The mockup's legend, and checked by reading after proven by a run.
        const legend = section.querySelector('.course-legend') as HTMLElement;
        expect([...legend.children].map((item) => item.textContent)).toEqual([
            'подтверждено делом',
            'проверено на глаз',
            'со слов, не проверено',
            'текущий',
            'не начат',
            'добавлен по вопросу или пробелу',
            'крупная тема',
        ]);
        // Each state with the station the graph draws it with, with no halo.
        const drawn = (i: number) => legend.children[i]?.firstElementChild as SVGSVGElement;
        expect(getComputedStyle(drawn(0).querySelector('circle') as Element).fill).toBe('rgb(242, 184, 102)');
        expect(drawn(1).querySelector('path')?.getAttribute('d')).toBe('M -5 0 Q 0 -4.5 5 0 Q 0 4.5 -5 0 Z');
        expect(drawn(2).querySelector('circle')?.getAttribute('stroke-dasharray')).toBe('3.2 2.6');
        expect(drawn(3).querySelectorAll('circle')).toHaveLength(2);
        expect(drawn(6).querySelector('rect')).not.toBeNull();
        expect(legend.querySelector('.course-station-halo')).toBeNull();
    });

    it('draws what verdicts made known of the nodes, and counts the nodes checked by eye only when there are any', async () => {
        const known = (node: Route['nodes'][number]): Route['nodes'][number] =>
            node.node === 'goroutines'
                ? { ...node, known: 'proven' }
                : node.node === 'sync'
                  ? { ...node, known: 'judged' }
                  : node;
        renderPage({ readRoute: async () => ({ ...route, nodes: route.nodes.map(known) }) });
        await screen.findByText('sync.Cond');
        expect(
            screen.getByText(
                'Подтверждено делом: 1 · проверено на глаз: 1 · со слов: 0 · впереди: 1 узел и 1 крупная тема',
            ),
        ).not.toBeNull();
        expect(node('Горутины и планировщик').textContent).toBe('Горутины и планировщикподтверждено делом');
        expect(station(0).querySelector('path')?.getAttribute('d')).toBe('M -4 0 L -1 3 L 4.5 -3');
        expect(node('sync: Mutex, WaitGroup').textContent).toBe('sync: Mutex, WaitGroupпроверено на глаз');
        expect(station(1).querySelector('path')?.getAttribute('d')).toBe('M -5 0 Q 0 -4.5 5 0 Q 0 4.5 -5 0 Z');
        // The track between them is travelled, in amber; the one on to the large topic is not.
        const track = (name: string) =>
            getComputedStyle(screen.getByRole('img', { name }).querySelector('path') as SVGPathElement).stroke;
        expect(track('От узла «Горутины и планировщик» к узлу «sync: Mutex, WaitGroup»')).toBe('rgb(242, 184, 102)');
        expect(track(`От узла «sync: Mutex, WaitGroup» к теме «${route.nodes[2]?.title}»`)).toBe('rgb(74, 82, 94)');

        // None checked by eye: the line is the mockup's.
        cleanup();
        renderPage({
            readRoute: async () => ({
                ...route,
                nodes: route.nodes.map((node) => (node.node === 'goroutines' ? { ...node, known: 'proven' } : node)),
            }),
        });
        expect(
            await screen.findByText('Подтверждено делом: 1 · со слов: 1 · впереди: 1 узел и 1 крупная тема'),
        ).not.toBeNull();
    });

    it('draws each node in its row, its title whole, its station on its track beside it', async () => {
        renderPage();
        await screen.findByText('sync.Cond');
        expect([...graph().querySelectorAll('ol > li')].map((row) => row.textContent)).toEqual([
            'Горутины и планировщик',
            'sync: Mutex, WaitGroupсо слов, не проверено',
            `${route.nodes[2]?.title}крупная тема`,
            'sync.Condдобавлен',
        ]);
        // A node not begun has no words under its title, and its title is quieter.
        const ahead = node('Горутины и планировщик');
        expect(getComputedStyle(ahead.firstElementChild as HTMLElement).color).toBe('rgb(197, 203, 211)');
        expect(at(ahead)).toEqual([79, 25, 936, 32]);
        expect(getComputedStyle(within(node('sync.Cond')).getByText('добавлен')).color).toBe('rgb(141, 184, 255)');
        // Each station on its track, level with the first line of its row: the added node on the second.
        const rows = [...graph().querySelectorAll('ol > li')];
        rows.forEach((row, i) => {
            expect(middle(station(i))[1]).toBeCloseTo((at(row)[1] ?? 0) + 16, 0);
        });
        expect(middle(station(0))[0]).toBeCloseTo(37, 0);
        expect(middle(station(3))[0]).toBeCloseTo(59, 0);
        // The title is whole, never cut.
        const title = node(route.nodes[2]?.title ?? '').firstElementChild as HTMLElement;
        expect(title.scrollWidth).toBeLessThanOrEqual(title.clientWidth);
        noScroll();
    });

    it('draws the tracks, each named for a screen reader, and the finish with its abilities', async () => {
        renderPage();
        await screen.findByText('sync.Cond');
        // Those ahead first, the added one over them.
        expect(screen.getAllByRole('img').map((track) => track.getAttribute('aria-label'))).toEqual([
            'От узла «Горутины и планировщик» к узлу «sync: Mutex, WaitGroup»',
            'От узла «sync: Mutex, WaitGroup» к теме «Проектирование под ограничения, нагрузку, отказы и всё, что встречается в настоящих сервисах»',
            'От темы «Проектирование под ограничения, нагрузку, отказы и всё, что встречается в настоящих сервисах» к финишу',
            'От узла «sync: Mutex, WaitGroup» к добавленному узлу «sync.Cond»',
        ]);
        const added = screen.getByRole('img', { name: /к добавленному узлу/ }).querySelector('path') as SVGPathElement;
        expect([getComputedStyle(added).stroke, getComputedStyle(added).strokeDasharray]).toEqual([
            'rgb(141, 184, 255)',
            '6px, 6px',
        ]);
        // The track to the finish ends at its top, inside the frame's border, as the tracks are drawn.
        const finish = graph().querySelector('.course-finish') as HTMLElement;
        const toFinish = screen.getByRole('img', { name: /к финишу/ }).querySelector('path') as SVGPathElement;
        expect(toFinish.getAttribute('d')).toMatch(new RegExp(` ${(at(finish)[1] ?? 0) - 1}$`));

        expect(within(finish).getByRole('heading', { level: 3, name: 'Финиш' })).not.toBeNull();
        expect(within(finish).getByText('что вы будете уметь')).not.toBeNull();
        expect(finish.querySelector('.icon-flag')).not.toBeNull();
        const abilities = [...finish.querySelectorAll('li')];
        expect(abilities.map((ability) => ability.textContent)).toEqual(route.goal?.finish);
        // Side by side, in columns, on a wide page.
        expect(new Set(abilities.map((ability) => ability.getBoundingClientRect().top)).size).toBe(1);
        expect(at(finish)[2]).toBe(graph().clientWidth - 48);
    });

    it('fits the graph into the column at any width, and draws the tracks anew when it changes', async () => {
        renderPage();
        await screen.findByText('sync.Cond');
        noScroll();
        const long = node(route.nodes[2]?.title ?? '');
        const toFinish = () =>
            screen
                .getByRole('img', { name: /к финишу/ })
                .querySelector('path')
                ?.getAttribute('d');
        const wide = toFinish();
        expect(long.getBoundingClientRect().height).toBe(49);

        // Narrow: the long title runs on several lines, the rows below move down, and so do the
        // tracks; the padding and the space between the tracks narrow too.
        await page.viewport(400, 900);
        await vi.waitFor(() => expect(toFinish()).not.toBe(wide));
        noScroll();
        expect(long.getBoundingClientRect().height).toBeGreaterThan(49);
        expect(middle(station(0))[0]).toBeCloseTo(29, 0);
        const rows = [...graph().querySelectorAll('ol > li')];
        rows.forEach((row, i) => {
            expect(middle(station(i))[1]).toBeCloseTo((at(row)[1] ?? 0) + 16, 0);
        });
        // The abilities of the finish one under another.
        const abilities = [...graph().querySelectorAll('.course-finish li')].map(
            (li) => li.getBoundingClientRect().top,
        );
        expect(new Set(abilities).size).toBe(3);

        await page.viewport(1440, 1060);
        await vi.waitFor(() => expect(toFinish()).toBe(wide));
    });

    it('opens the chat when the course has no route', async () => {
        const open = vi.fn();
        renderPage({
            readRoute: async () => ({ goal: null, nodes: [], lesson: null, begun: false, finish: null, proposals: [] }),
            open,
        });
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}/chat`));
        expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
    });

    it('says that a course is not there, or could not be read', async () => {
        renderPage({
            readRoute: async () => {
                throw new CourseNotFound('there is no such course');
            },
        });
        expect((await screen.findByText('Курс не найден.')).checkVisibility()).toBe(true);
        expect(screen.queryByRole('alert')).toBeNull();
        cleanup();
        renderPage({
            readCourse: async () => {
                throw new Error('read the journal: line 1');
            },
        });
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть курс. Обновите страницу.');
    });

    it('draws a route with no goal confirmed with a finish of its title alone', async () => {
        renderPage({
            readRoute: async () => ({
                goal: null,
                nodes: [{ node: 'a', title: 'A' }],
                lesson: null,
                begun: false,
                finish: null,
                proposals: [],
            }),
        });
        const finish = (await screen.findByRole('heading', { level: 3, name: 'Финиш' })).closest(
            '.course-finish',
        ) as HTMLElement;
        expect(finish.textContent).toBe('Финиш');
        expect(finish.querySelector('ul')).toBeNull();
        expect(screen.queryByText(/^Цель:/)).toBeNull();
    });

    it('reads the course and its route from the server by default', async () => {
        const fetch = vi.fn(async (url: string) => Response.json(url.endsWith('/route') ? route : course));
        vi.stubGlobal('fetch', fetch);
        render(
            <Frame>
                <CoursePage id={course.id} />
            </Frame>,
        );
        await screen.findByRole('heading', { level: 1, name: course.name });
        expect(fetch).toHaveBeenCalledWith(`/api/courses/${course.id}`);
        expect(fetch).toHaveBeenCalledWith(`/api/courses/${course.id}/route`);
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });

    it('is drawn in English on a page given in English, with a lesson open and at the finish', async () => {
        inEnglish();
        renderPage({ readRoute: async () => ({ ...route, lesson: open, begun: true }) });
        await screen.findByRole('region', { name: 'The current lesson' });
        expect(screen.getByText('Goal: Уверенно писать конкурентный код на Go')).not.toBeNull();
        expect(screen.getByRole('link', { name: 'Chat with the tutor' })).not.toBeNull();
        expect(screen.getByRole('link', { name: /Continue the lesson/ })).not.toBeNull();
        expect(screen.getByText('You stopped at the lesson')).not.toBeNull();
        const graph = screen.getByRole('region', { name: 'The course’s route' });
        expect(graph.textContent).toContain('proven by doing');
        expect(graph.textContent).toContain('what you will be able to do');
        expect(document.querySelector('.course-counts')?.textContent).toBe(
            'Proven by doing: 0 · by your word: 0 · ahead: 2 nodes and 1 large topic',
        );
        expect(
            screen.getByRole('img', {
                name: 'From the node “sync: Mutex, WaitGroup” to the node “sync.Cond” added from it',
            }),
        ).not.toBeNull();
        noRussianWords();
        cleanup();

        renderPage({
            readRoute: async () => ({
                ...route,
                begun: true,
                finish: { at: '2026-12-09T18:40:00+03:00', nodes: route.nodes },
            }),
        });
        const finish = await screen.findByRole('region', { name: 'The course’s finish' });
        expect(finish.textContent).toContain('What you can do');
        expect(finish.textContent).toContain('Not proven by doing');
        expect(finish.textContent).toContain('by your word');
        noRussianWords();
    });
});
