// The course's route as the course's page draws it (DECISIONS.md, entry 32, as the owner decided it
// on 2026-12-13; draft/mockup/CourseHome.dc.html): the nodes one a row, from top to bottom, and on
// their left the tracks between them, as a graph of commits draws its lines; how each node is
// drawn; and the line of counts over the graph. Plain functions of the route's nodes, so that the
// rule is tested apart from the page.
//
// A row comes after every node it builds on: the rows are taken by the longest way to them from a
// node that builds on nothing, and those of one step by the mean place of what they build on, else
// in the order they were added. A node stands on the track of the leftmost link that reaches it, or
// on the first free one; its links leave on its own track first, then on the first free ones. The
// finish is the confirmed goal, not a node: it stands under the last row, and a link leads to it
// from each node no other builds on, a node added beside it not counted — but such a node, added
// from another and building on nothing else, by the owner's decision. A link that would run up — a
// node building on the one added from it, which gradus allows — is not drawn. What the nodes are is
// the model's; the rule only places them. Where the rows are, which their text decides at the width
// of the page, the page measures, and `paths` draws the tracks through them.

import type { RouteNode } from './api';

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

/** What is known of the learner on a node: a track between two such nodes is travelled. */
const known = new Set<Kind>(['proven', 'judged', 'said']);

/** A row of the graph: the node, how it is drawn, and the track it stands on, from 0 on the left. */
export type Row = { node: RouteNode; kind: Kind; lane: number };

/**
 * How a link is drawn: travelled, in amber; ahead, in grey; or the dashed blue one of a node added
 * from another.
 */
export type Look = 'done' | 'ahead' | 'added';

/**
 * A link: the row it leaves, the row it reaches or null for the finish, the track it runs down, how
 * it is drawn, and what it says to a screen reader.
 */
export type Link = { from: number; to: number | null; lane: number; look: Look; label: string };

/** The graph: its rows from top to bottom, its links in the order of their rows, and how many tracks it has. */
export type Tracks = { rows: Row[]; links: Link[]; lanes: number };

/** The nodes in an order where each comes after those it builds on, and else in the order they were added. */
function ordered(nodes: RouteNode[], before: Map<string, string[]>): RouteNode[] {
    const done = new Set<string>();
    const out: RouteNode[] = [];
    const left = [...nodes];
    while (left.length > 0) {
        // The route has no cycle: gradus refuses a change that would make one. Should one come all
        // the same, the rest is taken in order rather than lost.
        const i = Math.max(
            0,
            left.findIndex((n) => (before.get(n.node) ?? []).every((key) => done.has(key))),
        );
        const next = left.splice(i, 1)[0] as RouteNode;
        done.add(next.node);
        out.push(next);
    }
    return out;
}

/**
 * The rows, the links and the tracks of the route; `current` is the node of the open lesson, and
 * `finished` says that the finish is confirmed, so that a link to it from a node known is travelled.
 */
