// The interface in Node: rendered to HTML on the server's side, with no document. The tests of how it
// behaves in a page run in a browser.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { App } from './App';

describe('App', () => {
    it('opens on the start screen, in the frame', () => {
        const html = renderToStaticMarkup(<App />);
        expect(html).toContain('<nav aria-label="Разделы" class="rail">');
        expect(html).toContain('<h1 class="start-title">Чему хотите научиться?</h1>');
    });

    it('takes nothing from another address', () => {
        expect(renderToStaticMarkup(<App />)).not.toMatch(/(?:https?:)?\/\//);
    });
});
