// The rule that places the route's nodes and arrows: on the graph of the mockup it gives the mockup's
// own places, draft/mockup/CourseHome.dc.html; and the counts over the graph.
import { describe, expect, it } from 'vitest';

import type { RouteNode } from './api';
import { counts, kindOf, layout } from './graph';

/** The route of the mockup, as the tutor of tools/screens builds it. */
const MOCKUP: RouteNode[] = [
    { node: 'goroutines', title: 'Горутины и планировщик' },
    { node: 'channels', title: 'Каналы и select' },
    { node: 'sync', title: 'sync: Mutex, WaitGroup', after: ['goroutines'], said: true, known: 'said' },
    { node: 'context', title: 'context и отмена', after: ['channels'] },
    { node: 'memory', title: 'Модель памяти и гонки данных', after: ['sync'] },
    { node: 'leaks', title: 'Утечки горутин', after: ['context'] },
    { node: 'patterns', title: 'Паттерны конкурентности', area: true, after: ['leaks'] },
    { node: 'design', title: 'Проектирование под ограничения', area: true, after: ['memory', 'patterns'] },
    { node: 'cond', title: 'sync.Cond', after: ['sync'], from: 'sync' },
];

const places = (nodes: RouteNode[]) =>
    Object.fromEntries(layout(nodes).boxes.map((b) => [b.node.node, [b.left, b.top, b.width]]));

