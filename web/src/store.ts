// The browser's local storage, which keeps the conveniences of one browser: the width of the panel
// beside the lesson (chatWidth.ts) and whether the frame's panel is open (panel.ts). A storage that
// cannot be reached, as in a private window, is none, and each convenience falls back to its default.

/** The storage of the browser, or none: one that cannot be reached, as in a private window, is none. */
export type Store = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'> | null;

/** The browser's local storage, or null where reaching it throws. */
export function browserStore(): Store {
    try {
        return window.localStorage;
    } catch {
        return null;
    }
}
