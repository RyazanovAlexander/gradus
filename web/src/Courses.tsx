// The list of the courses, as the interface mockup draws it: with courses, in
// draft/mockup/CourseList.dc.html — the title, the button of a new course and a card for each
// course, those changed last first; with none, in draft/mockup/Courses.dc.html — what a course is
// and the button of a new course.
//
// Where gradus departs from the mockup by the owner's decision (DECISIONS.md, entry 26): the button
// of a new course leads to the start screen, whose request creates a course (entry 28), while there
// is no dialog of a new course; there is no pinning, no search and no sorting, so the courses are one
// grid with no sections; every card has the menu of the course's actions the board draws on its
// pinned card, with one item, which deletes the course (entry 37); a card's second line and its icon say where the
// course is — the node of its open lesson, named as where the learner is, as the mockup has it;
// between lessons, that the next lesson follows the route; its route before the first lesson, that
// the learner has not begun yet; or its goal still settled in its chat, that the goal is being
// settled in the chat; at the finish of its goal confirmed last, with no lesson open, that the
// finish is reached and on which day, as draft/mockup/FinishList.dc.html draws it (entry 34) — with
// one open, the node where the learner is all the same; a card opens the course where it opens
// (entry 32); the point of the list with no course on the check promises a check by running where
// it can be run (entry 32). Its point on practice is the mockup's, practice in the IDE (entry 35).
import { type ReactNode, useEffect, useState } from 'react';

import './theme.css';
import './courses.css';
import { deleteCourse, type ListedCourse, listCourses } from './api';
import { CourseMenu, type DeleteCourse } from './CourseMenu';
import { finishDay } from './finish';
import { type Text, useText } from './i18n';
import {
    ChatCourseIcon,
    CheckPointIcon,
    CodePointIcon,
    CoursesIcon,
    MachinePointIcon,
    NewCourseIcon,
    RoutedCourseIcon,
    RoutePointIcon,
} from './icons';
import { openingPath } from './paths';

/** Reads the courses; by default from gradus's server. */
export type ReadCourses = () => Promise<ListedCourse[]>;

type State = { kind: 'loading' } | { kind: 'ready'; courses: ListedCourse[] } | { kind: 'failed' };

/** The points of the list with no course, what a course is, in the language of the interface. */
const pointsOf = (t: Text): [ReactNode, string][] => [
    [<RoutePointIcon key="route" />, t.courses.points.route],
    [<CodePointIcon key="code" />, t.courses.points.code],
    [<CheckPointIcon key="check" />, t.courses.points.check],
    [<MachinePointIcon key="machine" />, t.courses.points.machine],
];

export function Courses({
    readCourses = listCourses,
    remove = deleteCourse,
}: {
    readCourses?: ReadCourses;
    remove?: DeleteCourse;
}) {
    const t = useText();
    const [state, setState] = useState<State>({ kind: 'loading' });

    useEffect(() => {
        let current = true;
        readCourses().then(
            (courses) => current && setState({ kind: 'ready', courses }),
            () => current && setState({ kind: 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [readCourses]);

    if (state.kind === 'ready' && state.courses.length === 0) {
        return <NoCourse />;
    }
    return (
        <main className="courses">
            <div className="courses-column">
                <div className="courses-head">
                    <h1 className="courses-title">{t.courses.title}</h1>
                    {state.kind === 'ready' && (
                        <a className="courses-new" href="/">
                            {t.courses.newCourse}
                        </a>
                    )}
                </div>
                {state.kind === 'failed' && (
                    <p role="alert" className="courses-note">
                        {t.courses.failed}
                    </p>
                )}
                {state.kind === 'ready' && (
                    <ul aria-label={t.courses.list} className="courses-grid">
                        {state.courses.map((course) => (
                            <li key={course.id}>
                                <Card
                                    course={course}
                                    remove={remove}
                                    deleted={() =>
                                        setState((was) =>
                                            was.kind === 'ready'
                                                ? {
                                                      kind: 'ready',
                                                      courses: was.courses.filter((each) => each.id !== course.id),
                                                  }
                                                : was,
                                        )
                                    }
                                />
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </main>
    );
}

/**
 * A course's card: its icon, its name and where it is, leading where the course opens, and the menu of
 * its actions, which deletes it; `deleted` drops the card.
 */
function Card({ course, remove, deleted }: { course: ListedCourse; remove: DeleteCourse; deleted: () => void }) {
    const t = useText();
    const line = course.broken
        ? t.courses.broken
        : course.current
          ? t.courses.here(course.current)
          : course.finished
            ? t.courses.finished(finishDay(course.finished, t.finish.locale))
            : course.routed && course.begun
              ? t.courses.nextLesson
              : course.routed
                ? t.courses.notBegun
                : t.courses.goalInChat;
    return (
        <div className="courses-card">
            <a className="courses-card-link" href={openingPath(course)}>
                <span className={course.routed ? 'courses-mark courses-mark-routed' : 'courses-mark'}>
                    {course.routed ? <RoutedCourseIcon /> : <ChatCourseIcon />}
                </span>
                <span className="courses-card-text">
                    <span className="courses-card-name">{course.name}</span>
                    <span className="courses-card-line">{line}</span>
                </span>
            </a>
            <CourseMenu id={course.id} name={course.name} deleted={deleted} remove={remove} />
        </div>
    );
}

/** The list of the courses with no course: what a course is, and the button of a new course. */
function NoCourse() {
    const t = useText();
    return (
        <main className="courses">
            <div className="courses-column courses-column-empty">
                <h1 className="courses-title">{t.courses.title}</h1>
                <div className="courses-empty">
                    <div className="courses-empty-mark">
                        <CoursesIcon />
                    </div>
                    <div className="courses-empty-text">
                        <h2 className="courses-empty-title">{t.courses.emptyTitle}</h2>
                        <div className="courses-empty-line">{t.courses.emptyLine}</div>
                    </div>
                    <ul className="courses-points">
                        {pointsOf(t).map(([icon, text]) => (
                            <li key={text} className="courses-point">
                                {icon}
                                <span>{text}</span>
                            </li>
                        ))}
                    </ul>
                    <a className="courses-new-first" href="/">
                        <NewCourseIcon />
                        <span>{t.courses.newCourse}</span>
                    </a>
                </div>
            </div>
        </main>
    );
}
