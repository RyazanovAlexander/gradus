// Whether the frame's panel is open, kept in the browser's storage, a convenience of one browser,
// by the owner's remark of 2026-12-14: every item of the panel loads a page of its own, and the
// panel folded on each. The panel opened stays open on the next page, and folded stays folded;
// with nothing kept, or no storage to reach, it is folded, as the mockup draws every screen. This
// file holds no look.

import type { Store } from './store';

/** The key of the panel's state in the browser's storage. */
export const PANEL_KEY = 'gradus.panel';

/** The value kept while the panel is open; with the panel folded nothing is kept. */
const OPEN = 'open';

/** Whether the panel was left open: false for nothing kept, for another value and where the storage cannot be read. */
export function readOpen(store: Store): boolean {
    try {
        return store?.getItem(PANEL_KEY) === OPEN;
    } catch {
        return false;
    }
}

/** Keeps the panel open, or forgets it when folded; a storage that refuses is passed over. */
export function keepOpen(store: Store, open: boolean): void {
    try {
        if (open) {
            store?.setItem(PANEL_KEY, OPEN);
        } else {
            store?.removeItem(PANEL_KEY);
        }
    } catch {
        // The panel stays as it is as long as the page, then.
    }
}
