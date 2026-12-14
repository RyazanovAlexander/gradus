// The rule that puts the route's nodes in rows and draws the tracks between them, on the route of
// the mockup, draft/mockup/CourseHome.dc.html, and on a longer one; and the counts over the graph.
import { describe, expect, it } from 'vitest';

import type { RouteNode } from './api';
import { counts, kindOf, laneX, linkLabel, measures, NARROW, paths, textLeft, tracks } from './graph';
import { texts } from './i18n';

const say = texts.ru.graph.counts;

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

/** The mockup's route as the mockup draws it: three nodes proven by a run. */
const PROVEN = MOCKUP.map(
    (node): RouteNode =>
        ['goroutines', 'channels', 'context'].includes(node.node) ? { ...node, known: 'proven' } : node,
);

/** A longer route, of a course on profiling Go: more links that skip rows, and more tracks. */
const PROFILING: RouteNode[] = [
    { node: 'bench', title: 'Бенчмарки', said: true, known: 'said' },
    { node: 'benchstat', title: 'benchstat', after: ['bench'] },
    { node: 'cpu', title: 'CPU-профиль', after: ['bench'] },
    { node: 'flame', title: 'Flame graph', after: ['cpu'] },
    { node: 'mem', title: 'Профиль памяти', after: ['cpu'] },
    { node: 'escape', title: 'Escape analysis', after: ['mem'] },
    { node: 'allocs', title: 'Меньше аллокаций', after: ['escape', 'benchstat'] },
    { node: 'pool', title: 'sync.Pool', after: ['allocs'] },
    { node: 'http', title: 'net/http/pprof', after: ['mem', 'flame'] },
    { node: 'trace', title: 'go tool trace', area: true, after: ['http'] },
    { node: 'gc', title: 'GC', area: true, after: ['mem', 'trace'] },
    { node: 'final', title: 'Полный цикл', after: ['pool', 'gc', 'benchstat'] },
];

/** The rows of a graph as `key:lane`. */
const rows = (nodes: RouteNode[], current: string | null = null) =>
    tracks(nodes, current).rows.map((row) => `${row.node.node}:${row.lane}`);

/** The links of a graph as `from>to@lane look`, by the keys of their nodes; the finish is `finish`. */
const links = (nodes: RouteNode[], current: string | null = null, finished = false) => {
    const drawn = tracks(nodes, current, finished);
    return drawn.links.map(
        (link) =>
            `${drawn.rows[link.from]?.node.node}>${link.to === null ? 'finish' : drawn.rows[link.to]?.node.node}@${link.lane} ${link.look}`,
    );
};

