// The theme of the interface (DECISIONS.md, entry 24): dark, the one with none chosen, or light,
// kept in the settings of gradus. The server writes it into <html data-theme> of the page it gives,
// so the first paint is in it, with no request; the page of the settings changes it in place, and
// every screen with it, since their colours are theme.css's, by <html data-theme>. A page the
// browser brings back from its cache asks the settings again: the theme may have changed while it
// was away. The IDE of the lesson and the code in the chat take the theme too.
import { useEffect } from 'react';

/** A theme of the interface. */
export type Theme = 'dark' | 'light';

export const themes: readonly Theme[] = ['dark', 'light'];

/** The theme the page was given in, <html data-theme>; dark with no page, or in any other. */
export function pageTheme(): Theme {
    return typeof document !== 'undefined' && document.documentElement.dataset.theme === 'light' ? 'light' : 'dark';
}

/** Makes the theme the page's, <html data-theme>, while there is a page: every screen turns to it. */
export function markTheme(theme: Theme): void {
    if (typeof document !== 'undefined') {
        document.documentElement.dataset.theme = theme;
    }
}

/** Reads the theme the settings keep. */
export type ReadTheme = () => Promise<Theme>;

/**
 * When the browser brings the page back from its cache, reads the theme the settings keep, by
 * `read`, and makes it the page's; a page that cannot read it keeps its own.
 */
export function useRestoredTheme(read: ReadTheme): void {
    useEffect(() => {
        const restored = (event: PageTransitionEvent) => {
            if (event.persisted) {
                read().then(markTheme, () => {});
            }
        };
        window.addEventListener('pageshow', restored);
        return () => window.removeEventListener('pageshow', restored);
    }, [read]);
}
