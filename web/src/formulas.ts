// Where the formulas of the tutor's text are, as DECISIONS.md, entry 24, decided on 2026-12-23: LaTeX
// between $…$ or \(…\) within a line, and between $$…$$ or, on lines of its own, \[…\]. The parser of
// the Markdown asks this file at each dollar and backslash that is not in code, and at each block; it
// answers with the formula or leaves the text as it is. A dollar is money, a variable of the shell or
// a formula, and nothing but the text around it says which: formulaAt holds the rules.
//
// Nothing here draws: Formula.tsx does.
import type { BlockParseContext, InlineParseContext, MarkdownExtension } from '@tanstack/markdown';

/** The element a formula is in the parsed text, which Markdown.tsx draws by Formula.tsx. */
export const FORMULA = 'md-formula';

/** How a formula stands: within a line, on its own, or on its own and not closed yet, as the model writes it. */
export type Display = 'inline' | 'block' | 'open';

/** A formula of the text: its LaTeX, how it stands, and the text it was read from, its marks among it. */
export type FormulaOf = { tex: string; display: Display; source: string };

/** The longest formula looked for, within a line, on its own there, and on lines of its own: past it a mark that nothing closes is text. */
const LONGEST_INLINE = 500;
const LONGEST_BLOCK = 4000;
const LONGEST_LINES = 100;

/**
 * An amount and somewhere after it a word, "20,000 and", "5/month or", "5 (≈450) до": money, whatever
 * closes it. A word is of letters other than Latin and Greek, or Latin ones by themselves, not a product, "2ab".
 */
const MONEY = /^\d[^\\]*?(?:[^\P{L}A-Za-z\p{Script=Greek}]{2,}|[\s(][A-Za-z]{2,}(?=$|[\s,.;:)]))/u;

