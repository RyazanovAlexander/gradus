// The finish of a course as its cards draw it (DECISIONS.md, entry 34; draft/mockup/FinishChat.dc.html
// and FinishHome.dc.html): the nodes not proven by doing, each with its state, and the date of the
// finish in the words of the screens. Plain functions, so that the rule is tested apart from the
// cards.

import type { RouteNode } from './api';
import { type Kind, kindOf } from './graph';

/** A node not proven by doing: the node, how it is drawn, and its state after the dash. */
export type Unproven = { node: RouteNode; kind: Kind; state: string };

/** The states of a node not proven, in the order of the legend, and their words. */
const states: [Kind, string][] = [
    ['judged', 'проверено на глаз'],
    ['said', 'со слов'],
    ['ahead', 'не начат'],
    ['added', 'не начат'],
    ['area', 'крупная тема'],
];

/**
 * The nodes not proven by doing, as the cards of the finish name them: by the order of their states
 * in the legend, and within a state by the route's. No node is current at the finish: each is taken
 * by what is known of it (entry 34). A node added from another and not begun is drawn as added, and
 * says that it is not begun.
 */
export function unproven(nodes: RouteNode[]): Unproven[] {
    const drawn = nodes.map((node) => ({ node, kind: kindOf(node) }));
    return states.flatMap(([kind, state]) =>
        drawn.filter((each) => each.kind === kind).map((each) => ({ ...each, state })),
    );
}

const day = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'long' });

/** The day of the finish as the list of the courses says it: the day and the month's name. */
export function finishDay(at: string): string {
    return day.format(new Date(at));
}

/** The day of the finish with its year, as the course's page says it: the day, the month's name and the year. */
export function finishDate(at: string): string {
    return `${finishDay(at)} ${new Date(at).getFullYear()}`;
}

/** The day and the time of the finish, as the card in the chat says it: the date with its year, then the time. */
export function finishTime(at: string): string {
    const when = new Date(at);
    const two = (n: number) => String(n).padStart(2, '0');
    return `${finishDate(at)}, ${two(when.getHours())}:${two(when.getMinutes())}`;
}
