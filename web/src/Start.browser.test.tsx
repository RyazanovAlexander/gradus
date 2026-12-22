// The start screen in Chromium, in the frame of the screens, whose stylesheet holds the colours:
// the field, the examples that fill it, the button that sends the request, with fetch replaced, the
// keyboard, and the look as the stylesheet draws it.
import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { Frame } from './Frame';
import { texts } from './i18n';
import { startPath } from './paths';
import { Start } from './Start';
import css from './start.css?raw';

const examples = texts.ru.start.examples;

beforeEach(async () => {
    // The size the mockup is drawn at, its $preview.
    await page.viewport(1440, 900);
});

afterEach(async () => {
    cleanup();
    vi.unstubAllGlobals();
    await userEvent.unhover(document.body);
});

// The start screen with fetch answering as given, by default with the course created, and the opening of
// a page caught.
const course = { id: '2026-12-08-153012-k7f2', name: 'Go', created: '2026-12-08T15:30:12.345+03:00' };

// The page a test's learner came from: a kit's page of this origin, which brings a request.
const fromKit = () => `${window.location.origin}/kits/go`;

function renderSending(
    answer: () => Promise<Response> = async () => Response.json(course, { status: 201 }),
    cameFrom = fromKit(),
) {
    const fetch = vi.fn((_url: string, _init: { method: string; body: string }) => answer());
    vi.stubGlobal('fetch', fetch);
    const open = vi.fn();
    const rendered = render(
        <Frame>
            <Start open={open} cameFrom={cameFrom} />
        </Frame>,
    );
    return { ...rendered, fetch, open };
}

// Nothing the start screen does in a test leaves the page: a request sent opens nothing.
const renderStart = () => renderSending();

const field = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: 'Что и зачем вы хотите изучить' });
const send = () => screen.getByRole('button', { name: 'Начать курс' });
const example = (label: string) => screen.getByRole('button', { name: label });

