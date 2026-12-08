// The interface in Node: rendered to HTML on the server's side, with no document. The tests of how it
// behaves in a page run in a browser.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { App, courseOf } from './App';

describe('App', () => {
    it('opens on the start screen, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/" />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<h1 class="start-title">Чему хотите научиться?</h1>');
    });

    it('opens the chat of a course at its path, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/courses/2026-12-08-153012-k7f2" />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<div class="chat">');
        expect(html).not.toContain('start-title');
    });

    it('takes the course from the path, and no course from another path', () => {
        expect(courseOf('/courses/2026-12-08-153012-k7f2')).toBe('2026-12-08-153012-k7f2');
        expect(courseOf('/courses/a%2Fb')).toBe('a/b');
        for (const path of ['/', '/courses', '/courses/', '/courses/a/b', '/x/courses/a', '/courses/%E0%A4%A']) {
            expect(courseOf(path), path).toBeNull();
        }
    });

    it('takes nothing from another address', () => {
        expect(renderToStaticMarkup(<App path="/" />)).not.toMatch(/(?:https?:)?\/\//);
    });
});
