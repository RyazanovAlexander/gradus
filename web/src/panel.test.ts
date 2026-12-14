// Whether the frame's panel is open, kept in a storage of the test's own, in Node.
import { describe, expect, it } from 'vitest';

import { keepOpen, PANEL_KEY, readOpen } from './panel';
import type { Store } from './store';

/** A storage of the test's own. */
function memory(): Store & { items: Map<string, string> } {
    const items = new Map<string, string>();
    return {
        items,
        getItem: (key) => items.get(key) ?? null,
        setItem: (key, value) => void items.set(key, value),
        removeItem: (key) => void items.delete(key),
    };
}

describe('the panel kept', () => {
    it('is folded with nothing kept, open once kept open, and folded again once folded', () => {
        const store = memory();
        expect(readOpen(store)).toBe(false);
        keepOpen(store, true);
        expect(store.items.get(PANEL_KEY)).toBe('open');
        expect(readOpen(store)).toBe(true);
        keepOpen(store, false);
        expect(store.items.has(PANEL_KEY)).toBe(false);
        expect(readOpen(store)).toBe(false);
    });

    it('is folded for a value it did not keep', () => {
        const store = memory();
        for (const kept of ['', 'true', 'closed', 'OPEN']) {
            store.items.set(PANEL_KEY, kept);
            expect(readOpen(store)).toBe(false);
        }
    });

    it('is folded with no storage, or one that refuses, and keeping in either throws nothing', () => {
        expect(readOpen(null)).toBe(false);
        expect(() => keepOpen(null, true)).not.toThrow();
        const refusing: Store = {
            getItem: () => {
                throw new Error('denied');
            },
            setItem: () => {
                throw new Error('full');
            },
            removeItem: () => {
                throw new Error('denied');
            },
        };
        expect(readOpen(refusing)).toBe(false);
        expect(() => keepOpen(refusing, true)).not.toThrow();
        expect(() => keepOpen(refusing, false)).not.toThrow();
    });
});
