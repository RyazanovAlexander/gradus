// The list of the courses in Chromium, in the frame of the screens: a card for each course, those
// changed last first, its icon and its second line by where the course is, leading where it opens,
// and the button of a new course; with no course, what a course is; and what it says when the
// courses cannot be read. The look is that of draft/mockup/CourseList.dc.html and Courses.dc.html;
// the comparison by snapshots, tools/screens/, holds the rest of it.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import type { ListedCourse } from './api';
import type { DeleteCourse } from './CourseMenu';
import { Courses, type ReadCourses } from './Courses';
import css from './courses.css?raw';
import { Frame } from './Frame';
import { inEnglish, noRussianWords } from './languages.setup';
import { markTheme } from './theme';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

const listed: ListedCourse[] = [
    {
        id: '2026-12-08-160000-bbbb',
        name: 'Конкурентность в Go, от азов до продвинутого уровня',
        created: '2026-12-08T16:00:00+03:00',
        changed: '2026-12-08T16:10:00+03:00',
        routed: true,
    },
    {
        id: '2026-12-08-153012-aaaa',
        name: 'Научи меня профилировать и ускорять код на Go.',
        created: '2026-12-08T15:30:12+03:00',
        changed: '2026-12-08T15:31:00+03:00',
        routed: false,
    },
    {
        id: '2026-12-07-090000-cccc',
        name: '2026-12-07-090000-cccc',
        created: '2026-12-07T09:00:00+03:00',
        changed: '2026-12-07T09:00:00+03:00',
        routed: false,
        broken: true,
    },
];

const renderList = (readCourses: ReadCourses = async () => listed) =>
    render(
        <Frame screen={{ kind: 'courses' }}>
            <Courses readCourses={readCourses} />
        </Frame>,
    );

const textColour = 'rgb(236, 238, 241)';
const secondaryColour = 'rgb(163, 171, 182)';

