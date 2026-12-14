// The tests in the browser draw the screens in Russian, the language the mockup was drawn in and
// most of them say their words in: the page is given in it, as gradus gives it with Russian in the
// settings. A test in English gives the page its own language, inEnglish, and the page is Russian
// again after each test; noRussianWords then says that the screen shows none of the Russian words
// of the interface, so that none was left untranslated. The page is dark, the theme with none
// chosen, and dark again after a test that turned it light. The browser's storage is empty as each
// test begins: what one kept, the panel open or the width of the chat, does not reach the next, of
// its file or of another.
import { afterEach, beforeEach, expect } from 'vitest';

import { texts } from './i18n';

// A screen a test file draws as it is imported, as main.tsx does, is drawn in it too.
document.documentElement.lang = 'ru';

beforeEach(() => {
    document.documentElement.lang = 'ru';
    window.localStorage.clear();
});

afterEach(() => {
    document.documentElement.lang = 'ru';
    delete document.documentElement.dataset.theme;
});

/** Gives the page the language English, for the screens drawn after it. */
export function inEnglish(): void {
    document.documentElement.lang = 'en';
}

/** The words of a dictionary that are words, not a function of a value. */
function wordsOf(value: unknown): string[] {
    if (typeof value === 'string') {
        return [value.trim()];
    }
    if (typeof value === 'object' && value !== null) {
        return Object.values(value).flatMap(wordsOf);
    }
    return [];
}

/**
 * The Russian words of the interface that are not the same in English; but for the requests of the
 * examples, which a course created from one is named by, as data.
 */
const russian = (() => {
    const english = new Set(wordsOf(texts.en));
    const requests = new Set(texts.ru.start.examples.map((example) => example.request));
    return new Set(wordsOf(texts.ru).filter((word) => word !== '' && !english.has(word) && !requests.has(word)));
})();

/**
 * Says that the screen under `root` shows none of the Russian words of the interface: as the text of
 * an element of its own, or as what it names to a screen reader, its title or its placeholder.
 */
export function noRussianWords(root: Element = document.body): void {
    const found: string[] = [];
    for (const element of [root, ...root.querySelectorAll('*')]) {
        const own = [...element.childNodes]
            .filter((node) => node.nodeType === Node.TEXT_NODE)
            .map((node) => node.textContent ?? '')
            .join('')
            .trim();
        const said = ['aria-label', 'title', 'placeholder'].map((name) => element.getAttribute(name)?.trim() ?? '');
        for (const word of [own, ...said]) {
            if (russian.has(word)) {
                found.push(word);
            }
        }
    }
    expect(found).toEqual([]);
}
