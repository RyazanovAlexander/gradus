// The shell in Node: rendered to HTML on the server's side, with no document. The tests of how it
// behaves in a page run in a browser.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { App } from './App';

describe('App', () => {
    it('names gradus and says that the interface was built', () => {
        const html = renderToStaticMarkup(<App />);
        expect(html).toContain('<h1>gradus</h1>');
        expect(html).toContain('Интерфейс собран.');
    });

    it('takes nothing from another address', () => {
        expect(renderToStaticMarkup(<App />)).not.toMatch(/(?:https?:)?\/\//);
    });
});
