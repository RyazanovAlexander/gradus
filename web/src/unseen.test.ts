// The contents of a file of a kit as the card shows them: which characters are not seen, and how they and
// a long text are told.
import { describe, expect, it } from 'vitest';

import { chunksOf, pieces } from './unseen';

describe('pieces', () => {
    it('leaves a text whose every character is seen as it is, its ends of lines and tabs too', () => {
        const text = 'main = hspec $ do\n\tit "работает 🙂" pass\n';
        expect(pieces(text)).toEqual([{ text, unseen: false }]);
        expect(pieces('')).toEqual([]);
    });

    it('tells each character that is not seen by its code, where it stands', () => {
        expect(pieces('a\u202eb\u200b')).toEqual([
            { text: 'a', unseen: false },
            { text: 'U+202E', unseen: true },
            { text: 'b', unseen: false },
            { text: 'U+200B', unseen: true },
        ]);
        // Of control, of format, a break of a line and of a paragraph, one past the first plane, and those
        // drawn as nothing: the selectors of a variation, the fillers of Hangul, the joiner of graphemes.
        for (const [character, code] of [
            ['\u0000', 'U+0000'],
            ['\r', 'U+000D'],
            ['\u001b', 'U+001B'],
            ['\u00ad', 'U+00AD'],
            ['\u2028', 'U+2028'],
            ['\u2029', 'U+2029'],
            ['\u{e0041}', 'U+E0041'],
            ['\ufe00', 'U+FE00'],
            ['\u{e0100}', 'U+E0100'],
            ['\u3164', 'U+3164'],
            ['\u115f', 'U+115F'],
            ['\u034f', 'U+034F'],
        ]) {
            expect(pieces(character ?? '')).toEqual([{ text: code, unseen: true }]);
        }
    });

    it('tells a row of them in one piece, a long one by its first and its length', () => {
        expect(pieces('\u200b\u202e')).toEqual([{ text: 'U+200B U+202E', unseen: true }]);
        const [piece, ...others] = pieces('\u200b'.repeat(1000));
        expect(others).toEqual([]);
        expect(piece?.text).toBe(`${Array(8).fill('U+200B').join(' ')} … ×1000`);
    });
});

describe('chunksOf', () => {
    it('gives a short text whole, with no mark of the byte order and \\r\\n as \\n', () => {
        expect(chunksOf('\ufeffa\r\nb\n')).toEqual(['a\nb\n']);
        expect(chunksOf('')).toEqual(['']);
    });

    it('parts a long text by whole lines, which together are the text', () => {
        const text = Array.from({ length: 450 }, (_, i) => `line ${i}`).join('\n');
        const chunks = chunksOf(text);
        expect(chunks).toHaveLength(3);
        expect(chunks.join('')).toBe(text);
        expect(chunks[1]?.startsWith('line 200\n')).toBe(true);
    });
});
