// The frame in Chromium: its tooltips, its panel and the keyboard, with real events from the
// pointer and the keys, and its look as the stylesheet draws it.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { userEvent } from 'vitest/browser';
import type { ListedCourse } from './api';
import { Frame, type ReadCourses } from './Frame';
import css from './frame.css?raw';
import type { Screen } from './paths';

afterEach(async () => {
    cleanup();
    // The pointer stays where a test left it: away from the page's left edge, it hovers nothing.
    await userEvent.unhover(document.body);
});

const renderFrame = ({
    screen: shown = { kind: 'start' },
    readCourses = async () => [],
}: {
    screen?: Screen;
    readCourses?: ReadCourses;
} = {}) =>
    render(
        <Frame screen={shown} readCourses={readCourses}>
            <main>
                <button type="button">кнопка экрана</button>
            </main>
        </Frame>,
    );

/** The item with the name: the items of the courses and of the kits are links, the rest are buttons. */
const named = (name: string) =>
    screen.getByRole(name === 'Мои курсы' || name === 'Наборы' ? 'link' : 'button', { name });
const tooltip = () => screen.queryByRole('tooltip');
/** The icon the button shows: the icon of gradus has the class icon-logo. */
const icon = (button: HTMLElement) => button.querySelector('svg')?.getAttribute('class');

const textColour = 'rgb(236, 238, 241)';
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

    it('takes the keyboard focus on every item, and shows its tooltip', async () => {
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

    it('draws «Мои курсы» on the rail as a link to the list, lit under the pointer, on the list and on a course’s page and lesson', async () => {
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
        renderFrame({ screen: { kind: 'lesson', id: 'a' } });
        expect(background()).toBe(hoverColour);
        expect(named('Мои курсы').getAttribute('aria-current')).toBeNull();
        cleanup();
        renderFrame({ screen: { kind: 'chat', id: 'a' } });
        expect(background()).toBe('rgba(0, 0, 0, 0)');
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
        expect((await screen.findByText('Курсы появятся здесь, когда вы создадите первый.')).checkVisibility()).toBe(
            true,
        );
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
        renderFrame({ screen: { kind: 'kits' } });
        await userEvent.click(named('Открыть панель'));
        expect(named('Наборы').getAttribute('aria-current')).toBe('page');
        expect(getComputedStyle(named('Наборы')).backgroundColor).toBe(hoverColour);
        expect(getComputedStyle(named('Наборы')).fontWeight).toBe('600');
        expect(named('Мои курсы').getAttribute('aria-current')).toBeNull();
        cleanup();
        // On a kit's page the panel lights no item, as on a course's page.
        renderFrame({ screen: { kind: 'kit', id: 'go' } });
        await userEvent.click(named('Открыть панель'));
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
        renderFrame({ screen: { kind: 'courses' } });
        await userEvent.click(named('Открыть панель'));
        expect(named('Мои курсы').getAttribute('aria-current')).toBe('page');
        expect(getComputedStyle(named('Мои курсы')).backgroundColor).toBe(hoverColour);
        expect(getComputedStyle(named('Мои курсы')).fontWeight).toBe('600');
    });

    it('lists every course under «Недавние», as read when the panel opens, each where it opens, the open one current', async () => {
        const courses: ListedCourse[] = [
            { id: 'a', name: 'Конкурентность в Go', created: '', changed: '', routed: true },
            { id: 'b', name: 'Профилирование', created: '', changed: '', routed: false },
            { id: 'c', name: 'c', created: '', changed: '', routed: false, broken: true },
        ];
        let reads = 0;
        renderFrame({
            screen: { kind: 'chat', id: 'b' },
            readCourses: async () => {
                reads++;
                return courses;
            },
        });
        expect(reads).toBe(0);
        await userEvent.click(named('Открыть панель'));
        const recent = screen.getByRole('region', { name: 'Недавние' });
        const links = await within(recent).findAllByRole('link');
        expect(reads).toBe(1);
        expect(links.map((link) => [link.textContent, link.getAttribute('href')])).toEqual([
            ['Конкурентность в Go', '/courses/a'],
            ['Профилирование', '/courses/b/chat'],
            ['c', '/courses/c'],
        ]);
        expect(links.map((link) => link.getAttribute('aria-current'))).toEqual([null, 'page', null]);
        expect(getComputedStyle(links[1] as HTMLElement).backgroundColor).toBe(hoverColour);
        expect(getComputedStyle(links[1] as HTMLElement).fontWeight).toBe('600');
        expect(getComputedStyle(links[0] as HTMLElement).backgroundColor).toBe('rgba(0, 0, 0, 0)');
        expect(within(recent).queryByText('Курсы появятся здесь, когда вы создадите первый.')).toBeNull();
        for (const link of links) {
            expect(link.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
        }
    });

    it('marks the course of the lesson current under «Недавние»', async () => {
        renderFrame({
            screen: { kind: 'lesson', id: 'a' },
            readCourses: async () => [{ id: 'a', name: 'Go', created: '', changed: '', routed: true }],
        });
        await userEvent.click(named('Открыть панель'));
        const [link] = await within(screen.getByRole('region', { name: 'Недавние' })).findAllByRole('link');
        expect(link?.getAttribute('aria-current')).toBe('page');
    });

    it('says so under «Недавние» when the courses cannot be read', async () => {
        renderFrame({ readCourses: async () => Promise.reject(new Error('down')) });
        await userEvent.click(named('Открыть панель'));
        expect(await screen.findByText('Не удалось загрузить курсы.')).toBeTruthy();
        expect(screen.queryByText('Курсы появятся здесь, когда вы создадите первый.')).toBeNull();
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
        expect(targets()).toHaveLength(3);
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

    it('names no other address than gradus’s own pages, in the rail or in the panel', async () => {
        const { container } = renderFrame({
            readCourses: async () => [{ id: 'a', name: 'Go', created: '', changed: '', routed: true }],
        });
        const addresses = () => [...container.querySelectorAll('[href]')].map((each) => each.getAttribute('href'));
        expect(container.querySelector('[src]')).toBeNull();
        expect(addresses()).toEqual(['/courses', '/kits']);
        await userEvent.click(named('Открыть панель'));
        await screen.findByRole('link', { name: 'Go' });
        expect(container.querySelector('[src]')).toBeNull();
        expect(addresses()).toEqual(['/courses', '/kits', '/courses/a']);
    });
});
