import { describe, expect, it } from 'vitest';

import type { RouteNode } from './api';
import { finishDate, finishDay, finishTime, unproven } from './finish';
import { texts } from './i18n';

describe('unproven', () => {
    const nodes: RouteNode[] = [
        { node: 'go', title: 'Горутины', known: 'proven' },
        { node: 'patterns', title: 'Паттерны', area: true },
        { node: 'design', title: 'Проектирование', known: 'judged' },
        { node: 'sync', title: 'sync', said: true, known: 'said' },
        { node: 'cond', title: 'sync.Cond', from: 'sync' },
        { node: 'leaks', title: 'Утечки' },
        { node: 'cond2', title: 'sync.Once', from: 'sync', said: true, known: 'said' },
    ];

    it('names the nodes not proven by doing, by the legend and then by the route', () => {
        expect(
            unproven(nodes, texts.ru.finish.states).map(({ node, kind, state }) => [node.title, kind, state]),
        ).toEqual([
            ['Проектирование', 'judged', 'проверено на глаз'],
            ['sync', 'said', 'со слов'],
            ['sync.Once', 'said', 'со слов'],
            ['Утечки', 'ahead', 'не начат'],
            ['sync.Cond', 'added', 'не начат'],
            ['Паттерны', 'area', 'крупная тема'],
        ]);
        expect(unproven([{ node: 'a', title: 'A', known: 'proven' }], texts.ru.finish.states)).toEqual([]);
    });

    it('says their states in English', () => {
        expect(unproven(nodes, texts.en.finish.states).map(({ state }) => state)).toEqual([
            'judged by eye',
            'by your word',
            'by your word',
            'not begun',
            'not begun',
            'large topic',
        ]);
    });
});

describe('the date of the finish', () => {
    // A time of the browser's own zone, so that the test holds in any.
    const at = new Date(2026, 11, 9, 8, 5).toISOString();

    it('is said as the screens say it', () => {
        const locale = texts.ru.finish.locale;
        expect(finishDay(at, locale)).toBe('9 декабря');
        expect(finishDate(at, locale)).toBe('9 декабря 2026');
        expect(finishTime(at, locale)).toBe('9 декабря 2026, 08:05');
    });

    it('is said in English', () => {
        const locale = texts.en.finish.locale;
        expect(finishDay(at, locale)).toBe('9 December');
        expect(finishDate(at, locale)).toBe('9 December 2026');
        expect(finishTime(at, locale)).toBe('9 December 2026, 08:05');
    });
});
