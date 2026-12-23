// The course's page, as the interface mockup draws it in draft/mockup/CourseHome.dc.html: the way
// back to the list of the courses, the course's name and its goal; the block of the lesson with the
// action that continues the lesson; and the route — the line of counts, the legend of the states of
// a node and the graph of the route to the finish, the nodes one a row with the tracks between them
// on their left (Route.tsx, graph.ts). The route is the model's, as the projection of the journal
// keeps it (DECISIONS.md, entry 32); the page only draws it.
//
// Where gradus departs from the mockup by the owner's decision (DECISIONS.md, entries 26 and 32): a
// link to the chat with the tutor under the goal leads back to the chat the course began in; the
// goal is its why as it is; with no lesson open, the block of the lesson says that the tutor
// chooses the next by the route, and the action that continues the lesson asks it for one.
// Beside the course's name stands the menu of its actions, which deletes the course (entry 37), as on
// its card of the list; the page then leaves for the list. The page holds no stream of the course,
// which would hold its container: a course deleted elsewhere is found gone when the page reads it
// again, as its window takes the focus back, and the page leaves for the list then too.
//
// At the finish (entry 34, draft/mockup/FinishHome.dc.html) no node is current — the open lesson's
// is drawn by what is known of it —, the finish of the graph has a check, and under the graph the
// card of the finish says when it was reached, the goal's why as its heading, the counts and the
// nodes not proven by doing as they were then, and the abilities of the goal; by the owner's
// decisions when the finish's screen was built, its heading is the goal's why as it is, and its
// last line says nothing of what the goal was for.
import { useEffect, useRef, useState } from 'react';

import './theme.css';
import './course.css';
import {
    askLesson,
    type Course,
    CourseNotFound,
    deleteCourse,
    type Entry,
    getCourse,
    getRoute,
    type Reached,
    type Route,
    TutorBusy,
} from './api';
import { CourseMenu, type DeleteCourse } from './CourseMenu';
import { failureOf } from './failure';
import { finishDate } from './finish';
import { counts } from './graph';
import { useText } from './i18n';
import { BackIcon, CheckIcon, ForwardIcon } from './icons';
import { chatPath, coursesPath, lessonPath, type Open, openPage, replacePage } from './paths';
import { RouteSection } from './Route';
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

export function CoursePage({
    id,
    readCourse = getCourse,
    readRoute = getRoute,
    open = replacePage,
    ask = askLesson,
    go = openPage,
    remove = deleteCourse,
}: {
    id: string;
    readCourse?: ReadCourse;
    readRoute?: ReadRoute;
    open?: Open;
    ask?: AskLesson;
    go?: Open;
    remove?: DeleteCourse;
}) {
    const t = useText();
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

    // A course deleted elsewhere: the page, read again as its window takes the focus back, leaves for
    // the list. Any other failure of that read keeps the page as it is.
    const ready = state.kind === 'ready';
    useEffect(() => {
        if (!ready) {
            return;
        }
        let current = true;
        const again = () => {
            readCourse(id).catch((error: unknown) => {
                if (current && error instanceof CourseNotFound) {
                    open(coursesPath);
                }
            });
        };
        window.addEventListener('focus', again);
        return () => {
            current = false;
            window.removeEventListener('focus', again);
        };
    }, [id, ready, readCourse, open]);

    return (
        <main className="course">
            <div className="course-column">
                <div className="course-head">
                    <a className="course-back" href={coursesPath}>
                        <BackIcon />
                        <span>{t.course.back}</span>
                    </a>
                    {state.kind === 'ready' && (
                        <>
                            <div className="course-title-row">
                                <h1 className="course-title">{state.course.name}</h1>
                                <CourseMenu
                                    id={id}
                                    name={state.course.name}
                                    remove={remove}
                                    deleted={() => open(coursesPath)}
                                />
                            </div>
                            {state.route.goal !== null && (
                                <div className="course-goal">{t.course.goal(state.route.goal.why)}</div>
                            )}
                            <a className="course-chat" href={chatPath(id)}>
                                {t.course.chat}
                            </a>
                        </>
                    )}
                    {state.kind === 'missing' && <p className="course-note">{t.course.missing}</p>}
                    {state.kind === 'failed' && (
                        <p role="alert" className="course-note">
                            {t.course.failed}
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

/**
 * The card of the finish reached (DECISIONS.md, entry 34): when, the goal's why, the counts and
 * the nodes not proven by doing as they were when the learner confirmed it, the abilities of the
 * goal, and that the course stays open.
 */
function FinishSection({ finish, goal }: { finish: Reached; goal: GoalInput }) {
    const t = useText();
    return (
        <section aria-label={t.course.finishLabel} className="finish-card">
            <div className="finish-head">
                <div className="finish-reached">
                    <CheckIcon />
                    <span>{t.course.reached(finishDate(finish.at, t.finish.locale))}</span>
                </div>
                <h2 className="finish-title">{goal.why}</h2>
                <div className="finish-counts">{counts(finish.nodes, t.graph.counts)}</div>
            </div>
            <div className="finish-columns">
                <div className="finish-column">
                    <div className="finish-label">{t.course.able}</div>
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
            <div className="finish-open">{t.course.open}</div>
        </section>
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
    const t = useText();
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
            setFailure(failureOf(error, t, { busy: t.course.busy, failed: t.course.askFailed }));
        } finally {
            busy.current = false;
        }
    };

    const [mark, title, task] =
        lesson !== null
            ? [
                  t.course.stoppedAt,
                  route.nodes.find((node) => node.node === lesson.node)?.title ?? lesson.title,
                  t.course.inWork(lesson.title),
              ]
            : route.begun
              ? [t.course.closed, t.course.next, t.course.tutorChooses]
              : [t.course.notBegun, t.course.first, t.course.tutorChooses];
    return (
        <section aria-label={t.course.lessonLabel} className="course-lesson">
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
                    <span>{t.course.continue}</span>
                    <ForwardIcon />
                </a>
            ) : (
                <button type="button" className="course-continue" onClick={() => void continueLesson()}>
                    <span>{t.course.continue}</span>
                    <ForwardIcon />
                </button>
            )}
        </section>
    );
}
