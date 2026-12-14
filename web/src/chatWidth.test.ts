// The bounds of the chat's width beside the lesson, its steps from the keyboard, and the width kept
// in a storage of the test's own, in Node.
import { describe, expect, it, vi } from 'vitest';

import { bounds, CHAT_MIN, clamp, IDE_MIN, KEY, keepWidth, keyed, readWidth, STEP } from './chatWidth';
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

describe('bounds and clamp', () => {
    it('hold the chat between its least width and what leaves the IDE its own', () => {
        expect(bounds(1376)).toEqual({ min: CHAT_MIN, max: 1376 - IDE_MIN });
        expect(clamp(100, 1376)).toBe(CHAT_MIN);
        expect(clamp(5000, 1376)).toBe(1376 - IDE_MIN);
        expect(clamp(500.4, 1376)).toBe(500);
        // A row too narrow for both: the chat keeps its least width.
        expect(bounds(600)).toEqual({ min: CHAT_MIN, max: CHAT_MIN });
        expect(clamp(700, 600)).toBe(CHAT_MIN);
    });
});

describe('keyed', () => {
    it('widens the chat by the arrow to the left, narrows it by the one to the right, and goes to the bounds', () => {
        expect(keyed('ArrowLeft', 400, 1376)).toBe(400 + STEP);
        expect(keyed('ArrowRight', 400, 1376)).toBe(400 - STEP);
        expect(keyed('ArrowRight', CHAT_MIN, 1376)).toBe(CHAT_MIN);
        expect(keyed('ArrowLeft', 1376 - IDE_MIN, 1376)).toBe(1376 - IDE_MIN);
        expect(keyed('Home', 500, 1376)).toBe(CHAT_MIN);
        expect(keyed('End', 500, 1376)).toBe(1376 - IDE_MIN);
        expect(keyed('Enter', 500, 1376)).toBeNull();
    });
});

describe('readWidth and keepWidth', () => {
    it('keep the width, and forget it', () => {
        const store = memory();
        expect(readWidth(store)).toBeNull();
        keepWidth(store, 560);
        expect(store.items.get(KEY)).toBe('560');
        expect(readWidth(store)).toBe(560);
        keepWidth(store, null);
        expect(store.items.has(KEY)).toBe(false);
    });

    it('take no width that is not one', () => {
        const store = memory();
        for (const kept of ['', 'wide', '-5', '0', 'Infinity']) {
            store.items.set(KEY, kept);
            expect(readWidth(store)).toBeNull();
        }
    });

    it('pass over a storage that is not there, or throws', () => {
        expect(readWidth(null)).toBeNull();
        keepWidth(null, 500);
        const refusing: Store = {
            getItem: vi.fn(() => {
                throw new Error('SecurityError');
            }),
            setItem: vi.fn(() => {
                throw new Error('QuotaExceededError');
            }),
            removeItem: vi.fn(() => {
                throw new Error('SecurityError');
            }),
        };
        expect(readWidth(refusing)).toBeNull();
        expect(() => keepWidth(refusing, 500)).not.toThrow();
        expect(() => keepWidth(refusing, null)).not.toThrow();
    });
});
