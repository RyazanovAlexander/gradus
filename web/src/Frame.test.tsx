// The markup of the frame in Node, rendered to HTML on the server's side: the names and the states a
// screen reader is given, and that the markup names no other address than gradus's own pages. How
// the frame behaves, and its stylesheet, which this project reads as empty, are tested in a browser:
// Frame.browser.test.tsx.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Frame } from './Frame';
import type { Screen } from './paths';

const markup = (screen: Screen = { kind: 'start' }) =>
    renderToStaticMarkup(
        <Frame screen={screen}>
            <main>экран</main>
        </Frame>,
    );

/** The opening tag of the element with this name. */
const named = (html: string, tag: string, name: string) => {
    const found = html.match(new RegExp(`<${tag}[^>]*aria-label="${name}"[^>]*>`));
    if (!found) {
        throw new Error(`no ${tag} named ${name} in ${html}`);
    }
    return found[0];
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
        const toggle = named(markup(), 'button', 'Открыть панель');
        expect(toggle).toContain('type="button"');
        expect(toggle).toContain('aria-expanded="false"');
        expect(toggle).not.toContain('aria-disabled');
    });

    it('leads by «Мои курсы» to the list of the courses, the current page on the list alone', () => {
        const courses = named(markup(), 'a', 'Мои курсы');
        expect(courses).toContain('href="/courses"');
        expect(courses).not.toContain('aria-current');
        expect(named(markup({ kind: 'courses' }), 'a', 'Мои курсы')).toContain('aria-current="page"');
        expect(named(markup({ kind: 'course', id: 'a' }), 'a', 'Мои курсы')).not.toContain('aria-current');
    });

    it('lights «Мои курсы» on the list and on a course’s page, not on the start screen or in a chat', () => {
        const lit = (screen: Screen) => named(markup(screen), 'a', 'Мои курсы').includes('rail-button active');
        expect(lit({ kind: 'courses' })).toBe(true);
        expect(lit({ kind: 'course', id: 'a' })).toBe(true);
        expect(lit({ kind: 'chat', id: 'a' })).toBe(false);
        expect(lit({ kind: 'start' })).toBe(false);
    });

    it('shows «Наборы» as a button marked unavailable, which leads nowhere', () => {
        const kits = named(markup(), 'button', 'Наборы');
        expect(kits).toContain('type="button"');
        expect(kits).toContain('aria-disabled="true"');
        expect(kits).not.toContain(' disabled');
        expect(kits).not.toContain('href=');
    });

    it('hides every icon from a screen reader', () => {
        const html = markup();
        const icons = html.match(/<svg[^>]*>/g) ?? [];
        expect(icons).toHaveLength(3);
        for (const icon of icons) {
            expect(icon).toContain('aria-hidden="true"');
        }
    });

    it('takes nothing from another address in its markup, and links only to gradus’s own pages', () => {
        const html = markup();
        expect(html).not.toMatch(/(?:https?:)?\/\/|\ssrc=/);
        expect(html.match(/href="[^"]*"/g)).toEqual(['href="/courses"']);
    });
});
