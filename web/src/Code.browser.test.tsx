// The code of the tutor's text (Code.tsx), in Chromium, with the look of markdown.css over
// frame.css's colours: a block highlighted by its tokens in the colours of the lesson's IDE, and
// the action that copies it. The languages are loaded before the tests, so that a block is drawn
// with its tokens at once; Code.loading.browser.test.tsx draws one before they are.
import { act, cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeAll, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';

import { keysToCopy, PathLinksContext, SAID_FOR } from './Code';
import './frame.css';
import { loadHighlighter } from './highlight';
import { Markdown } from './Markdown';

const drawn = (text: string, writing = false) => {
    const { container } = render(<Markdown text={text} writing={writing} />);
    return container.firstElementChild as HTMLElement;
};

/** The tokens drawn in a block: the class of each and its text. */
const tokens = (md: HTMLElement) =>
    [...md.querySelectorAll('pre code span')].map((span) => [span.className, span.textContent]);

const colour = (element: Element | null) => getComputedStyle(element as HTMLElement).color;

beforeAll(async () => {
    await loadHighlighter();
});

afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
    vi.useRealTimers();
    window.getSelection()?.removeAllRanges();
});

describe('a block of code', () => {
    it('draws Go by its tokens, in the colours of «Default Dark Modern», its text whole', () => {
        const code = 'func (c *Counter) Inc() {\n\tc.n++ // one more\n\treturn\n}';
        const md = drawn(`\`\`\`go\n${code}\n\`\`\``);
        expect(md.querySelector('pre code')?.textContent).toBe(code);
        expect(tokens(md)).toEqual([
            ['tok-keyword', 'func'],
            ['tok-operator', '*'],
            ['tok-function', 'Inc'],
            ['tok-property', 'n'],
            ['tok-operator', '++'],
            ['tok-comment', '// one more'],
            ['tok-keyword', 'return'],
        ]);
        expect(colour(md.querySelector('.tok-keyword'))).toBe('rgb(86, 156, 214)');
        expect(colour(md.querySelector('.tok-function'))).toBe('rgb(220, 220, 170)');
        expect(colour(md.querySelector('.tok-comment'))).toBe('rgb(106, 153, 85)');
        expect(colour(md.querySelector('.tok-operator'))).toBe('rgb(212, 212, 212)');
        // A field takes the colour of the text: the library does not tell it from a variable.
        expect(colour(md.querySelector('.tok-property'))).toBe('rgb(204, 204, 204)');
    });

    it('draws Go in the colours of «Default Light Modern» in the light theme, as the IDE is then', () => {
        document.documentElement.dataset.theme = 'light';
        const md = drawn('```go\nfunc (c *Counter) Inc() string { return "x" } // one\n```');
        expect(colour(md.querySelector('pre code'))).toBe('rgb(59, 59, 59)');
        expect(getComputedStyle(md.querySelector('pre') as Element).backgroundColor).toBe('rgb(255, 255, 255)');
        expect(colour(md.querySelector('.tok-keyword'))).toBe('rgb(0, 0, 255)');
        expect(colour(md.querySelector('.tok-function'))).toBe('rgb(121, 94, 38)');
        expect(colour(md.querySelector('.tok-type'))).toBe('rgb(38, 127, 153)');
        expect(colour(md.querySelector('.tok-string'))).toBe('rgb(163, 21, 21)');
        expect(colour(md.querySelector('.tok-comment'))).toBe('rgb(0, 128, 0)');
    });

    it('draws the strings and the types of Go in their colours, and HTML in code as text', () => {
        const md = drawn('```golang\nvar s string = "<b>x</b>"\n```');
        expect(md.querySelector('b')).toBeNull();
        expect(colour(md.querySelector('.tok-string'))).toBe('rgb(206, 145, 120)');
        expect(colour(md.querySelector('.tok-type'))).toBe('rgb(78, 201, 176)');
        expect(md.querySelector('.tok-string')?.textContent).toBe('"<b>x</b>"');
    });

    it('draws the shell by its name, its command in the colour of a function', () => {
        const md = drawn(
            "Начните с этих команд:\n```sh\ngo test -run='^$' -bench=TopWords\ngo tool pprof -top -cum cpu.out\n```",
        );
        expect(tokens(md)).toEqual([
            ['tok-command', 'go'],
            ['tok-string', "'^$'"],
            ['tok-command', 'go'],
        ]);
        expect(colour(md.querySelector('.tok-command'))).toBe('rgb(220, 220, 170)');
    });

    it('draws any language the block names, Rust and Python among them, in the colours of the IDE', () => {
        const md = drawn(
            '```rust\n#[derive(Debug)]\nfn main() { let n = 1; }\n```\n\n```py\ndef f():\n    return None\n```',
        );
        const [rust, python] = [...md.querySelectorAll<HTMLElement>('pre code')] as [HTMLElement, HTMLElement];
        expect(tokens(rust)).toEqual([
            ['tok-attr', '#[derive'],
            ['tok-type', 'Debug'],
            ['tok-keyword', 'fn'],
            ['tok-function', 'main'],
            ['tok-keyword', 'let'],
            ['tok-operator', '='],
            ['tok-number', '1'],
        ]);
        expect(colour(rust.querySelector('.tok-attr'))).toBe('rgb(156, 220, 254)');
        expect(colour(rust.querySelector('.tok-number'))).toBe('rgb(181, 206, 168)');
        expect(tokens(python)).toEqual([
            ['tok-keyword', 'def'],
            ['tok-function', 'f'],
            ['tok-keyword', 'return'],
            ['tok-literal', 'None'],
        ]);
        expect(colour(python.querySelector('.tok-literal'))).toBe('rgb(86, 156, 214)');
    });

    it('draws markup, a diff and Markdown in the colours of «Default Dark Modern», and a key the colour of the text', () => {
        const md = drawn(
            [
                '```html\n<a href="x">t</a>\n```',
                '```css\n.a { color: red; }\n```',
                '```diff\n@@ -1 +1 @@\n-a\n+b\n```',
                '```markdown\n# Заголовок\n`код` [ссылка](u)\n```',
                '```json\n{"a": 1}\n```',
            ].join('\n\n'),
        );
        const look = (name: string) => colour(md.querySelector(`.tok-${name}`));
        expect(['tag', 'attr', 'selector', 'meta', 'deleted', 'inserted', 'heading', 'code-inline'].map(look)).toEqual([
            'rgb(86, 156, 214)',
            'rgb(156, 220, 254)',
            'rgb(215, 186, 125)',
            'rgb(86, 156, 214)',
            'rgb(206, 145, 120)',
            'rgb(181, 206, 168)',
            'rgb(86, 156, 214)',
            'rgb(206, 145, 120)',
        ]);
        expect(getComputedStyle(md.querySelector('.tok-heading') as Element).fontWeight).toBe('700');
        expect(getComputedStyle(md.querySelector('.tok-link') as Element).textDecorationLine).toBe('underline');
        // A key of JSON and a property of CSS: the library gives them the class of a field of Go.
        expect(look('property')).toBe('rgb(204, 204, 204)');
    });

    it('draws markup, a diff and Markdown in the colours of «Default Light Modern» in the light theme', () => {
        document.documentElement.dataset.theme = 'light';
        const md = drawn(
            [
                '```html\n<a href="x">t</a>\n```',
                '```css\n.a { color: red; }\n```',
                '```diff\n@@ -1 +1 @@\n-a\n+b\n```',
                '```markdown\n# Заголовок\n`код`\n```',
            ].join('\n\n'),
        );
        const look = (name: string) => colour(md.querySelector(`.tok-${name}`));
        expect(['tag', 'attr', 'selector', 'meta', 'deleted', 'inserted', 'heading', 'code-inline'].map(look)).toEqual([
            'rgb(128, 0, 0)',
            'rgb(229, 0, 0)',
            'rgb(128, 0, 0)',
            'rgb(0, 0, 255)',
            'rgb(163, 21, 21)',
            'rgb(9, 134, 88)',
            'rgb(128, 0, 0)',
            'rgb(128, 0, 0)',
        ]);
    });

    it('leaves as they are a block with no language, a transcript, a language unknown, and code within a line', () => {
        const md = drawn(
            [
                'Вывод `go test`:',
                // A block that names no language, as the courses begun have them, even one that looks like Go.
                '```\n      flat  flat%\n     1.17s 38.24%\n```',
                '```\nfunc main() {}\n```',
                '```console\n$ go test ./...\nPASS\n```',
                '```nosuch\nfn main() {}\n```',
                '```text\nfunc main() {}\n```',
            ].join('\n\n'),
        );
        expect(md.querySelectorAll('pre span')).toHaveLength(0);
        expect([...md.querySelectorAll('pre code')].map((code) => code.textContent)).toEqual([
            '      flat  flat%\n     1.17s 38.24%',
            'func main() {}',
            '$ go test ./...\nPASS',
            'fn main() {}',
            'func main() {}',
        ]);
        expect(md.querySelector('p code')?.textContent).toBe('go test');
    });

    it("draws a variable of the shell in the IDE's light blue", () => {
        const md = drawn('```sh\necho $HOME\n```');
        expect(md.querySelector('.tok-variable')?.textContent).toBe('$HOME');
        expect(colour(md.querySelector('.tok-variable'))).toBe('rgb(156, 220, 254)');
    });

    it('stands apart from the words of an item or a quote it is in', () => {
        const md = drawn(
            '1. Запустите:\n   ```\n   go test -race\n   ```\n2. Исправьте гонку.\n\n> Вывод:\n>\n> ```\n> PASS\n> ```',
        );
        const blocks = [...md.querySelectorAll('.md-code')].map((block) => getComputedStyle(block));
        expect(blocks.map((look) => [look.marginTop, look.marginBottom])).toEqual([
            ['8px', '8px'],
            ['8px', '8px'],
        ]);
    });

    it('highlights the block the model is still writing', () => {
        const md = drawn('Вот так:\n```go\nfunc main() {', true);
        expect(md.querySelector('pre code')?.textContent).toBe('func main() {');
        expect(tokens(md)).toEqual([
            ['tok-keyword', 'func'],
            ['tok-function', 'main'],
        ]);
    });
});

