// Where the formulas of the tutor's text are (formulas.ts), as the parser of the Markdown gives them:
// a dollar that opens a formula, and one that is money, a variable of the shell or code.
import { parseMarkdown } from '@tanstack/markdown/parser';
import { describe, expect, it } from 'vitest';

import { FORMULA, formulasExtension, splitFormulas } from './formulas';

/** The formulas of the text, in its order: how each stands, and its LaTeX, or its source while it is open. */
function found(text: string, writing = false): string[][] {
    const formulas: string[][] = [];
    const walk = (node: unknown): void => {
        if (Array.isArray(node)) {
            node.forEach(walk);
        } else if (typeof node === 'object' && node !== null) {
            const { tagName, properties } = node as {
                tagName?: string;
                properties?: Record<string, string>;
            };
            if (tagName === FORMULA && properties !== undefined) {
                const { display = '', tex = '', source = '' } = properties;
                formulas.push([display, display === 'open' ? source : tex]);
            }
            Object.values(node).forEach(walk);
        }
    };
    walk(parseMarkdown(text, { extensions: [formulasExtension(writing)], headingIds: false }).children);
    return formulas;
}

const inline = (...formulas: string[]) => formulas.map((tex) => ['inline', tex]);
const block = (...formulas: string[]) => formulas.map((tex) => ['block', tex]);

