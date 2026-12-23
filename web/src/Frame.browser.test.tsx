// The frame in Chromium: its tooltips, its panel and the keyboard, with real events from the
// pointer and the keys, and its look as the stylesheet draws it.
import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import chatCss from './chat.css?raw';
import courseCss from './course.css?raw';
import coursesCss from './courses.css?raw';
import { Frame } from './Frame';
import css from './frame.css?raw';
import kitsCss from './kits.css?raw';
import { PANEL_KEY } from './panel';
import type { Screen } from './paths';
import settingsCss from './settings.css?raw';
import type { Store } from './store';

afterEach(async () => {
    cleanup();
    // The pointer stays where a test left it: away from the page's left edge, it hovers nothing.
    await userEvent.unhover(document.body);
});

/** Draws the frame on the screen `screen`, keeping the panel in `store`, or in the browser's storage with none given. */
const renderFrame = ({ screen: shown = { kind: 'start' }, store }: { screen?: Screen; store?: Store } = {}) =>
    render(
        <Frame screen={shown} {...(store === undefined ? {} : { store })}>
            <main>
                <button type="button">кнопка экрана</button>
            </main>
        </Frame>,
    );

/** The items that are links: the courses, the kits and the settings. */
const links = ['Мои курсы', 'Наборы', 'Настройки'];
/** The item with the name: the items of the courses, of the kits and of the settings are links, the rest are buttons. */
const named = (name: string) => screen.getByRole(links.includes(name) ? 'link' : 'button', { name });
const tooltip = () => screen.queryByRole('tooltip');
/** The icon the button shows: the icon of gradus has the class icon-logo. */
const icon = (button: HTMLElement) => button.querySelector('svg')?.getAttribute('class');

/** The stylesheets of the screens beside the rail: the page's own basis is in each. */
const screenSheets = {
    'frame.css': css,
    'chat.css': chatCss,
    'course.css': courseCss,
    'courses.css': coursesCss,
    'kits.css': kitsCss,
    'settings.css': settingsCss,
};

const textColour = 'rgb(236, 238, 241)';
const hoverColour = 'rgb(35, 39, 46)';

