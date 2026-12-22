// The contents of a file of a kit of the learner's own, before they confirm it (DECISIONS.md, entry 45):
// a character that is not seen may hide what a file does, or show it in another order, so the card shows
// it by its code. Which are not seen is the rule of the server, notSeen of kits/own.go: a character of
// control or of format, a break of a line or of a paragraph, and one Unicode has a program draw as
// nothing, a selector of a variation among them, but for the end of a line, for the tab, and for the mark
// of the byte order an editor may write first.

/** A piece of a text: as it is, or the codes of characters that are not seen, U+202E. */
export type Piece = { text: string; unseen: boolean };

const notSeen = /(?:(?![\n\t])[\p{Cc}\p{Cf}\p{Zl}\p{Zp}\p{Default_Ignorable_Code_Point}])+/gu;

const code = (character: string) => `U+${(character.codePointAt(0) ?? 0).toString(16).toUpperCase().padStart(4, '0')}`;

/** The most codes in a row that are written one by one: a longer row is its first codes and its length. */
const ROW = 8;

/** The text in pieces, each row of characters that are not seen one piece. */
export function pieces(text: string): Piece[] {
    const found: Piece[] = [];
    let at = 0;
    for (const match of text.matchAll(notSeen)) {
        if (match.index > at) {
            found.push({ text: text.slice(at, match.index), unseen: false });
        }
        const row = Array.from(match[0]);
        const codes = row.slice(0, ROW).map(code).join(' ');
        found.push({ text: row.length > ROW ? `${codes} … ×${row.length}` : codes, unseen: true });
        at = match.index + match[0].length;
    }
    if (at < text.length) {
        found.push({ text: text.slice(at), unseen: false });
    }
    return found;
}

/** How many lines a part of a long text has, so that the browser draws only the parts in sight. */
const LINES = 200;

/**
 * The text in parts of whole lines, which together are the text with its ends of lines, \r\n told as \n,
 * and with no mark of the byte order before it.
 */
export function chunksOf(text: string): string[] {
    const lines = text
        .replace(/^\uFEFF/, '')
        .replaceAll('\r\n', '\n')
        .split('\n');
    const chunks: string[] = [];
    for (let i = 0; i < lines.length; i += LINES) {
        const rest = i + LINES < lines.length ? '\n' : '';
        chunks.push(lines.slice(i, i + LINES).join('\n') + rest);
    }
    return chunks;
}