describe('the formulas of the text', () => {
    it.each([
        ['between dollars', 'Пусть $x^2$ и $y$.', inline('x^2', 'y')],
        ['between \\( and \\)', '\\(a+b\\) и \\(c\\)', inline('a+b', 'c')],
        ['of numbers', '$5$ и $10$', inline('5', '10')],
        ['with an ending after it', '$x$-ось, $n$-й, $k$ый, $n$th', inline('x', 'n', 'k', 'n')],
        ['with marks after it', '($x$), $y$;$z$!', inline('x', 'y', 'z')],
        ['with the marks of Markdown in it', '$a*b$ и $c*d$, $a_i$ и $b_i$', inline('a*b', 'c*d', 'a_i', 'b_i')],
        ['in bold and in italics', '**$a*b$** и *пусть $c$*', inline('a*b', 'c')],
        ['in a link and a heading', '### О $x$\n\n[$y$](https://a.b)', inline('x', 'y')],
        ['in a table', '| a | b |\n|---|---|\n| $x$ | $y_1$ |', inline('x', 'y_1')],
        ['with a dollar in its words', '$\\text{если $x>0$}$', inline('\\text{если $x>0$}')],
        ['with braces and a word after a number', '$\\{1,2\\}$, $2\\sin x$', inline('\\{1,2\\}', '2\\sin x')],
        ['after money', 'стоит $5, а $x$ — переменная', inline('x')],
        [
            'of a number and a product',
            '$2ab + 3$, $2\u{3b1}\u{3b2}$, $3(xy+1)$',
            inline('2ab + 3', '2\u{3b1}\u{3b2}', '3(xy+1)'),
        ],
    ])('are found within a line: %s', (_, text, want) => {
        expect(found(text)).toEqual(want);
    });

    it.each([
        ['money', 'Стоит $5 и $10.'],
        ['money, the sign after the last', 'от $5 до 10$'],
        ['a long sum', '$20,000 and 30$'],
        ['a sum with the sign after', '20,000$ и 30$'],
        ['money of a country', 'US$5 и US$7'],
        ['a range', '$5-$10, $5/$10, $1,$2'],
        ['a sum with another in brackets', 'от $5 (≈450 ₽) до 10$'],
        ['a price of a month', '$5/мес или 10$, $5/mo or 10$'],
        ['the sign of money in brackets', 'cost ($) and ($)'],
        ['variables of the shell', '$HOME и $PATH'],
        ['a list of paths', 'путь $HOME/bin:$PATH'],
        ['variables in braces', '$' + '{A}/$' + '{B} и $(pwd)/$(date)'],
        ['an assignment', '$a=$b;'],
        ['parameters', '$1, $2, $3'],
        ["the shell's own variables", 'PID $$ и $? и $!'],
        ['the shell and make in one line', 'In bash $$ is the PID, and in make $$ is a dollar.'],
        ['the shell and make in Russian', 'В bash $$ — номер процесса, а в make $$ и есть доллар'],
        ['two of them and a word between', '$$ и $$, ($$) and ($$), kill $$; echo $$'],
        ['two of them and code between', 'PID $$ в `sh` = $$'],
        ['two of them over lines', 'PID is $$ in shell\nand kill $$ too'],
        ['one of them at the end of a line', 'номер — $$\nи снова $$ тут'],
        ['two of them at the start of a paragraph', '$$ is the PID in shell\nand $$ in make'],
        ['a prompt', '$ go run main.go\n$ ls'],
        ['dollars escaped', '\\$5 и \\$6$'],
        ['code', '`$x$` и `\\(y\\)`'],
        ['a dollar before code', 'имя $x `и $y$`'],
        ['a block of code', '```sh\necho $x$\n$$\ny\n$$\n```'],
        ['brackets escaped', '\\[ссылка\\] слово'],
        ['nothing between', '$$ $$, \\( \\)'],
        ['a mark nothing closes', 'незакрытая $$\na+b\n\nи $x'],
        ['a formula too long for a line', `$${'x'.repeat(600)}$`],
    ])('are none where there is %s', (_, text) => {
        expect(found(text)).toEqual([]);
    });

    it.each([
        [
            'on lines of its own, within a paragraph',
            'Вот:\n$$\na\n+ b\n- c\n= d\n$$\nдальше',
            block('a\n+ b\n- c\n= d'),
        ],
        ['on one line, a mark of the sentence after it', '$$x + y$$.', block('x + y.')],
        ['between \\[ and \\]', '\\[\na_{1} * b * c\n\\]', block('a_{1} * b * c')],
        ['within a line', '$$x$$ в строке $$y$$', block('x', 'y')],
        ['with words after one', '$$\na\n- b\n$$, где a — длина', block('a\n- b,')],
        ['two with words between', '$$\na\n$$ и\n$$\nb\n$$', block('a', 'b')],
        ['two and words on their lines', '$$\na\n$$ и $$\n+ b\n$$ тоже\nвот `$$`', block('a', '+ b')],
        ['one opened after words', 'Вот: $$\na\n- b\n$$\nдальше\n$$c$$', block('a\n- b', 'c')],
        ['with spaces at the marks', '$$ x + y $$ и $$ ab $$ и $$ 2 \\sin x $$', block('x + y', 'ab', '2 \\sin x')],
        [
            'of words',
            '$$ путь = скорость * время $$, $$ путь / время $$',
            block('путь = скорость * время', 'путь / время'),
        ],
        ['of a word on lines of its own', '$$\nпуть\n$$', block('путь')],
        ['after a mention of the shell', 'В sh $$ — номер, а вот $$\na\n+ b\n$$', block('a\n+ b')],
        ['between \\[ and \\], with words after it', '\\[\na\n\\] где', block('a')],
        ['in an item and after one', '- пункт\n  $$\n  x\n  $$\n  хвост\n\n1. a\n   $$y$$', block('x', 'y')],
        ['in a quote', '> $$\n> x\n> $$', block('x')],
        [
            'of several lines aligned',
            '$$\n\\begin{aligned}\na &= b \\\\\n  &= c\n\\end{aligned}\n$$',
            block('\\begin{aligned}\na &= b \\\\\n&= c\n\\end{aligned}'),
        ],
    ])('are found on their own: %s', (_, text, want) => {
        expect(found(text)).toEqual(want);
    });

    it('leave the words before and after them their own paragraphs, a list a list', () => {
        const { children } = parseMarkdown('Вот:\n$$\nx\n$$\nдальше\n- a\n- b', {
            extensions: [formulasExtension(false)],
        });
        expect(children.map((node) => node.type)).toEqual(['paragraph', 'component', 'paragraph', 'list']);
    });

    it('leave a rule and a table before them what they are', () => {
        const types = (text: string) =>
            parseMarkdown(text, { extensions: [formulasExtension(false)] }).children.map((node) => node.type);
        for (const rule of ['***', '---', '_ _ _']) {
            expect(types(`${rule}\n$$\nx\n$$`)).toEqual(['thematicBreak', 'component']);
        }
        expect(types('Имя | Знач\n--- | ---\nx | 1\n\n$$x$$')).toEqual(['table', 'component']);
        for (const line of ['--- | ---', ':-- | :-:', ' -|- ']) {
            expect(types(`Имя | Знач\n${line}\nx | 1\n$$x$$`)[0]).toBe('table');
        }
        for (const line of ['---|', '--- | x', '-- - | ---', '--- || ---']) {
            expect(types(`Имя | Знач\n${line}\n$$x$$`)).toEqual(['paragraph', 'component']);
        }
        expect(types('$$\na\n$$ и\n---')).toEqual(['paragraph', 'thematicBreak']);
    });

    it('stay between their words, in one paragraph', () => {
        const { children } = parseMarkdown('Вот: $$\na\n$$, где *b*\nи $$\nc\n$$.\n\nвсё', {
            extensions: [formulasExtension(false)],
        });
        expect(children.map((node) => node.type)).toEqual(['paragraph', 'paragraph']);
        const [first] = children as {
            children: { type: string; value?: string }[];
        }[];
        expect(first?.children.map(({ type, value }) => value ?? type)).toEqual([
            'Вот:',
            'inlineComponent',
            'где ',
            'emphasis',
            '\nи',
            'inlineComponent',
        ]);
    });

    it('stay closed as the model writes on after them', () => {
        const text = '$$\na\n$$, где a — длина.\nИ ещё';
        for (let end = 8; end <= text.length; end += 1) {
            expect(found(text.slice(0, end), true).map(([display]) => display)).toEqual(['block']);
        }
    });

    it('are open while the model writes them, on lines of their own alone, and text once it has stopped', () => {
        const text = 'Вот:\n$$\na\n+ b';
        expect(found(text, true)).toEqual([['open', '$$\na\n+ b']]);
        expect(found(text)).toEqual([]);
        expect(found('Вот $x', true)).toEqual([]);
        expect(found('$$\na\n\nдальше', true)).toEqual([]);
        expect(found(`${text}\n$$`, true)).toEqual(block('a\n+ b'));
    });

    it.each([
        ['dollars', '$x'.repeat(50000)],
        ['braces after dollars', '${'.repeat(50000)],
        ['brackets opened', '\\('.repeat(50000)],
        ['formulas opened on lines', '\\[\na\n'.repeat(25000)],
        ['blocks closed and opened on lines', 'a $$b\n$$ c\n'.repeat(12000)],
        ['a line under the columns that is none', `a | b\n-|-${' '.repeat(100000)}x`],
        ['a line of dashes under the columns', `a | b\n${'- '.repeat(50000)}|${'-'.repeat(50000)}x`],
        ['a line of blocks', '$$a$$ '.repeat(20000)],
        ['long words between dollars', `$$ ${'x'.repeat(3900)}$$`.repeat(25)],
        ['an amount and words', '$5 a'.repeat(30000)],
        ['blocks opened on lines', 'a\n$$b{\n'.repeat(17000)],
    ])(
        'are looked for in no long time in a text of %s',
        (_, text) => {
            // Well under a second here, and time enough for a loaded machine: with no end to the search it would be past it.
            const begun = performance.now();
            found(text);
            expect(performance.now() - begun).toBeLessThan(10_000);
        },
        60_000,
    );
});

describe('splitFormulas', () => {
    it("parts the formulas of a card's words, each within the line, from the words, code among them", () => {
        const [a, b] = [
            { tex: 'x^2', display: 'inline', source: '$x^2$' },
            { tex: 'y', display: 'inline', source: '$$y$$' },
        ];
        expect(splitFormulas('Чему равно $x^2$ при $$y$$?')).toEqual(['Чему равно ', a, ' при ', b, '?']);
        expect(splitFormulas('$x^2$')).toEqual([a]);
        expect(splitFormulas('**5** или `$x$`, \\$x$ и `один')).toEqual(['**5** или `$x$`, \\$x$ и `один']);
        expect(splitFormulas('Что такое $$ в bash и $$ в make?')).toEqual(['Что такое $$ в bash и $$ в make?']);
        expect(splitFormulas('')).toEqual([]);
    });
});
