// The formulas of the tutor's text drawn (Formula.tsx, drawFormula.ts), in Chromium: as MathML the browser
// draws, within the words and on their own, in the look of formula.css, and as their source where they
// cannot be drawn.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';

import './frame.css';
import './chat.css';
import { drawFormula, plainLetters, wholeBars } from './drawFormula';
import { formulasLoaded, GrownContext, WithFormulas } from './Formula';
import { Markdown } from './Markdown';

const drawn = (text: string, writing = false) => {
    const { container } = render(<Markdown text={text} writing={writing} />);
    return container.firstElementChild as HTMLElement;
};

beforeAll(async () => {
    drawn('$x$');
    await vi.waitFor(() => expect(formulasLoaded()).not.toBeNull());
    cleanup();
});

afterEach(cleanup);

describe('a formula of the text', () => {
    it('is drawn within the words, which stay as they are', () => {
        const md = drawn('Корни $ax^2+bx=0$ при **$a \\neq 0$**, цена $5 и $10, код `$HOME`.');
        const formulas = [...md.querySelectorAll('.md-formula > math')];
        expect(formulas).toHaveLength(2);
        expect(formulas[0]?.namespaceURI).toBe('http://www.w3.org/1998/Math/MathML');
        expect(formulas[0]?.querySelector('msup')?.textContent).toBe('x2');
        expect(md.querySelector('strong math')).not.toBeNull();
        expect(md.textContent).toContain('цена $5 и $10, код $HOME.');
    });

    it('stands on its own in the middle, and one wider than the text scrolls in its own box', () => {
        const { container } = render(
            <div style={{ width: 320 }}>
                <Markdown text={`Сумма:\n$$\nx = 1\n$$\n\n$$${'a + '.repeat(40)}b$$`} />
            </div>,
        );
        const [short, long] = [...container.querySelectorAll('.md-formula-block')] as HTMLElement[];
        const box = short?.getBoundingClientRect() as DOMRect;
        const inner = short?.querySelector('mrow')?.getBoundingClientRect() as DOMRect;
        expect(Math.abs(inner.left - box.left - (box.right - inner.right))).toBeLessThan(2);
        expect(short?.scrollWidth).toBe(short?.clientWidth);
        expect(long?.clientWidth).toBe(320);
        expect(long?.scrollWidth).toBeGreaterThan(400);
        expect(container.scrollWidth).toBeLessThanOrEqual(container.clientWidth);
    });

    it('breaks within a line after its signs, and one that nothing breaks scrolls with its paragraph', () => {
        const { container } = render(
            <div style={{ width: 320 }}>
                <Markdown
                    text={`Сумма $${'a + '.repeat(40)}b$ конечна.\n\nДробь $\\frac{${'a + '.repeat(40)}b}{2}$ тоже.`}
                />
            </div>,
        );
        const [breaks, whole] = [...container.querySelectorAll('p')];
        expect(breaks?.scrollWidth).toBe(320);
        expect(breaks?.getBoundingClientRect().height).toBeGreaterThan(80);
        expect(whole?.scrollWidth).toBeGreaterThan(400);
        expect(whole?.clientWidth).toBe(320);
        expect(whole?.scrollHeight).toBe(whole?.clientHeight);
    });

    it('scrolls with its list, and with the title of a card, where nothing breaks it', () => {
        const wide = `$\\frac{${'a + '.repeat(40)}b}{2}$`;
        const { container } = render(
            <div style={{ width: 320 }}>
                <Markdown text={`- слова\n- дробь ${wide}\n\n1. без формул`} />
                <h2 className="chat-card-title">
                    <WithFormulas text={wide} />
                </h2>
            </div>,
        );
        const md = container.querySelector('.md') as HTMLElement;
        const [list, plain] = [...md.children] as HTMLElement[];
        const title = container.querySelector('h2');
        for (const box of [list, title]) {
            expect(box?.scrollWidth).toBeGreaterThan(400);
            expect(box?.clientWidth).toBeLessThanOrEqual(342);
            expect(box?.scrollHeight).toBe(box?.clientHeight);
        }
        expect(md.scrollWidth).toBe(320);
        // The words of a list with a formula stand where those of any other do, its markers in the box.
        const [first, other] = [list, plain].map((of) => of?.querySelector('li')?.getBoundingClientRect().left);
        expect(first).toBe(other);
        expect((first ?? 0) - (list?.getBoundingClientRect().left ?? 0)).toBe(44);
    });

    it('has one line over and one under what it says to, not the sign of it beside', () => {
        const md = drawn('$\\overline{AB}$ и $\\underline{x}$');
        const signs = [...md.querySelectorAll(':is(.tml-overline, .tml-underline) > mo:last-child')];
        expect(signs).toHaveLength(2);
        expect(signs.map((sign) => sign.getBoundingClientRect().width)).toEqual([0, 0]);
        expect(getComputedStyle(md.querySelector('.tml-overline') as Element).borderTopStyle).toBe('solid');
    });

    it('that Temml does not read is its source, the others drawn still', () => {
        const md = drawn('$\\nosuch{x}$ и $x$\n\n$$\n\\begin{matrix} a\n$$');
        expect([...md.querySelectorAll('code')].map((code) => code.textContent)).toEqual([
            '$\\nosuch{x}$',
            '$$\n\\begin{matrix} a\n$$',
        ]);
        expect(md.querySelectorAll('math')).toHaveLength(1);
    });

    it.each([
        '\\href{https://example.com}{x}',
        '\\url{https://example.com}',
        '\\includegraphics{https://example.com/a.png}',
        '\\class{chat-card}{x}',
        '\\id{root}{x}',
        '\\style{color:red}{x}',
        '\\data{a=b}{x}',
        '\\def\\a{\\a\\a}\\a',
    ])('holds nothing of a page: %s is its source', (tex) => {
        expect(drawFormula(tex, true)).toBeNull();
    });

    it('takes no id and no link, and no larger size than gradus lets it', () => {
        const host = document.createElement('div');
        for (const tex of [
            '\\begin{align} a &= b \\label{eq:1} \\end{align}',
            '\\ref{eq:1} \\eqref{eq:1}',
            '\\pmb{x}',
        ]) {
            const elements = drawFormula(tex, true);
            expect(elements).not.toBeNull();
            host.append(...(elements ?? []));
        }
        expect(host.querySelector('[id], a, [href]')).toBeNull();
        const rule = drawFormula('\\rule{9999em}{9999pt}', false)?.[0]?.querySelector('mspace');
        expect([rule?.getAttribute('width'), rule?.getAttribute('height')]).toEqual(['40em', '400pt']);
    });

    it('keeps a macro of one formula out of the next', () => {
        expect(drawFormula('\\gdef\\mine{x} \\mine', false)).not.toBeNull();
        expect(drawFormula('\\mine', false)).toBeNull();
    });

    it('strikes out what is cancelled, and sets the cases of a function to the left', () => {
        const md = drawn(
            '$\\cancel{x}$\n\n$$|x| = \\begin{cases} x, & x \\ge 0 \\\\ -x, & \\text{иначе} \\end{cases}$$',
        );
        const strike = md.querySelector('.tml-cancel') as HTMLElement;
        expect(getComputedStyle(strike).clipPath).toContain('polygon');
        expect(getComputedStyle(md.querySelector('mtd') as Element).textAlign).toBe('-webkit-left');
    });

    it('is of the letters every font has, in their look, where no font has those of mathematics', () => {
        const host = document.createElement('div');
        const plain = (math: string, lacks: (first: number) => boolean) => {
            host.innerHTML = `<math>${math}</math>`;
            plainLetters(host, ({ first }) => lacks(first));
            return [...host.querySelectorAll('math > *')].map((letter) => [letter.textContent, letter.className]);
        };
        const letters =
            '<mi>θ</mi><mi>\u{1d6c9}</mi><mi>∂</mi><mi mathvariant="normal">π</mi><mi>x</mi><mo>\u{1d6c1}</mo>' +
            '<mi>\u{1d73d}</mi><mi>\u{1d753}</mi><mi>\u{1d74b}</mi><mi>\u{1d499}</mi><mi>\u{1d4a9}</mi><mi>\u{1d524}</mi><mn>\u{1d7cf}\u{1d7d0}</mn>';
        expect(plain(letters, () => true)).toEqual([
            ['θ', 'md-letter-italic'],
            ['θ', 'md-letter-bold'],
            ['∂', 'md-letter-italic'],
            ['π', ''],
            ['x', ''],
            ['∇', 'md-letter-bold'],
            // A letter and its variant stay two letters.
            ['θ', 'md-letter-bold md-letter-italic'],
            ['ϕ', 'md-letter-bold md-letter-italic'],
            ['φ', 'md-letter-bold md-letter-italic'],
            ['x', 'md-letter-bold md-letter-italic'],
            ['N', 'md-letter-script'],
            ['g', 'md-letter-fraktur'],
            ['12', 'md-letter-bold'],
        ]);
        // Only the alphabets that are lacking, each by itself.
        expect(plain('<mi>θ</mi><mi>\u{1d400}</mi><mi>\u{1d499}</mi>', (first) => first === 0x1d400)).toEqual([
            ['θ', ''],
            ['A', 'md-letter-bold'],
            ['\u{1d499}', ''],
        ]);
    });

    it('has a whole bar in each fraction, but in one that names its own, as a binomial', () => {
        const host = document.createElement('div');
        host.append(...(drawFormula('\\frac{a}{b} \\binom{n}{k}', false) ?? []));
        const bars = () =>
            [...host.querySelectorAll('mfrac')].map((fraction) => fraction.getAttribute('linethickness'));
        const [, own] = bars();
        // Chromium draws a thin one by itself.
        expect(bars()).toEqual([null, own]);
        expect(own).toMatch(/^0/);
        wholeBars(host);
        expect(bars()).toEqual(['1px', own]);
    });

    it('goes to a value by an arrow over it, not to a power', () => {
        const arrow = drawn('$\\cancelto{0}{x}$').querySelector('.tml-cancelto') as Element;
        const { maskImage, backgroundColor, position } = getComputedStyle(arrow);
        expect(maskImage).toContain('data:image/svg+xml');
        expect(backgroundColor).not.toBe('rgba(0, 0, 0, 0)');
        expect(position).toBe('absolute');
    });

    it('tells the page around it that it is drawn', () => {
        const grown = vi.fn();
        render(
            <GrownContext.Provider value={grown}>
                <Markdown text="Пусть $x$." />
            </GrownContext.Provider>,
        );
        expect(grown).toHaveBeenCalledTimes(1);
    });
});

