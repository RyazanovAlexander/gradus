// The markup of the frame in Node, rendered to HTML on the server's side: the names and the states a
// screen reader is given, and that the markup names no other address than gradus's own pages. How
// the frame behaves, and its stylesheet, which this project reads as empty, are tested in a browser:
// Frame.browser.test.tsx.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Frame } from './Frame';
import { type Language, LanguageProvider } from './i18n';
import type { Screen } from './paths';

const markup = (screen: Screen = { kind: 'start' }, language: Language = 'ru') =>
    renderToStaticMarkup(
        <LanguageProvider initial={language}>
            <Frame screen={screen}>
                <main>экран</main>
            </Frame>
        </LanguageProvider>,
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

    it('leads by «Наборы» to the kits, the current page on the kits alone', () => {
        const kits = named(markup(), 'a', 'Наборы');
        expect(kits).toContain('href="/kits"');
        expect(kits).not.toContain('aria-disabled');
        expect(kits).not.toContain('aria-current');
        expect(named(markup({ kind: 'kits' }), 'a', 'Наборы')).toContain('aria-current="page"');
        expect(named(markup({ kind: 'kit', id: 'go' }), 'a', 'Наборы')).not.toContain('aria-current');
        expect(named(markup({ kind: 'kits' }), 'a', 'Мои курсы')).not.toContain('aria-current');
    });

    it('lights «Наборы» on the kits and on a kit’s page, and on no other screen', () => {
        const lit = (screen: Screen) => named(markup(screen), 'a', 'Наборы').includes('rail-button active');
        expect(lit({ kind: 'kits' })).toBe(true);
        expect(lit({ kind: 'kit', id: 'go' })).toBe(true);
        expect(lit({ kind: 'courses' })).toBe(false);
        expect(lit({ kind: 'course', id: 'a' })).toBe(false);
        expect(lit({ kind: 'start' })).toBe(false);
        expect(named(markup({ kind: 'kits' }), 'a', 'Мои курсы')).not.toContain('rail-button active');
    });

    it('leads by «Настройки» to the settings, lit and the current page on them alone', () => {
        const settings = named(markup(), 'a', 'Настройки');
        expect(settings).toContain('href="/settings"');
        expect(settings).not.toContain('aria-current');
        expect(settings).not.toContain('rail-button active');
        const on = named(markup({ kind: 'settings' }), 'a', 'Настройки');
        expect(on).toContain('aria-current="page"');
        expect(on).toContain('rail-button active');
        expect(named(markup({ kind: 'settings' }), 'a', 'Наборы')).not.toContain('rail-button active');
        expect(named(markup({ kind: 'kits' }), 'a', 'Настройки')).not.toContain('rail-button active');
    });

    it('names the rail in English', () => {
        const html = markup({ kind: 'kits' }, 'en');
        expect(named(html, 'nav', 'Sections')).toContain('class="rail"');
        expect(named(html, 'button', 'Open the panel')).toContain('aria-expanded="false"');
        expect(named(html, 'a', 'My courses')).toContain('href="/courses"');
        expect(named(html, 'a', 'Kits')).toContain('aria-current="page"');
        expect(named(html, 'a', 'Settings')).toContain('href="/settings"');
    });

    it('hides every icon from a screen reader', () => {
        const html = markup();
        const icons = html.match(/<svg[^>]*>/g) ?? [];
        expect(icons).toHaveLength(4);
        for (const icon of icons) {
            expect(icon).toContain('aria-hidden="true"');
        }
    });

    it('takes nothing from another address in its markup, and links only to gradus’s own pages', () => {
        const html = markup();
        expect(html).not.toMatch(/(?:https?:)?\/\/|\ssrc=/);
        expect(html.match(/href="[^"]*"/g)).toEqual(['href="/courses"', 'href="/kits"', 'href="/settings"']);
    });
});
