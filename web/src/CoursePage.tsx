// The course's page, as the interface mockup draws it in draft/mockup/CourseHome.dc.html: the way
// back to the list of the courses, the course's name and its goal; the block of the lesson with the
// action that continues the lesson; and the route — the line of counts, the legend of the states of
// a node and the graph of the route to the finish, from top to bottom (graph.ts). The route is the
// model's, as the projection of the journal keeps it (DECISIONS.md, entry 32); the page only draws
// it.
//
// Where gradus departs from the mockup by the owner's decision (DECISIONS.md, entries 26 and 32): a
// link to the chat with the tutor under the goal leads back to the chat the course began in; the
// goal is its why as it is; with no lesson open, the block of the lesson says that the tutor
// chooses the next by the route, and the action that continues the lesson asks it for one; a node
// added from another is marked as added, since gradus does not know whether a gap or a question
// added it; the finish says what the learner will be able to do, with the abilities of the goal,
// one a line. The node of the open lesson is marked as where the learner is, as the mockup draws
// it. What is known of the learner on a node is what gradus gives (entry 32): proven by a run, as
// the mockup draws it; checked by reading, which it does not draw, with a solid amber border and an
// eye, in the legend after proven by a run and in the counts after it while there is any (the
// owner's decisions of 2026-12-08 and 2026-12-09).
//
// At the finish (entry 34, draft/mockup/FinishHome.dc.html) no node is current — the open lesson's
// is drawn by what is known of it —, the finish of the graph has a check, and under the graph the
// card of the finish says when it was reached, the goal's why as its heading, the counts and the
// nodes not proven by doing as they were then, and the abilities of the goal; by the owner's
// decisions when the finish's screen was built, its heading is the goal's why as it is, and its
// last line says nothing of what the goal was for.
import { useEffect, useId, useRef, useState } from 'react';

import './course.css';
import {
    askLesson,
    type Course,
    CourseNotFound,
    type Entry,
    getCourse,
    getRoute,
    type Reached,
    type Route,
    TutorBusy,
} from './api';
import { finishDate } from './finish';
import { type Box, counts, type Kind, layout } from './graph';
import { AddedIcon, BackIcon, CheckIcon, CurrentIcon, EyeIcon, ForwardIcon, ProvenIcon, SaidIcon } from './icons';
import { chatPath, coursesPath, lessonPath, type Open, openPage } from './paths';
import { Unproven } from './Widgets';
import type { GoalInput } from './widget';

type State =
    | { kind: 'loading' }
    | { kind: 'ready'; course: Course; route: Route }
    | { kind: 'missing' }
    | { kind: 'failed' };

/** Reads the course with the id, and its route; by default from gradus's server. */
export type ReadCourse = (id: string) => Promise<Course>;
export type ReadRoute = (id: string) => Promise<Route>;

/** Asks the tutor for the next lesson of the course with the id; by default of gradus's server. */
export type AskLesson = (id: string) => Promise<Entry>;

const replacePage: Open = (path) => window.location.replace(path);

/** The words of a node of each kind under its title. */
const said: Record<Kind, string> = {
    current: 'вы здесь',
    proven: 'подтверждено делом',
    judged: 'проверено на глаз',
    said: 'со слов, не проверено',
    added: 'добавлен',
    area: 'крупная тема',
    ahead: 'не начат',
};

/**
 * The legend of the states, as the mockup draws it, and checked by reading, which it does not draw,
 * after proven by a run (the owner's decision of 2026-12-08).
 */
const legend = [
    ['proven', 'подтверждено делом'],
    ['judged', 'проверено на глаз'],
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
    ask = askLesson,
    go = openPage,
}: {
    id: string;
    readCourse?: ReadCourse;
    readRoute?: ReadRoute;
    open?: Open;
    ask?: AskLesson;
    go?: Open;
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
                    <a className="course-back" href={coursesPath}>
                        <BackIcon />
                        <span>Мои курсы</span>
                    </a>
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
                        <LessonBlock id={id} route={state.route} ask={ask} readRoute={readRoute} go={go} />
                        <RouteSection route={state.route} />
                        {state.route.finish !== null && state.route.goal !== null && (
                            <FinishSection finish={state.route.finish} goal={state.route.goal} />
                        )}
                    </>
                )}
            </div>
        </main>
    );
}

