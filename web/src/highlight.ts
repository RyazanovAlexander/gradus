// The highlighting of a block of code of the tutor's text, as DECISIONS.md, entry 24, decided on
// 2026-12-14 and amended on 2026-12-16: TanStack Highlight splits the code into tokens, and Code.tsx
// draws them into elements of React — the library's HTML of a string is never taken. A block is
// highlighted in the language it names, any language the library has, by the library's own names
// and aliases: gradus holds no list of languages, and defines one the library has not, Lean
// (lean.ts), until it has. The library's core, all its languages and that one are chunks of the
// build, loaded together once, when the first block that names a language is drawn; the first screen
// loads none.
//
// A block that names no language is drawn as it is, as is one whose name the library does not know,
// one named text, and one named console: a transcript of commands with their output, which the library takes for
// the shell and whose output its tokens would draw as commands line by line.
import type { Highlighter, HighlightToken } from '@tanstack/highlight/core';

/** What TanStack Markdown calls the language of a block that names none. */
const NONE = 'plaintext';

/** The language the library falls back to, which has no tokens: a name it does not know comes to it. */
const PLAIN = 'plaintext';

/**
 * The names of a block drawn as it is, with nothing loaded: none, the library's names of plain text
 * the teacher's prompt names, and a transcript of a console.
 */
const PLAIN_NAMES = new Set([NONE, '', 'text', 'txt', 'console']);

/** Whether a block named `lang` may be highlighted at all: whether drawing it is worth the load. */
export function namesLanguage(lang: string): boolean {
    return !PLAIN_NAMES.has(lang.trim().toLowerCase());
}

let loading: Promise<Highlighter> | null = null;
let loaded: Highlighter | null = null;

/** What waits for the highlighter: the blocks drawn before it was loaded. */
const waiting = new Set<(highlighter: Highlighter) => void>();

/**
 * Calls `then` with the highlighter once it is loaded, by whichever block's load: a block drawn while
 * a load failed is highlighted when a later one succeeds; at once when it is loaded already. Returns
 * what stops the wait.
 */
export function whenLoaded(then: (highlighter: Highlighter) => void): () => void {
    if (loaded !== null) {
        then(loaded);
        return () => undefined;
    }
    waiting.add(then);
    return () => {
        waiting.delete(then);
    };
}

/**
 * The highlighter of all the library's languages and of Lean, loaded once; a load that failed is tried again by
 * the next call, so that a block drawn later is highlighted when the chunk can be had.
 */
export function loadHighlighter(): Promise<Highlighter> {
    loading ??= Promise.all([
        import('@tanstack/highlight/core'),
        import('@tanstack/highlight/languages'),
        import('./lean'),
    ]).then(
        ([core, languages, { lean }]) => {
            const highlighter = core.createHighlighter({ languages: [...Object.values(languages), lean] });
            loaded = highlighter;
            for (const then of waiting) {
                then(highlighter);
            }
            waiting.clear();
            return highlighter;
        },
        (error: unknown) => {
            loading = null;
            throw error;
        },
    );
    return loading;
}

/** The highlighter once it is loaded, or null before. */
export function highlighterLoaded(): Highlighter | null {
    return loaded;
}

/**
 * The tokens of `code` in the language the block names, `lang`: the code whole, each piece with the
 * class of its token or none; null when the block is drawn as it is.
 */
export function tokensOf(highlighter: Highlighter, lang: string, code: string): HighlightToken[] | null {
    if (!namesLanguage(lang)) {
        return null;
    }
    const language = highlighter.normalizeLanguage(lang);
    return language === PLAIN ? null : highlighter.tokenize(code, { lang: language }).tokens;
}
