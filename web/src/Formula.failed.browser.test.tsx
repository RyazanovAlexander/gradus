// A formula whose chunk cannot be had (Formula.tsx): its source stays, and the next formula asks again.
import { cleanup, render } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';

import { formulasLoaded } from './Formula';
import { Markdown } from './Markdown';

const asked = vi.hoisted(() => vi.fn());
vi.mock('./drawFormula', () => {
    asked();
    throw new Error('no chunk');
});

afterEach(cleanup);

it('stays its source when what draws it cannot be loaded', async () => {
    const { container } = render(<Markdown text="Пусть $x$." />);
    await vi.waitFor(() => expect(asked).toHaveBeenCalled());
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(formulasLoaded()).toBeNull();
    expect(container.querySelector('code')?.textContent).toBe('$x$');
});
