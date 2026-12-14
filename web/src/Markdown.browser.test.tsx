// The tutor's text drawn by its Markdown (Markdown.tsx), in Chromium, with the look of markdown.css
// over frame.css's colours.
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import './frame.css';
import { addressOf, Markdown } from './Markdown';

const drawn = (text: string, writing = false) => {
    const { container } = render(<Markdown text={text} writing={writing} />);
    return container.firstElementChild as HTMLElement;
};

describe('Markdown', () => {
    it('draws bold, italics, code, a block of code, lists and a heading', () => {
        const md = drawn(
            "## Как снять профиль\n\n**list: какая строка виновата** и *flat*\n\n```\ngo tool pprof -list 'normalize' cpu.out\n```\n\n1. Запустите `go test`.\n2. Найдите строку:\n   - в `top`;\n   - в `list`.",
        );
        expect(md.className).toBe('md');
        // A heading is a line of bold, not a heading of the page, and takes no id.
        expect(md.querySelector('h1, h2, h3, h4, h5, h6, [id]')).toBeNull();
        const heading = md.querySelector('.md-heading') as HTMLElement;
        expect([heading.tagName, heading.textContent, getComputedStyle(heading).fontWeight]).toEqual([
            'P',
            'Как снять профиль',
            '600',
        ]);
        expect(md.querySelector('strong')?.textContent).toBe('list: какая строка виновата');
        expect(md.querySelector('em')?.textContent).toBe('flat');
        expect(md.querySelector('pre code')?.textContent).toBe("go tool pprof -list 'normalize' cpu.out");
        expect([...md.querySelectorAll(':scope > ol > li')].length).toBe(2);
        expect([...md.querySelectorAll('ol ul li')].map((item) => item.textContent)).toEqual(['в top;', 'в list.']);
        expect(md.textContent).not.toMatch(/[*`]/);
    });

    it("draws code on its own ground in JetBrains Mono, and a block of code on the ground of the IDE's editor", () => {
        const md = drawn('Код `top -cum`:\n\n```\ngo test -bench=.\n```');
        const inline = md.querySelector('p code') as HTMLElement;
        const look = getComputedStyle(inline);
        expect([look.fontFamily.split(',')[0], look.fontSize, look.backgroundColor, look.borderRadius]).toEqual([
            '"JetBrains Mono"',
            '13px',
            'rgb(35, 39, 46)',
            '6px',
        ]);
        const block = getComputedStyle(md.querySelector('pre') as HTMLElement);
        expect([block.backgroundColor, block.borderTopColor, block.borderRadius, block.overflowX]).toEqual([
            'rgb(31, 31, 31)',
            'rgb(47, 53, 62)',
            '8px',
            'auto',
        ]);
        const code = getComputedStyle(md.querySelector('pre code') as HTMLElement);
        expect([code.whiteSpace, code.color, code.tabSize]).toEqual(['pre', 'rgb(204, 204, 204)', '4']);
        // Blocks ten pixels apart, the first at the top: the block of code with its action is one.
        expect(getComputedStyle(md.querySelector('p') as HTMLElement).marginTop).toBe('0px');
        expect(getComputedStyle(md.querySelector('.md-code') as HTMLElement).marginTop).toBe('10px');
        expect(getComputedStyle(md.querySelector('pre') as HTMLElement).marginTop).toBe('0px');
    });

    it('draws no picture but its words, shows HTML as text, and opens a link to the web in a new tab', () => {
        const md = drawn(
            '![граф вызовов](https://example.com/graph.png) <img src="https://example.com/a.png"> <b>жирный</b>\n\n[pprof](https://go.dev/blog/pprof), [скрипт](javascript:alert(1)), [почта](mailto:a@b.c)',
        );
        expect(md.querySelector('img')).toBeNull();
        expect(md.querySelector('b')).toBeNull();
        expect(md.textContent).toContain('граф вызовов');
        expect(md.textContent).toContain('<img src="https://example.com/a.png"> <b>жирный</b>');
        const links = [...md.querySelectorAll('a')];
        expect(links.map((link) => [link.textContent, link.getAttribute('href'), link.target, link.rel])).toEqual([
            ['pprof', 'https://go.dev/blog/pprof', '_blank', 'noopener noreferrer'],
        ]);
        expect(md.textContent).toContain('скрипт');
        expect(md.textContent).toContain('почта');
        expect(getComputedStyle(links[0] as HTMLElement).color).toBe('rgb(242, 184, 102)');
    });

    it('keeps a line break of the text, and draws a footnote with no link, no id and no word of the library', () => {
        const md = drawn('Шаг 1: запустите тест\nШаг 2: найдите гонку[^1]\n\n[^1]: см. модель памяти Go');
        const first = md.querySelector('p') as HTMLElement;
        expect(first.textContent).toBe('Шаг 1: запустите тест\nШаг 2: найдите гонку1');
        expect(getComputedStyle(first).whiteSpace).toBe('pre-line');
        expect(md.querySelector('a')).toBeNull();
        expect(md.querySelector('[id]')).toBeNull();
        expect(md.textContent).not.toContain('Footnotes');
        expect(md.textContent).toContain('см. модель памяти Go');
    });

    it('keeps a link to the web alone', () => {
        expect(addressOf('https://go.dev', 'link', 'https://go.dev')).toBe('https://go.dev');
        expect(addressOf('HTTP://go.dev', 'link', 'HTTP://go.dev')).toBe('HTTP://go.dev');
        expect(addressOf('https://go.dev/a.png', 'image', 'https://go.dev/a.png')).toBeNull();
        expect(addressOf('mailto:a@b.c', 'link', 'mailto:a@b.c')).toBeNull();
        expect(addressOf('/api/courses', 'link', '/api/courses')).toBeNull();
        expect(addressOf('javascript:alert(1)', 'link', '')).toBeNull();
    });

    it('draws the message being written as it stands, a block of code not closed yet a block', () => {
        const md = drawn("Начните с этих команд:\n```\ngo test -run='^$'", true);
        expect(md.querySelector('pre code')?.textContent).toBe("go test -run='^$'");
        expect(md.textContent).not.toContain('```');
    });

    it('takes the class given beside its own, and a table scrolls sideways in its own box', () => {
        render(<Markdown className="chat-tutor" text={'| flat | cum |\n|---|---|\n| 0.02s | 3.12s |'} />);
        const table = screen.getByRole('table');
        expect(table.closest('.md')?.className).toBe('md chat-tutor');
        expect([getComputedStyle(table).display, getComputedStyle(table).overflowX]).toEqual(['block', 'auto']);
        expect(screen.getAllByRole('columnheader').map((cell) => cell.textContent)).toEqual(['flat', 'cum']);
    });
});