describe('Courses in the browser', () => {
    it('shows a card for each course, in the order read, each leading where the course opens', async () => {
        renderList();
        expect(screen.getByRole('heading', { level: 1, name: 'Мои курсы' }).checkVisibility()).toBe(true);
        const list = await screen.findByRole('list', { name: 'Курсы' });
        const cards = within(list).getAllByRole('link');
        expect(cards.map((card) => card.getAttribute('href'))).toEqual([
            '/courses/2026-12-08-160000-bbbb',
            '/courses/2026-12-08-153012-aaaa/chat',
            '/courses/2026-12-07-090000-cccc',
        ]);
        expect(cards.map((card) => card.textContent)).toEqual([
            'Конкурентность в Go, от азов до продвинутого уровняВы ещё не начинали',
            'Научи меня профилировать и ускорять код на Go.Цель уточняется в чате',
            '2026-12-07-090000-ccccНе удалось прочитать курс',
        ]);
    });

    it('says where a course with a route is: the node of its open lesson, its finish, the next lesson, or none begun', async () => {
        const routed = listed[0] as ListedCourse;
        renderList(async () => [
            { ...routed, id: 'a', current: 'Модель памяти и гонки данных', begun: true },
            { ...routed, id: 'b', begun: true },
            { ...routed, id: 'c', begun: false },
            // At the finish, but with a lesson open: where the learner is now (DECISIONS.md, entry 34).
            { ...routed, id: 'd', begun: true, finished: new Date(2026, 11, 9, 18, 40).toISOString() },
            { ...routed, id: 'e', current: 'sync.Cond', begun: true, finished: '2026-12-09T18:40:00+03:00' },
        ]);
        const cards = within(await screen.findByRole('list', { name: 'Курсы' })).getAllByRole('link');
        expect(cards.map((card) => card.textContent?.slice(routed.name.length))).toEqual([
            'Вы здесь: «Модель памяти и гонки данных»',
            'Следующий урок — по маршруту',
            'Вы ещё не начинали',
            'Финиш достигнут · 9 декабря',
            'Вы здесь: «sync.Cond»',
        ]);
    });

    it('draws a course with a route with the amber icon, and the others with the grey one', async () => {
        renderList();
        const cards = within(await screen.findByRole('list', { name: 'Курсы' })).getAllByRole('link');
        const mark = (card: HTMLElement) => getComputedStyle(card.querySelector('.courses-mark') as HTMLElement);
        const [routed, chat, broken] = cards as [HTMLElement, HTMLElement, HTMLElement];
        expect(mark(routed).backgroundColor).toBe('rgb(46, 38, 22)');
        expect(mark(routed).color).toBe('rgb(242, 184, 102)');
        for (const card of [chat, broken]) {
            expect(mark(card).backgroundColor).toBe('rgb(35, 39, 46)');
            expect(mark(card).color).toBe('rgb(197, 203, 211)');
        }
        expect(routed.querySelector('svg path')?.getAttribute('d')).not.toBe(
            chat.querySelector('svg path')?.getAttribute('d'),
        );
    });

    it('draws the cards in two columns, each a target of at least 44 px, its name over its line', async () => {
        renderList();
        const cards = within(await screen.findByRole('list', { name: 'Курсы' })).getAllByRole('link');
        const [first, second, third] = cards.map((card) => card.getBoundingClientRect()) as [DOMRect, DOMRect, DOMRect];
        expect(first.top).toBe(second.top);
        expect(first.left).toBeLessThan(second.left);
        expect(third.left).toBe(first.left);
        expect(third.top).toBeGreaterThan(first.bottom);
        for (const card of cards) {
            expect(card.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
            expect(getComputedStyle(card).color).toBe(textColour);
            expect(getComputedStyle(card).textDecorationLine).toBe('none');
        }
        const line = within(cards[0] as HTMLElement).getByText('Вы ещё не начинали');
        expect(getComputedStyle(line).color).toBe(secondaryColour);
    });

    it('edges each card in the light theme, and in the dark draws it with no edge seen, its icon where the mockup has it', async () => {
        renderList();
        // A card is its link and the menu of its actions.
        const cards = within(await screen.findByRole('list', { name: 'Курсы' }))
            .getAllByRole('link')
            .map((link) => link.parentElement as HTMLElement);
        for (const card of cards) {
            const look = getComputedStyle(card);
            expect(look.borderTopWidth).toBe('1px');
            expect(look.borderTopColor).toBe('rgba(0, 0, 0, 0)');
            expect(look.backgroundColor).toBe('rgb(24, 27, 32)');
            const box = card.getBoundingClientRect();
            const mark = (card.querySelector('.courses-mark') as HTMLElement).getBoundingClientRect();
            expect(mark.left - box.left).toBe(20);
            expect(look.paddingTop).toBe('13px');
        }
        markTheme('light');
        for (const card of cards) {
            const look = getComputedStyle(card);
            expect(look.backgroundColor).toBe('rgb(255, 255, 255)');
            for (const side of ['Top', 'Right', 'Bottom', 'Left'] as const) {
                expect(look[`border${side}Color`]).toBe('rgb(218, 222, 228)');
                expect(look[`border${side}Width`]).toBe('1px');
            }
        }
    });

    it('has the menu of the course’s actions on every card, at its right, and drops the card of a course deleted', async () => {
        const remove = vi.fn<DeleteCourse>(async () => {});
        render(
            <Frame screen={{ kind: 'courses' }}>
                <Courses readCourses={async () => listed.slice(0, 2)} remove={remove} />
            </Frame>,
        );
        const list = await screen.findByRole('list', { name: 'Курсы' });
        for (const course of listed.slice(0, 2)) {
            const button = within(list).getByRole('button', { name: `Действия с курсом «${course.name}»` });
            const card = button.closest('.courses-card') as HTMLElement;
            expect(card.getBoundingClientRect().right - button.getBoundingClientRect().right).toBe(14);
        }

        const first = listed[0] as ListedCourse;
        await userEvent.click(within(list).getByRole('button', { name: `Действия с курсом «${first.name}»` }));
        await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
        await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Удалить' }));
        expect(remove).toHaveBeenCalledWith(first.id);
        await vi.waitFor(() => expect(within(list).getAllByRole('listitem')).toHaveLength(1));
        expect(within(list).queryByText(first.name)).toBeNull();

        // With the last gone, the list says what a course is.
        const last = listed[1] as ListedCourse;
        await userEvent.click(within(list).getByRole('button', { name: `Действия с курсом «${last.name}»` }));
        await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
        await userEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Удалить' }));
        await screen.findByRole('heading', { level: 2, name: 'Курс — это разговор с тьютором и маршрут к вашей цели' });
    });

    it('leads by «Новый курс» to the start screen, where a request creates a course', async () => {
        renderList();
        await screen.findByRole('list', { name: 'Курсы' });
        const create = screen.getByRole('link', { name: 'Новый курс' });
        expect(create.getAttribute('href')).toBe('/');
        expect(create.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
        expect(getComputedStyle(create).backgroundColor).toBe(textColour);
    });

    it('says what a course is when there is none, with «Новый курс» leading to the start screen', async () => {
        renderList(async () => []);
        const title = await screen.findByRole('heading', {
            level: 2,
            name: 'Курс — это разговор с тьютором и маршрут к вашей цели',
        });
        expect(title.checkVisibility()).toBe(true);
        expect(screen.getByRole('heading', { level: 1, name: 'Мои курсы' }).checkVisibility()).toBe(true);
        expect(screen.queryByRole('list', { name: 'Курсы' })).toBeNull();
        const points = within(screen.getByRole('main')).getAllByRole('listitem');
        expect(points.map((point) => point.textContent)).toEqual([
            'Маршрут под вашу цель: тьютор перестраивает его по вашим результатам и вопросам',
            'Короткая теория и сразу практика в IDE',
            'Решения проверяются запуском, где это возможно',
            'Курс и среда работают на вашей машине',
        ]);
        const create = within(screen.getByRole('main')).getByRole('link', { name: 'Новый курс' });
        expect(create.getAttribute('href')).toBe('/');
        expect(create.getBoundingClientRect().height).toBe(48);
    });

    it('says so when the courses cannot be read', async () => {
        renderList(async () => Promise.reject(new Error('down')));
        const alert = await screen.findByRole('alert');
        expect(alert.textContent).toBe('Не удалось загрузить курсы. Обновите страницу.');
        expect(screen.queryByRole('link', { name: 'Новый курс' })).toBeNull();
    });

    it('reads the courses from the server by default', async () => {
        const fetch = vi.fn(async () => Response.json(listed));
        vi.stubGlobal('fetch', fetch);
        render(<Courses />);
        await screen.findByRole('list', { name: 'Курсы' });
        expect(fetch).toHaveBeenCalledWith('/api/courses');
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });

    it('is drawn in English on a page given in English, with courses and with none', async () => {
        inEnglish();
        const routed = listed[0] as ListedCourse;
        renderList(async () => [
            ...listed,
            { ...routed, id: 'a', current: 'Модель памяти и гонки данных', begun: true },
            { ...routed, id: 'd', begun: true, finished: new Date(2026, 11, 9, 18, 40).toISOString() },
        ]);
        expect(screen.getByRole('heading', { level: 1, name: 'My courses' })).not.toBeNull();
        const cards = within(await screen.findByRole('list', { name: 'Courses' })).getAllByRole('link');
        expect(cards.map((card) => card.querySelector('.courses-card-line')?.textContent)).toEqual([
            'You have not started yet',
            'The goal is being settled in the chat',
            'Could not read the course',
            'You are here: “Модель памяти и гонки данных”',
            'Finish reached · 9 December',
        ]);
        expect(screen.getByRole('link', { name: 'New course' })).not.toBeNull();
        noRussianWords();
        cleanup();

        renderList(async () => []);
        await screen.findByRole('heading', {
            level: 2,
            name: 'A course is a conversation with the tutor and a route to your goal',
        });
        expect(screen.getByText('The course and its environment run on your machine')).not.toBeNull();
        noRussianWords();
    });
});
