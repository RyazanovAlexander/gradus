// A picture of SVG of the tutor's text (Picture.tsx), drawn by its Markdown in Chromium.
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';

import './frame.css';
import { Markdown } from './Markdown';
import { pictureOf } from './Picture';

const G =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 100"><title>Очереди P</title><rect x="10" y="10" width="80" height="40" fill="#3b82f6"/></svg>';

const drawn = (text: string, writing = false) => render(<Markdown text={text} writing={writing} />);

/** The SVG an address data: holds. */
const svgOf = (address: string) => decodeURIComponent(address.slice(address.indexOf(',') + 1));

afterEach(() => {
    cleanup();
    Reflect.deleteProperty(window, 'ran');
});

describe('Picture', () => {
    it('draws a block of SVG as an image of an address data:, named by its title, in place of the block', async () => {
        const { container } = drawn(`Планировщик:\n\n\`\`\`svg\n${G}\n\`\`\`\n\nДальше — кража работы.`);
        const image = screen.getByRole('img', { name: 'Очереди P' }) as HTMLImageElement;
        expect(image.src).toMatch(/^data:image\/svg\+xml;charset=utf-8,/);
        await image.decode();
        expect(image.naturalWidth).toBeGreaterThan(0);
        expect(container.querySelector('pre')).toBeNull();
        expect(container.querySelector('.md-copy')).toBeNull();
        expect(container.textContent).toContain('Дальше — кража работы.');
    });

    it('is as wide as the text with no width in pixels of its own, never wider with one, and keeps its box before it is drawn', async () => {
        const { container } = render(
            <div style={{ width: '400px' }}>
                <Markdown
                    text={[G, G.replace('<svg ', '<svg width="900" '), G.replace('<svg ', '<svg width="100%" ')]
                        .map((svg) => `\`\`\`svg\n${svg}\n\`\`\``)
                        .join('\n\n')}
                />
            </div>,
        );
        const [fill, sized, relative] = [...container.querySelectorAll('img')] as HTMLImageElement[];
        // Its box is there before the image is decoded: the text after it does not move once it is.
        expect(fill?.getBoundingClientRect().height).toBe(200);
        await Promise.all([fill?.decode(), sized?.decode(), relative?.decode()]);
        expect(fill?.closest('.md-picture')?.className).toBe('md-picture md-picture-fill');
        expect(sized?.closest('.md-picture')?.className).toBe('md-picture');
        expect(relative?.closest('.md-picture')?.className).toBe('md-picture md-picture-fill');
        for (const image of [fill, sized, relative]) {
            const box = image?.getBoundingClientRect();
            expect([box?.width, box?.height]).toEqual([400, 200]);
        }
    });

    it('gives an svg with no namespace that of SVG, and XLink’s if it uses it, takes the language in any case, and names one with no title by a word', async () => {
        drawn(
            '```SVG\n<!-- <svg> -->\n<svg viewBox="0 0 10 10"><defs><circle id="c" cx="5" cy="5" r="4"/></defs><use xlink:href="#c"/></svg>\n```',
        );
        const image = screen.getByRole('img', { name: 'Схема' }) as HTMLImageElement;
        await image.decode();
        expect(image.naturalWidth).toBeGreaterThan(0);
    });

    it('takes out what could act once the picture is opened on its own, and keeps what is its own', async () => {
        const evil = [
            '<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10" onload="window.ran=1">',
            '<script>window.ran=1</script>',
            '<foreignObject><div xmlns="http://www.w3.org/1999/xhtml">x</div></foreignObject>',
            '<style>@import "https://example.com/a.css";</style>',
            '<style>.k { fill: url( "#g" ) }</style>',
            '<a href="https://example.com"><rect width="1" height="1"/></a>',
            '<image xlink:href="https://example.com/a.png"/>',
            '<rect width="10" height="10" style="fill: url(https://example.com/x)" fill="url(\'#g\')" onclick="window.ran=1"/>',
            '<use href="#g"/>',
            '</svg>',
        ].join('');
        drawn(`\`\`\`svg\n${evil}\n\`\`\``);
        const image = screen.getByRole('img') as HTMLImageElement;
        await image.decode();
        expect(Reflect.get(window, 'ran')).toBeUndefined();
        const kept = svgOf(image.src);
        for (const gone of ['script', 'foreignObject', 'onload', 'onclick', 'example.com', '@import']) {
            expect(kept).not.toContain(gone);
        }
        for (const own of ['.k { fill: url( "#g" ) }', 'fill="url(\'#g\')"', '<use href="#g"/>', '<a>']) {
            expect(kept).toContain(own);
        }
    });

    it('draws a block that is no picture of SVG as the block of code it is', () => {
        for (const text of ['<svg><rect></svg>', '<html><body/></html>', 'не SVG']) {
            const { container, unmount } = drawn(`\`\`\`svg\n${text}\n\`\`\``);
            expect(container.querySelector('img')).toBeNull();
            expect(container.querySelector('pre code')?.textContent).toBe(text);
            expect(container.querySelector('.md-copy')).not.toBeNull();
            unmount();
        }
    });

    it('draws the block as code once the browser cannot draw the picture', () => {
        const { container } = drawn(`\`\`\`svg\n${G}\n\`\`\``);
        fireEvent.error(screen.getByRole('img'));
        expect(container.querySelector('img')).toBeNull();
        expect(container.querySelector('pre code')?.textContent).toBe(G);
    });

    it('draws the frame of a picture while the message is written and it is not whole yet', () => {
        const { container, rerender } = drawn('Схема:\n```svg\n<svg xmlns="http://www.w3.org/2000/svg"><rect', true);
        expect(container.querySelector('pre')).toBeNull();
        // The frame of a picture with a sketch in it, the words a screen reader's (entry 39).
        expect(screen.getByRole('status').textContent).toBe('Схема рисуется…');
        expect(container.querySelector('.waiting-picture-sketch')).not.toBeNull();
        rerender(<Markdown text={`Схема:\n\`\`\`svg\n${G}\n\`\`\``} writing />);
        expect(screen.getByRole('img', { name: 'Очереди P' })).toBeTruthy();
        expect(screen.queryByRole('status')).toBeNull();
    });

    it('reads a picture: its title, its width in pixels and its proportions', () => {
        expect(pictureOf(G)).toMatchObject({ title: 'Очереди P', width: null, ratio: '200 / 100' });
        expect(pictureOf('<svg width="5px" height="2"><title>  </title></svg>')).toMatchObject({
            title: null,
            width: 5,
            ratio: '5 / 2',
        });
        expect(pictureOf('<svg width="auto" viewBox="0 0 0 1"/>')).toMatchObject({ width: null, ratio: null });
        expect(pictureOf('<svg xmlns="http://www.w3.org/1999/xhtml"/>')).toBeNull();
        expect(pictureOf('<svg xmlns="http://www.w3.org/2000/svg"/><svg/>')).toBeNull();
        expect(pictureOf('<svg width=" 12 px "/>')).toMatchObject({ width: 12 });
        expect(pictureOf('<svg width="12 em"/>')).toMatchObject({ width: null });
    });

    it('reads what comes before the root and what reaches out in a time that grows with the text, not past it', () => {
        // Runs a pattern would backtrack on: on 40 comments or declarations a pattern of them repeated
        // takes hours, and on 200000 spaces a length of two runs of spaces takes a minute, so a
        // pattern back fails by the test's timeout, not by a clock.
        expect(pictureOf(`<!--${'--><!--'.repeat(40)}`)).toBeNull();
        expect(pictureOf(`<?${'?><?'.repeat(40)}`)).toBeNull();
        expect(pictureOf(`<svg width="1${' '.repeat(200000)}x"/>`)).toMatchObject({ width: null });
        const style = `<svg><style>.k { fill: url(${'url('.repeat(20000)}</style></svg>`;
        expect(decodeURIComponent(pictureOf(style)?.address ?? '')).not.toContain('url(');
        // Comments and a declaration before the root, each to its first end, still read.
        expect(pictureOf('<?xml version="1.0"?>\n<!-- a -->\n<!-- b --><svg width="3"/>')).toMatchObject({ width: 3 });
    });
});
