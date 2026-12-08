// The course's chat in Chromium, in the frame of the screens: the course's name in its header, cut to
// one line, and what it says when the course is not there or cannot be read.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';

import { type Course, CourseNotFound } from './api';
import { Chat } from './Chat';
import css from './chat.css?raw';
import { Frame } from './Frame';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

const course: Course = {
    id: '2026-12-08-153012-k7f2',
    name: 'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Это нужно для собеседования на позицию Staff Golang. И ещё немного, чтобы строка точно не уместилась в шапке.',
    created: '2026-12-08T15:30:12.345+03:00',
};

const renderChat = (read: (id: string) => Promise<Course>) =>
    render(
        <Frame>
            <Chat id={course.id} read={read} />
        </Frame>,
    );

const title = () => screen.getByRole('heading', { level: 1 });

describe('Chat in the browser', () => {
    it('reads the course by its id and shows its name in the header, on one line', async () => {
        const read = vi.fn(async () => course);
        renderChat(read);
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

    it('says that a course is not there', async () => {
        renderChat(async () => {
            throw new CourseNotFound('there is no such course');
        });
        expect((await screen.findByText('Курс не найден.')).checkVisibility()).toBe(true);
        expect(title().textContent).toBe('');
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('says that the course could not be read', async () => {
        renderChat(async () => {
            throw new Error('read the journal: line 1');
        });
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть курс. Обновите страницу.');
    });

    it('reads the course from the server by default', async () => {
        const fetch = vi.fn(async () => Response.json(course));
        vi.stubGlobal('fetch', fetch);
        render(<Chat id={course.id} />);
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        expect(fetch).toHaveBeenCalledWith(`/api/courses/${course.id}`);
    });

    it('does not show a course that came after the page went to another', async () => {
        let first = (_: Course) => {};
        const read = vi.fn((id: string) =>
            id === 'first' ? new Promise<Course>((resolve) => (first = resolve)) : Promise.resolve(course),
        );
        const { rerender } = render(<Chat id="first" read={read} />);
        rerender(<Chat id={course.id} read={read} />);
        await vi.waitFor(() => expect(title().textContent).toBe(course.name));
        first({ ...course, name: 'старый' });
        await new Promise((resolve) => setTimeout(resolve, 10));
        expect(title().textContent).toBe(course.name);
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });
});
