// The language of the interface in Chromium: the page's, <html lang>, by default; changed for every
// screen under it, <html lang> with it; and read again from the settings when the browser brings the
// page back from its cache.
import { act, cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { LanguageProvider, pageLanguage, type ReadLanguage, useLanguage, useText } from './i18n';

afterEach(() => {
    cleanup();
});

function Shown() {
    const { language, choose } = useLanguage();
    return (
        <button type="button" onClick={() => choose(language === 'ru' ? 'en' : 'ru')}>
            {useText().frame.settings}
        </button>
    );
}

/** The browser brings the page back, from its cache or not. */
const shown = (persisted: boolean) =>
    act(async () => {
        window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted }));
        await Promise.resolve();
    });

describe('the language of the interface', () => {
    it('is the page’s, English in any but Russian', () => {
        expect(pageLanguage()).toBe('ru');
        for (const [lang, want] of [
            ['en', 'en'],
            ['de', 'en'],
            ['', 'en'],
            ['ru', 'ru'],
        ]) {
            document.documentElement.lang = lang as string;
            expect(pageLanguage()).toBe(want);
        }
    });

    it('changes every screen under it, and the page’s, when chosen', async () => {
        render(
            <LanguageProvider>
                <Shown />
            </LanguageProvider>,
        );
        const button = screen.getByRole('button');
        expect(button.textContent).toBe('Настройки');
        await act(async () => button.click());
        expect(button.textContent).toBe('Settings');
        expect(document.documentElement.lang).toBe('en');
    });

    it('is read again from the settings when the browser brings the page back from its cache', async () => {
        const read = vi.fn<ReadLanguage>(async () => 'en');
        render(
            <LanguageProvider read={read}>
                <Shown />
            </LanguageProvider>,
        );
        await shown(false);
        expect(read).not.toHaveBeenCalled();
        await shown(true);
        await vi.waitFor(() => expect(screen.getByRole('button').textContent).toBe('Settings'));
        expect(document.documentElement.lang).toBe('en');
        // One that cannot be read leaves the language as it is.
        read.mockRejectedValueOnce(new Error('gradus stopped'));
        await shown(true);
        expect(screen.getByRole('button').textContent).toBe('Settings');
    });
});