describe('the action that copies a block', () => {
    const block = () => drawn('```\ngo tool pprof -list normalize cpu.out\n```');
    const action = () => screen.getByRole('button', { name: 'Скопировать код' });
    const said = (md: HTMLElement) => md.querySelector('.md-copy-said') as HTMLElement;

    it('is unseen at rest, in the top right corner, and seen under the pointer', async () => {
        const md = block();
        const look = getComputedStyle(action());
        expect([look.opacity, look.position, look.top, look.right, look.width, look.height]).toEqual([
            '0',
            'absolute',
            '6px',
            '6px',
            '28px',
            '28px',
        ]);
        expect(getComputedStyle(said(md)).opacity).toBe('0');
        await userEvent.hover(md.querySelector('pre') as HTMLElement);
        await vi.waitFor(() => expect(getComputedStyle(action()).opacity).toBe('1'));
    });

    it('copies the text of its block, says so by a tick for two seconds, and is seen while it says it', async () => {
        const write = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined);
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
        const md = block();
        await act(async () => action().click());
        expect(write).toHaveBeenCalledWith('go tool pprof -list normalize cpu.out');
        expect(said(md).textContent).toBe('Скопировано');
        expect(md.querySelector('.md-code')?.className).toBe('md-code md-code-copied');
        act(() => vi.advanceTimersByTime(SAID_FOR - 1));
        expect(said(md).textContent).toBe('Скопировано');
        act(() => vi.advanceTimersByTime(1));
        expect(said(md).textContent).toBe('');
        expect(getComputedStyle(said(md)).opacity).toBe('0');
        expect(md.querySelector('.md-code')?.className).toBe('md-code');
    });

    it('is seen in green while it says it copied', async () => {
        vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined);
        block();
        await act(async () => action().click());
        // The action fades in: its look is read once the change is done.
        await vi.waitFor(() =>
            expect([getComputedStyle(action()).opacity, colour(action())]).toEqual(['1', 'rgb(127, 209, 143)']),
        );
    });

    it('says it again for two seconds from the second copy', async () => {
        vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined);
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
        const md = block();
        await act(async () => action().click());
        act(() => vi.advanceTimersByTime(SAID_FOR - 500));
        await act(async () => action().click());
        act(() => vi.advanceTimersByTime(SAID_FOR - 1));
        expect(said(md).textContent).toBe('Скопировано');
    });

    it('selects the text of its block when the clipboard refuses, and says to copy it by the keys', async () => {
        vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new DOMException('denied', 'NotAllowedError'));
        const md = block();
        await act(async () => action().click());
        expect(window.getSelection()?.toString()).toBe('go tool pprof -list normalize cpu.out');
        expect(said(md).textContent).toBe('Выделено — Ctrl+C');
        await vi.waitFor(() => expect(colour(action())).toBe('rgb(240, 140, 122)'));
    });

    it('selects the text of its block when there is no clipboard', async () => {
        vi.spyOn(navigator.clipboard, 'writeText').mockImplementation(() => {
            throw new TypeError('no clipboard');
        });
        const md = block();
        await act(async () => action().click());
        expect(window.getSelection()?.toString()).toBe('go tool pprof -list normalize cpu.out');
        expect(said(md).textContent).toBe('Выделено — Ctrl+C');
    });

    it('forgets what it said when its block is gone', async () => {
        vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue(undefined);
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
        const { unmount } = render(<Markdown text={'```\nls\n```'} />);
        await act(async () => action().click());
        expect(vi.getTimerCount()).toBe(1);
        unmount();
        expect(vi.getTimerCount()).toBe(0);
    });

    it('says nothing, and selects nothing, when the clipboard answers after its block is gone', async () => {
        const answers: { copied: () => void; refused: () => void }[] = [];
        vi.spyOn(navigator.clipboard, 'writeText').mockImplementation(
            () =>
                new Promise<void>((copied, refuse) => answers.push({ copied, refused: () => refuse(new Error('no')) })),
        );
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
        const first = render(<Markdown text={'```\nls\n```'} />);
        await act(async () => action().click());
        first.unmount();
        await act(async () => answers[0]?.copied());
        expect(vi.getTimerCount()).toBe(0);
        const second = render(<Markdown text={'```\nls\n```'} />);
        await act(async () => action().click());
        second.unmount();
        await act(async () => answers[1]?.refused());
        expect(vi.getTimerCount()).toBe(0);
        expect(window.getSelection()?.toString()).toBe('');
    });

    it("names the keys of the learner's system: ⌘C on a Mac, Ctrl+C on any other", () => {
        expect(keysToCopy('Mozilla/5.0 (Macintosh; Intel Mac OS X 15_2) AppleWebKit/605.1.15')).toBe('⌘C');
        expect(keysToCopy('Mozilla/5.0 (iPad; CPU OS 18_2 like Mac OS X)')).toBe('⌘C');
        expect(keysToCopy('Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 HeadlessChrome/140')).toBe('Ctrl+C');
        expect(keysToCopy('Mozilla/5.0 (Windows NT 10.0; Win64; x64)')).toBe('Ctrl+C');
    });
});