describe('a formula the model is writing', () => {
    it('is its source until it is closed, then drawn, and stays the element it was as the text goes on', () => {
        const text = 'Вот:\n$$\na_1 * b\n+ c * d\n$$\nгде $a_1$ — первый.\n\n$$x$$';
        const { container, rerender } = render(<Markdown text="" writing />);
        let first: Element | null = null;
        const seen: string[] = [];
        for (let end = 1; end <= text.length; end += 1) {
            rerender(<Markdown text={text.slice(0, end)} writing />);
            const source = container.querySelector('.md-formula-source');
            const math = container.querySelector('.md-formula-block > math');
            const state = math !== null ? 'drawn' : source !== null ? 'source' : 'words';
            if (seen.at(-1) !== state) {
                seen.push(state);
            }
            // Written as it is, with none of its signs taken for the text's.
            if (state === 'source' && end > text.indexOf('+ c')) {
                expect(text).toContain(source?.textContent);
                expect(container.querySelector('li, em')).toBeNull();
            }
            first ??= math;
            if (first !== null) {
                expect(math).toBe(first);
            }
        }
        expect(seen).toEqual(['words', 'source', 'drawn']);
        expect(container.querySelectorAll('math')).toHaveLength(3);
    });
});

describe('the words of a card', () => {
    it('have their formulas drawn and the rest as it is written', () => {
        render(
            <h2>
                <WithFormulas text="Чему равно $x^2$ при **x** = 3?" />
            </h2>,
        );
        const heading = screen.getByRole('heading');
        expect(heading.querySelectorAll('math')).toHaveLength(1);
        expect(heading.lastChild?.textContent).toBe(' при **x** = 3?');
    });
});
