// The filter of the kits (DECISIONS.md, entries 41 and 45): the learner's own, and the kits of a category.
// gradus knows no category by its name, so the filter is built from the categories the kits name. A
// category is one by its key, which every kit that names it names alike; the page of kits names what it
// shows in its address, `?own`, or `?category=` and the key, so that the browser's back from a kit returns
// to it, and a category of any key is not taken for the learner's own kits.

import type { KitTile } from './api';
import type { Language } from './language';
import { kitsPath } from './paths';

/** The learner's own kits as a choice of the filter: no key of a category, whatever the key. */
export const own: unique symbol = Symbol('own');

/** What the page of kits shows: the learner's own, the category of the key, or all the kits for null. */
export type Choice = typeof own | string | null;

/** A button of the filter: a category, its name and how many kits name it. */
export type CategoryFilter = { id: string; name: string; count: number };

/**
 * The categories of the kits, each once, by the number of the kits that name it, most first, then
 * by its name in the language of the interface.
 */
export function categoriesOf(kits: readonly KitTile[], language: Language): CategoryFilter[] {
    const found = new Map<string, CategoryFilter>();
    for (const kit of kits) {
        for (const category of kit.categories) {
            const was = found.get(category.id);
            found.set(category.id, { id: category.id, name: was?.name ?? category.name, count: (was?.count ?? 0) + 1 });
        }
    }
    return [...found.values()].sort((a, b) => b.count - a.count || a.name.localeCompare(b.name, language));
}

/** The kits of the choice. */
export function kitsOf(kits: readonly KitTile[], choice: Choice): KitTile[] {
    if (choice === null) {
        return [...kits];
    }
    return choice === own ? kits.filter(isOwn) : kits.filter((kit) => kit.categories.some(({ id }) => id === choice));
}

/** Whether the kit is of the learner's own. */
export function isOwn(kit: KitTile): boolean {
    return kit.standing !== undefined;
}

/** The choice the address of the page asks for, `?own` or `?category=`; null for none. */
export function choiceAsked(search: string): Choice {
    const asked = new URLSearchParams(search);
    return asked.has('own') ? own : asked.get('category') || null;
}

/** The address of the page of kits that shows the choice. */
export function kitsPathOf(choice: Choice): string {
    if (choice === null) {
        return kitsPath;
    }
    return choice === own ? `${kitsPath}?own` : `${kitsPath}?category=${encodeURIComponent(choice)}`;
}

/**
 * The way back from a kit's page to the kits: the page of kits the learner came from, of this
 * origin, with what it showed, or all the kits when they came from elsewhere.
 */
export function kitsBack(referrer: string, origin: string): string {
    if (!URL.canParse(referrer)) {
        return kitsPath;
    }
    const came = new URL(referrer);
    return came.origin === origin && came.pathname === kitsPath ? kitsPathOf(choiceAsked(came.search)) : kitsPath;
}
