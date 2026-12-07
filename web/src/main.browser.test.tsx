// The entry of the build in Chromium: importing main.tsx puts the interface into the page's #root,
// as the page the server gives at / has it; mount refuses a page without one. The browser runs a
// module once, so #root is made before the only import.
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const root = document.createElement('div');
root.id = 'root';
document.body.append(root);

const { mount } = await import('./main');

describe('main', () => {
    it('puts the interface into #root when it is imported', async () => {
        const heading = await screen.findByRole('heading', { level: 1, name: 'Чему хотите научиться?' });
        expect(root.contains(heading)).toBe(true);
    });

    it('fails on a page without #root, rather than showing nothing', () => {
        const page = document.implementation.createHTMLDocument('без #root');
        expect(() => mount(page)).toThrow('the page has no #root to put the interface in');
        expect(page.body.childElementCount).toBe(0);
    });
});