describe('code that names a path of the lesson', () => {
    const lesson = (text: string, show = vi.fn()) => {
        const links = { pathOf: (code: string) => (code === 'NOTES.md' ? '01-pprof-cpu/NOTES.md' : null), show };
        const { container } = render(
            <PathLinksContext.Provider value={links}>
                <Markdown text={text} />
            </PathLinksContext.Provider>,
        );
        return container.firstElementChild as HTMLElement;
    };

    it('is the action that shows it on the lesson’s page, and a block or other code is not', () => {
        const show = vi.fn();
        const md = lesson('Ответьте в `NOTES.md`, пакет `wordfreq`.\n\n```\nNOTES.md\n```', show);
        const link = screen.getByRole('button', { name: 'NOTES.md' });
        expect(link.getAttribute('title')).toBe('Показать в IDE');
        link.click();
        expect(show).toHaveBeenCalledWith('01-pprof-cpu/NOTES.md');
        expect(screen.queryByRole('button', { name: 'wordfreq' })).toBeNull();
        expect(md.querySelector('pre button')).toBeNull();
    });

    it('turns amber with a solid line under the pointer', async () => {
        lesson('Ответьте в `NOTES.md`.');
        const code = screen.getByRole('button', { name: 'NOTES.md' }).querySelector('code') as HTMLElement;
        await userEvent.hover(code);
        await vi.waitFor(() => expect(getComputedStyle(code).textDecorationStyle).toBe('solid'));
        await vi.waitFor(() => expect(colour(code)).toBe('rgb(242, 184, 102)'));
    });

    it('is code alone elsewhere: the course’s chat and its cards have no paths of the lesson', () => {
        const md = drawn('Ответьте в `NOTES.md`.');
        expect(screen.queryByRole('button', { name: 'NOTES.md' })).toBeNull();
        expect(md.querySelector('code')?.textContent).toBe('NOTES.md');
    });
});

describe('code that names a path within a link', () => {
    it('is the link’s words, not an action inside it', () => {
        const links = { pathOf: () => '01-pprof-cpu/NOTES.md', show: vi.fn() };
        render(
            <PathLinksContext.Provider value={links}>
                <Markdown text="Смотрите [`NOTES.md`](https://example.com/notes)." />
            </PathLinksContext.Provider>,
        );
        const link = screen.getByRole('link', { name: 'NOTES.md' });
        expect(link.querySelector('button')).toBeNull();
        expect(link.querySelector('code')?.textContent).toBe('NOTES.md');
    });
});
