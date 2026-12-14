// The route on the course's page (DECISIONS.md, entry 32, as the owner decided it on 2026-12-13;
// draft/mockup/CourseHome.dc.html): the heading, the line of counts, the legend of the states and
// the graph — the nodes one a row, each title whole, under it what is known of it; on their left the
// tracks between them, a node a station on its track, the tracks travelled in amber; under the rows,
// the finish, the abilities of the goal. The graph is as wide as the page's column and runs as long
// as its rows: where the rows are, which their text decides at the width of the page, is measured
// once they are drawn, and again whenever the frame changes its size, so that the tracks follow
// them. At the finish (entry 34, draft/mockup/FinishHome.dc.html) no node is current and the finish
// has a check.

import { type ReactNode, useCallback, useLayoutEffect, useRef, useState } from 'react';

import type { Route } from './api';
import { counts, type Kind, type Look, laneX, linkLabel, measures, paths, STATION, textLeft, tracks } from './graph';
import { useText } from './i18n';
import { AbilityIcon, CheckIcon, FlagIcon } from './icons';
import type { GoalInput } from './widget';

/** The legend of the states, each with its station, checked by reading after proven by a run. */
const legend = ['proven', 'judged', 'said', 'current', 'ahead', 'added', 'area'] as const;

/** The order the tracks are drawn in: those ahead under the others, the travelled ones on top. */
const layer: Record<Look, number> = { ahead: 0, added: 1, done: 2 };

/** Where the rows and the finish stand in the frame, and how wide and high the frame is. */
type Measured = { width: number; height: number; tops: number[]; finish: number };

const same = (a: Measured | null, b: Measured) =>
    a !== null &&
    a.width === b.width &&
    a.height === b.height &&
    a.finish === b.finish &&
    a.tops.length === b.tops.length &&
    a.tops.every((top, i) => top === b.tops[i]);

export function RouteSection({ route }: { route: Route }) {
    const t = useText();
    // At the finish no node is current (DECISIONS.md, entry 34).
    const finished = route.finish !== null;
    const current = finished ? null : (route.lesson?.node ?? null);
    const drawn = tracks(route.nodes, current, finished);
    const frame = useRef<HTMLDivElement>(null);
    const [measured, setMeasured] = useState<Measured | null>(null);
    const m = measures(measured?.width ?? Number.POSITIVE_INFINITY);
    const left = textLeft(drawn.lanes, m);

    const measure = useCallback(() => {
        const element = frame.current;
        if (element === null) {
            return;
        }
        const rows = [...element.querySelectorAll<HTMLElement>(':scope > ol > li')];
        const finish = element.querySelector<HTMLElement>(':scope > .course-finish');
        const next = {
            width: element.clientWidth,
            height: element.clientHeight,
            tops: rows.map((row) => row.offsetTop),
            finish: finish?.offsetTop ?? 0,
        };
        setMeasured((last) => (same(last, next) ? last : next));
    }, []);

    // Each drawing is measured before it is painted: the tracks follow the rows in the same frame.
    useLayoutEffect(measure);
    useLayoutEffect(() => {
        const element = frame.current;
        if (element === null) {
            return;
        }
        const observer = new ResizeObserver(measure);
        observer.observe(element);
        return () => observer.disconnect();
    }, [measure]);

    const lines = measured === null ? [] : paths(drawn, m, measured.tops, measured.finish);
    const order = drawn.links
        .map((_, i) => i)
        .sort((a, b) => layer[drawn.links[a]?.look ?? 'ahead'] - layer[drawn.links[b]?.look ?? 'ahead']);

    return (
        <section aria-label={t.route.label} className="course-route">
            <div className="course-route-head">
                <h2 className="course-route-title">{t.route.title}</h2>
                <div className="course-counts">{counts(route.nodes, t.graph.counts, current)}</div>
            </div>
            <div className="course-legend">
                {legend.map((kind) => (
                    <div key={kind} className="course-legend-item">
                        <svg aria-hidden="true" width="24" height="24" viewBox="-12 -12 24 24">
                            <Station kind={kind} />
                        </svg>
                        <span>{t.route.legend[kind]}</span>
                    </div>
                ))}
            </div>
            <div ref={frame} className="course-graph">
                {measured !== null &&
                    order.map((i) => {
                        const link = drawn.links[i];
                        return (
                            link !== undefined && (
                                <svg
                                    key={`${link.from}-${link.to}`}
                                    role="img"
                                    aria-label={linkLabel(drawn, link, t.graph.link)}
                                    className="course-tracks"
                                    width={left}
                                    height={measured.height}
                                >
                                    <path d={lines[i]} className={`course-track course-track-${link.look}`} />
                                </svg>
                            )
                        );
                    })}
                {measured !== null && (
                    <svg aria-hidden="true" className="course-tracks" width={left} height={measured.height}>
                        {drawn.rows.map((row, i) => (
                            <g
                                key={row.node.node}
                                transform={`translate(${laneX(row.lane, m)} ${(measured.tops[i] ?? 0) + STATION})`}
                            >
                                <Station kind={row.kind} halo />
                            </g>
                        ))}
                    </svg>
                )}
                <ol className="course-rows" style={{ padding: `${m.pad}px ${m.pad}px 0 ${left - 10}px` }}>
                    {drawn.rows.map(({ node, kind }) => (
                        <li key={node.node} className={`course-row course-row-${kind}`}>
                            <span className="course-row-title">{node.title}</span>
                            {t.route.said[kind] !== '' && (
                                <span className="course-row-state">{t.route.said[kind]}</span>
                            )}
                        </li>
                    ))}
                </ol>
                <Finish goal={route.goal} reached={finished} margin={`26px ${m.pad}px ${m.pad}px`} />
            </div>
        </section>
    );
}

