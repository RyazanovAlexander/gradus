// The language a block of the tutor's code is highlighted in, and its tokens (highlight.ts).
import { describe, expect, it } from 'vitest';

import { languageOf, tokensOf } from './highlight';

describe('languageOf', () => {
    it('takes the language the block names, Go or the shell, in any case', () => {
        expect(['go', 'golang', 'Go'].map((lang) => languageOf(lang, 'x'))).toEqual(['go', 'go', 'go']);
        expect(['sh', 'shell', 'bash', 'zsh', 'SH'].map((lang) => languageOf(lang, 'x'))).toEqual(
            Array(5).fill('shell'),
        );
    });

    it('highlights no other language the block names, even when it looks like Go', () => {
        expect(languageOf('python', 'import os')).toBeNull();
        expect(languageOf('text', 'func main() {}')).toBeNull();
        // A transcript of a console holds output beside its commands.
        expect(languageOf('console', '$ go test ./...\nPASS')).toBeNull();
        // A name of Object's is no language either.
        expect(['constructor', '__proto__', 'toString'].map((lang) => languageOf(lang, 'x'))).toEqual([
            null,
            null,
            null,
        ]);
    });

    it('guesses Go in a block that names no language, by a keyword at the head of a line or :=', () => {
        expect(languageOf('plaintext', 'package main')).toBe('go');
        expect(languageOf('plaintext', '// Inc adds one.\nfunc (c *Counter) Inc() {')).toBe('go');
        expect(languageOf('plaintext', '\ttype Counter struct{}')).toBe('go');
        expect(languageOf('plaintext', 'n := len(xs)')).toBe('go');
        expect(languageOf('plaintext', 'import (\n\t"sync"\n)')).toBe('go');
        expect(languageOf('plaintext', 'const limit = 3')).toBe('go');
        expect(languageOf('plaintext', 'var mu sync.Mutex')).toBe('go');
    });

    it('guesses the shell by a known command at the head of the first line', () => {
        expect(languageOf('plaintext', "go test -run='^$' -bench=TopWords -benchmem -cpuprofile cpu.out")).toBe(
            'shell',
        );
        expect(languageOf('plaintext', '\n  go tool pprof -top cpu.out\ngo tool pprof -list x cpu.out')).toBe('shell');
        expect(languageOf('plaintext', 'make')).toBe('shell');
    });

    it('leaves the output of a command, a transcript, what only looks like Go, and an empty block as they are', () => {
        expect(
            languageOf('plaintext', '      flat  flat%   sum%        cum   cum%\n     1.17s 38.24% 38.24%'),
        ).toBeNull();
        expect(languageOf('plaintext', 'gopher: ok')).toBeNull();
        expect(languageOf('plaintext', '$ go test ./...\nok  \texample.com/x\t0.01s\nPASS')).toBeNull();
        expect(languageOf('plaintext', 'type: service\nname: gradus')).toBeNull();
        expect(languageOf('plaintext', 'CFLAGS:=-O2')).toBeNull();
        expect(languageOf('plaintext', '')).toBeNull();
    });

    it('guesses in a time in line with the block, however many blank lines and blanks it holds', () => {
        const started = performance.now();
        expect(languageOf('plaintext', `${'\n'.repeat(50_000)}x`)).toBeNull();
        expect(languageOf('plaintext', `x${' '.repeat(50_000)}y`)).toBeNull();
        expect(languageOf('plaintext', `${'\n'.repeat(50_000)}func main() {}`)).toBe('go');
        expect(performance.now() - started).toBeLessThan(200);
    });
});

describe('tokensOf', () => {
    it('gives the code whole, each piece with the class of its token', () => {
        const code = 'func normalize(s string) string {\n\treturn ""\n}';
        const tokens = tokensOf(code, 'go');
        expect(tokens.map((token) => token.value).join('')).toBe(code);
        expect(
            tokens.filter((token) => token.className !== undefined).map((token) => [token.className, token.value]),
        ).toEqual([
            ['keyword', 'func'],
            ['function', 'normalize'],
            ['type', 'string'],
            ['type', 'string'],
            ['keyword', 'return'],
            ['string', '""'],
        ]);
    });

    it('marks the command and the quoted words of the shell', () => {
        const tokens = tokensOf("go tool pprof -list 'normalize' cpu.out", 'shell');
        expect(
            tokens.filter((token) => token.className !== undefined).map((token) => [token.className, token.value]),
        ).toEqual([
            ['command', 'go'],
            ['string', "'normalize'"],
        ]);
    });
});
