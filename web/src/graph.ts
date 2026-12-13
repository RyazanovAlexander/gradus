// The course's route as the course's page draws it (DECISIONS.md, entry 32;
// draft/mockup/CourseHome.dc.html): where each node stands, the arrows between them, how each node
// is drawn, and the line of counts over the graph. Plain functions of the route's nodes, so that
// the rule is tested apart from the page.
//
// The graph runs from top to bottom, in a grid of the mockup's measures: a node is in the column of
// the first node it builds on, a row below it; a node it builds on in the same row, in the column
// beside, gives an arrow from the side; one lower or farther puts the node a row below all it builds
// on. A node added from another, which builds on nothing else, stands beside it on the left, in a
// narrower column. On the graph of the mockup the rule gives the mockup to the pixel. The finish is
// the confirmed goal, not a node: under the last row, across the main columns, with an arrow from
// each node of a main column that no node builds on — a node added beside another gives none, by
// the owner's decision. What the nodes are is the model's; the rule only places them.

import type { RouteNode } from './api';

/** The measures of the mockup's grid, in pixels. */
const PAD = 24;
const MAIN = 280;
const SIDE = 220;
const GAP = 72;
const ROW = 112;
const HEIGHT = 64;

/**
 * How a node is drawn, from what the projection keeps of it: the current node — the open lesson's —
 * over all else, as the mockup draws the node where the learner is; then what is known of the
 * learner on it, as gradus gives it — proven by a run, checked by reading, known from the learner's
 * words —, then where it came from, then its size.
 */
export type Kind = 'current' | 'proven' | 'judged' | 'said' | 'added' | 'area' | 'ahead';

export function kindOf(node: RouteNode, current: string | null = null): Kind {
    if (node.node === current) {
        return 'current';
    }
    if (node.known !== undefined) {
        return node.known;
    }
    if (node.from) {
        return 'added';
    }
    return node.area ? 'area' : 'ahead';
}

/** A node in its place: its left and top edges and its width; every node is HEIGHT high. */
export type Box = { node: RouteNode; kind: Kind; left: number; top: number; width: number };

/**
 * An arrow: what it says to a screen reader, whether it is the dashed blue one of a node added from
 * another, its box in the graph, and its path inside the box.
 */
export type Arrow = {
    label: string;
    added: boolean;
    left: number;
    top: number;
    width: number;
    height: number;
    d: string;
};

/** The graph drawn: its width, the nodes, the arrows, and where the finish begins and how wide it is. */
export type Layout = {
    width: number;
    boxes: Box[];
    arrows: Arrow[];
    finish: { left: number; top: number; width: number };
};

/** A point of the graph, x and y. */
type Point = [number, number];

/** A place in the grid: a main column, or the narrow column on the left of one, and a row. */
type Place = { col: number; side: boolean; row: number };

const cellOf = (p: Place) => `${p.side ? 's' : 'm'}${p.col}:${p.row}`;

/** The place of a column in the order they are drawn, the narrow one of a main column before it. */
const indexOf = (p: Place) => 2 * p.col + (p.side ? 0 : 1);

/** The nodes in an order where each comes after those it builds on, and else in the order they were added. */
function ordered(nodes: RouteNode[]): RouteNode[] {
    const keys = new Set(nodes.map((n) => n.node));
    const done = new Set<string>();
    const out: RouteNode[] = [];
    const left = [...nodes];
    while (left.length > 0) {
        // The route has no cycle: gradus refuses a change that would make one. Should one come all
        // the same, the rest is taken in order rather than lost.
        const i = Math.max(
            0,
            left.findIndex((n) => (n.after ?? []).every((key) => done.has(key) || !keys.has(key))),
        );
        const next = left.splice(i, 1)[0] as RouteNode;
        done.add(next.node);
        out.push(next);
    }
    return out;
}

