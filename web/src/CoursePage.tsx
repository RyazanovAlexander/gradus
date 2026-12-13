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
//
// At the finish (entry 34, draft/mockup/FinishHome.dc.html) no node is current — the open lesson's
// is drawn by what is known of it —, the finish of the graph has a check, and under the graph the
// card of the finish says when it was reached, the goal's why as its heading, the counts and the
// nodes not proven by doing as they were then, and the abilities of the goal; by the owner's
// decisions when the finish's screen was built, its heading is the goal's why as it is, and its
// last line says nothing of what the goal was for.
import { useEffect, useRef, useState } from 'react';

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
import { counts } from './graph';
import { BackIcon, CheckIcon, ForwardIcon } from './icons';
import { chatPath, coursesPath, lessonPath, type Open, openPage } from './paths';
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

const replacePage: Open = (path) => window.location.replace(path);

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