const textColour = 'rgb(236, 238, 241)';
const secondaryColour = 'rgb(163, 171, 182)';
const hoverColour = 'rgb(35, 39, 46)';
const accentColour = 'rgb(242, 184, 102)';
const pageColour = 'rgb(15, 17, 20)';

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

    it('shows «Начать курс» muted and sending nothing while the field is empty, or holds only spaces', async () => {
        const { fetch, open } = renderSending();
        expect(send().getAttribute('aria-disabled')).toBe('true');
        expect(send().checkVisibility()).toBe(true);
        // Playwright waits for an element marked aria-disabled to be enabled before it clicks it.
        await userEvent.click(send(), { force: true });
        await userEvent.type(field(), '   {Enter}');
        expect(send().getAttribute('aria-disabled')).toBe('true');
        field().focus();
        await userEvent.tab();
        expect(document.activeElement).toBe(send());
        await userEvent.keyboard('{Enter}');
        await userEvent.keyboard(' ');
        expect(fetch).not.toHaveBeenCalled();
        expect(open).not.toHaveBeenCalled();
        const look = getComputedStyle(send());
        expect(look.backgroundColor).toBe(hoverColour);
        expect(look.color).toBe(secondaryColour);
        expect(look.cursor).toBe('default');
        expect(getComputedStyle(send().querySelector('svg') as SVGElement).strokeWidth).toBe('2px');
    });

    it('draws «Начать курс» amber, as the mockup does, once there is a request', async () => {
        renderSending();
        await userEvent.click(example(examples[0].label));
        expect(send().getAttribute('aria-disabled')).toBe('false');
        const look = getComputedStyle(send());
        expect(look.backgroundColor).toBe(accentColour);
        expect(look.color).toBe(pageColour);
        expect(look.cursor).toBe('pointer');
        await userEvent.clear(field());
        expect(send().getAttribute('aria-disabled')).toBe('true');
    });

    it('creates the course with the request by «Начать курс» and opens its chat', async () => {
        const { fetch, open } = renderSending();
        await userEvent.type(field(), '  Хочу понять каналы в Go ');
        await userEvent.click(send());
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}/chat`));
        expect(fetch).toHaveBeenCalledTimes(1);
        expect(fetch).toHaveBeenCalledWith('/api/courses', expect.objectContaining({ method: 'POST' }));
        expect(JSON.parse(fetch.mock.calls[0]?.[1].body ?? '')).toEqual({ request: '  Хочу понять каналы в Go ' });
    });

    it('sends the request by Enter in the field', async () => {
        const { fetch, open } = renderSending();
        await userEvent.click(example(examples[1].label));
        await userEvent.keyboard('{Enter}');
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}/chat`));
        expect(JSON.parse(fetch.mock.calls[0]?.[1].body ?? '')).toEqual({ request: examples[1].request });
    });

    it('breaks the request’s line by Shift+Enter, growing the field downwards with «Начать курс» at its bottom', async () => {
        const { fetch } = renderSending();
        const box = field().parentElement as HTMLElement;
        expect(field().getBoundingClientRect().height).toBe(48);
        await userEvent.type(field(), 'Go{Shift>}{Enter}{/Shift}с нуля');
        expect(field().value).toBe('Go\nс нуля');
        expect(fetch).not.toHaveBeenCalled();
        expect(field().getBoundingClientRect().height).toBe(70);
        expect(box.getBoundingClientRect().bottom - send().getBoundingClientRect().bottom).toBe(11);
    });

    it('wraps a long example in the field, which grows to show it whole', async () => {
        renderStart();
        await userEvent.click(example(examples[0].label));
        expect(field().getBoundingClientRect().height).toBe(70);
        expect(field().scrollHeight).toBe(field().clientHeight);
    });

    it('sends a request once, however often «Начать курс» is pressed while it is on its way', async () => {
        let answer = (_: Response) => {};
        const { fetch, open } = renderSending(() => new Promise<Response>((resolve) => (answer = resolve)));
        await userEvent.type(field(), 'Go');
        await userEvent.click(send());
        expect(send().getAttribute('aria-disabled')).toBe('true');
        await userEvent.click(send(), { force: true });
        await userEvent.keyboard('{Enter}');
        expect(fetch).toHaveBeenCalledTimes(1);
        answer(Response.json(course, { status: 201 }));
        await vi.waitFor(() => expect(open).toHaveBeenCalledTimes(1));
        expect(fetch).toHaveBeenCalledTimes(1);
    });

    it('says that the course was not created, and lets the request be sent again', async () => {
        const { fetch, open } = renderSending(async () => Response.json({ error: 'disk full' }, { status: 500 }));
        await userEvent.type(field(), 'Go');
        await userEvent.click(send());
        const alert = await screen.findByRole('alert');
        expect(alert.textContent).toBe('Не удалось создать курс. Попробуйте ещё раз.');
        expect(field().value).toBe('Go');
        expect(send().getAttribute('aria-disabled')).toBe('false');
        expect(open).not.toHaveBeenCalled();

        fetch.mockImplementation(async () => Response.json(course, { status: 201 }));
        await userEvent.click(send());
        await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}/chat`));
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('says that a request is too long, apart from other failures', async () => {
        renderSending(async () => Response.json({ error: 'the request is longer than 16384 bytes' }, { status: 413 }));
        await userEvent.type(field(), 'Go');
        await userEvent.click(send());
        expect((await screen.findByRole('alert')).textContent).toBe('Запрос слишком длинный: сократите его.');
    });

    it('can send again on the page the browser brings back from the chat by «Назад»', async () => {
        const { fetch, open } = renderSending();
        await userEvent.type(field(), 'Go');
        await userEvent.click(send());
        await vi.waitFor(() => expect(open).toHaveBeenCalledTimes(1));
        expect(send().getAttribute('aria-disabled')).toBe('true');

        // A page shown anew, not from the cache, changes nothing.
        window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: false }));
        await userEvent.click(send(), { force: true });
        expect(fetch).toHaveBeenCalledTimes(1);

        window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }));
        await vi.waitFor(() => expect(send().getAttribute('aria-disabled')).toBe('false'));
        await userEvent.click(send());
        await vi.waitFor(() => expect(open).toHaveBeenCalledTimes(2));
        expect(fetch).toHaveBeenCalledTimes(2);
    });

    it('goes from the rail to the field, «Начать курс» and the examples, in that order, by Tab', async () => {
        renderStart();
        const order = [
            screen.getByRole('button', { name: 'Открыть панель' }),
            screen.getByRole('link', { name: 'Мои курсы' }),
            screen.getByRole('link', { name: 'Наборы' }),
            screen.getByRole('link', { name: 'Настройки' }),
            field(),
            send(),
            ...examples.map(({ label }) => example(label)),
        ];
        for (const element of order) {
            await userEvent.tab();
            expect(document.activeElement).toBe(element);
        }
    });

    describe('with a request in its address, from an example of a course on a kit', () => {
        const request = 'Хочу выучить Go с нуля и написать свой HTTP-сервис & тесты к нему.';
        let before = '';
        beforeEach(() => {
            before = window.location.href;
            window.history.replaceState(
                window.history.state,
                '',
                `${window.location.pathname}?request=${encodeURIComponent(request)}`,
            );
        });
        afterEach(() => {
            window.history.replaceState(window.history.state, '', before);
        });

        it('opens with the request in the field, the focus there and the caret at its end, and sends nothing', async () => {
            const { fetch, open } = renderSending();
            expect(field().value).toBe(request);
            expect(document.activeElement).toBe(field());
            expect([field().selectionStart, field().selectionEnd]).toEqual([request.length, request.length]);
            expect(send().getAttribute('aria-disabled')).toBe('false');
            await new Promise((resolve) => setTimeout(resolve, 50));
            expect(fetch).not.toHaveBeenCalled();
            expect(open).not.toHaveBeenCalled();
        });

        it('forgets the request in its address, so that a reload opens the field empty', () => {
            const path = window.location.pathname;
            renderStart();
            expect(window.location.search).toBe('');
            expect(window.location.pathname).toBe(path);
        });

        it('takes no request from a page that is not a kit of gradus, and keeps the address as it is', () => {
            for (const cameFrom of [
                '',
                'https://example.com/kits/go',
                'https://example.com/kits',
                `${window.location.origin}/courses`,
                'not an address',
            ]) {
                renderSending(undefined, cameFrom);
                expect(field().value, cameFrom).toBe('');
                expect(document.activeElement, cameFrom).toBe(document.body);
                expect(window.location.search, cameFrom).toBe(`?request=${encodeURIComponent(request)}`);
                cleanup();
            }
        });

        it('takes the beginning of a request from the page of the kits, with its last space, to go on from', async () => {
            for (const lang of ['ru', 'en'] as const) {
                document.documentElement.lang = lang;
                const beginning = texts[lang].kits.createRequest;
                window.history.replaceState(window.history.state, '', startPath(beginning).slice(1));
                const { fetch } = renderSending(undefined, `${window.location.origin}/kits?own`);
                const input = screen.getByRole<HTMLTextAreaElement>('textbox');
                expect(input.value).toBe(beginning);
                expect(document.activeElement).toBe(input);
                await userEvent.keyboard('Haskell');
                expect(input.value).toBe(`${beginning}Haskell`);
                expect(window.location.search).toBe('');
                expect(fetch).not.toHaveBeenCalled();
                cleanup();
            }
        });

        it('lets the learner edit the request and starts the course with it by «Начать курс»', async () => {
            const { fetch, open } = renderSending();
            await userEvent.keyboard(' На Go 1.27.');
            await userEvent.click(send());
            await vi.waitFor(() => expect(open).toHaveBeenCalledWith(`/courses/${course.id}/chat`));
            expect(JSON.parse(fetch.mock.calls[0]?.[1].body ?? '')).toEqual({ request: `${request} На Go 1.27.` });
        });
    });

    it('opens with the field empty when its address asks for a blank request', () => {
        const before = window.location.href;
        window.history.replaceState(window.history.state, '', `${window.location.pathname}?request=%20%20`);
        try {
            renderStart();
            expect(field().value).toBe('');
            expect(document.activeElement).toBe(document.body);
        } finally {
            window.history.replaceState(window.history.state, '', before);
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

    it('draws no ring of the focus around the text, and keeps the field’s border as it is', () => {
        renderStart();
        const box = field().parentElement as HTMLElement;
        field().focus();
        expect(document.activeElement).toBe(field());
        expect(getComputedStyle(field()).outlineStyle).toBe('none');
        expect(getComputedStyle(box).borderColor).toBe('rgb(47, 53, 62)');
    });

    // The stylesheet as text is checked here: the project in Node reads a stylesheet as empty.
    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });

    it('names no other address than gradus’s own pages', async () => {
        const { container } = renderStart();
        await userEvent.click(example(examples[0].label));
        expect(container.querySelector('[src]')).toBeNull();
        expect([...container.querySelectorAll('[href]')].map((each) => each.getAttribute('href'))).toEqual([
            '/courses',
            '/kits',
            '/settings',
        ]);
    });
});
