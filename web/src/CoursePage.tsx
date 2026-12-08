// The course's page, as the interface mockup draws it in draft/mockup/CourseHome.dc.html: the way
// back to «Мои курсы», the course's name and its goal; the block of the lesson with «Продолжить
// урок»; and «Маршрут» — the line of counts, the legend of the states of a node and the graph of the
// route to the finish, from top to bottom (graph.ts). The route is the model's, as the projection of
// the journal keeps it (DECISIONS.md, entry 32); the page only draws it.
//
// Where gradus departs from the mockup by the owner's decision (DECISIONS.md, entries 26 and 32):
// «Мои курсы» has no screen yet, so its way back is drawn and does nothing; a link «Чат с тьютором»
// under the goal leads back to the chat the course began in; the goal is its «зачем» as it is; until
// there is a lesson, the block of the lesson says so and «Продолжить урок» is muted; a node added
// from another is «добавлен», since gradus does not know whether a gap or a question added it; the
// finish is «Финиш: что вы будете уметь» with the abilities of the goal, one a line.
import { useEffect, useId, useState } from 'react';

import './course.css';
import { type Course, CourseNotFound, getCourse, getRoute, type Route } from './api';
import { type Box, counts, type Kind, layout } from './graph';
import { AddedIcon, BackIcon, ForwardIcon, SaidIcon } from './icons';
import { chatPath, type Open } from './paths';

type State =
    | { kind: 'loading' }
    | { kind: 'ready'; course: Course; route: Route }
    | { kind: 'missing' }
    | { kind: 'failed' };

/** Reads the course with the id, and its route; by default from gradus's server. */
export type ReadCourse = (id: string) => Promise<Course>;
export type ReadRoute = (id: string) => Promise<Route>;

const replacePage: Open = (path) => window.location.replace(path);

/** The words of a node of each kind under its title. */
const said: Record<Kind, string> = {
    said: 'со слов, не проверено',
    added: 'добавлен',
    area: 'крупная тема',
    ahead: 'не начат',
};

/** The legend of the states, as the mockup draws it. */
const legend = [
    ['done', 'подтверждено делом'],
    ['said', 'со слов, не проверено'],
    ['current', 'текущий'],
    ['ahead', 'не начат'],
    ['added', 'добавлен по вопросу или пробелу'],
    ['area', 'крупная тема'],
] as const;

