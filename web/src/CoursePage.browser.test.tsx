// The course's page in Chromium, in the frame of the screens: the way back, the name and the goal,
// the way to the chat, the block of the lesson in each of its states and the action that continues
// the lesson, and the route — its counts, its legend and its graph, each node and arrow where
// graph.ts puts it, with the look of draft/mockup/CourseHome.dc.html; and what it says when the
// course is not there, cannot be read or has no route. The server is the test's own.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';

import { type Course, CourseNotFound, type Entry, type Route, TutorBusy } from './api';
import { CoursePage } from './CoursePage';
import css from './course.css?raw';
import { Frame } from './Frame';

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
        why: 'Пройти собеседование на позицию Staff Golang',
        term: 'Не указаны',
        finish: ['Нахожу гонку', 'Объясняю модель памяти', 'Проектирую под ограничения'],
    },
    nodes: [
        { node: 'goroutines', title: 'Горутины и планировщик' },
        { node: 'sync', title: 'sync: Mutex, WaitGroup', after: ['goroutines'], said: true, known: 'said' },
        {
            node: 'design',
            title: 'Проектирование под ограничения, нагрузку, отказы и всё, что спросят на собеседовании',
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
}: {
    readCourse?: (id: string) => Promise<Course>;
    readRoute?: (id: string) => Promise<Route>;
    open?: (path: string) => void;
    ask?: (id: string) => Promise<Entry>;
    go?: (path: string) => void;
} = {}) =>
    render(
        <Frame>
            <CoursePage id={course.id} readCourse={readCourse} readRoute={readRoute} open={open} ask={ask} go={go} />
        </Frame>,
    );

/** The node of the graph with the title. */
const node = (title: string) => screen.getByTitle(title);

