// The start screen in Chromium, in the frame of the screens, whose stylesheet holds the colours:
// the field, the examples that fill it, the button that sends nothing yet, the keyboard, and the look
// as the stylesheet draws it.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { Frame } from './Frame';
import { examples, Start } from './Start';
import css from './start.css?raw';

beforeEach(async () => {
    // The size the mockup is drawn at, its $preview.
    await page.viewport(1440, 900);
});

afterEach(async () => {
    cleanup();
    await userEvent.unhover(document.body);
});

const renderStart = () =>
    render(
        <Frame>
            <Start />
        </Frame>,
    );

const field = () => screen.getByRole<HTMLInputElement>('textbox', { name: 'Что и зачем вы хотите изучить' });
const send = () => screen.getByRole('button', { name: 'Начать курс' });
const example = (label: string) => screen.getByRole('button', { name: label });

const textColour = 'rgb(236, 238, 241)';
const secondaryColour = 'rgb(163, 171, 182)';
const hoverColour = 'rgb(35, 39, 46)';

describe('Start in the browser', () => {
    it('asks «Чему хотите научиться?» and shows an empty field with its placeholder', () => {
        renderStart();
        expect(screen.getByRole('heading', { level: 1, name: 'Чему хотите научиться?' }).checkVisibility()).toBe(true);
        expect(field().checkVisibility()).toBe(true);
        expect(field().value).toBe('');
        expect(field().placeholder).toBe('Опишите, что и зачем хотите изучить');
    });

    it('gives the field its label for a screen reader without drawing it', () => {
        renderStart();
        const label = screen.getByText('Что и зачем вы хотите изучить');
        expect(label).toBeInstanceOf(HTMLLabelElement);
        const box = label.getBoundingClientRect();
        expect(box.width).toBeLessThanOrEqual(1);
        expect(box.height).toBeLessThanOrEqual(1);
    });

    it('puts the full request of an example into the field, in place of what was there, and the focus there', async () => {
        renderStart();
        await userEvent.type(field(), 'что-то своё');
        for (const { label, request } of examples) {
            await userEvent.click(example(label));
            expect(field().value).toBe(request);
            expect(document.activeElement).toBe(field());
            expect([field().selectionStart, field().selectionEnd]).toEqual([request.length, request.length]);
        }
        await userEvent.keyboard(' и про пулы');
        expect(field().value).toBe(`${examples[2].request} и про пулы`);
    });

    it('puts the caret at the end when the example picked is already in the field', async () => {
        renderStart();
        const { label, request } = examples[0];
        await userEvent.click(example(label));
        field().setSelectionRange(0, 0);
        await userEvent.click(example(label));
        expect(field().value).toBe(request);
        expect([field().selectionStart, field().selectionEnd]).toEqual([request.length, request.length]);
    });

    it('puts the request of an example into the field from the keyboard, by Enter and by Space', async () => {
        renderStart();
        for (const [key, { label, request }] of [
            ['{Enter}', examples[1]],
            [' ', examples[2]],
        ] as const) {
            example(label).focus();
            await userEvent.keyboard(key);
            expect(field().value).toBe(request);
            expect(document.activeElement).toBe(field());
            expect(field().selectionStart).toBe(request.length);
        }
    });

    it('takes what is typed, and sends nothing on Enter', async () => {
        renderStart();
        const before = location.href;
        await userEvent.type(field(), 'Хочу понять каналы в Go{Enter}');
        expect(field().value).toBe('Хочу понять каналы в Go');
        expect(document.activeElement).toBe(field());
        expect(location.href).toBe(before);
    });

    it('shows «Начать курс», which takes the focus and does nothing, drawn muted', async () => {
        renderStart();
        const before = location.href;
        await userEvent.click(example(examples[0].label));
        expect(send().getAttribute('aria-disabled')).toBe('true');
        expect(send().checkVisibility()).toBe(true);
        // Playwright waits for an element marked aria-disabled to be enabled before it clicks it.
        await userEvent.click(send(), { force: true });
        field().focus();
        await userEvent.tab();
        expect(document.activeElement).toBe(send());
        await userEvent.keyboard('{Enter}');
        await userEvent.keyboard(' ');
        expect(field().value).toBe(examples[0].request);
        expect(location.href).toBe(before);
        const look = getComputedStyle(send());
        expect(look.backgroundColor).toBe(hoverColour);
        expect(look.color).toBe(secondaryColour);
        expect(look.cursor).toBe('default');
        expect(getComputedStyle(send().querySelector('svg') as SVGElement).strokeWidth).toBe('2px');
    });

    it('goes from the rail to the field, «Начать курс» and the examples, in that order, by Tab', async () => {
        renderStart();
        const order = [
            screen.getByRole('button', { name: 'Открыть панель' }),
            screen.getByRole('button', { name: 'Мои курсы' }),
            screen.getByRole('button', { name: 'Наборы' }),
            field(),
            send(),
            ...examples.map(({ label }) => example(label)),
        ];
        for (const element of order) {
            await userEvent.tab();
            expect(document.activeElement).toBe(element);
        }
    });

    it('does not take the focus by itself when the page opens', () => {
        renderStart();
        expect(document.activeElement).toBe(document.body);
    });

    it('makes «Начать курс» and every example a target of at least 44 × 44 px', () => {
        renderStart();
        for (const target of [send(), ...examples.map(({ label }) => example(label))]) {
            const box = target.getBoundingClientRect();
            expect(box.width, target.textContent ?? '').toBeGreaterThanOrEqual(44);
            expect(box.height, target.textContent ?? '').toBeGreaterThanOrEqual(44);
        }
        expect(send().getBoundingClientRect().width).toBe(48);
        expect(send().getBoundingClientRect().height).toBe(48);
    });

    it('stands in the middle of the page at 1440 px: the field 760 px wide, the examples 700 px', () => {
        renderStart();
        const main = screen.getByRole('main').getBoundingClientRect();
        const middle = main.left + main.width / 2;
        const box = field().parentElement?.getBoundingClientRect() as DOMRect;
        const list = example(examples[0].label).parentElement?.getBoundingClientRect() as DOMRect;
        const heading = screen.getByRole('heading', { level: 1 }).getBoundingClientRect();
        expect(box.width).toBe(760);
        expect(list.width).toBe(700);
        for (const part of [box, list, heading]) {
            expect(part.left + part.width / 2).toBeCloseTo(middle, 0);
        }
        // Vertically too: the parts together, between the top of the page and its bottom.
        expect(heading.top - main.top).toBeCloseTo(main.bottom - list.bottom, 0);
    });

    it('draws the title, the field and the examples as the mockup does', () => {
        renderStart();
        const title = getComputedStyle(screen.getByRole('heading', { level: 1 }));
        expect([title.fontSize, title.lineHeight, title.fontWeight]).toEqual(['40px', '48px', '500']);
        const box = getComputedStyle(field().parentElement as HTMLElement);
        expect(box.backgroundColor).toBe('rgb(28, 32, 38)');
        expect(box.borderColor).toBe('rgb(47, 53, 62)');
        expect(box.borderRadius).toBe('34px');
        const input = getComputedStyle(field());
        expect([input.color, input.fontSize, input.fontFamily]).toEqual([
            textColour,
            '17px',
            'Inter, system-ui, sans-serif',
        ]);
        expect(input.backgroundColor).toBe('rgba(0, 0, 0, 0)');
        expect(getComputedStyle(field(), '::placeholder').color).toBe(secondaryColour);
        for (const { label } of examples) {
            const look = getComputedStyle(example(label));
            expect([look.color, look.fontSize, look.backgroundColor, look.cursor]).toEqual([
                textColour,
                '16px',
                'rgba(0, 0, 0, 0)',
                'pointer',
            ]);
            expect(getComputedStyle(example(label).querySelector('svg') as SVGElement).stroke).toBe(secondaryColour);
        }
    });

    // The stylesheet as text is checked here: the project in Node reads a stylesheet as empty.
    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });

    it('names no other address', async () => {
        const { container } = renderStart();
        await userEvent.click(example(examples[0].label));
        expect(container.querySelector('[href], [src]')).toBeNull();
    });
});