export function layout(nodes: RouteNode[], current: string | null = null): Layout {
    const place = new Map<string, Place>();
    const taken = new Set<string>();
    // The narrow cells an arrow from the side crosses, which no node takes after it.
    const crossed = new Set<string>();
    let mains = 0;

    const put = (key: string, p: Place) => {
        place.set(key, p);
        taken.add(cellOf(p));
        if (!p.side && p.col === mains) {
            mains++;
        }
    };
    const free = (p: Place) => !taken.has(cellOf(p)) && !crossed.has(cellOf(p));
    // The cell, if it is free; else the first free main cell of the row to its right, or a new column.
    const firstFree = (p: Place): Place => {
        if (free(p)) {
            return p;
        }
        for (let col = p.side ? p.col : p.col + 1; col < mains; col++) {
            const main = { col, side: false, row: p.row };
            if (free(main)) {
                return main;
            }
        }
        return { col: mains, side: false, row: p.row };
    };
    // Two places of a row with no column between them, or only a narrow one that holds nothing there.
    const beside = (a: Place, b: Place) => {
        const gap = Math.abs(indexOf(a) - indexOf(b));
        if (gap === 1) {
            return true;
        }
        const between = { col: Math.max(a.col, b.col), side: true, row: a.row };
        return gap === 2 && !a.side && !b.side && !taken.has(cellOf(between));
    };

    const order = ordered(nodes);
    for (const n of order) {
        const after = [...new Set(n.after ?? [])].filter((key) => place.has(key));
        const from = n.from ? place.get(n.from) : undefined;
        if (from !== undefined && !from.side && after.every((key) => key === n.from)) {
            const side = { col: from.col, side: true, row: from.row };
            if (free(side)) {
                put(n.node, side);
                continue;
            }
        }
        if (after.length === 0) {
            put(n.node, firstFree({ col: mains, side: false, row: 0 }));
            continue;
        }
        const parents = after.map((key) => place.get(key) as Place);
        const first = parents[0] as Place;
        let row = first.row + 1;
        let p: Place;
        for (;;) {
            // Only a node added beside another stands in a narrow column: what builds on it goes in
            // the main column beside it.
            p = firstFree({ col: first.col, side: false, row });
            const at = p;
            if (parents.every((q) => q.row < at.row || (q.row === at.row && beside(q, at)))) {
                break;
            }
            row = Math.max(...parents.map((q) => q.row)) + 1;
        }
        for (const q of parents) {
            if (q.row === p.row && !q.side && !p.side) {
                crossed.add(cellOf({ col: Math.max(q.col, p.col), side: true, row: p.row }));
            }
        }
        put(n.node, p);
    }

    // The columns from left to right, each narrow one only where a node stands in it.
    const sideX = new Map<number, number>();
    const mainX = new Map<number, number>();
    let x = PAD;
    for (let col = 0; col < mains; col++) {
        if ([...place.values()].some((p) => p.side && p.col === col)) {
            sideX.set(col, x);
            x += SIDE + GAP;
        }
        mainX.set(col, x);
        x += MAIN + GAP;
    }
    const width = x - GAP + PAD;
    const rows = Math.max(0, ...[...place.values()].map((p) => p.row + 1));

    const boxOf = new Map<string, Box>();
    const boxes = nodes.map((node) => {
        const p = place.get(node.node) as Place;
        const box: Box = {
            node,
            kind: kindOf(node, current),
            left: (p.side ? sideX.get(p.col) : mainX.get(p.col)) as number,
            top: PAD + p.row * ROW,
            width: p.side ? SIDE : MAIN,
        };
        boxOf.set(node.node, box);
        return box;
    });
    const first = mainX.get(0) ?? PAD;
    const finish = {
        left: first,
        top: PAD + rows * ROW,
        width: (mainX.get(mains - 1) ?? PAD) + MAIN - first,
    };

    // Whether a node stands in the column of the box, in a row after `from` and before `to`.
    const between = (box: Box, from: number, to: number) =>
        boxes.some((b) => b.left === box.left && b.top > from && b.top < to);
    const pathOf = (p: Box, c: Box | null): Point[] => {
        const px = p.left + p.width / 2;
        const bottom = p.top + HEIGHT;
        if (c !== null && c.top === p.top) {
            const y = p.top + HEIGHT / 2;
            return c.left > p.left
                ? [
                      [p.left + p.width, y],
                      [c.left, y],
                  ]
                : [
                      [p.left, y],
                      [c.left + c.width, y],
                  ];
        }
        const target = c ?? { left: p.left, top: finish.top, width: p.width };
        const cx = target.left + target.width / 2;
        if (cx === px && !between(p, p.top, target.top)) {
            return [
                [px, bottom],
                [px, target.top],
            ];
        }
        const below = bottom + (ROW - HEIGHT) / 2;
        const above = target.top - (ROW - HEIGHT) / 2;
        if (below === above) {
            return [
                [px, bottom],
                [px, below],
                [cx, below],
                [cx, target.top],
            ];
        }
        // Down the gap between the columns, beside the column the arrow goes to.
        const gx =
            px <= cx && cx !== px
                ? target.left - (target.left === PAD ? PAD : GAP) / 2
                : target.left + target.width + (target.left + target.width === width - PAD ? PAD : GAP) / 2;
        return [
            [px, bottom],
            [px, below],
            [gx, below],
            [gx, above],
            [cx, above],
            [cx, target.top],
        ];
    };

    const arrows: Arrow[] = [];
    const arrow = (p: Box, c: Box | null, added: boolean) => {
        const source = `${p.node.area ? 'темы' : 'узла'} «${p.node.title}»`;
        const target =
            c === null
                ? 'финишу'
                : added
                  ? `добавленному узлу «${c.node.title}»`
                  : `${c.node.area ? 'теме' : 'узлу'} «${c.node.title}»`;
        arrows.push({ label: `От ${source} к ${target}`, added, ...drawn(pathOf(p, c)) });
    };
    const builtOn = new Set(nodes.flatMap((n) => n.after ?? []));
    for (const n of nodes) {
        const box = boxOf.get(n.node) as Box;
        const after = [...new Set(n.after ?? [])];
        for (const key of after) {
            arrow(boxOf.get(key) as Box, box, key === n.from);
        }
        const from = n.from ? boxOf.get(n.from) : undefined;
        if (from !== undefined && !after.includes(from.node.node)) {
            arrow(from, box, true);
        }
    }
    for (const n of nodes) {
        if (!builtOn.has(n.node) && !(place.get(n.node) as Place).side) {
            arrow(boxOf.get(n.node) as Box, null, false);
        }
    }
    return { width, boxes, arrows, finish };
}

