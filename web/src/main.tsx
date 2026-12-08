// The entry of the build: it puts the interface into the page the server gives at /.
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App } from './App';

/** Puts the interface into the page's #root, and fails on a page without one rather than show nothing. */
export function mount(page: Document): void {
    const root = page.getElementById('root');
    if (!root) {
        throw new Error('the page has no #root to put the interface in');
    }
    createRoot(root).render(
        <StrictMode>
            <App path={window.location.pathname} />
        </StrictMode>,
    );
}

mount(document);
