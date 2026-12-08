// The interface in Chromium: the start screen and a course's chat in the frame of the screens,
// rendered by Testing Library into a real page and found there as a person with a screen reader
// would find it, by its role and its name.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { App } from './App';

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

describe('App in the browser', () => {
    it('opens on the start screen, in one main landmark', () => {
        render(<App path="/" />);
        const heading = screen.getByRole('heading', { level: 1, name: 'Чему хотите научиться?' });
        expect(heading.checkVisibility()).toBe(true);
        expect(screen.getByRole('main').contains(heading)).toBe(true);
        expect(screen.getByRole('main').contains(screen.getByRole('textbox'))).toBe(true);
    });

    it('stands in the frame, beside the rail', () => {
        render(<App path="/" />);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(rail.nextElementSibling).toBe(screen.getByRole('main'));
        expect(screen.getByRole('button', { name: 'Открыть панель' }).checkVisibility()).toBe(true);
    });

    it('opens the chat of the course at its path, beside the rail', async () => {
        const course = { id: '2026-12-08-153012-k7f2', name: 'Go с нуля', created: '2026-12-08T15:30:12+03:00' };
        vi.stubGlobal(
            'fetch',
            vi.fn(async () => Response.json(course)),
        );
        render(<App path={`/courses/${course.id}`} />);
        const heading = await screen.findByRole('heading', { level: 1, name: course.name });
        expect(heading.checkVisibility()).toBe(true);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(rail.nextElementSibling?.contains(screen.getByRole('main'))).toBe(true);
        expect(screen.queryByRole('textbox')).toBeNull();
    });
});
