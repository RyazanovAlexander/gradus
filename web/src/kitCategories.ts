// The filter of the kits by their categories (DECISIONS.md, entry 41): gradus knows no category by
// its name, so the filter is built from the categories the kits name. A category is one by its key,
// which every kit that names it names alike; the page of kits names the category it shows in its
// address, `?category=` and the key, so that the browser's back from a kit returns to it.

import type { KitTile } from './api';
import type { Language } from './language';
import { kitsPath } from './paths';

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

/** The kits of the category, or all of them for none. */
export function kitsOf(kits: readonly KitTile[], category: string | null): KitTile[] {
    return category === null ? [...kits] : kits.filter((kit) => kit.categories.some(({ id }) => id === category));
}

/** The category the address of the page asks for, `?category=`; null for none. */
export function categoryAsked(search: string): string | null {
    const asked = new URLSearchParams(search).get('category');
    return asked === null || asked === '' ? null : asked;
}

/** The address of the page of kits that shows the category, or all the kits for none. */
export function kitsPathOf(category: string | null): string {
    return category === null ? kitsPath : `${kitsPath}?category=${encodeURIComponent(category)}`;
}

/**
 * The way back from a kit's page to the kits: the page of kits the learner came from, of this
 * origin, with the category it showed, or all the kits when they came from elsewhere.
 */
export function kitsBack(referrer: string, origin: string): string {
    if (!URL.canParse(referrer)) {
        return kitsPath;
    }
    const came = new URL(referrer);
    return came.origin === origin && came.pathname === kitsPath ? kitsPathOf(categoryAsked(came.search)) : kitsPath;
}
