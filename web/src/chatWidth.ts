// The width of the panel beside the lesson — the tasks and the chat, the chat's width before
// 2026-12-13 —, which the learner sets by the separator between the main area and the panel, by
// the owner's wish of 2026-12-10: its bounds, its steps from the keyboard, and the
// width kept in the browser's storage, a convenience of one browser. This file holds no look.

/** The narrowest the chat goes: its cards, its ready replies and its field still fit. */
export const CHAT_MIN = 320;

/** The narrowest the IDE beside the chat goes: the chat grows no wider than leaves it so much. */
export const IDE_MIN = 400;

/** How far one press of an arrow moves the separator. */
export const STEP = 16;

/** The key of the width kept in the browser's storage. */
export const KEY = 'gradus.chat-width';

/** The bounds of the chat's width in a row `row` px wide: the least, and the most that leaves the IDE IDE_MIN. */
export function bounds(row: number): { min: number; max: number } {
    return { min: CHAT_MIN, max: Math.max(CHAT_MIN, row - IDE_MIN) };
}

/** The width held to the bounds of the row, a whole number of pixels. */
export function clamp(width: number, row: number): number {
    const { min, max } = bounds(row);
    return Math.round(Math.min(Math.max(width, min), max));
}

/**
 * The width a key on the separator gives, from the width `width` in a row `row` px wide; null for a
 * key that is not the separator's. The chat is on the right: the arrow to the left widens it.
 */
export function keyed(key: string, width: number, row: number): number | null {
    const { min, max } = bounds(row);
    switch (key) {
        case 'ArrowLeft':
            return clamp(width + STEP, row);
        case 'ArrowRight':
            return clamp(width - STEP, row);
        case 'Home':
            return min;
        case 'End':
            return max;
        default:
            return null;
    }
}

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

/** The width kept, or null for none, for one not a width, and where the storage cannot be read. */
export function readWidth(store: Store): number | null {
    try {
        const kept = Number(store?.getItem(KEY) ?? Number.NaN);
        return Number.isFinite(kept) && kept > 0 ? kept : null;
    } catch {
        return null;
    }
}

/** Keeps the width, or forgets it for null; a storage that refuses is passed over. */
export function keepWidth(store: Store, width: number | null): void {
    try {
        if (width === null) {
            store?.removeItem(KEY);
        } else {
            store?.setItem(KEY, String(width));
        }
    } catch {
        // The width lasts as long as the page, then.
    }
}
