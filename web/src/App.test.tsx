// The interface in Node: rendered to HTML on the server's side, with no document. The tests of how it
// behaves in a page run in a browser.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { App } from './App';

describe('App', () => {
    it('opens on the start screen, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/" language="ru" />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<h1 class="start-title">Чему хотите научиться?</h1>');
    });

    it('opens the page of a course at its path, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/courses/2026-12-08-153012-k7f2" language="ru" />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<main class="course">');
        expect(html).not.toContain('start-title');
    });

    it('opens the chat of a course at its path, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/courses/2026-12-08-153012-k7f2/chat" language="ru" />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<div class="chat">');
        expect(html).not.toContain('start-title');
    });

    it('opens «Мои курсы» at its path, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/courses" language="ru" />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<main class="courses">');
        expect(html).toContain('aria-current="page"');
        expect(html).not.toContain('start-title');
    });

    it('opens the kits at their path, in the frame, «Наборы» the current page', () => {
        const html = renderToStaticMarkup(<App path="/kits" language="ru" />);
        expect(html).toContain('<main class="kits">');
        expect(html).toContain('<a href="/kits" class="rail-button active" aria-label="Наборы" aria-current="page">');
        expect(html).not.toContain('start-title');
    });

    it('opens the page of a kit at its path, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/kits/go" language="ru" />);
        expect(html).toContain('<main class="kit">');
        expect(html).toContain('<a href="/kits" class="rail-button active" aria-label="Наборы">');
        expect(html).not.toContain('start-title');
    });

    it('opens the page of a kit of the learner at its path, in the frame', () => {
        const html = renderToStaticMarkup(<App path="/kits/own-haskell" language="ru" />);
        expect(html).toContain('<main class="kit">');
        expect(html).not.toContain('start-title');
    });

    it('is in English with no language given, as with no page to give it', () => {
        const html = renderToStaticMarkup(<App path="/" />);
        expect(html).toContain('<nav aria-label="Sections" class="rail">');
        expect(html).toContain('<h1 class="start-title">What do you want to learn?</h1>');
        expect(renderToStaticMarkup(<App path="/kits" language="en" />)).toContain(
            'aria-label="Kits" aria-current="page"',
        );
    });

    it('takes nothing from another address', () => {
        expect(renderToStaticMarkup(<App path="/" language="ru" />)).not.toMatch(/(?:https?:)?\/\//);
    });
});