describe('layout', () => {
    it('places the graph of the mockup where the mockup draws it', () => {
        const drawn = layout(MOCKUP);
        expect(drawn.width).toBe(972);
        expect(places(MOCKUP)).toEqual({
            goroutines: [316, 24, 280],
            channels: [668, 24, 280],
            sync: [316, 136, 280],
            context: [668, 136, 280],
            memory: [316, 248, 280],
            leaks: [668, 248, 280],
            patterns: [668, 360, 280],
            design: [316, 360, 280],
            cond: [24, 136, 220],
        });
        expect(drawn.finish).toEqual({ left: 316, top: 472, width: 632 });
    });

    it('draws the arrows of the mockup, but that from «Паттерны конкурентности» to the finish', () => {
        const arrows = layout(MOCKUP).arrows.map(({ label, added, left, top, width, height, d }) => [
            label,
            added,
            `${left} ${top} ${width} ${height}`,
            d,
        ]);
        const down = 'M 4 0 L 4 43';
        const aside = 'M 71 4 L 4 4';
        expect(arrows).toEqual([
            ['От узла «Горутины и планировщик» к узлу «sync: Mutex, WaitGroup»', false, '452 88 8 47', down],
            ['От узла «Каналы и select» к узлу «context и отмена»', false, '804 88 8 47', down],
            ['От узла «sync: Mutex, WaitGroup» к узлу «Модель памяти и гонки данных»', false, '452 200 8 47', down],
            ['От узла «context и отмена» к узлу «Утечки горутин»', false, '804 200 8 47', down],
            ['От узла «Утечки горутин» к теме «Паттерны конкурентности»', false, '804 312 8 47', down],
            [
                'От узла «Модель памяти и гонки данных» к теме «Проектирование под ограничения»',
                false,
                '452 312 8 47',
                down,
            ],
            ['От темы «Паттерны конкурентности» к теме «Проектирование под ограничения»', false, '597 388 71 8', aside],
            ['От узла «sync: Mutex, WaitGroup» к добавленному узлу «sync.Cond»', true, '245 164 71 8', aside],
            ['От темы «Проектирование под ограничения» к финишу', false, '452 424 8 47', down],
        ]);
    });

    it('puts a node below all it builds on when one is lower or not beside it', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B' },
            { node: 'b2', title: 'B2', after: ['b'] },
            { node: 'b3', title: 'B3', after: ['b2'] },
            { node: 'c', title: 'C', after: ['a', 'b3'] },
        ];
        expect(places(nodes).c).toEqual([24, 360, 280]);
        const arrow = layout(nodes).arrows.find((a) => a.label === 'От узла «B3» к узлу «C»');
        // Down into the gap under B3, across to the column of C, down into it.
        expect(arrow).toMatchObject({
            left: 160,
            top: 312,
            width: 360,
            height: 47,
            d: 'M 356 0 L 356 24 L 4 24 L 4 43',
        });
    });

    it('takes the next free column when the cell is taken', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['a'] },
        ];
        expect(places(nodes)).toEqual({ a: [24, 24, 280], b: [24, 136, 280], c: [376, 136, 280] });
        const drawn = layout(nodes);
        expect(drawn.width).toBe(680);
        expect(drawn.finish).toEqual({ left: 24, top: 248, width: 632 });
        expect(drawn.arrows.map((a) => a.label)).toEqual([
            'От узла «A» к узлу «B»',
            'От узла «A» к узлу «C»',
            'От узла «B» к финишу',
            'От узла «C» к финишу',
        ]);
    });

    it('routes a long arrow down the gap between the columns', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['b'] },
            { node: 'x', title: 'X' },
            { node: 'd', title: 'D', after: ['x', 'c'] },
            { node: 'e', title: 'E', after: ['a'] },
        ];
        expect(places(nodes)).toMatchObject({ d: [376, 360, 280], e: [376, 136, 280] });
        const drawn = layout(nodes);
        // From X down the gap on the right of the column of D, back over it, down into it.
        expect(drawn.arrows.find((a) => a.label === 'От узла «X» к узлу «D»')).toMatchObject({
            d: 'M 4 0 L 4 24 L 156 24 L 156 248 L 4 248 L 4 267',
        });
        // A sink with a node under it in its column goes round it to the finish.
        expect(drawn.arrows.find((a) => a.label === 'От узла «E» к финишу')).toMatchObject({ left: 512 });
        expect(drawn.arrows.find((a) => a.label === 'От узла «D» к финишу')).toMatchObject({ d: 'M 4 0 L 4 43' });
    });

    it('goes down a column with nothing between in one line', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['b'] },
            { node: 'd', title: 'D', after: ['a', 'c'] },
            { node: 'x', title: 'X' },
            { node: 'y', title: 'Y', after: ['x'] },
        ];
        const drawn = layout(nodes);
        expect(drawn.arrows.find((a) => a.label === 'От узла «A» к узлу «D»')).toMatchObject({
            d: 'M 4 0 L 4 24 L 180 24 L 180 248 L 4 248 L 4 267',
        });
        // The finish of a node of another column, with no node under it: one line down.
        expect(drawn.arrows.find((a) => a.label === 'От узла «Y» к финишу')).toMatchObject({
            top: 200,
            height: 271,
            d: 'M 4 0 L 4 267',
        });
    });

    it('draws a node added from another as a node of its own when it cannot stand beside it', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'], from: 'a' },
            { node: 'c', title: 'C', after: ['a'], from: 'a' },
            { node: 'd', title: 'D', from: 'gone' },
            { node: 'e', title: 'E', after: ['b'], from: 'b' },
        ];
        expect(places(nodes)).toEqual({
            a: [316, 24, 280],
            b: [24, 24, 220],
            c: [316, 136, 280],
            d: [668, 24, 280],
            e: [668, 136, 280],
        });
        const drawn = layout(nodes);
        expect(drawn.arrows.filter((a) => a.added).map((a) => a.label)).toEqual([
            'От узла «A» к добавленному узлу «B»',
            'От узла «A» к добавленному узлу «C»',
            'От узла «B» к добавленному узлу «E»',
        ]);
        // A node beside another leads to the finish through it; one that builds on it stands in a
        // main column, and leads to the finish itself.
        expect(drawn.arrows.filter((a) => a.label.endsWith('финишу')).map((a) => a.label)).toEqual([
            'От узла «C» к финишу',
            'От узла «D» к финишу',
            'От узла «E» к финишу',
        ]);
    });

    it('puts what builds on a node added beside another in a main column, with its arrow to the finish', () => {
        const nodes: RouteNode[] = [
            { node: 'sync', title: 'sync' },
            { node: 'cond', title: 'sync.Cond', after: ['sync'], from: 'sync' },
            { node: 'use', title: 'Очередь на sync.Cond', after: ['cond'] },
        ];
        expect(places(nodes)).toEqual({ sync: [316, 24, 280], cond: [24, 24, 220], use: [316, 136, 280] });
        expect(layout(nodes).arrows.map((a) => a.label)).toEqual([
            'От узла «sync» к добавленному узлу «sync.Cond»',
            'От узла «sync.Cond» к узлу «Очередь на sync.Cond»',
            'От узла «Очередь на sync.Cond» к финишу',
        ]);
    });

    it('draws the arrow of a node added from one it does not build on', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['b'], from: 'a' },
        ];
        const drawn = layout(nodes);
        expect(places(nodes).c).toEqual([24, 248, 280]);
        expect(drawn.arrows.find((a) => a.added)).toMatchObject({ label: 'От узла «A» к добавленному узлу «C»' });
    });

    it('places a node on the right of the one it builds on beside it', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B' },
            { node: 'a2', title: 'A2', after: ['a'] },
            { node: 'c', title: 'C', after: ['b', 'a2'] },
        ];
        expect(places(nodes).c).toEqual([376, 136, 280]);
        expect(layout(nodes).arrows.find((a) => a.label === 'От узла «A2» к узлу «C»')).toMatchObject({
            left: 304,
            top: 164,
            width: 71,
            height: 8,
            d: 'M 0 4 L 67 4',
        });
    });

    it('takes the nodes of a cycle in order rather than lose them', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A', after: ['b'] },
            { node: 'b', title: 'B', after: ['a'] },
        ];
        expect(layout(nodes).boxes).toHaveLength(2);
    });
});

