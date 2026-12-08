// The markup of the start screen in Node, rendered to HTML on the server's side: its words, the names
// and the states a screen reader is given, and that it names no other address. How it behaves, and
// its stylesheet, which this project reads as empty, are tested in a browser: Start.browser.test.tsx.
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { chatPath, examples, Start } from './Start';

const markup = () => renderToStaticMarkup(<Start />);

describe('Start', () => {
    it('is a main landmark with the title «Чему хотите научиться?»', () => {
        const html = markup();
        expect(html).toMatch(/^<main class="start">/);
        expect(html).toContain('<h1 class="start-title">Чему хотите научиться?</h1>');
    });

    it('labels the field for a screen reader and asks for what and why in its placeholder', () => {
        const html = markup();
        const label = html.match(/<label for="([^"]+)" class="visually-hidden">Что и зачем вы хотите изучить<\/label>/);
        expect(label).not.toBeNull();
        const input = html.match(/<input[^>]*>/)?.[0] ?? '';
        expect(input).toContain(`id="${label?.[1]}"`);
        expect(input).toContain('type="text"');
        expect(input).toContain('placeholder="Опишите, что и зачем хотите изучить"');
        expect(input).toContain('value=""');
    });

    it('sends the field by «Начать курс», a button of its form marked unavailable while the field is empty', () => {
        const html = markup();
        const form = html.match(/<form class="start-field">.*?<\/form>/)?.[0] ?? '';
        const send = form.match(/<button[^>]*aria-label="Начать курс"[^>]*>/)?.[0] ?? '';
        expect(form).toContain('<input');
        expect(send).toContain('type="submit"');
        expect(send).toContain('aria-disabled="true"');
        expect(send).not.toContain(' disabled');
    });

    it('shows no failure before a request is sent', () => {
        expect(markup()).not.toContain('role="alert"');
    });

    it('opens the chat of a course at its path', () => {
        expect(chatPath('2026-12-08-153012-k7f2')).toBe('/courses/2026-12-08-153012-k7f2');
        expect(chatPath('a/b')).toBe('/courses/a%2Fb');
    });

    it('offers the three examples of the mockup as buttons, each with its full request', () => {
        expect(examples.map((example) => example.label)).toEqual([
            'Конкурентность в Go для собеседования на Staff',
            'Go с нуля: написать свой HTTP-сервис',
            'Профилирование и ускорение кода на Go',
        ]);
        expect(examples.map((example) => example.request)).toEqual([
            'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Это нужно для собеседования на позицию Staff Golang.',
            'Хочу выучить Go с нуля и написать свой HTTP-сервис.',
            'Научи меня профилировать и ускорять код на Go.',
        ]);
        const html = markup();
        expect(html.match(/<button type="button" class="start-example">/g)).toHaveLength(3);
        for (const { label } of examples) {
            expect(html).toContain(`<span>${label}</span></button>`);
        }
    });

    it('hides every icon from a screen reader', () => {
        const icons = markup().match(/<svg[^>]*>/g) ?? [];
        expect(icons).toHaveLength(4);
        for (const icon of icons) {
            expect(icon).toContain('aria-hidden="true"');
        }
    });

    it('takes nothing from another address in its markup', () => {
        const html = markup();
        expect(html).not.toMatch(/(?:https?:)?\/\/|\ssrc=|\shref=/);
    });
});