function RouteSection({ route }: { route: Route }) {
    // At the finish no node is current (DECISIONS.md, entry 34).
    const current = route.finish === null ? (route.lesson?.node ?? null) : null;
    const drawn = layout(route.nodes, current);
    const arrowHead = useId();
    return (
        <section aria-label="Маршрут курса" className="course-route">
            <div className="course-route-head">
                <h2 className="course-route-title">Маршрут</h2>
                <div className="course-counts">{counts(route.nodes, current)}</div>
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
                        {route.finish !== null && <ProvenIcon />}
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

/**
 * The card of the finish reached (DECISIONS.md, entry 34): when, the goal's why, the counts and
 * the nodes not proven by doing as they were when the learner confirmed it, the abilities of the
 * goal, and that the course stays open.
 */
function FinishSection({ finish, goal }: { finish: Reached; goal: GoalInput }) {
    return (
        <section aria-label="Финиш курса" className="finish-card">
            <div className="finish-head">
                <div className="finish-reached">
                    <CheckIcon />
                    <span>{`Финиш достигнут · ${finishDate(finish.at)}`}</span>
                </div>
                <h2 className="finish-title">{goal.why}</h2>
                <div className="finish-counts">{counts(finish.nodes)}</div>
            </div>
            <div className="finish-columns">
                <div className="finish-column">
                    <div className="finish-label">Что вы умеете</div>
                    <ul className="finish-abilities">
                        {goal.finish.map((ability, i) => (
                            // biome-ignore lint/suspicious/noArrayIndexKey: the abilities are drawn anew with the goal, and two may be the same
                            <li key={i}>{ability}</li>
                        ))}
                    </ul>
                </div>
                <div className="finish-column">
                    <Unproven nodes={finish.nodes} />
                </div>
            </div>
            <div className="finish-open">
                Курс открыт: можно повторять темы или поставить новую цель в чате с тьютором.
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
            {kind === 'current' && <CurrentIcon />}
            {kind === 'proven' && <ProvenIcon />}
            {kind === 'judged' && <EyeIcon />}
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

/**
 * The block of the lesson (DECISIONS.md, entry 32, and the owner's decisions of 2026-12-08): the
 * open lesson — its node, the line of its task and the action that continues the lesson, a link to
 * its screen —; or, with none open, the next lesson, which the tutor chooses by the route — before
 * the first lesson, that the learner has not begun yet, after one, that the lesson is closed — and
 * the action that continues the lesson, which asks the tutor for it and opens the lesson's screen,
 * where the tutor prepares it.
 */
function LessonBlock({
    id,
    route,
    ask,
    readRoute,
    go,
}: {
    id: string;
    route: Route;
    ask: AskLesson;
    readRoute: ReadRoute;
    go: Open;
}) {
    const [failure, setFailure] = useState<string | null>(null);
    // A second press while the ask is on its way asks nothing.
    const busy = useRef(false);
    const lesson = route.lesson;

    const continueLesson = async () => {
        if (busy.current) {
            return;
        }
        busy.current = true;
        setFailure(null);
        try {
            await ask(id);
            go(lessonPath(id));
        } catch (error) {
            // Refused: a lesson may have been opened since the page was read, or the tutor still answers.
            if (error instanceof TutorBusy && (await readRoute(id).catch(() => null))?.lesson) {
                go(lessonPath(id));
                return;
            }
            setFailure(
                error instanceof TutorBusy
                    ? 'Тьютор ещё отвечает в чате: нажмите, когда он закончит.'
                    : 'Не удалось попросить урок. Попробуйте ещё раз.',
            );
        } finally {
            busy.current = false;
        }
    };

    const [mark, title, task] =
        lesson !== null
            ? [
                  'Вы остановились на уроке',
                  route.nodes.find((node) => node.node === lesson.node)?.title ?? lesson.title,
                  `Задача в работе: ${lesson.title}`,
              ]
            : route.begun
              ? ['Урок закрыт', 'Следующий урок', 'Тьютор выберет его по маршруту']
              : ['Вы ещё не начинали', 'Первый урок', 'Тьютор выберет его по маршруту'];
    return (
        <section aria-label="Текущий урок" className="course-lesson">
            <div className="course-lesson-text">
                <div className="course-lesson-mark">{mark}</div>
                <h2 className="course-lesson-title">{title}</h2>
                <div className="course-lesson-task">{task}</div>
                {failure !== null && (
                    <p role="alert" className="course-lesson-failure">
                        {failure}
                    </p>
                )}
            </div>
            {lesson !== null ? (
                <a className="course-continue" href={lessonPath(id)}>
                    <span>Продолжить урок</span>
                    <ForwardIcon />
                </a>
            ) : (
                <button type="button" className="course-continue" onClick={() => void continueLesson()}>
                    <span>Продолжить урок</span>
                    <ForwardIcon />
                </button>
            )}
        </section>
    );
}