export function tracks(nodes: RouteNode[], current: string | null = null, finished = false): Tracks {
    const keys = new Set(nodes.map((n) => n.node));
    const afterOf = new Map(
        nodes.map((n) => [n.node, [...new Set((n.after ?? []).filter((key) => key !== n.node && keys.has(key)))]]),
    );
    // What each node builds on: its `after`, and the node it was added from, each once, each there,
    // each before it in the order of the `after`s. gradus refuses a cycle of `after`s, not one through
    // `from` — a node may come to build on the one added from it —, and a link against the order is
    // not drawn: every link runs down.
    const first = new Map(ordered(nodes, afterOf).map((n, i) => [n.node, i]));
    const earlier = (key: string, n: RouteNode) => (first.get(key) as number) < (first.get(n.node) as number);
    const before = new Map<string, string[]>();
    for (const n of nodes) {
        const after = (afterOf.get(n.node) ?? []).filter((key) => earlier(key, n));
        const from = n.from !== undefined && keys.has(n.from) && earlier(n.from, n) ? [n.from] : [];
        before.set(n.node, [...new Set([...after, ...from])]);
    }
    // A node added from another, which builds on nothing else, stands beside it: it leads nowhere.
    const beside = (n: RouteNode) => {
        const of = before.get(n.node) ?? [];
        return n.from !== undefined && of.length === 1 && of[0] === n.from;
    };

    // The step of each node: the longest way to it.
    const step = new Map<string, number>();
    for (const n of ordered(nodes, before)) {
        const steps = (before.get(n.node) ?? []).map((key) => step.get(key)).filter((s) => s !== undefined);
        step.set(n.node, steps.length === 0 ? 0 : Math.max(...steps) + 1);
    }
    const steps: RouteNode[][] = [];
    for (const n of nodes) {
        const s = step.get(n.node) as number;
        steps[s] = [...(steps[s] ?? []), n];
    }
    // The place of a node in its step, from 0 to 1; a step of one node puts it in the middle.
    const place = new Map<string, number>();
    const rows: RouteNode[] = [];
    for (const nodesOfStep of steps) {
        const mean = (n: RouteNode) => {
            const of = (before.get(n.node) ?? []).map((key) => place.get(key) as number);
            return of.length === 0 ? 0 : of.reduce((sum, p) => sum + p, 0) / of.length;
        };
        // Sorting is stable: nodes of one mean keep the order they were added in.
        const sorted = [...(nodesOfStep ?? [])].sort((a, b) => mean(a) - mean(b));
        sorted.forEach((n, i) => {
            place.set(n.node, sorted.length === 1 ? 0.5 : i / (sorted.length - 1));
        });
        rows.push(...sorted);
    }
    const index = new Map(rows.map((n, i) => [n.node, i]));

    // The links: to each node from what it builds on, and to the finish from each node nothing builds
    // on but a node beside it.
    type Pending = { from: number; to: number | null; added: boolean };
    const pending: Pending[] = [];
    const builtOn = new Set<string>();
    for (const n of rows) {
        for (const key of before.get(n.node) ?? []) {
            if (!beside(n)) {
                builtOn.add(key);
            }
            pending.push({ from: index.get(key) as number, to: index.get(n.node) as number, added: key === n.from });
        }
    }
    for (const n of rows) {
        if (!builtOn.has(n.node) && !beside(n)) {
            pending.push({ from: index.get(n.node) as number, to: null, added: false });
        }
    }
    const end = rows.length;
    const at = (p: Pending) => p.to ?? end;
    pending.sort((a, b) => a.from - b.from || at(a) - at(b));

    // The tracks, row by row.
    const busy: boolean[] = [];
    const free = () => {
        let lane = 0;
        while (busy[lane]) {
            lane++;
        }
        return lane;
    };
    const laneOf: number[] = [];
    const linkLane = new Map<Pending, number>();
    rows.forEach((_, i) => {
        const coming = pending.filter((p) => p.to === i);
        laneOf[i] = coming.length > 0 ? Math.min(...coming.map((p) => linkLane.get(p) as number)) : free();
        for (const p of coming) {
            busy[linkLane.get(p) as number] = false;
        }
        for (const p of pending.filter((each) => each.from === i)) {
            const lane = busy[laneOf[i] as number] ? free() : (laneOf[i] as number);
            busy[lane] = true;
            linkLane.set(p, lane);
        }
    });

    const drawn: Row[] = rows.map((node, i) => ({ node, kind: kindOf(node, current), lane: laneOf[i] as number }));
    const links: Link[] = pending.map((p) => {
        const source = drawn[p.from] as Row;
        const target = p.to === null ? null : (drawn[p.to] as Row);
        const travelled =
            known.has(source.kind) &&
            (target === null ? finished : known.has(target.kind) || target.kind === 'current');
        return {
            from: p.from,
            to: p.to,
            lane: linkLane.get(p) as number,
            look: p.added ? 'added' : travelled ? 'done' : 'ahead',
            label: labelOf(source.node, target?.node ?? null, p.added),
        };
    });
    const lanes = Math.max(0, ...drawn.map((r) => r.lane + 1), ...links.map((l) => l.lane + 1));
    return { rows: drawn, links, lanes };
}

/** What a link says to a screen reader: from a node or a large topic, to a node, a topic, a node added from it or the finish. */
function labelOf(from: RouteNode, to: RouteNode | null, added: boolean): string {
    const source = `${from.area ? 'темы' : 'узла'} «${from.title}»`;
    const target =
        to === null
            ? 'финишу'
            : added
              ? `добавленному узлу «${to.title}»`
              : `${to.area ? 'теме' : 'узлу'} «${to.title}»`;
    return `От ${source} к ${target}`;
}

/** Below this width of its frame the graph is drawn narrow. */
export const NARROW = 480;

/**
 * The measures of the graph at a width of its frame: the padding round the rows and the space
 * between two tracks, narrower on a narrow frame, so that the text keeps room.
 */
export type Measures = { pad: number; step: number };

export function measures(width: number): Measures {
    return width < NARROW ? { pad: 16, step: 16 } : { pad: 24, step: 22 };
}

/** How far a station stands below the top of its row: the middle of the first line of the title. */
export const STATION = 16;

/** The middle of a track, from the left of the frame. */
export function laneX(lane: number, m: Measures): number {
    return m.pad + 12 + lane * m.step;
}

/** Where the text of the rows begins, from the left of the frame: past the last track and its station. */
export function textLeft(lanes: number, m: Measures): number {
    return laneX(Math.max(lanes, 1) - 1, m) + 30;
}

/**
 * The path of each link, in the order of the links, through the tops of the rows and of the finish
 * in the frame: down its track from its station, curving out of the track of the node it leaves and
 * into that of the node it reaches.
 */
export function paths(drawn: Tracks, m: Measures, tops: number[], finish: number): string[] {
    return drawn.links.map((link) => {
        const source = drawn.rows[link.from] as Row;
        const x1 = laneX(source.lane, m);
        const y1 = (tops[link.from] ?? 0) + STATION;
        const xe = laneX(link.lane, m);
        const target = link.to === null ? null : (drawn.rows[link.to] as Row);
        const x2 = target === null ? xe : laneX(target.lane, m);
        const y2 = link.to === null ? finish : (tops[link.to] ?? 0) + STATION;
        let d = `M ${x1} ${y1}`;
        if (xe !== x1) {
            d += ` C ${x1} ${y1 + 13} ${xe} ${y1 + 11} ${xe} ${y1 + 26}`;
        }
        d += ` L ${xe} ${xe === x2 ? y2 : y2 - 26}`;
        if (xe !== x2) {
            d += ` C ${xe} ${y2 - 11} ${x2} ${y2 - 13} ${x2} ${y2}`;
        }
        return d;
    });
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
