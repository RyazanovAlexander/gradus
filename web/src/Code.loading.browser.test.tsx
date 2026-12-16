// A block of code drawn before the languages are loaded (Code.tsx, highlight.ts): drawn as it is at
// once, its tokens once the chunk of the languages comes. Its own file, so that nothing has loaded
// the languages before it: each file of the tests has modules of its own.
import { cleanup, render } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { highlighterLoaded } from './highlight';
import { Markdown } from './Markdown';

afterEach(cleanup);

describe('a block of code drawn before the languages are loaded', () => {
    it('loads nothing for a block that names no language', async () => {
        render(<Markdown text={'```\nfunc main() {}\n```'} writing={false} />);
        // A turn of the loop, for an effect that would load the chunk to have begun it.
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(highlighterLoaded()).toBeNull();
    });

    it('is drawn as it is at once, and by its tokens once the languages come', async () => {
        const { container } = render(<Markdown text={'```rust\nfn main() {}\n```'} writing={false} />);
        const code = container.querySelector('pre code') as HTMLElement;
        expect(code.textContent).toBe('fn main() {}');
        expect(code.querySelectorAll('span')).toHaveLength(0);
        await vi.waitFor(() =>
            expect([...code.querySelectorAll('span')].map((span) => [span.className, span.textContent])).toEqual([
                ['tok-keyword', 'fn'],
                ['tok-function', 'main'],
            ]),
        );
        expect(code.textContent).toBe('fn main() {}');
        expect(highlighterLoaded()).not.toBeNull();
    });
});
