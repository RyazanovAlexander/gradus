// The shell in Chromium, in the frame of the screens: rendered by Testing Library into a real page,
// and found there as a person with a screen reader would find it, by its role and its name.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import { App } from './App';

afterEach(cleanup);

describe('App in the browser', () => {
    it('shows the heading gradus and says that the interface was built', () => {
        render(<App />);
        const heading = screen.getByRole('heading', { level: 1, name: 'gradus' });
        expect(heading.checkVisibility()).toBe(true);
        expect(screen.getByText('Интерфейс собран. Здесь будет начальный экран.')).toBeInstanceOf(HTMLParagraphElement);
    });

    it('puts everything into one main landmark', () => {
        render(<App />);
        expect(screen.getByRole('main').contains(screen.getByRole('heading', { name: 'gradus' }))).toBe(true);
    });

    it('stands in the frame, beside the rail', () => {
        render(<App />);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(rail.nextElementSibling).toBe(screen.getByRole('main'));
        expect(screen.getByRole('button', { name: 'Открыть панель' }).checkVisibility()).toBe(true);
    });
});
