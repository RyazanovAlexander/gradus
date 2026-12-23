// A formula drawn from its LaTeX by Temml, as DECISIONS.md, entry 24, decided on 2026-12-23: into
// elements of MathML, which the browser draws, never a string of HTML. Its own chunk of the build with
// Temml and the look, formula.css: Formula.tsx loads it when the first formula is drawn.
import temml from 'temml';

import './formula.css';

/**
 * Macros of the text's own, over Temml's: a label would take an id and a reference a link within the
 * page, neither of which the tutor's text has; \pmb sets a style in an attribute, which the policy of
 * gradus's page refuses.
 */
const macros = () => ({
    '\\label': { tokens: [], numArgs: 1 },
    '\\ref': '\\text',
    '\\eqref': '\\text',
    '\\pmb': '\\boldsymbol',
});

/** The largest size a formula may name, in ems and in points. */
const LARGEST: [number, number] = [40, 400];

/**
 * The elements of the formula, or null for LaTeX that Temml does not read. Temml trusts none of it, so
 * that it holds no link, no picture and no class or style of its own.
 */
export function drawFormula(tex: string, block: boolean): Element[] | null {
    const host = document.createElement('span');
    try {
        temml.render(tex, host, {
            displayMode: block,
            throwOnError: true,
            // A long formula within a line breaks after its signs, as the words around it do.
            wrap: 'tex',
            maxSize: LARGEST,
            macros: macros(),
        });
    } catch {
        return null;
    }
    plainLetters(host, isLacking);
    if (THINS) {
        wholeBars(host);
    }
    return [...host.children];
}

/** Whether the browser is WebKit, as formula.css tells it: it draws no bar thinner than a pixel, as of a fraction within a line. */
const THINS = CSS.supports('-webkit-backdrop-filter', 'blur(1px)') && !CSS.supports('-moz-appearance', 'none');

/** Gives the bar of each fraction that names no thickness of its own a pixel. */
export function wholeBars(host: Element): void {
    for (const fraction of host.querySelectorAll('mfrac:not([linethickness])')) {
        fraction.setAttribute('linethickness', '1px');
    }
}

/** A style of the letters of mathematics: the class of formula.css that draws a usual letter so. */
type Style = 'italic' | 'bold' | 'script' | 'fraktur' | 'sans' | 'mono' | 'double';

/** An alphabet of Unicode's mathematical letters: where it begins, the usual letters in its order, and its look. */
type Alphabet = { first: number; letters: string; look: Style[] };

const LATIN = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz';
const GREEK = 'ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡϴΣΤΥΦΧΨΩ∇αβγδεζηθικλμνξοπρςστυφχψω∂ϵϑϰϕϱϖ';
const DIGITS = '0123456789';

/** The alphabets that follow one another from the letter first on, each in its look. */
const run = (first: number, letters: string, looks: Style[][]): Alphabet[] =>
    looks.map((look, i) => ({ first: first + i * [...letters].length, letters, look }));

const ITALIC_GREEK = 0x1d6e2;

const ALPHABETS: Alphabet[] = [
    ...run(0x1d400, LATIN, [
        ['bold'],
        ['italic'],
        ['bold', 'italic'],
        ['script'],
        ['bold', 'script'],
        ['fraktur'],
        ['double'],
        ['bold', 'fraktur'],
        ['sans'],
        ['bold', 'sans'],
        ['italic', 'sans'],
        ['bold', 'italic', 'sans'],
        ['mono'],
    ]),
    ...run(0x1d6a8, GREEK, [['bold'], ['italic'], ['bold', 'italic'], ['bold', 'sans'], ['bold', 'italic', 'sans']]),
    ...run(0x1d7ce, DIGITS, [['bold'], ['double'], ['sans'], ['bold', 'sans'], ['mono']]),
];

const known = new Map<number, boolean>();

/**
 * Whether no font here has the alphabet that begins with the letter first, whose letters the browser
 * would draw as empty boxes: three of them are then as wide as a sign that is in no font.
 */
function isLacking({ first, letters }: Alphabet): boolean {
    let lacking = known.get(first);
    if (lacking === undefined) {
        const context = document.createElement('canvas').getContext('2d');
        if (context !== null) {
            const fonts = getComputedStyle(document.documentElement).getPropertyValue('--formula-fonts');
            context.font = `100px ${fonts}`;
        }
        const width = (code: number) => context?.measureText(String.fromCodePoint(code)).width ?? 0;
        const none = width(0x1d7cc);
        const { length } = [...letters];
        lacking = none > 0 && [length / 2, length / 2 + 2, length - 1].every((at) => width(first + at) === none);
        known.set(first, lacking);
    }
    return lacking;
}

/**
 * The letters of the formula that are of an alphabet lacks tells to be in no font, in the letters every
 * font has, drawn in the look of that alphabet by formula.css. A Greek letter by itself the browser
 * takes for the slanted one of mathematics: it is of that alphabet too.
 */
export function plainLetters(host: Element, lacks: (alphabet: Alphabet) => boolean): void {
    for (const token of host.querySelectorAll('mi, mo, mn, mtext')) {
        const text = token.textContent ?? '';
        const looks = new Set<Style>();
        const plain = text.replace(/[\u{1d400}-\u{1d7ff}]/gu, (letter) => {
            const code = letter.codePointAt(0) ?? 0;
            const alphabet = ALPHABETS.find(
                ({ first, letters }) => code >= first && code < first + [...letters].length,
            );
            if (alphabet === undefined || !lacks(alphabet)) {
                return letter;
            }
            for (const style of alphabet.look) {
                looks.add(style);
            }
            return [...alphabet.letters][code - alphabet.first] ?? letter;
        });
        if (plain !== text) {
            token.textContent = plain;
        } else if (
            /^[\p{Script=Greek}∂]$/u.test(text) &&
            token.localName === 'mi' &&
            !token.hasAttribute('mathvariant') &&
            ALPHABETS.some((alphabet) => alphabet.first === ITALIC_GREEK && lacks(alphabet))
        ) {
            looks.add('italic');
        }
        if (looks.size > 0) {
            // Told upright, or the browser takes the letter of mathematics for it: Firefox whatever the look says.
            token.setAttribute('mathvariant', 'normal');
            token.classList.add(...[...looks].map((style) => `md-letter-${style}`));
        }
    }
}
