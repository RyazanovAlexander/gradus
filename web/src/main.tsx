// The entry of the build: it puts the interface into the page the server gives at /.
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import { App } from './App';

const root = document.getElementById('root');
if (!root) {
    throw new Error('the page has no #root to put the interface in');
}
createRoot(root).render(
    <StrictMode>
        <App />
    </StrictMode>,
);