describe('tracks', () => {
    it('puts the mockup’s route in rows, each after what it builds on, on three tracks', () => {
        const drawn = tracks(PROVEN, 'memory');
        expect(drawn.lanes).toBe(3);
        expect(drawn.rows.map((row) => [row.node.node, row.kind, row.lane])).toEqual([
            ['goroutines', 'proven', 0],
            ['channels', 'proven', 1],
            ['sync', 'said', 0],
            ['context', 'proven', 1],
            ['memory', 'current', 0],
            ['cond', 'added', 2],
            ['leaks', 'ahead', 1],
            ['patterns', 'area', 1],
            ['design', 'area', 0],
        ]);
    });

    it('links the mockup’s nodes, travelled to the current one, and names each link', () => {
        expect(links(PROVEN, 'memory')).toEqual([
            'goroutines>sync@0 done',
            'channels>context@1 done',
            'sync>memory@0 done',
            'sync>cond@2 added',
            'context>leaks@1 ahead',
            'memory>design@0 ahead',
            'leaks>patterns@1 ahead',
            'patterns>design@1 ahead',
            'design>finish@0 ahead',
        ]);
        const drawn = tracks(PROVEN, 'memory');
        expect(drawn.links.map((link) => linkLabel(drawn, link, texts.ru.graph.link))).toEqual([
            'От узла «Горутины и планировщик» к узлу «sync: Mutex, WaitGroup»',
            'От узла «Каналы и select» к узлу «context и отмена»',
            'От узла «sync: Mutex, WaitGroup» к узлу «Модель памяти и гонки данных»',
            'От узла «sync: Mutex, WaitGroup» к добавленному узлу «sync.Cond»',
            'От узла «context и отмена» к узлу «Утечки горутин»',
            'От узла «Модель памяти и гонки данных» к теме «Проектирование под ограничения»',
            'От узла «Утечки горутин» к теме «Паттерны конкурентности»',
            'От темы «Паттерны конкурентности» к теме «Проектирование под ограничения»',
            'От темы «Проектирование под ограничения» к финишу',
        ]);
    });

    it('orders a step by the mean place of what it builds on, and takes a free track for a link that skips rows', () => {
        expect(rows(PROFILING)).toEqual([
            'bench:0',
            'benchstat:0',
            'cpu:1',
            'flame:1',
            'mem:3',
            'http:1',
            'escape:4',
            'trace:1',
            'allocs:0',
            'gc:1',
            'pool:0',
            'final:0',
        ]);
        const drawn = tracks(PROFILING);
        expect(drawn.lanes).toBe(6);
        // From «benchstat» to the last node, past nine rows, on a track of its own.
        expect(links(PROFILING)).toContain('benchstat>final@2 ahead');
        expect(links(PROFILING).at(-1)).toBe('final>finish@0 ahead');
    });

    it('keeps the order the nodes were added in when the places are the same', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'c', title: 'C', after: ['a'] },
            { node: 'b', title: 'B', after: ['a'] },
        ];
        expect(rows(nodes)).toEqual(['a:0', 'c:0', 'b:1']);
        expect(links(nodes)).toEqual(['a>c@0 ahead', 'a>b@1 ahead', 'c>finish@0 ahead', 'b>finish@1 ahead']);
    });

    it('puts a node below the longest way to it, not only below the first it builds on', () => {
        const nodes: RouteNode[] = [
            { node: 'end', title: 'End', after: ['a', 'c'] },
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['b'] },
        ];
        expect(rows(nodes)).toEqual(['a:0', 'b:0', 'c:0', 'end:0']);
        expect(links(nodes)).toEqual([
            'a>b@0 ahead',
            'a>end@1 ahead',
            'b>c@0 ahead',
            'c>end@0 ahead',
            'end>finish@0 ahead',
        ]);
    });

    it('starts a node that builds on nothing on the first free track', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B' },
            { node: 'c', title: 'C', after: ['a'] },
        ];
        expect(rows(nodes)).toEqual(['a:0', 'b:1', 'c:0']);
        expect(links(nodes)).toEqual(['a>c@0 ahead', 'b>finish@1 ahead', 'c>finish@0 ahead']);
    });

    it('gives no link to the finish from a node added beside another, but from one that builds on more', () => {
        expect(links(MOCKUP).filter((link) => link.includes('finish'))).toEqual(['design>finish@0 ahead']);
        const more: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B' },
            { node: 'c', title: 'C', after: ['a', 'b'], from: 'a' },
        ];
        expect(links(more)).toEqual(['a>c@0 added', 'b>c@1 ahead', 'c>finish@0 ahead']);
    });

    it('links a node added from one it does not build on, dashed, beside its own links', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['b'], from: 'a' },
        ];
        expect(links(nodes)).toEqual(['a>b@0 ahead', 'a>c@1 added', 'b>c@0 ahead', 'c>finish@0 ahead']);
    });

    it('leaves out what names no node, the node itself, and what is named twice', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a', 'a', 'b', 'gone'], from: 'gone' },
        ];
        expect(links(nodes)).toEqual(['a>b@0 ahead', 'b>finish@0 ahead']);
        expect(tracks(nodes).rows.map((row) => row.kind)).toEqual(['ahead', 'added']);
    });

    it('takes the nodes of a cycle in order rather than lose them, and draws every link down', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A', after: ['b'] },
            { node: 'b', title: 'B', after: ['a'] },
        ];
        const drawn = tracks(nodes);
        expect(drawn.rows).toHaveLength(2);
        expect(drawn.links.every((link) => link.to === null || link.to > link.from)).toBe(true);
        expect(Number.isFinite(drawn.lanes)).toBe(true);
    });

    it('draws a node that comes to build on the one added from it, with no link against the order', () => {
        // gradus refuses a cycle of afters, not one through from: a builds on x, which was added from a.
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A', after: ['x'] },
            { node: 'x', title: 'X', from: 'a' },
        ];
        expect(rows(nodes)).toEqual(['x:0', 'a:0']);
        expect(links(nodes)).toEqual(['x>a@0 ahead', 'a>finish@0 ahead']);
        expect(tracks(nodes).lanes).toBe(1);
    });

    it('links a node to the finish when only a node added beside it builds on it', () => {
        expect(
            links([
                { node: 'a', title: 'A' },
                { node: 'b', title: 'B', from: 'a' },
            ]),
        ).toEqual(['a>b@0 added', 'a>finish@1 ahead']);
        expect(
            links([
                { node: 'a', title: 'A' },
                { node: 'b', title: 'B', after: ['a'] },
                { node: 'c', title: 'C', after: ['b'], from: 'b' },
            ]),
        ).toEqual(['a>b@0 ahead', 'b>c@0 added', 'b>finish@1 ahead']);
    });

    it('travels a track between nodes known, to the current one, and to the finish once it is confirmed', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A', known: 'proven' },
            { node: 'b', title: 'B', after: ['a'], known: 'judged' },
            { node: 'c', title: 'C', after: ['b'], said: true, known: 'said' },
            { node: 'd', title: 'D', after: ['c'] },
        ];
        expect(links(nodes)).toEqual(['a>b@0 done', 'b>c@0 done', 'c>d@0 ahead', 'd>finish@0 ahead']);
        expect(links(nodes, 'd')).toEqual(['a>b@0 done', 'b>c@0 done', 'c>d@0 done', 'd>finish@0 ahead']);
        expect(links(nodes.slice(0, 3), null, true)).toEqual(['a>b@0 done', 'b>c@0 done', 'c>finish@0 done']);
        expect(links(nodes, null, true).at(-1)).toBe('d>finish@0 ahead');
    });

    it('draws an empty route with no track', () => {
        expect(tracks([])).toEqual({ rows: [], links: [], lanes: 0 });
    });
});