/**
 * The finish under the rows: a flag, or a check once the finish is confirmed, and, once there is a
 * goal, what the learner will be able to do — its abilities, in columns as wide as they fit.
 */
function Finish({ goal, reached, margin }: { goal: GoalInput | null; reached: boolean; margin: string }) {
    const t = useText();
    return (
        <div className="course-finish" style={{ margin }}>
            <div className="course-finish-head">
                <span className={reached ? 'course-finish-badge course-finish-reached' : 'course-finish-badge'}>
                    {reached ? <CheckIcon /> : <FlagIcon />}
                </span>
                <span className="course-finish-name">
                    <h3 className="course-finish-title">{t.route.finish}</h3>
                    {goal !== null && <span className="course-finish-what">{t.route.finishWhat}</span>}
                </span>
            </div>
            {goal !== null && goal.finish.length > 0 && (
                <ul className="course-finish-abilities">
                    {goal.finish.map((ability, i) => (
                        // biome-ignore lint/suspicious/noArrayIndexKey: the abilities are drawn anew with the goal, and two may be the same
                        <li key={i}>
                            <AbilityIcon />
                            <span>{ability}</span>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

/**
 * The station of a node of each kind, centred on the point (0, 0), in the colours of theme.css: the
 * current one with a halo, which pulses, but in the legend.
 */
function Station({ kind, halo = false }: { kind: Kind; halo?: boolean }): ReactNode {
    switch (kind) {
        case 'proven':
            return (
                <>
                    <circle r="9" style={{ fill: 'var(--accent)' }} />
                    <path
                        d="M -4 0 L -1 3 L 4.5 -3"
                        style={{ fill: 'none', stroke: 'var(--on-accent)' }}
                        strokeWidth="2.2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    />
                </>
            );
        case 'judged':
            return (
                <>
                    <circle r="8.5" style={{ fill: 'var(--deep)', stroke: 'var(--accent-text)' }} strokeWidth="2" />
                    <path
                        d="M -5 0 Q 0 -4.5 5 0 Q 0 4.5 -5 0 Z"
                        style={{ fill: 'none', stroke: 'var(--accent-text)' }}
                        strokeWidth="1.4"
                        strokeLinejoin="round"
                    />
                    <circle r="1.5" style={{ fill: 'var(--accent-text)' }} />
                </>
            );
        case 'said':
            return (
                <circle
                    r="8"
                    style={{ fill: 'var(--deep)', stroke: 'var(--accent-text)' }}
                    strokeWidth="2.5"
                    strokeDasharray="3.2 2.6"
                />
            );
        case 'current':
            return (
                <>
                    {halo && (
                        <circle
                            className="course-station-halo"
                            r="16"
                            style={{ fill: 'var(--accent)' }}
                            opacity="0.3"
                        />
                    )}
                    <circle
                        r="10.5"
                        style={{ fill: 'var(--accent-ground)', stroke: 'var(--accent-text)' }}
                        strokeWidth="3"
                    />
                    <circle r="3.5" style={{ fill: 'var(--accent-text)' }} />
                </>
            );
        case 'added':
            return (
                <>
                    <circle r="8.5" style={{ fill: 'var(--added-ground)', stroke: 'var(--added)' }} strokeWidth="2" />
                    <path
                        d="M -3.5 0 H 3.5 M 0 -3.5 V 3.5"
                        style={{ stroke: 'var(--added)' }}
                        strokeWidth="1.8"
                        strokeLinecap="round"
                    />
                </>
            );
        case 'area':
            return (
                <rect
                    x="-9"
                    y="-9"
                    width="18"
                    height="18"
                    rx="5"
                    style={{ fill: 'var(--deep)', stroke: 'var(--quiet)' }}
                    strokeWidth="2"
                    strokeDasharray="3.5 2.5"
                />
            );
        default:
            return <circle r="7.5" style={{ fill: 'var(--surface)', stroke: 'var(--quiet)' }} strokeWidth="2.5" />;
    }
}