/**
 * The box and the path of an arrow through the points, the last of which it points at. Its head
 * stands a little short of the point, as the mockup's do; the box has room for the line and the
 * head on every side but the one it starts from.
 */
function drawn(path: Point[]): Omit<Arrow, 'label' | 'added'> {
    const points = [...path];
    const end = points.length - 1;
    const [x0, y0] = points[end - 1] as Point;
    const [x1, y1] = points[end] as Point;
    points[end] = [x1 - 5 * Math.sign(x1 - x0), y1 - 5 * Math.sign(y1 - y0)];
    const xs = points.map(([x]) => x);
    const ys = points.map(([, y]) => y);
    let left = Math.min(...xs) - 4;
    let right = Math.max(...xs) + 4;
    let top = Math.min(...ys) - 4;
    const bottom = Math.max(...ys) + 4;
    const [sx, sy] = points[0] as Point;
    const [nx, ny] = points[1] as Point;
    if (ny > sy) {
        top = sy;
    } else if (nx < sx) {
        right = sx;
    } else {
        left = sx;
    }
    const d = points.map(([x, y], i) => `${i === 0 ? 'M' : 'L'} ${x - left} ${y - top}`).join(' ');
    return { left, top, width: right - left, height: bottom - top, d };
}

/** The word for a count, in its form: one, a few, many. */
export function counted(n: number, one: string, few: string, many: string): string {
    const tens = n % 100;
    const units = n % 10;
    if (tens >= 11 && tens <= 14) {
        return `${n} ${many}`;
    }
    if (units === 1) {
        return `${n} ${one}`;
    }
    return `${n} ${units >= 2 && units <= 4 ? few : many}`;
}

/**
 * The line of counts over the graph: what the learner proved, what was checked by eye — only when
 * there is any, by the owner's decision —, what they said, and what is ahead, nodes and large topics
 * apart, each node counted as it is drawn; the current node is in none, as the mockup counts it. Counts, not a percentage: the far topics are not split into nodes yet
 * (draft/mockup/README.md, "The course's page").
 */
export function counts(nodes: RouteNode[], current: string | null = null): string {
    const kinds = nodes.map((node) => kindOf(node, current));
    const proven = kinds.filter((kind) => kind === 'proven').length;
    const judged = kinds.filter((kind) => kind === 'judged').length;
    const said = kinds.filter((kind) => kind === 'said').length;
    const ahead = kinds.filter((kind) => kind === 'ahead' || kind === 'added').length;
    const areas = kinds.filter((kind) => kind === 'area').length;
    const parts = [
        ahead > 0 ? counted(ahead, 'узел', 'узла', 'узлов') : '',
        areas > 0 ? counted(areas, 'крупная тема', 'крупные темы', 'крупных тем') : '',
    ].filter((part) => part !== '');
    const eye = judged > 0 ? ` · проверено на глаз: ${judged}` : '';
    const line = `Подтверждено делом: ${proven}${eye} · со слов: ${said}`;
    return parts.length === 0 ? line : `${line} · впереди: ${parts.join(' и ')}`;
}
