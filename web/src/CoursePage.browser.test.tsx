// The course's page in Chromium, in the frame of the screens: the way back, the name and the goal,
// the way to the chat, the block of the lesson, and the route — its counts, its legend and its graph,
// each node and arrow where graph.ts puts it, with the look of draft/mockup/CourseHome.dc.html; and
// what it says when the course is not there, cannot be read or has no route. The server is the
// test's own.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';

import { type Course, CourseNotFound, type Route } from './api';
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
        { node: 'sync', title: 'sync: Mutex, WaitGroup', after: ['goroutines'], said: true },
        {
            node: 'design',
            title: 'Проектирование под ограничения, нагрузку, отказы и всё, что спросят на собеседовании',
            area: true,
            after: ['sync'],
        },
        { node: 'cond', title: 'sync.Cond', after: ['sync'], from: 'sync' },
    ],
};

const renderPage = ({
    readCourse = async () => course,
    readRoute = async () => route,
    open = vi.fn(),
}: {
    readCourse?: (id: string) => Promise<Course>;
    readRoute?: (id: string) => Promise<Route>;
    open?: (path: string) => void;
} = {}) =>
    render(
        <Frame>
            <CoursePage id={course.id} readCourse={readCourse} readRoute={readRoute} open={open} />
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

    it('says that there is no lesson yet, and mutes «Продолжить урок»', async () => {
        renderPage();
        const lesson = await screen.findByRole('region', { name: 'Текущий урок' });
        expect(within(lesson).getByText('Вы ещё не начинали').checkVisibility()).toBe(true);
        expect(within(lesson).getByRole('heading', { level: 2, name: 'Первый урок' }).checkVisibility()).toBe(true);
        expect(within(lesson).getByText('Тьютор выберет его по маршруту').checkVisibility()).toBe(true);
        const button = within(lesson).getByRole('button', { name: 'Продолжить урок' });
        expect(button.getAttribute('aria-disabled')).toBe('true');
        const look = getComputedStyle(button);
        expect([look.backgroundColor, look.color]).toEqual(['rgb(35, 39, 46)', 'rgb(163, 171, 182)']);
        expect(button.getBoundingClientRect().height).toBe(48);
    });

    it('counts the route and draws the legend of the mockup', async () => {
        renderPage();
        const section = await screen.findByRole('region', { name: 'Маршрут курса' });
        expect(within(section).getByRole('heading', { level: 2, name: 'Маршрут' }).checkVisibility()).toBe(true);
        expect(
            within(section).getByText('Подтверждено делом: 0 · со слов: 1 · впереди: 2 узла и 1 крупная тема'),
        ).not.toBeNull();
        for (const text of [
            'подтверждено делом',
            'со слов, не проверено',
            'текущий',
            'не начат',
            'добавлен по вопросу или пробелу',
            'крупная тема',
        ]) {
            expect(within(section).getAllByText(text).length, text).toBeGreaterThan(0);
        }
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
        renderPage({ readRoute: async () => ({ goal: null, nodes: [] }), open });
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
        renderPage({ readRoute: async () => ({ goal: null, nodes: [{ node: 'a', title: 'A' }] }) });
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