describe('measures', () => {
    it('narrows the padding and the space between tracks on a narrow frame', () => {
        expect(measures(1038)).toEqual({ pad: 24, step: 22 });
        expect(measures(NARROW)).toEqual({ pad: 24, step: 22 });
        expect(measures(NARROW - 1)).toEqual({ pad: 16, step: 16 });
    });

    it('puts the tracks from the left and the text past the last of them', () => {
        const wide = measures(1038);
        expect([0, 1, 2].map((lane) => laneX(lane, wide))).toEqual([36, 58, 80]);
        expect(textLeft(3, wide)).toBe(110);
        expect(textLeft(0, wide)).toBe(66);
        expect(textLeft(3, measures(300))).toBe(90);
    });
});

describe('paths', () => {
    const wide = measures(1038);

    it('runs a link down its track, curving out of a station and into another, and into the finish', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B', after: ['a'] },
            { node: 'c', title: 'C', after: ['a'] },
        ];
        // a on track 0, then b on 0 and c on 1; the stations 16 below the tops of their rows.
        expect(paths(tracks(nodes), wide, [24, 80, 136], 220)).toEqual([
            'M 36 40 L 36 96',
            'M 36 40 C 36 53 58 51 58 66 L 58 152',
            'M 36 96 L 36 220',
            'M 58 152 L 58 220',
        ]);
    });

    it('curves into the track of the node it reaches when its own track is another', () => {
        const nodes: RouteNode[] = [
            { node: 'a', title: 'A' },
            { node: 'b', title: 'B' },
            { node: 'c', title: 'C', after: ['b', 'a'] },
        ];
        // c stands on track 0, a's: the link from b comes down track 1 and curves into it.
        expect(paths(tracks(nodes), wide, [24, 80, 136], 220)).toEqual([
            'M 36 40 L 36 152',
            'M 58 96 L 58 126 C 58 141 36 139 36 152',
            'M 36 152 L 36 220',
        ]);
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
            tracks(
                [
                    { node: 'a', title: 'A' },
                    { node: 'b', title: 'B', after: ['a'] },
                ],
                'b',
            ).rows.map((row) => row.kind),
        ).toEqual(['ahead', 'current']);
    });
});

