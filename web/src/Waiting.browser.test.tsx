// The places where the learner waits for the tutor (Waiting.tsx; DECISIONS.md, entry 39), drawn in
// Chromium: each a status whose words are read and not drawn, each moving, and nothing moving where
// the system asks for less motion.
import { cleanup, render, screen } from '@testing-library/react';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, describe, expect, it } from 'vitest';

import './frame.css';
import { WaitingBar, WaitingDots, WaitingKit, WaitingLesson, WaitingPicture, WaitingRing } from './Waiting';
import css from './waiting.css?raw';

afterEach(() => {
    cleanup();
    delete document.documentElement.dataset.theme;
});

/** The status of a place: its words read by a screen reader, in a box that draws none of them. */
function status(words: string) {
    const place = screen.getByRole('status');
    expect(place.textContent).toBe(words);
    const said = screen.getByText(words);
    const box = said.getBoundingClientRect();
    expect(box.width * box.height).toBeLessThanOrEqual(1);
    return place;
}

const animation = (element: Element | null, pseudo?: string) => {
    expect(element).not.toBeNull();
    return getComputedStyle(element as Element, pseudo).animationName;
};

describe('Waiting', () => {
    it('draws each place by motion, the words for a screen reader alone', () => {
        const dots = render(<WaitingDots label="Тьютор пишет…" />);
        const marks = Array.from(status('Тьютор пишет…').querySelectorAll('.waiting-dots-marks > span'));
        expect(marks).toHaveLength(3);
        expect(marks[0]?.parentElement?.getAttribute('aria-hidden')).toBe('true');
        expect(animation(marks[0] ?? null)).toBe('waiting-dot');
        expect(animation(marks[2] ?? null)).toBe('waiting-dot');
        expect(getComputedStyle(marks[2] as Element).animationDelay).toBe('0.32s');
        dots.unmount();

        const lesson = render(<WaitingLesson label="Тьютор готовит урок…" />);
        const bones = Array.from(status('Тьютор готовит урок…').querySelectorAll('.waiting-bone'));
        expect(bones).toHaveLength(5);
        expect(animation(bones[0] ?? null, '::after')).toBe('waiting-shine');
        lesson.unmount();

        const kit = render(<WaitingKit label="Тьютор работает с набором…" />);
        const parts = Array.from(status('Тьютор работает с набором…').querySelectorAll('.waiting-bone'));
        expect(parts).toHaveLength(7);
        expect(animation(parts[0] ?? null, '::after')).toBe('waiting-shine');
        kit.unmount();

        const bar = render(<WaitingBar className="tasks-checking" label="Тьютор проверяет решение…" />);
        const place = status('Тьютор проверяет решение…');
        expect(place.classList).toContain('tasks-checking');
        expect(animation(place.querySelector('.waiting-bar-track'), '::before')).toBe('waiting-run');
        bar.unmount();

        const picture = render(<WaitingPicture label="Схема рисуется…" />);
        const frame = status('Схема рисуется…');
        expect(animation(frame, '::after')).toBe('waiting-shine');
        expect(animation(frame.querySelector('.waiting-picture-sketch rect'))).toBe('waiting-draw');
        picture.unmount();

        const { container } = render(
            <button type="button">
                <WaitingRing />
                Проверить
            </button>,
        );
        expect(screen.getByRole('button', { name: 'Проверить' })).toBeTruthy();
        expect(container.querySelector('.waiting-ring')?.getAttribute('aria-hidden')).toBe('true');
        expect(animation(container.querySelector('.waiting-ring'))).toBe('waiting-turn');
    });

    it('gives a status its words once it is in the page, so that a screen reader reads them', () => {
        // The first markup, before any effect, has the motion and no words.
        for (const place of [
            <WaitingDots key="dots" label="Тьютор пишет…" />,
            <WaitingLesson key="lesson" label="Тьютор готовит урок…" />,
            <WaitingBar key="bar" label="Тьютор проверяет решение…" />,
            <WaitingPicture key="picture" label="Схема рисуется…" />,
        ]) {
            const markup = renderToStaticMarkup(place);
            expect(markup).toContain('role="status"');
            expect(markup).not.toMatch(/Тьютор|Схема/);
        }
        render(<WaitingDots label="Тьютор пишет…" />);
        expect(screen.getByRole('status').textContent).toBe('Тьютор пишет…');
    });

    it('moves only where the system asks for no less motion', () => {
        const sheet = new CSSStyleSheet();
        sheet.replaceSync(css);
        const moving: string[] = [];
        let guarded = 0;
        for (const rule of Array.from(sheet.cssRules)) {
            if (rule instanceof CSSMediaRule) {
                expect(rule.conditionText).toBe('(prefers-reduced-motion: no-preference)');
                guarded += rule.cssRules.length;
            } else if (rule instanceof CSSStyleRule && rule.style.animationName !== '') {
                moving.push(rule.selectorText);
            }
        }
        expect(moving).toEqual([]);
        expect(guarded).toBeGreaterThan(0);
    });

    it('shines in the colours of each theme', () => {
        const shine = () => getComputedStyle(document.documentElement).getPropertyValue('--shine').trim();
        expect(shine()).toBe('rgba(255, 255, 255, 0.08)');
        document.documentElement.dataset.theme = 'light';
        expect(shine()).toBe('rgba(255, 255, 255, 0.8)');
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });
});