describe('Frame in the browser', () => {
    it('shows the name of each item of the rail as a tooltip under the pointer', async () => {
        renderFrame();
        for (const name of ['Открыть панель', 'Мои курсы', 'Наборы', 'Настройки']) {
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

    it('takes the keyboard focus on every item, and shows its tooltip', async () => {
        renderFrame();
        for (const name of ['Открыть панель', 'Мои курсы', 'Наборы', 'Настройки']) {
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

    it('draws «Наборы» on the rail as a link to the kits, lit under the pointer, on the kits and on a kit’s page', async () => {
        const background = () => getComputedStyle(named('Наборы')).backgroundColor;
        renderFrame();
        const link = named('Наборы');
        expect(link.getAttribute('href')).toBe('/kits');
        expect(link.getAttribute('aria-disabled')).toBeNull();
        expect(getComputedStyle(link).color).toBe(textColour);
        expect(getComputedStyle(link).cursor).toBe('pointer');
        expect(background()).toBe('rgba(0, 0, 0, 0)');
        await userEvent.hover(link);
        expect(background()).toBe(hoverColour);
        await userEvent.unhover(link);
        cleanup();
        renderFrame({ screen: { kind: 'kits' } });
        expect(background()).toBe(hoverColour);
        expect(named('Наборы').getAttribute('aria-current')).toBe('page');
        expect(getComputedStyle(named('Мои курсы')).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        cleanup();
        renderFrame({ screen: { kind: 'kit', id: 'go' } });
        expect(background()).toBe(hoverColour);
        expect(named('Наборы').getAttribute('aria-current')).toBeNull();
        cleanup();
        renderFrame({ screen: { kind: 'courses' } });
        expect(background()).toBe('rgba(0, 0, 0, 0)');
    });

    it('stands «Настройки» apart at the bottom of the rail, and of the panel, lit on the settings', async () => {
        renderFrame();
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        const style = getComputedStyle(rail);
        expect(named('Настройки').getBoundingClientRect().bottom + Number.parseFloat(style.paddingBottom)).toBe(
            rail.getBoundingClientRect().bottom,
        );
        expect(
            named('Настройки').getBoundingClientRect().top - named('Наборы').getBoundingClientRect().bottom,
        ).toBeGreaterThan(100);
        expect(getComputedStyle(named('Настройки')).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        cleanup();
        renderFrame({ screen: { kind: 'settings' } });
        expect(getComputedStyle(named('Настройки')).backgroundColor).toBe(hoverColour);
        expect(named('Настройки').getAttribute('aria-current')).toBe('page');
        await userEvent.click(named('Открыть панель'));
        const panel = screen.getByRole('navigation', { name: 'Разделы' });
        const item = within(panel).getByRole('link', { name: 'Настройки' });
        expect(item.getAttribute('aria-current')).toBe('page');
        expect(item.getBoundingClientRect().bottom + Number.parseFloat(getComputedStyle(panel).paddingBottom)).toBe(
            panel.getBoundingClientRect().bottom,
        );
    });

    it('draws «Мои курсы» on the rail as a link to the list, lit under the pointer, on the list and on a course’s page', async () => {
        const background = () => getComputedStyle(named('Мои курсы')).backgroundColor;
        renderFrame();
        const link = named('Мои курсы');
        expect(link.getAttribute('href')).toBe('/courses');
        expect(getComputedStyle(link).color).toBe(textColour);
        expect(getComputedStyle(link).textDecorationLine).toBe('none');
        expect(background()).toBe('rgba(0, 0, 0, 0)');
        await userEvent.hover(link);
        expect(background()).toBe(hoverColour);
        await userEvent.unhover(link);
        cleanup();
        renderFrame({ screen: { kind: 'courses' } });
        expect(background()).toBe(hoverColour);
        expect(named('Мои курсы').getAttribute('aria-current')).toBe('page');
        cleanup();
        renderFrame({ screen: { kind: 'course', id: 'a' } });
        expect(background()).toBe(hoverColour);
        expect(named('Мои курсы').getAttribute('aria-current')).toBeNull();
        cleanup();
        renderFrame({ screen: { kind: 'chat', id: 'a' } });
        expect(background()).toBe('rgba(0, 0, 0, 0)');
    });

    it('draws neither the rail nor the panel on a lesson, its screen from the left edge of the window', () => {
        renderFrame({ screen: { kind: 'lesson', id: 'a' } });
        expect(screen.queryByRole('navigation')).toBeNull();
        expect(screen.queryByRole('button', { name: 'Открыть панель' })).toBeNull();
        expect(screen.queryByRole('link')).toBeNull();
        expect(screen.getByRole('main').getBoundingClientRect().left).toBe(0);
        // Every other screen keeps the rail.
        for (const shown of [
            { kind: 'start' },
            { kind: 'courses' },
            { kind: 'course', id: 'a' },
            { kind: 'chat', id: 'a' },
            { kind: 'kits' },
            { kind: 'kit', id: 'go' },
            { kind: 'settings' },
        ] satisfies Screen[]) {
            cleanup();
            renderFrame({ screen: shown });
            expect(screen.getByRole('navigation', { name: 'Разделы' })).not.toBeNull();
            expect(screen.getByRole('main').getBoundingClientRect().left).toBe(64);
        }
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
        expect(tooltip()).toBeNull();
    });

    it('shows «Наборы» in the panel as a link to the kits, lit and current on the kits alone', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        const link = named('Наборы');
        expect(link.textContent).toBe('Наборы');
        expect(link.getAttribute('href')).toBe('/kits');
        expect(link.getAttribute('aria-current')).toBeNull();
        expect(getComputedStyle(link).color).toBe(textColour);
        expect(getComputedStyle(link).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        cleanup();
        // The panel opened stays open on the next page.
        renderFrame({ screen: { kind: 'kits' } });
        expect(named('Наборы').getAttribute('aria-current')).toBe('page');
        expect(getComputedStyle(named('Наборы')).backgroundColor).toBe(hoverColour);
        expect(getComputedStyle(named('Наборы')).fontWeight).toBe('600');
        expect(named('Мои курсы').getAttribute('aria-current')).toBeNull();
        cleanup();
        // On a kit's page the panel lights no item, as on a course's page.
        renderFrame({ screen: { kind: 'kit', id: 'go' } });
        expect(named('Наборы').getAttribute('aria-current')).toBeNull();
        expect(getComputedStyle(named('Наборы')).backgroundColor).toBe('rgba(0, 0, 0, 0)');
    });

    it('shows «Мои курсы» in the panel as a link to the list, lit and current on the list alone', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        const link = named('Мои курсы');
        expect(link.textContent).toBe('Мои курсы');
        expect(link.getAttribute('href')).toBe('/courses');
        expect(link.getAttribute('aria-current')).toBeNull();
        expect(getComputedStyle(link).color).toBe(textColour);
        expect(getComputedStyle(link).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        cleanup();
        // The panel opened stays open on the next page.
        renderFrame({ screen: { kind: 'courses' } });
        expect(named('Мои курсы').getAttribute('aria-current')).toBe('page');
        expect(getComputedStyle(named('Мои курсы')).backgroundColor).toBe(hoverColour);
        expect(getComputedStyle(named('Мои курсы')).fontWeight).toBe('600');
    });

    it('holds no list of the courses in the panel: its three items are its only links', async () => {
        renderFrame({ screen: { kind: 'course', id: 'a' } });
        await userEvent.click(named('Открыть панель'));
        const panel = screen.getByRole('navigation', { name: 'Разделы' });
        expect(within(panel).queryByRole('region')).toBeNull();
        expect(within(panel).queryByRole('heading')).toBeNull();
        expect(within(panel).queryByText('Недавние')).toBeNull();
        expect(
            within(panel)
                .getAllByRole('link')
                .map((link) => link.textContent),
        ).toEqual(['Мои курсы', 'Наборы', 'Настройки']);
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

    // On a busy page the icon under the pointer turns only after the button is pressed. Chromium makes no
    // click of a press whose element has left the page, so the press must fall on the button itself.
    it('opens the panel by a click during which the icon turns', async () => {
        renderFrame();
        const toggle = named('Открыть панель');
        await userEvent.hover(toggle);
        expect(icon(toggle)).toBe('icon');
        let turned: string | null | undefined;
        const turn = () => {
            fireEvent.mouseLeave(toggle);
            turned = icon(toggle);
        };
        document.addEventListener('mousedown', turn, { once: true });
        await userEvent.click(toggle);
        expect(turned).toBe('icon-logo');
        expect(named('Свернуть панель')).toBeInstanceOf(HTMLButtonElement);
    });

    it('leaves Escape to the screen while the focus is outside the panel', async () => {
        renderFrame();
        await userEvent.click(named('Открыть панель'));
        named('кнопка экрана').focus();
        await userEvent.keyboard('{Escape}');
        expect(named('Свернуть панель')).toBeInstanceOf(HTMLButtonElement);
    });

    it('keeps the panel open on the page its item loads, and folded once folded, in the browser’s storage', async () => {
        renderFrame({ screen: { kind: 'courses' } });
        await userEvent.click(named('Открыть панель'));
        expect(window.localStorage.getItem(PANEL_KEY)).toBe('open');
        // Each item loads a page of its own: the frame is drawn anew, here on the kits.
        cleanup();
        renderFrame({ screen: { kind: 'kits' } });
        expect(named('Свернуть панель').getAttribute('aria-expanded')).toBe('true');
        expect(named('Наборы').getAttribute('aria-current')).toBe('page');
        expect(screen.queryByRole('button', { name: 'Открыть панель' })).toBeNull();
        // The page opened with the panel takes no focus by itself.
        expect(document.activeElement).toBe(document.body);
        // A lesson draws no panel, kept open or not, and the next page has it open still.
        cleanup();
        renderFrame({ screen: { kind: 'lesson', id: 'a' } });
        expect(screen.queryByRole('navigation')).toBeNull();
        cleanup();
        renderFrame({ screen: { kind: 'settings' } });
        await userEvent.click(named('Свернуть панель'));
        expect(window.localStorage.getItem(PANEL_KEY)).toBeNull();
        cleanup();
        renderFrame({ screen: { kind: 'courses' } });
        expect(named('Открыть панель').getAttribute('aria-expanded')).toBe('false');
        expect(screen.queryByRole('button', { name: 'Свернуть панель' })).toBeNull();
    });

    it('draws the panel as the pages after it left it when the browser brings the page back from its cache', async () => {
        const shown = (persisted: boolean) =>
            act(() => {
                window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted }));
            });
        renderFrame({ screen: { kind: 'courses' } });
        await userEvent.click(named('Открыть панель'));
        named('кнопка экрана').focus();
        // The page after it folded the panel; this one comes back by Back.
        window.localStorage.removeItem(PANEL_KEY);
        await shown(false);
        expect(named('Свернуть панель')).toBeInstanceOf(HTMLButtonElement);
        await shown(true);
        expect(named('Открыть панель').getAttribute('aria-expanded')).toBe('false');
        expect(document.activeElement).toBe(named('кнопка экрана'));
        window.localStorage.setItem(PANEL_KEY, 'open');
        await shown(true);
        expect(named('Свернуть панель').getAttribute('aria-expanded')).toBe('true');
        expect(document.activeElement).toBe(named('кнопка экрана'));
    });

    it('opens on the rail and still opens the panel with no storage to keep it in', async () => {
        renderFrame({ store: null });
        await userEvent.click(named('Открыть панель'));
        expect(named('Свернуть панель')).toBeInstanceOf(HTMLButtonElement);
        expect(window.localStorage.getItem(PANEL_KEY)).toBeNull();
        cleanup();
        renderFrame({ store: null });
        expect(named('Открыть панель')).toBeInstanceOf(HTMLButtonElement);
    });

    it('does not take the focus by itself when the page opens', () => {
        renderFrame();
        expect(document.activeElement).toBe(document.body);
    });

    it('makes every target at least 44 × 44 px, and the rail 64 px wide', async () => {
        renderFrame();
        const targets = () =>
            [...screen.getAllByRole('button'), ...screen.getAllByRole('link')].filter(
                (b) => b.textContent !== 'кнопка экрана',
            );
        const atLeast44 = (target: HTMLElement) => {
            const box = target.getBoundingClientRect();
            expect(box.width, target.textContent ?? '').toBeGreaterThanOrEqual(44);
            expect(box.height, target.textContent ?? '').toBeGreaterThanOrEqual(44);
        };
        expect(screen.getByRole('navigation').getBoundingClientRect().width).toBe(64);
        expect(targets()).toHaveLength(4);
        targets().forEach(atLeast44);
        await userEvent.click(named('Открыть панель'));
        expect(targets()).toHaveLength(4);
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

    it('names no other address than gradus’s own pages, in the rail or in the panel', async () => {
        const { container } = renderFrame();
        const addresses = () => [...container.querySelectorAll('[href]')].map((each) => each.getAttribute('href'));
        expect(container.querySelector('[src]')).toBeNull();
        expect(addresses()).toEqual(['/courses', '/kits', '/settings']);
        await userEvent.click(named('Открыть панель'));
        expect(container.querySelector('[src]')).toBeNull();
        expect(addresses()).toEqual(['/courses', '/kits', '/settings']);
    });
});

// The owner's remark of 2026-12-14: on a long page the rail went up with it, and its items could not
// be reached until the page was scrolled back. The window scrolls as before, and the rail and the
// open panel stay where they are beside it; in a frame so narrow that the page goes under them, they
// scroll with it, or they would cover it.
describe('Frame in a scrolled window', () => {
    // The window as the tests before these had it, given back after each.
    let window0 = { width: 0, height: 0 };

    beforeEach(async () => {
        window0 = { width: window.innerWidth, height: window.innerHeight };
        await page.viewport(1440, 900);
    });

    afterEach(async () => {
        window.scrollTo(0, 0);
        await page.viewport(window0.width, window0.height);
    });

    /** A screen far taller than the window, in a frame as wide as the window or as `width`. */
    const renderTall = (width?: number) =>
        render(
            <div style={width === undefined ? undefined : { width: `${width}px` }}>
                <Frame screen={{ kind: 'course', id: 'a' }}>
                    <main style={{ height: '3000px' }}>
                        <button type="button">кнопка экрана</button>
                    </main>
                </Frame>
            </div>,
        );

    /** The rail or the panel, at the top of the window and as tall as it. */
    const heldToWindow = () => {
        const box = screen.getByRole('navigation', { name: 'Разделы' }).getBoundingClientRect();
        expect(box.top).toBe(0);
        expect(box.height).toBe(window.innerHeight);
    };

    it('keeps the rail at the top of the window, its items and their tooltips over the page', async () => {
        renderTall();
        window.scrollTo(0, 1500);
        expect(window.scrollY).toBe(1500);
        heldToWindow();
        for (const name of ['Открыть панель', 'Мои курсы', 'Наборы', 'Настройки']) {
            const box = named(name).getBoundingClientRect();
            expect(box.top).toBeGreaterThanOrEqual(0);
            expect(box.bottom).toBeLessThanOrEqual(window.innerHeight);
            await userEvent.hover(named(name));
            const tip = tooltip()?.getBoundingClientRect();
            expect(tip).toBeDefined();
            if (tip !== undefined) {
                const over = document.elementFromPoint(tip.right - 4, tip.top + tip.height / 2);
                expect(over?.closest('[role="tooltip"]')).toBe(tooltip());
            }
            await userEvent.unhover(named(name));
        }
    });

    it('keeps the open panel at the top of the window, as tall as it', async () => {
        renderTall();
        await userEvent.click(named('Открыть панель'));
        window.scrollTo(0, 1500);
        expect(window.scrollY).toBe(1500);
        heldToWindow();
        expect(named('Свернуть панель').getBoundingClientRect().top).toBeGreaterThanOrEqual(0);
    });

    it('lets the rail and the panel scroll with the page where the page goes under them', async () => {
        // 64 px of the rail and 320 px of the page do not fit in 360 px.
        renderTall(360);
        window.scrollTo(0, 1500);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(getComputedStyle(rail).position).toBe('static');
        expect(rail.getBoundingClientRect().bottom).toBeLessThan(0);
        cleanup();
        // 280 px of the panel and 320 px of the page do not fit in 500 px; the rail does.
        window.scrollTo(0, 0);
        renderTall(500);
        expect(getComputedStyle(screen.getByRole('navigation', { name: 'Разделы' })).position).toBe('sticky');
        await userEvent.click(named('Открыть панель'));
        window.scrollTo(0, 1500);
        const panel = screen.getByRole('navigation', { name: 'Разделы' });
        expect(getComputedStyle(panel).position).toBe('static');
        expect(panel.getBoundingClientRect().bottom).toBeLessThan(0);
    });

    it('lets the rail scroll with the page in a window lower than the rail, and the panel scroll in itself', async () => {
        // A window zoomed far in: wide enough for the page beside them, lower than the rail.
        await page.viewport(1440, 150);
        renderTall();
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(getComputedStyle(rail).position).toBe('static');
        // The rail itself, its items and its padding, is the 240 px frame.css asks the window for:
        // the item of the settings, at its bottom, stands one gap under the kits where the rail is
        // no taller than its items.
        const style = getComputedStyle(rail);
        const below = Number.parseFloat(style.rowGap) + 44 + Number.parseFloat(style.paddingBottom);
        expect(named('Наборы').getBoundingClientRect().bottom + below - rail.getBoundingClientRect().top).toBe(240);
        window.scrollTo(0, 100);
        expect(named('Наборы').getBoundingClientRect().bottom).toBeLessThanOrEqual(window.innerHeight);
        window.scrollTo(0, 0);
        // The panel stays, as tall as the window, and scrolls its own items into sight.
        await userEvent.click(named('Открыть панель'));
        window.scrollTo(0, 1500);
        heldToWindow();
        const panel = screen.getByRole('navigation', { name: 'Разделы' });
        expect(panel.scrollHeight).toBeGreaterThan(panel.clientHeight);
        panel.scrollTo(0, panel.scrollHeight);
        expect(
            within(panel).getByRole('link', { name: 'Настройки' }).getBoundingClientRect().bottom,
        ).toBeLessThanOrEqual(window.innerHeight);
    });

    // The frame wraps the page under the rail or the panel at the page's basis of 320 px, which each
    // screen sets for itself; frame.css holds the rail and the panel to the window by that basis.
    it('gives every screen beside the rail the basis of 320 px the frame counts on', () => {
        for (const [name, sheet] of Object.entries(screenSheets)) {
            expect(sheet, name).toContain('flex: 999 1 320px;');
            expect(sheet.match(/flex: 999 1 \d+px;/g), name).toEqual(['flex: 999 1 320px;']);
        }
    });
});