describe('CoursePage in the browser', () => {
    it('shows the course’s name, its goal, the way back and the way to its chat', async () => {
        renderPage();
        const title = await screen.findByRole('heading', { level: 1, name: course.name });
        expect(screen.getByRole('main').contains(title)).toBe(true);
        expect(screen.getByText('Цель: Пройти собеседование на позицию Staff Golang').checkVisibility()).toBe(true);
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
        const drawn = getComputedStyle(here);
        expect([drawn.backgroundColor, drawn.borderTopWidth, drawn.borderTopColor]).toEqual([
            'rgb(46, 38, 22)',
            '3px',
            'rgb(242, 184, 102)',
        ]);
        expect(here.querySelector('svg circle')).not.toBeNull();
        expect(getComputedStyle(within(here).getByText('вы здесь')).color).toBe('rgb(242, 184, 102)');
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
        const swatch = (i: number) => getComputedStyle(legend.children[i]?.firstElementChild as HTMLElement);
        expect(swatch(0).backgroundColor).toBe('rgb(242, 184, 102)');
        expect([swatch(1).backgroundColor, swatch(1).borderTopStyle, swatch(1).borderTopColor]).toEqual([
            'rgb(24, 27, 32)',
            'solid',
            'rgb(242, 184, 102)',
        ]);
    });

    it('draws what verdicts made known of the nodes, and counts the nodes checked by eye only when there are any', async () => {
        const known = (node: Route['nodes'][number]): Route['nodes'][number] =>
            node.node === 'goroutines'
                ? { ...node, known: 'proven' }
                : node.node === 'sync'
                  ? { ...node, known: 'judged' }
                  : node;
        renderPage({ readRoute: async () => ({ ...route, nodes: route.nodes.map(known) }) });
        await screen.findByTitle('sync.Cond');
        expect(
            screen.getByText(
                'Подтверждено делом: 1 · проверено на глаз: 1 · со слов: 0 · впереди: 1 узел и 1 крупная тема',
            ),
        ).not.toBeNull();
        const proven = node('Горутины и планировщик');
        expect(proven.textContent).toBe('Горутины и планировщикподтверждено делом');
        const look = getComputedStyle(proven);
        expect([look.backgroundColor, look.color]).toEqual(['rgb(242, 184, 102)', 'rgb(15, 17, 20)']);
        expect(getComputedStyle(within(proven).getByText('подтверждено делом')).color).toBe('rgb(15, 17, 20)');
        expect(proven.querySelector('svg path')?.getAttribute('d')).toBe('M3 8.5 L6.5 12 L13 4.5');
        const judged = node('sync: Mutex, WaitGroup');
        expect(judged.textContent).toBe('sync: Mutex, WaitGroupпроверено на глаз');
        const eye = getComputedStyle(judged);
        expect([eye.backgroundColor, eye.borderTopStyle, eye.borderTopWidth, eye.borderTopColor]).toEqual([
            'rgb(24, 27, 32)',
            'solid',
            '2px',
            'rgb(242, 184, 102)',
        ]);
        expect(getComputedStyle(within(judged).getByText('проверено на глаз')).color).toBe('rgb(242, 184, 102)');
        expect(judged.querySelector('svg')).not.toBeNull();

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

    it('draws each node where the route puts it, in the look of its kind', async () => {
        renderPage();
        await screen.findByTitle('sync.Cond');
        const graph = node('Горутины и планировщик').parentElement as HTMLElement;
        const at = (element: HTMLElement) => {
            const box = element.getBoundingClientRect();
            const origin = graph.getBoundingClientRect();
            return [box.left - origin.left, box.top - origin.top, box.width, box.height];
        };
        expect(at(node('Горутины и планировщик'))).toEqual([316, 24, 280, 64]);
        expect(at(node('sync: Mutex, WaitGroup'))).toEqual([316, 136, 280, 64]);
        expect(at(node('sync.Cond'))).toEqual([24, 136, 220, 64]);
        expect(graph.getBoundingClientRect().width).toBe(620);

        expect(within(node('Горутины и планировщик')).getByText('не начат')).not.toBeNull();
        const said = node('sync: Mutex, WaitGroup');
        expect(within(said).getByText('со слов, не проверено')).not.toBeNull();
        expect(getComputedStyle(said).borderStyle).toBe('dashed');
        expect(said.querySelector('svg')).not.toBeNull();
        const added = node('sync.Cond');
        expect(within(added).getByText('добавлен')).not.toBeNull();
        expect(getComputedStyle(added).backgroundColor).toBe('rgb(23, 32, 46)');

        // A title too long for its node is cut at its end, on one line.
        const area = node(route.nodes[2]?.title ?? '');
        expect(within(area).getByText('крупная тема')).not.toBeNull();
        const text = area.querySelector('.course-node-text') as HTMLElement;
        expect(text.scrollWidth).toBeGreaterThan(text.clientWidth);
        expect(getComputedStyle(text).textOverflow).toBe('ellipsis');
        expect(area.getBoundingClientRect().height).toBe(64);
    });

    it('draws the arrows, each named for a screen reader, and the finish with its abilities', async () => {
        renderPage();
        await screen.findByTitle('sync.Cond');
        expect(screen.getAllByRole('img').map((arrow) => arrow.getAttribute('aria-label'))).toEqual([
            'От узла «Горутины и планировщик» к узлу «sync: Mutex, WaitGroup»',
            'От узла «sync: Mutex, WaitGroup» к теме «Проектирование под ограничения, нагрузку, отказы и всё, что спросят на собеседовании»',
            'От узла «sync: Mutex, WaitGroup» к добавленному узлу «sync.Cond»',
            'От темы «Проектирование под ограничения, нагрузку, отказы и всё, что спросят на собеседовании» к финишу',
        ]);
        const added = screen.getByRole('img', { name: /к добавленному узлу/ });
        expect(getComputedStyle(added).strokeDasharray).toBe('6px, 6px');
        const finish = screen.getByText('Финиш: что вы будете уметь').closest('.course-finish') as HTMLElement;
        expect(finish.textContent).toBe(`Финиш: что вы будете уметь${route.goal?.finish.join('') ?? ''}`);
        // The title and each ability on a line of their own.
        const tops = [...finish.querySelectorAll('.course-finish-ability')].map(
            (line) => line.getBoundingClientRect().top,
        );
        expect(tops).toHaveLength(3);
        expect(tops.every((top, i) => i === 0 || top > (tops[i - 1] ?? 0))).toBe(true);
        expect(finish.getBoundingClientRect().height).toBeGreaterThan(72);
        expect(finish.getBoundingClientRect().width).toBe(280);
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
        const finish = (await screen.findByText('Финиш: что вы будете уметь')).closest('.course-finish') as HTMLElement;
        expect(finish.textContent).toBe('Финиш: что вы будете уметь');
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
});