/** What stands before a dollar that opens nothing, and after one that closes nothing: a word of Latin letters goes on there. */
const WORD_BEFORE = /[A-Za-z0-9_]/;
const WORD_AFTER = /^(?!(?:th|st|nd|rd|s)\b)[A-Za-z0-9_({]/;

/** What a formula has and a sentence has not: a sign of LaTeX, or an operator between spaces. */
const SIGN = /[\\^_{}=]|\s[-+*/<>]\s/;

/** Words: a letter neither Latin nor Greek, two words of two letters and more in a row, or one of three alone, "and", or none, only marks. */
const WORDS =
    /[^\P{L}A-Za-z\p{Script=Greek}]|(?<!\p{L})\p{L}{2,}[\s,.;:]+\p{L}{2,}|^[\s,.;:()]*(?:[A-Za-z]{3,}[\s,.;:()]*)?$/u;

/**
 * Whether what stands between two dollars and two is the sentence between two mentions of them, the shell's
 * own number of its process or a dollar of make: "$$ in the shell and $$ in make". A mark of a sentence or a
 * space is at one end of it at least, or code is in it.
 */
function isSentence(between: string): boolean {
    return between.includes('`') || (/^[\s,.;:)]|[\s(]$/.test(between) && !SIGN.test(between) && WORDS.test(between));
}

/** Where `close` stands in `text` from `start` on, before `end`, not escaped; a dollar within braces, as in \text{if $x$}, closes nothing. -1 for nowhere. */
function closing(text: string, start: number, end: number, close: string): number {
    let depth = 0;
    for (let i = start; i < end; i += 1) {
        if (text.startsWith(close, i) && (close !== '$' || depth <= 0)) {
            return i;
        }
        const char = text.charAt(i);
        if (char === '\\') {
            i += 1;
        } else if (char === '{') {
            depth += 1;
        } else if (char === '}') {
            depth -= 1;
        }
    }
    return -1;
}

/** Whether what stands between two dollars is a formula, by itself and by what is around it. */
function isInline(tex: string, before: string, after: string): boolean {
    return (
        tex !== '' &&
        tex.trim() === tex &&
        !tex.includes('`') &&
        // The sign of money in brackets, "($) and ($)".
        !tex.startsWith(')') &&
        !WORD_BEFORE.test(before) &&
        // The second dollar of two that opened nothing.
        !(before === '$' && isSentence(tex)) &&
        !WORD_AFTER.test(after) &&
        (tex.includes('\\') || !MONEY.test(tex))
    );
}

/** The formula that opens at `index` of a line or of a paragraph, or null for none. */
export function formulaAt(text: string, index: number): FormulaOf | null {
    const two = text.slice(index, index + 2);
    const open = two === '$$' || two === '\\(' ? two : text.charAt(index) === '$' ? '$' : null;
    if (open === null) {
        return null;
    }
    const start = index + open.length;
    const close = open === '\\(' ? '\\)' : open;
    const longest = open === '$$' ? LONGEST_BLOCK : LONGEST_INLINE;
    const at = closing(text, start, Math.min(text.length, start + longest), close);
    if (at === -1) {
        return null;
    }
    const tex = text.slice(start, at);
    const end = at + close.length;
    const is =
        open === '$'
            ? isInline(tex, text.slice(Math.max(0, index - 1), index), text.slice(end, end + 3))
            : tex.trim() !== '' && !(open === '$$' && isSentence(tex));
    return is ? { tex: tex.trim(), display: open === '$$' ? 'block' : 'inline', source: text.slice(index, end) } : null;
}

/** A line that opens a formula of its own. */
const OPENS = /^\s*(\$\$|\\\[)/;

/** The mark of the sentence a formula stands in, right after it: it is drawn with the formula. */
const MARK = /^\s*([.,;:](?![.,;:]))?\s*/;

/** A line that begins another block than a paragraph, a row of a table or a rule across the text among them. */
const OTHER = /^\s*(?:`{3,}|~{3,}|#{1,6}(?:\s|$)|>|[-+*]\s|\d{1,9}[.)]\s|\||([-*_])(?:\s*\1){2,}\s*$)/;

/** A cell of the line under the names of the columns of a table. */
const COLUMN = /^:?-+:?$/;

/** Whether the line is the one under the names of the columns of a table, which may be written with no bar at its sides. */
function isColumns(line: string): boolean {
    const cells = line.split('|').map((cell) => cell.trim());
    if (cells.length > 2 && cells.at(-1) === '') {
        cells.pop();
    }
    return cells.length > 1 && cells.every((cell) => COLUMN.test(cell));
}

/** Whether another block than a paragraph begins at the line: no formula is looked for past it. */
function isOther(lines: string[], index: number): boolean {
    const line = lines[index] ?? '';
    return OTHER.test(line) || (line.includes('|') && isColumns(lines[index + 1] ?? ''));
}

/** A formula read from the lines: the words of its last line after it, and the index of that line. */
type Read = FormulaOf & { rest: string; last: number };

/**
 * The formula that `text`, the end of the line at `index` or the whole of it, begins with, or null for
 * none. It ends before an empty line; `writing`, one the lines end in is open.
 */
function readAt(lines: string[], index: number, text: string, writing: boolean): Read | null {
    const open = OPENS.exec(text)?.[1];
    if (open === undefined) {
        return null;
    }
    const close = open === '$$' ? '$$' : '\\]';
    const read: string[] = [];
    for (let i = index; i < Math.min(lines.length, index + LONGEST_LINES); i += 1) {
        const line = (i === index ? text : (lines[i] ?? '')).trim();
        if (line === '') {
            break;
        }
        const at = closing(line, i === index ? open.length : 0, line.length, close);
        if (at !== -1) {
            const after = line.slice(at + close.length);
            const [marked = '', mark = ''] = MARK.exec(after) ?? [];
            const between = [...read, line.slice(0, at)].join('\n').slice(open.length);
            const tex = between.trim();
            const source = [...read, line.slice(0, at + close.length) + mark].join('\n');
            // Marks on lines of their own hold a formula whatever it is of.
            const apart = between.startsWith('\n') && between.endsWith('\n');
            return tex === '' || (open === '$$' && !apart && isSentence(between))
                ? null
                : { tex: tex + mark, display: 'block', source, rest: after.slice(marked.length), last: i };
        }
        read.push(line);
    }
    // An empty line after it may be only where the text has come to.
    return writing && lines.slice(index + read.length).every((line) => line.trim() === '')
        ? { tex: '', display: 'open', source: read.join('\n'), rest: '', last: index + read.length - 1 }
        : null;
}

/** Where a formula between two dollars and two opens in the line that does not close it there, code passed by, or -1. */
function unclosed(line: string): number {
    let i = 0;
    while (i < line.length) {
        const char = line.charAt(i);
        if (char === '\\') {
            i += 2;
        } else if (char === '`') {
            const end = line.indexOf('`', i + 1);
            i = (end === -1 ? i : end) + 1;
        } else if (line.startsWith('$$', i)) {
            const end = closing(line, i + 2, line.length, '$$');
            if (end === -1) {
                return i;
            }
            // The second mark of a sentence may open a formula.
            i = isSentence(line.slice(i + 2, end)) ? i + 2 : end + 2;
        } else {
            i += 1;
        }
    }
    return -1;
}

/** What the parsed text holds of a formula: an element of Formula.tsx's, with no children. */
function element({ tex, display, source }: FormulaOf) {
    return {
        name: FORMULA,
        tagName: FORMULA,
        attributes: {},
        properties: { tex, display, source },
        children: [],
    };
}

function parseInline({ source, index }: InlineParseContext) {
    const formula = formulaAt(source, index);
    return formula === null
        ? undefined
        : { node: { type: 'inlineComponent' as const, ...element(formula) }, length: formula.source.length };
}

/**
 * A formula of its own, or the paragraph with formulas over its lines or before one: the parser knows no
 * formula, and would take a line of it that begins with a plus or a minus for an item of a list. Lines
 * with neither are the parser's.
 */
function parseBlock({ lines, index, parseInline: inline, consume }: BlockParseContext, writing: boolean) {
    const children: ReturnType<typeof inline> = [];
    let words: string[] = [];
    const say = () => {
        const text = words.join('\n').trim();
        if (text !== '') {
            children.push(...inline(text));
        }
        words = [];
    };
    // Whether the paragraph is this file's: it holds a formula over its lines, or ends before one.
    let ours = false;
    let i = index;
    let text = lines[i] ?? '';
    let whole = true;
    while (i < lines.length && !(whole && (text.trim() === '' || isOther(lines, i)))) {
        const own = whole ? readAt(lines, i, text, writing) : null;
        if (own !== null && own.rest === '') {
            if (i === index) {
                consume(own.last - index + 1);
                return { type: 'component' as const, ...element(own) };
            }
            ours = true;
            break;
        }
        // One closed on the line it opened in, its words after it, is of that line: parseInline finds it.
        const across = own !== null && own.last > i;
        const at = across ? 0 : unclosed(text);
        const formula = across ? own : at === -1 ? null : readAt(lines, i, text.slice(at), false);
        if (formula !== null) {
            words.push(text.slice(0, at).trim());
            say();
            children.push({ type: 'inlineComponent' as const, ...element(formula) });
            ours = true;
            i = formula.last;
            text = formula.rest;
            whole = false;
            if (text !== '') {
                continue;
            }
        } else {
            words.push(text.trim());
        }
        i += 1;
        text = lines[i] ?? '';
        whole = true;
    }
    if (!ours) {
        return undefined;
    }
    say();
    consume(i - index);
    return { type: 'paragraph' as const, children };
}

/** The extension of the Markdown that finds the formulas; `writing`, in a message the model still writes. */
export function formulasExtension(writing: boolean): MarkdownExtension {
    return {
        name: 'formulas',
        inlineParser: { markers: '$\\', parse: parseInline },
        parseBlock: (context) => parseBlock(context, writing),
    };
}

/** A text drawn as text, its formulas apart: the words of a card. Code between backticks holds none. */
export function splitFormulas(text: string): (string | FormulaOf)[] {
    const parts: (string | FormulaOf)[] = [];
    let words = 0;
    let i = 0;
    while (i < text.length) {
        const formula = formulaAt(text, i);
        if (formula !== null) {
            if (i > words) {
                parts.push(text.slice(words, i));
            }
            // Within a line of a card, each formula stands within the line.
            parts.push({ ...formula, display: 'inline' });
            i += formula.source.length;
            words = i;
            continue;
        }
        const code = text.charAt(i) === '`' ? text.indexOf('`', i + 1) : -1;
        i = code !== -1 ? code + 1 : i + (text.charAt(i) === '\\' ? 2 : 1);
    }
    if (words < text.length) {
        parts.push(text.slice(words));
    }
    return parts;
}