describe('counts', () => {
    it('counts the mockup’s route as the page says it', () => {
        expect(counts(MOCKUP, say)).toBe('Подтверждено делом: 0 · со слов: 1 · впереди: 6 узлов и 2 крупные темы');
        // The current node is counted in none of them, as the mockup counts it.
        expect(counts(MOCKUP, say, 'memory')).toBe(
            'Подтверждено делом: 0 · со слов: 1 · впереди: 5 узлов и 2 крупные темы',
        );
        expect(counts(MOCKUP, say, 'sync')).toBe(
            'Подтверждено делом: 0 · со слов: 0 · впереди: 6 узлов и 2 крупные темы',
        );
    });

    it('counts the nodes proven and those checked by eye, which it names only when there are any', () => {
        const known = MOCKUP.map(
            (node): RouteNode =>
                ['goroutines', 'channels', 'context'].includes(node.node) ? { ...node, known: 'proven' } : node,
        );
        // The mockup's line.
        expect(counts(known, say, 'memory')).toBe(
            'Подтверждено делом: 3 · со слов: 1 · впереди: 2 узла и 2 крупные темы',
        );
        const judged = known.map((node): RouteNode => (node.node === 'leaks' ? { ...node, known: 'judged' } : node));
        expect(counts(judged, say, 'memory')).toBe(
            'Подтверждено делом: 3 · проверено на глаз: 1 · со слов: 1 · впереди: 1 узел и 2 крупные темы',
        );
    });

    it('says each count in its form, and leaves out what is not ahead', () => {
        const nodes = (n: number, area = false): RouteNode[] =>
            Array.from({ length: n }, (_, i) => ({ node: `${area}${i}`, title: 'T', area }));
        expect(counts(nodes(1), say)).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 1 узел');
        expect(counts(nodes(3), say)).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 3 узла');
        expect(counts(nodes(12), say)).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 12 узлов');
        expect(counts(nodes(21), say)).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 21 узел');
        expect(counts(nodes(1, true), say)).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 1 крупная тема');
        expect(counts(nodes(5, true), say)).toBe('Подтверждено делом: 0 · со слов: 0 · впереди: 5 крупных тем');
        expect(counts([{ node: 'a', title: 'A', said: true, known: 'said', area: true }], say)).toBe(
            'Подтверждено делом: 0 · со слов: 1',
        );
        // Each node is counted as it is drawn: one added from another, a large topic or not, as a node.
        expect(counts([{ node: 'a', title: 'A', from: 'b', area: true }], say)).toBe(
            'Подтверждено делом: 0 · со слов: 0 · впереди: 1 узел',
        );
    });

    it('says the counts and the links in English', () => {
        const english = texts.en.graph.counts;
        expect(counts(MOCKUP, english)).toBe(
            'Proven by doing: 0 · by your word: 1 · ahead: 6 nodes and 2 large topics',
        );
        const one = (area: boolean): RouteNode[] => [{ node: 'a', title: 'A', area }];
        expect(counts(one(false), english)).toBe('Proven by doing: 0 · by your word: 0 · ahead: 1 node');
        expect(counts(one(true), english)).toBe('Proven by doing: 0 · by your word: 0 · ahead: 1 large topic');
        const judged = MOCKUP.map((node): RouteNode => (node.node === 'leaks' ? { ...node, known: 'judged' } : node));
        expect(counts(judged, english, 'memory')).toBe(
            'Proven by doing: 0 · judged by eye: 1 · by your word: 1 · ahead: 4 nodes and 2 large topics',
        );
        const drawn = tracks(PROVEN, 'memory');
        expect(drawn.links.map((link) => linkLabel(drawn, link, texts.en.graph.link))).toEqual([
            'From the node “Горутины и планировщик” to the node “sync: Mutex, WaitGroup”',
            'From the node “Каналы и select” to the node “context и отмена”',
            'From the node “sync: Mutex, WaitGroup” to the node “Модель памяти и гонки данных”',
            'From the node “sync: Mutex, WaitGroup” to the node “sync.Cond” added from it',
            'From the node “context и отмена” to the node “Утечки горутин”',
            'From the node “Модель памяти и гонки данных” to the topic “Проектирование под ограничения”',
            'From the node “Утечки горутин” to the topic “Паттерны конкурентности”',
            'From the topic “Паттерны конкурентности” to the topic “Проектирование под ограничения”',
            'From the topic “Проектирование под ограничения” to the finish',
        ]);
    });
});
