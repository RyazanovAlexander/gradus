// The theme of the interface in Chromium: the page's, by <html data-theme>, which every screen's
// colours follow, and the settings' again when the browser brings the page back from its cache.
import { act, cleanup, render } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { markTheme, pageTheme, type ReadTheme, useRestoredTheme } from './theme';
import './theme.css';

afterEach(() => {
    cleanup();
});

/** The browser brings the page back, from its cache or not. */
const shown = (persisted: boolean) =>
    act(async () => {
        window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted }));
        await Promise.resolve();
        await Promise.resolve();
    });

function Restoring({ read }: { read: ReadTheme }) {
    useRestoredTheme(read);
    return null;
}

const page = () => getComputedStyle(document.documentElement).getPropertyValue('--page').trim();

describe('the theme of the interface', () => {
    it('is the page’s, dark in any but light', () => {
        expect(pageTheme()).toBe('dark');
        for (const [theme, want] of [
            ['light', 'light'],
            ['dark', 'dark'],
            ['sepia', 'dark'],
        ]) {
            document.documentElement.dataset.theme = theme as string;
            expect(pageTheme()).toBe(want);
        }
    });

    it('turns the colours of the page when marked', () => {
        expect(page()).toBe('#0f1114');
        markTheme('light');
        expect(document.documentElement.dataset.theme).toBe('light');
        expect(page()).toBe('#f7f8fa');
        markTheme('dark');
        expect(page()).toBe('#0f1114');
    });

    it('is read again when the browser brings the page back from its cache, and kept when it cannot be', async () => {
        const read = vi.fn<ReadTheme>(async () => 'light');
        const { unmount } = render(<Restoring read={read} />);
        await shown(false);
        expect(read).not.toHaveBeenCalled();
        await shown(true);
        expect(read).toHaveBeenCalledTimes(1);
        expect(document.documentElement.dataset.theme).toBe('light');
        read.mockRejectedValueOnce(new Error('gone'));
        markTheme('dark');
        await shown(true);
        expect(document.documentElement.dataset.theme).toBe('dark');
        unmount();
        await shown(true);
        expect(read).toHaveBeenCalledTimes(2);
    });
});
