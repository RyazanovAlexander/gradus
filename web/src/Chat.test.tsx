// The course's chat in Node, rendered to HTML on the server's side, before its course is read: a
// header with an empty title over an empty column. What it shows once read is tested in a browser,
// Chat.browser.test.tsx.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Chat } from './Chat';

describe('Chat', () => {
    it('is a header with the title of level 1 over the main landmark', () => {
        const html = renderToStaticMarkup(<Chat id="x" read={() => new Promise(() => {})} />);
        expect(html).toBe(
            '<div class="chat"><header class="chat-head"><h1 class="chat-title"></h1></header><main class="chat-messages"></main></div>',
        );
    });
});
