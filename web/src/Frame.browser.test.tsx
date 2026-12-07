// The frame in Chromium: its tooltips, its panel and the keyboard, with real events from the
// pointer and the keys, and its look as the stylesheet draws it.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { userEvent } from 'vitest/browser';
import { Frame } from './Frame';
import css from './frame.css?raw';

afterEach(async () => {
    cleanup();
    // The pointer stays where a test left it: away from the page's left edge, it hovers nothing.
    await userEvent.unhover(document.body);
});

const renderFrame = () =>
    render(
        <Frame>
            <main>
                <button type="button">кнопка экрана</button>
            </main>
        </Frame>,
    );

const named = (name: string) => screen.getByRole('button', { name });
const tooltip = () => screen.queryByRole('tooltip');
/** The icon the button shows: the icon of gradus has the class icon-logo. */
const icon = (button: HTMLElement) => button.querySelector('svg')?.getAttribute('class');

const textColour = 'rgb(236, 238, 241)';
const secondaryColour = 'rgb(163, 171, 182)';
const hoverColour = 'rgb(35, 39, 46)';

describe('Frame in the browser', () => {
    it('shows the name of each item of the rail as a tooltip under the pointer', async () => {
        renderFrame();
        for (const name of ['Открыть панель', 'Мои курсы', 'Наборы']) {
            await userEvent.hover(named(name));
            expect(tooltip()?.textContent).toBe(name);
            expect(tooltip()?.checkVisibility()).toBe(true);
            await userEvent.unhover(named(name));
            expect(tooltip()).toBeNull();
        }
    });

    it('turns the icon of gradus into the icon of the panel under the pointer', async () => {
        renderFrame();
        const toggle = named('Открыть панель');
        expect(icon(toggle)).toBe('icon-logo');
        expect(getComputedStyle(toggle).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        await userEvent.hover(toggle);
        expect(icon(toggle)).toBe('icon');
        expect(getComputedStyle(toggle).backgroundColor).toBe(hoverColour);
        await userEvent.unhover(toggle);
        expect(icon(toggle)).toBe('icon-logo');
    });

    it('takes the keyboard focus on every item, the unavailable ones too, and shows its tooltip', async () => {
        renderFrame();
        for (const name of ['Открыть панель', 'Мои курсы', 'Наборы']) {
            await userEvent.tab();
            expect(document.activeElement).toBe(named(name));
            expect(tooltip()?.textContent).toBe(name);
        }
        expect(icon(named('Открыть панель'))).toBe('icon-logo');
        await userEvent.tab();
        expect(document.activeElement).toBe(named('кнопка экрана'));
        expect(tooltip()).toBeNull();
    });

    it('hides a tooltip on Escape and leaves the focus where it was', async () => {
        renderFrame();
        await userEvent.tab();
        await userEvent.tab();
        expect(tooltip()?.textContent).toBe('Мои курсы');
        await userEvent.keyboard('{Escape}');
        expect(tooltip()).toBeNull();
        expect(document.activeElement).toBe(named('Мои курсы'));
    });

    it('hides only the tooltip on Escape: the item under the pointer stays lit, and the icon of the panel stays', async () => {
        renderFrame();
        const toggle = named('Открыть панель');
        await userEvent.hover(toggle);
        await userEvent.keyboard('{Escape}');
        expect(tooltip()).toBeNull();
        expect(icon(toggle)).toBe('icon');
        expect(getComputedStyle(toggle).backgroundColor).toBe(hoverColour);
        await userEvent.hover(named('Наборы'));
        expect(tooltip()?.textContent).toBe('Наборы');
    });

    it('keeps the tooltip of the focused item when the pointer crosses another', async () => {
        renderFrame();
        await userEvent.tab();
        const toggle = named('Открыть панель');
        await userEvent.hover(named('Наборы'));
        expect(tooltip()?.textContent).toBe('Наборы');
        expect(icon(toggle)).toBe('icon');
        await userEvent.unhover(named('Наборы'));
        expect(tooltip()?.textContent).toBe('Открыть панель');
        expect(icon(toggle)).toBe('icon');
        expect(getComputedStyle(toggle).backgroundColor).toBe(hoverColour);
    });

    it('keeps the tooltip under the pointer when the focus leaves another item', async () => {
        renderFrame();
        await userEvent.tab();
        await userEvent.tab();
        await userEvent.hover(named('Наборы'));
        await userEvent.tab();
        await userEvent.tab();
        expect(document.activeElement).toBe(named('кнопка экрана'));
        expect(tooltip()?.textContent).toBe('Наборы');
    });

    it('hides a tooltip on an Escape the screen has handled itself', async () => {
        render(
            <Frame>
                <main>
                    <input
                        aria-label="поле экрана"
                        onKeyDown={(event) => {
                            if (event.key === 'Escape') {
                                event.preventDefault();
                            }
                        }}
                    />
                </main>
            </Frame>,
        );
        screen.getByRole('textbox', { name: 'поле экрана' }).focus();
        await userEvent.hover(named('Мои курсы'));
        await userEvent.keyboard('{Escape}');
        expect(tooltip()).toBeNull();
    });

    it('hides a tooltip the pointer shows on Escape, whatever has the focus', async () => {
        renderFrame();
        named('кнопка экрана').focus();
        await userEvent.hover(named('Наборы'));
        expect(tooltip()?.textContent).toBe('Наборы');
        await userEvent.keyboard('{Escape}');
        expect(tooltip()).toBeNull();
    });

    it('does nothing when an unavailable item is clicked, and draws it in the secondary colour', async () => {
        renderFrame();
        const before = location.href;
        for (const name of ['Мои курсы', 'Наборы']) {
            const item = named(name);
            // Playwright waits for an element marked aria-disabled to be enabled before it clicks it.
            await userEvent.click(item, { force: true });
            expect(location.href).toBe(before);
            expect(screen.queryByRole('button', { name: 'Свернуть панель' })).toBeNull();
            expect(getComputedStyle(item).color).toBe(secondaryColour);
            expect(getComputedStyle(item).backgroundColor).toBe('rgba(0, 0, 0, 0)');
            expect(getComputedStyle(item).cursor).toBe('default');
        }
        expect(getComputedStyle(named('Открыть панель')).color).toBe(textColour);
    });

    it('opens the panel in place of the rail, with the focus on «Свернуть панель»', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        expect(screen.queryByRole('button', { name: 'Открыть панель' })).toBeNull();
        const fold = named('Свернуть панель');
        expect(fold.getAttribute('aria-expanded')).toBe('true');
        expect(document.activeElement).toBe(fold);
        const panel = screen.getByRole('navigation', { name: 'Разделы' });
        expect(panel.textContent).toContain('gradus');
        expect(screen.getByRole('heading', { level: 2, name: 'Недавние' }).checkVisibility()).toBe(true);
        expect(screen.getByText('Курсы появятся здесь, когда вы создадите первый.').checkVisibility()).toBe(true);
        expect(tooltip()).toBeNull();
    });

    it('shows «Мои курсы» and «Наборы» in the panel as text, unavailable and in the secondary colour', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        for (const name of ['Мои курсы', 'Наборы']) {
            const item = named(name);
            expect(item.textContent).toBe(name);
            expect(item.getAttribute('aria-disabled')).toBe('true');
            // Playwright waits for an element marked aria-disabled to be enabled before it clicks it.
            await userEvent.click(item, { force: true });
            expect(getComputedStyle(item).color).toBe(secondaryColour);
        }
        expect(named('Свернуть панель')).toBeInstanceOf(HTMLButtonElement);
    });

    it('folds the panel back into the rail, with the focus on «Открыть панель» and no tooltip after a click', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        await userEvent.click(named('Свернуть панель'));
        expect(screen.queryByRole('button', { name: 'Свернуть панель' })).toBeNull();
        const toggle = named('Открыть панель');
        expect(document.activeElement).toBe(toggle);
        expect(toggle.matches(':focus-visible')).toBe(false);
        expect(toggle.getAttribute('aria-expanded')).toBe('false');
        await userEvent.unhover(document.body);
        expect(tooltip()).toBeNull();
    });

    it('opens and folds the panel from the keyboard, Escape folding it too', async () => {
        renderFrame();
        await userEvent.tab();
        await userEvent.keyboard('{Enter}');
        expect(document.activeElement).toBe(named('Свернуть панель'));
        expect(named('Свернуть панель').matches(':focus-visible')).toBe(true);
        await userEvent.tab();
        expect(document.activeElement).toBe(named('Мои курсы'));
        await userEvent.keyboard('{Escape}');
        expect(screen.queryByRole('button', { name: 'Свернуть панель' })).toBeNull();
        expect(document.activeElement).toBe(named('Открыть панель'));
        // The focus came by the keyboard: it has the ring and the tooltip, as any focus by the keyboard.
        expect(named('Открыть панель').matches(':focus-visible')).toBe(true);
        expect(tooltip()?.textContent).toBe('Открыть панель');
        await userEvent.keyboard('{Enter}');
        await userEvent.keyboard('{Enter}');
        expect(document.activeElement).toBe(named('Открыть панель'));
    });

    it('leaves Escape to the screen while the focus is outside the panel', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        named('кнопка экрана').focus();
        await userEvent.keyboard('{Escape}');
        expect(named('Свернуть панель')).toBeInstanceOf(HTMLButtonElement);
    });

    it('does not take the focus by itself when the page opens', () => {
        renderFrame();
        expect(document.activeElement).toBe(document.body);
    });

    it('makes every target at least 44 × 44 px, and the rail 64 px wide', async () => {
        renderFrame();
        const targets = () => screen.getAllByRole('button').filter((b) => b.textContent !== 'кнопка экрана');
        const atLeast44 = (button: HTMLElement) => {
            const box = button.getBoundingClientRect();
            expect(box.width, button.textContent ?? '').toBeGreaterThanOrEqual(44);
            expect(box.height, button.textContent ?? '').toBeGreaterThanOrEqual(44);
        };
        expect(screen.getByRole('navigation').getBoundingClientRect().width).toBe(64);
        targets().forEach(atLeast44);
        await userEvent.click(named('Открыть панель'));
        expect(targets()).toHaveLength(3);
        targets().forEach(atLeast44);
    });

    it('draws the page dark, in the system font', () => {
        renderFrame();
        const frame = screen.getByRole('navigation').parentElement as HTMLElement;
        expect(getComputedStyle(frame).backgroundColor).toBe('rgb(15, 17, 20)');
        expect(getComputedStyle(frame).color).toBe(textColour);
        expect(getComputedStyle(frame).fontFamily).toBe('Inter, system-ui, sans-serif');
    });

    // The stylesheet as text is checked here: the project in Node reads a stylesheet as empty.
    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).toContain('font-family: Inter, system-ui, sans-serif;');
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });

    it('names no other address, in the rail or in the panel', async () => {
        const { container } = renderFrame();
        expect(container.querySelector('[href], [src]')).toBeNull();
        await userEvent.click(named('Открыть панель'));
        expect(container.querySelector('[href], [src]')).toBeNull();
    });
});
