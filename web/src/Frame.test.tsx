// The markup of the frame in Node, rendered to HTML on the server's side: the names and the states a
// screen reader is given, and that the markup names no other address. How the
// frame behaves, and its stylesheet, which this project reads as empty, are tested in a browser:
// Frame.browser.test.tsx.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Frame } from './Frame';

const markup = () =>
    renderToStaticMarkup(
        <Frame>
            <main>экран</main>
        </Frame>,
    );

/** The opening tag of the button with this name. */
const button = (html: string, name: string) => {
    const tag = html.match(new RegExp(`<button[^>]*aria-label="${name}"[^>]*>`));
    if (!tag) {
        throw new Error(`no button named ${name} in ${html}`);
    }
    return tag[0];
};

describe('Frame', () => {
    it('opens on the rail, named for a screen reader, with no tooltip and no panel', () => {
        const html = markup();
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).not.toContain('role="tooltip"');
        expect(html).not.toContain('Свернуть панель');
        expect(html).toContain('<main>экран</main>');
    });

    it('opens the panel by a real button that says the panel is folded', () => {
        const toggle = button(markup(), 'Открыть панель');
        expect(toggle).toContain('type="button"');
        expect(toggle).toContain('aria-expanded="false"');
        expect(toggle).not.toContain('aria-disabled');
    });

    it('shows «Мои курсы» and «Наборы» as buttons marked unavailable, which lead nowhere', () => {
        const html = markup();
        for (const name of ['Мои курсы', 'Наборы']) {
            const item = button(html, name);
            expect(item).toContain('type="button"');
            expect(item).toContain('aria-disabled="true"');
            expect(item).not.toContain(' disabled');
        }
        expect(html).not.toContain('href=');
    });

    it('hides every icon from a screen reader', () => {
        const html = markup();
        const icons = html.match(/<svg[^>]*>/g) ?? [];
        expect(icons).toHaveLength(3);
        for (const icon of icons) {
            expect(icon).toContain('aria-hidden="true"');
        }
    });

    it('takes nothing from another address in its markup', () => {
        expect(markup()).not.toMatch(/(?:https?:)?\/\/|\ssrc=/);
    });
});