export function CoursePage({
    id,
    readCourse = getCourse,
    readRoute = getRoute,
    open = replacePage,
}: {
    id: string;
    readCourse?: ReadCourse;
    readRoute?: ReadRoute;
    open?: Open;
}) {
    const [state, setState] = useState<State>({ kind: 'loading' });

    useEffect(() => {
        let current = true;
        setState({ kind: 'loading' });
        Promise.all([readCourse(id), readRoute(id)]).then(
            ([course, route]) => {
                if (!current) {
                    return;
                }
                // A route with no node has no page: the course opens its chat (DECISIONS.md, entry 32).
                if (route.nodes.length === 0) {
                    open(chatPath(id));
                    return;
                }
                setState({ kind: 'ready', course, route });
            },
            (error: unknown) => current && setState({ kind: error instanceof CourseNotFound ? 'missing' : 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [id, readCourse, readRoute, open]);

    return (
        <main className="course">
            <div className="course-column">
                <div className="course-head">
                    <button type="button" className="course-back" aria-disabled="true">
                        <BackIcon />
                        <span>Мои курсы</span>
                    </button>
                    {state.kind === 'ready' && (
                        <>
                            <h1 className="course-title">{state.course.name}</h1>
                            {state.route.goal !== null && (
                                <div className="course-goal">{`Цель: ${state.route.goal.why}`}</div>
                            )}
                            <a className="course-chat" href={chatPath(id)}>
                                Чат с тьютором
                            </a>
                        </>
                    )}
                    {state.kind === 'missing' && <p className="course-note">Курс не найден.</p>}
                    {state.kind === 'failed' && (
                        <p role="alert" className="course-note">
                            Не удалось открыть курс. Обновите страницу.
                        </p>
                    )}
                </div>
                {state.kind === 'ready' && (
                    <>
                        <section aria-label="Текущий урок" className="course-lesson">
                            <div className="course-lesson-text">
                                <div className="course-lesson-mark">Вы ещё не начинали</div>
                                <h2 className="course-lesson-title">Первый урок</h2>
                                <div className="course-lesson-task">Тьютор выберет его по маршруту</div>
                            </div>
                            <button type="button" className="course-continue" aria-disabled="true">
                                <span>Продолжить урок</span>
                                <ForwardIcon />
                            </button>
                        </section>
                        <RouteSection route={state.route} />
                    </>
                )}
            </div>
        </main>
    );
}

function RouteSection({ route }: { route: Route }) {
    const drawn = layout(route.nodes);
    const arrowHead = useId();
    return (
        <section aria-label="Маршрут курса" className="course-route">
            <div className="course-route-head">
                <h2 className="course-route-title">Маршрут</h2>
                <div className="course-counts">{counts(route.nodes)}</div>
            </div>
            <div className="course-legend">
                {legend.map(([kind, text]) => (
                    <div key={kind} className="course-legend-item">
                        <span className={`course-swatch course-swatch-${kind}`} />
                        <span>{text}</span>
                    </div>
                ))}
            </div>
            <div className="course-graph-frame">
                <div
                    className="course-graph"
                    style={{
                        width: drawn.width,
                        paddingTop: drawn.finish.top,
                        paddingLeft: drawn.finish.left,
                        paddingRight: drawn.width - drawn.finish.left - drawn.finish.width,
                    }}
                >
                    {drawn.arrows.map((arrow, i) => {
                        const head = `${arrowHead}-${i}`;
                        return (
                            <svg
                                // biome-ignore lint/suspicious/noArrayIndexKey: the arrows are drawn anew with the route, in its order
                                key={i}
                                role="img"
                                aria-label={arrow.label}
                                className={arrow.added ? 'course-arrow course-arrow-added' : 'course-arrow'}
                                width={arrow.width}
                                height={arrow.height}
                                viewBox={`0 0 ${arrow.width} ${arrow.height}`}
                                preserveAspectRatio="none"
                                style={{ left: arrow.left, top: arrow.top, width: arrow.width, height: arrow.height }}
                            >
                                <defs>
                                    <marker
                                        id={head}
                                        orient="auto"
                                        markerWidth="5"
                                        markerHeight="5"
                                        refX="2"
                                        refY="2"
                                        overflow="visible"
                                    >
                                        <path d="M0 0 L4 2 L0 4 Z" className="course-arrow-head" />
                                    </marker>
                                </defs>
                                <path d={arrow.d} markerEnd={`url(#${head})`} />
                            </svg>
                        );
                    })}
                    {drawn.boxes.map((box) => (
                        <Node key={box.node.node} box={box} />
                    ))}
                    <div className="course-finish">
                        <span>
                            <b className="course-finish-title">Финиш: что вы будете уметь</b>
                            {(route.goal?.finish ?? []).map((ability, i) => (
                                // biome-ignore lint/suspicious/noArrayIndexKey: the abilities are drawn anew with the goal, and two may be the same
                                <span key={i}>
                                    <br />
                                    <span className="course-finish-ability">{ability}</span>
                                </span>
                            ))}
                        </span>
                    </div>
                </div>
            </div>
        </section>
    );
}

function Node({ box }: { box: Box }) {
    const { node, kind } = box;
    return (
        <div
            className={`course-node course-node-${kind}`}
            style={{ left: box.left, top: box.top, width: box.width }}
            title={node.title}
        >
            {kind === 'said' && <SaidIcon />}
            {kind === 'added' && <AddedIcon />}
            <span className="course-node-text">
                <b>{node.title}</b>
                <br />
                <span className="course-node-state">{said[kind]}</span>
            </span>
        </div>
    );
}