describe('kindOf', () => {
    it('draws what is known of the learner first, then where the node came from, then its size', () => {
        expect(kindOf({ node: 'a', title: 'A', known: 'proven', from: 'b', area: true })).toBe('proven');
        expect(kindOf({ node: 'a', title: 'A', known: 'judged', from: 'b', area: true })).toBe('judged');
        expect(kindOf({ node: 'a', title: 'A', said: true, known: 'said', from: 'b', area: true })).toBe('said');
        expect(kindOf({ node: 'a', title: 'A', from: 'b', area: true })).toBe('added');
        expect(kindOf({ node: 'a', title: 'A', area: true })).toBe('area');
        expect(kindOf({ node: 'a', title: 'A' })).toBe('ahead');
    });

    it('takes what is known as gradus gives it: a mark said that a verdict «неверно» overrides is nothing', () => {
        expect(kindOf({ node: 'a', title: 'A', said: true })).toBe('ahead');
        expect(kindOf({ node: 'a', title: 'A', said: true, known: 'proven' })).toBe('proven');
    });

    it('draws the current node, the open lesson’s, over all else', () => {
        expect(kindOf({ node: 'a', title: 'A', known: 'proven', from: 'b', area: true }, 'a')).toBe('current');
        expect(kindOf({ node: 'a', title: 'A' }, 'b')).toBe('ahead');
        expect(kindOf({ node: 'a', title: 'A' }, null)).toBe('ahead');
        expect(
            layout(
                [
                    { node: 'a', title: 'A' },
                    { node: 'b', title: 'B', after: ['a'] },
                ],
                'b',
            ).boxes.map((box) => box.kind),
        ).toEqual(['ahead', 'current']);
    });
});

describe('counts', () => {
    it('counts the mockup’s route as the page says it', () => {
        expect(counts(MOCKUP)).toBe('Подтверждено делом: 0 · со слов: 1 · впереди: 6 узлов и 2 крупные темы');
        // The current node is counted in none of them, as the mockup counts it.
        expect(counts(MOCKUP, 'memory')).toBe('Подтверждено делом: 0 · со слов: 1 · впереди: 5 узлов и 2 крупные темы');
        expect(counts(MOCKUP, 'sync')).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 6 узлов и 2 крупные темы');
    });

    it('counts the nodes proven and those checked by eye, which it names only when there are any', () => {
        const known = MOCKUP.map(
            (node): RouteNode =>
                ['goroutines', 'channels', 'context'].includes(node.node) ? { ...node, known: 'proven' } : node,
        );
        // The mockup's line.
        expect(counts(known, 'memory')).toBe('Подтверждено делом: 3 · со слов: 1 · впереди: 2 узла и 2 крупные темы');
        const judged = known.map((node): RouteNode => (node.node === 'leaks' ? { ...node, known: 'judged' } : node));
        expect(counts(judged, 'memory')).toBe(
            'Подтверждено делом: 3 · проверено на глаз: 1 · со слов: 1 · впереди: 1 узел и 2 крупные темы',
        );
    });

    it('says each count in its form, and leaves out what is not ahead', () => {
        const nodes = (n: number, area = false): RouteNode[] =>
            Array.from({ length: n }, (_, i) => ({ node: `${area}${i}`, title: 'T', area }));
        expect(counts(nodes(1))).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 1 узел');
        expect(counts(nodes(3))).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 3 узла');
        expect(counts(nodes(12))).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 12 узлов');
        expect(counts(nodes(21))).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 21 узел');
        expect(counts(nodes(1, true))).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 1 крупная тема');
        expect(counts(nodes(5, true))).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 5 крупных тем');
        expect(counts([{ node: 'a', title: 'A', said: true, known: 'said', area: true }])).toBe(
            'Подтверждено делом: 0 · со слов: 1',
        );
        // Each node is counted as it is drawn: one added from another, a large topic or not, as a node.
        expect(counts([{ node: 'a', title: 'A', from: 'b', area: true }])).toBe(
            'Подтверждено делом: 0 · со слов: 0 · впереди: 1 узел',
        );
    });
});
