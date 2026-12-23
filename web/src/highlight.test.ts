// The language a block of the tutor's code is highlighted in, by the library's names, and its tokens
// (highlight.ts).
import type { HighlightToken } from '@tanstack/highlight/core';
import { describe, expect, it, vi } from 'vitest';

import { highlighterLoaded, loadHighlighter, namesLanguage, tokensOf, whenLoaded } from './highlight';

/** The pieces of tokens that have a class: the class and the text of each. */
const classed = (tokens: HighlightToken[] | null) =>
    tokens?.filter((token) => token.className !== undefined).map((token) => [token.className, token.value]);

describe('namesLanguage', () => {
    it('says that a block worth highlighting names a language, in any case', () => {
        expect(['go', 'rust', 'Python', 'ts', 'nosuch'].map(namesLanguage)).toEqual(Array(5).fill(true));
    });

    it('says that a block with no language, of text, or a transcript of a console, is drawn as it is, with nothing loaded', () => {
        // TanStack Markdown calls the language of a block that names none plaintext.
        expect(['plaintext', 'text', 'TXT', 'console', 'Console', '', ' '].map(namesLanguage)).toEqual(
            Array(7).fill(false),
        );
    });
});

describe('loadHighlighter', () => {
    it('loads the languages once, and gives the highlighter loaded after', async () => {
        const first = loadHighlighter();
        expect(loadHighlighter()).toBe(first);
        const highlighter = await first;
        expect(highlighterLoaded()).toBe(highlighter);
        expect(await loadHighlighter()).toBe(highlighter);
    });

    it('gives the highlighter at once to what waits for it once it is loaded', async () => {
        const highlighter = await loadHighlighter();
        const got = vi.fn();
        whenLoaded(got)();
        expect(got).toHaveBeenCalledWith(highlighter);
    });

    it('tries again on the next call when the chunk could not be had', async () => {
        vi.resetModules();
        let refuse = true;
        vi.doMock('@tanstack/highlight/languages', async (original) => {
            if (refuse) {
                throw new Error('the chunk could not be had');
            }
            return original();
        });
        try {
            const fresh = await import('./highlight');
            // A block drawn before the load failed, and one gone before a load succeeds.
            const drawn = vi.fn();
            fresh.whenLoaded(drawn);
            const gone = vi.fn();
            const stop = fresh.whenLoaded(gone);
            await expect(fresh.loadHighlighter()).rejects.toThrow();
            expect(fresh.highlighterLoaded()).toBeNull();
            expect(drawn).not.toHaveBeenCalled();
            stop();
            refuse = false;
            vi.resetModules();
            const again = await fresh.loadHighlighter();
            expect(fresh.highlighterLoaded()).toBe(again);
            expect(drawn).toHaveBeenCalledExactlyOnceWith(again);
            expect(gone).not.toHaveBeenCalled();
        } finally {
            vi.doUnmock('@tanstack/highlight/languages');
            vi.resetModules();
        }
    });
});

describe('tokensOf', async () => {
    const highlighter = await loadHighlighter();
    const tokens = (lang: string, code: string) => tokensOf(highlighter, lang, code);

    it('highlights any language the library has, by its names and its aliases', () => {
        const rust = 'fn main() { let n = 1; }';
        expect(classed(tokens('rust', rust))).toEqual([
            ['keyword', 'fn'],
            ['function', 'main'],
            ['keyword', 'let'],
            ['operator', '='],
            ['number', '1'],
        ]);
        expect(tokens('rs', rust)).toEqual(tokens('rust', rust));
        expect(tokens('RUST', rust)).toEqual(tokens('rust', rust));

        const python = 'def f(x):\n    return None';
        expect(classed(tokens('python', python))).toEqual([
            ['keyword', 'def'],
            ['function', 'f'],
            ['keyword', 'return'],
            ['literal', 'None'],
        ]);
        expect(tokens('py', python)).toEqual(tokens('python', python));

        const ts = 'const n: number = 1;';
        expect(classed(tokens('ts', ts))).toEqual([
            ['keyword', 'const'],
            ['type', 'number'],
            ['number', '1'],
        ]);
        expect(tokens('typescript', ts)).toEqual(tokens('ts', ts));
    });

    it('gives the code whole, each piece with the class of its token', () => {
        const code = 'func normalize(s string) string {\n\treturn ""\n}';
        const go = tokens('go', code);
        expect(go?.map((token) => token.value).join('')).toBe(code);
        expect(classed(go)).toEqual([
            ['keyword', 'func'],
            ['function', 'normalize'],
            ['type', 'string'],
            ['type', 'string'],
            ['keyword', 'return'],
            ['string', '""'],
        ]);
        expect(tokens('golang', code)).toEqual(go);
    });

    it('marks the command and the quoted words of the shell, by any of its names', () => {
        const code = "go tool pprof -list 'normalize' cpu.out";
        expect(classed(tokens('sh', code))).toEqual([
            ['command', 'go'],
            ['string', "'normalize'"],
        ]);
        expect(['bash', 'shell', 'zsh'].map((lang) => tokens(lang, code))).toEqual(Array(3).fill(tokens('sh', code)));
    });

    it('highlights Lean by the definition of gradus, only while the library has none', async () => {
        const languages = Object.values(await import('@tanstack/highlight/languages'));
        // Once the library has Lean, lean.ts goes.
        expect(languages.flatMap(({ name, aliases = [] }) => [name, ...aliases])).not.toContain('lean');
        const code = 'example : 1 = 1 := by rfl';
        expect(classed(tokens('lean', code))).toEqual([
            ['keyword', 'example'],
            ['number', '1'],
            ['number', '1'],
            ['keyword', 'by'],
            ['keyword', 'rfl'],
        ]);
        expect(['lean4', 'Lean'].map((lang) => tokens(lang, code))).toEqual(Array(2).fill(tokens('lean', code)));
    });

    it('draws as it is a block that names no language, even one that looks like Go', () => {
        expect(tokens('plaintext', 'package main\n\nfunc main() {}')).toBeNull();
        expect(tokens('plaintext', 'go test -race ./...')).toBeNull();
    });

    it('draws as it is a block of text, a transcript of a console, and a language the library does not know', () => {
        expect(tokens('text', 'func main() {}')).toBeNull();
        expect(tokens('plain text', 'func main() {}')).toBeNull();
        expect(tokens('txt', 'func main() {}')).toBeNull();
        expect(tokens('console', '$ go test ./...\nok  \texample.com/x\t0.01s\nPASS')).toBeNull();
        expect(tokens('nosuch', 'fn main() {}')).toBeNull();
        // A name of Object's is no language either.
        expect(['constructor', '__proto__', 'toString'].map((lang) => tokens(lang, 'x'))).toEqual([null, null, null]);
    });
});
