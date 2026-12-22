// The filter of the kits by their categories, built from the kits alone.
import { describe, expect, it } from 'vitest';

import type { KitTile } from './api';
import { categoriesOf, choiceAsked, kitsBack, kitsOf, kitsPathOf, own } from './kitCategories';

const languages = { id: 'languages', name: 'Языки программирования' };
const mathematics = { id: 'mathematics', name: 'Математика' };
const databases = { id: 'databases', name: 'Базы данных' };
const design = { id: 'system-design', name: 'Проектирование систем' };

const kit = (id: string, ...categories: KitTile['categories']): KitTile => ({ id, name: id, purpose: id, categories });

const kits = [
    kit('go', languages),
    kit('lean', languages, mathematics),
    kit('python', languages),
    kit('sql', databases),
    kit('system-design', design),
    kit('math', mathematics),
];

describe('the categories of the kits', () => {
    it('are each once, with the number of the kits that name it, most first, then by name', () => {
        expect(categoriesOf(kits, 'ru')).toEqual([
            { id: 'languages', name: 'Языки программирования', count: 3 },
            { id: 'mathematics', name: 'Математика', count: 2 },
            { id: 'databases', name: 'Базы данных', count: 1 },
            { id: 'system-design', name: 'Проектирование систем', count: 1 },
        ]);
    });

    it('are ordered by their names in the language of the interface', () => {
        const english = [
            kit('sql', { id: 'databases', name: 'Databases' }),
            kit('system-design', { id: 'system-design', name: 'Architecture' }),
        ];
        expect(categoriesOf(english, 'en').map(({ id }) => id)).toEqual(['system-design', 'databases']);
    });

    it('are none for no kit', () => {
        expect(categoriesOf([], 'en')).toEqual([]);
    });
});

describe('the kits of a category', () => {
    it('are those that name it, a kit of two categories in both, and all of them for none', () => {
        expect(kitsOf(kits, 'mathematics').map(({ id }) => id)).toEqual(['lean', 'math']);
        expect(kitsOf(kits, 'languages').map(({ id }) => id)).toEqual(['go', 'lean', 'python']);
        expect(kitsOf(kits, null)).toEqual(kits);
        expect(kitsOf(kits, 'cooking')).toEqual([]);
    });

    it('are not the learner’s own, whatever they are now, which a category of the same key is not', () => {
        const mine = kits.map((each, n) => (n < 3 ? each : { ...each, standing: 'unreadable' as const }));
        const named = [...mine, kit('x', { id: 'own', name: 'Свои' })];
        expect(kitsOf(named, own).map(({ id }) => id)).toEqual(['sql', 'system-design', 'math']);
        expect(kitsOf(named, 'own').map(({ id }) => id)).toEqual(['x']);
        expect(kitsOf(kits, own)).toEqual([]);
    });
});

describe('the address of the page of kits', () => {
    it('names the category it shows, and reads it back', () => {
        expect(kitsPathOf(null)).toBe('/kits');
        expect(kitsPathOf('system-design')).toBe('/kits?category=system-design');
        expect(kitsPathOf('a b&c')).toBe('/kits?category=a%20b%26c');
        expect(choiceAsked('?category=a%20b%26c')).toBe('a b&c');
        expect(choiceAsked('?category=languages&x=1')).toBe('languages');
        expect(choiceAsked('')).toBeNull();
        expect(choiceAsked('?category=')).toBeNull();
        expect(choiceAsked('?page=2')).toBeNull();
    });

    it('names the learner’s own kits apart from a category of any key', () => {
        expect(kitsPathOf(own)).toBe('/kits?own');
        expect(choiceAsked('?own')).toBe(own);
        expect(choiceAsked('?own=')).toBe(own);
        const long = `own&category=x#?%/${'я'.repeat(500)}`;
        for (const key of ['own', long]) {
            expect(choiceAsked(new URL(kitsPathOf(key), 'http://x').search)).toBe(key);
        }
    });
});

describe('the way back from a kit', () => {
    const origin = 'http://127.0.0.1:8158';

    it('returns to the category the page of kits showed, of this origin alone', () => {
        expect(kitsBack(`${origin}/kits?category=databases`, origin)).toBe('/kits?category=databases');
        expect(kitsBack(`${origin}/kits?own`, origin)).toBe('/kits?own');
        expect(kitsBack(`${origin}/kits`, origin)).toBe('/kits');
        expect(kitsBack(`${origin}/kits?category=`, origin)).toBe('/kits');
    });

    it('returns to all the kits from anywhere else, or from nowhere', () => {
        expect(kitsBack('', origin)).toBe('/kits');
        expect(kitsBack(`${origin}/courses`, origin)).toBe('/kits');
        expect(kitsBack(`${origin}/kits/go?category=databases`, origin)).toBe('/kits');
        expect(kitsBack('http://127.0.0.1:9999/kits?category=databases', origin)).toBe('/kits');
    });
});
