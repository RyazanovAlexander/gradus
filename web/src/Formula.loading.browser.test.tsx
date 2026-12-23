// A formula drawn before what draws it is loaded (Formula.tsx): its source at once, the formula once
// the chunk comes. Its own file, so that nothing has loaded the chunk before it: each file of the
// tests has modules of its own.
import { cleanup, render } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { formulasLoaded } from './Formula';
import { Markdown } from './Markdown';

afterEach(cleanup);

describe('a formula drawn before what draws it is loaded', () => {
    it('loads nothing for a text with none', async () => {
        render(<Markdown text="Цена $5 и $10, `$x$`" />);
        // A turn of the loop, for an effect that would load the chunk to have begun it.
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(formulasLoaded()).toBeNull();
    });

    it('is its source at once, and is drawn once the chunk comes', async () => {
        const { container } = render(<Markdown text={'Пусть $x^2$.\n\n$$y$$'} />);
        expect([...container.querySelectorAll('code')].map((code) => code.textContent)).toEqual(['$x^2$', '$$y$$']);
        await vi.waitFor(() => expect(container.querySelectorAll('math')).toHaveLength(2));
        expect(container.querySelector('code')).toBeNull();
        expect(formulasLoaded()).not.toBeNull();
    });
});
