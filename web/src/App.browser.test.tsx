// The interface in Chromium: the start screen in the frame of the screens, rendered by Testing
// Library into a real page and found there as a person with a screen reader would find it, by its
// role and its name.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import { App } from './App';

afterEach(cleanup);

describe('App in the browser', () => {
    it('opens on the start screen, in one main landmark', () => {
        render(<App />);
        const heading = screen.getByRole('heading', { level: 1, name: 'Чему хотите научиться?' });
        expect(heading.checkVisibility()).toBe(true);
        expect(screen.getByRole('main').contains(heading)).toBe(true);
        expect(screen.getByRole('main').contains(screen.getByRole('textbox'))).toBe(true);
    });

    it('stands in the frame, beside the rail', () => {
        render(<App />);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(rail.nextElementSibling).toBe(screen.getByRole('main'));
        expect(screen.getByRole('button', { name: 'Открыть панель' }).checkVisibility()).toBe(true);
    });
});
