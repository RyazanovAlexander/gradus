// «Мои курсы», the list of the courses, as the interface mockup draws it: with courses, in
// draft/mockup/CourseList.dc.html — the title, «Новый курс» and a card for each course, those changed
// last first; with none, in draft/mockup/Courses.dc.html — what a course is and «Новый курс».
//
// Where gradus departs from the mockup by the owner's decision (DECISIONS.md, entry 26): «Новый курс»
// leads to the start screen, whose request creates a course (entry 28), while there is no dialog «Новый
// курс»; there is no pinning, no search, no sorting and no menu of a course, so the courses are one
// grid with no sections; a card's second line and its icon say where the course is — the node of its
// open lesson, «Вы здесь: «…»», as the mockup has it; between lessons, «Следующий урок — по
// маршруту»; its route before the first lesson, «Вы ещё не начинали»; or its goal still settled in
// its chat, «Цель уточняется в чате»; at the finish of its goal confirmed last, with no lesson open,
// «Финиш достигнут · 9 декабря», as draft/mockup/FinishList.dc.html draws it (entry 34) — with one
// open, «Вы здесь: «…»» all the same; a card opens the course where it opens (entry 32); the
// points of the list with no course promise practice in the learner's own editor (entry 31) and a
// check by running where it can be run (entry 32).
import { type ReactNode, useEffect, useState } from 'react';

import './courses.css';
import { type ListedCourse, listCourses } from './api';
import type { ReadCourses } from './Frame';
import { finishDay } from './finish';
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

type State = { kind: 'loading' } | { kind: 'ready'; courses: ListedCourse[] } | { kind: 'failed' };

/** The points of the list with no course: what a course is. */
const points: [ReactNode, string][] = [
    [<RoutePointIcon key="route" />, 'Маршрут под вашу цель: тьютор перестраивает его по вашим результатам и вопросам'],
    [<CodePointIcon key="code" />, 'Короткая теория и сразу практика в вашем редакторе'],
    [<CheckPointIcon key="check" />, 'Решения проверяются запуском, где это возможно'],
    [<MachinePointIcon key="machine" />, 'Курс и среда работают на вашей машине'],
];

export function Courses({ readCourses = listCourses }: { readCourses?: ReadCourses }) {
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
                    <h1 className="courses-title">Мои курсы</h1>
                    {state.kind === 'ready' && (
                        <a className="courses-new" href="/">
                            Новый курс
                        </a>
                    )}
                </div>
                {state.kind === 'failed' && (
                    <p role="alert" className="courses-note">
                        Не удалось загрузить курсы. Обновите страницу.
                    </p>
                )}
                {state.kind === 'ready' && (
                    <ul aria-label="Курсы" className="courses-grid">
                        {state.courses.map((course) => (
                            <li key={course.id}>
                                <Card course={course} />
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </main>
    );
}

/** A course's card: its icon, its name and where it is, leading where the course opens. */
function Card({ course }: { course: ListedCourse }) {
    const line = course.broken
        ? 'Не удалось прочитать курс'
        : course.current
          ? `Вы здесь: «${course.current}»`
          : course.finished
            ? `Финиш достигнут · ${finishDay(course.finished)}`
            : course.routed && course.begun
              ? 'Следующий урок — по маршруту'
              : course.routed
                ? 'Вы ещё не начинали'
                : 'Цель уточняется в чате';
    return (
        <a className="courses-card" href={openingPath(course)}>
            <span className={course.routed ? 'courses-mark courses-mark-routed' : 'courses-mark'}>
                {course.routed ? <RoutedCourseIcon /> : <ChatCourseIcon />}
            </span>
            <span className="courses-card-text">
                <span className="courses-card-name">{course.name}</span>
                <span className="courses-card-line">{line}</span>
            </span>
        </a>
    );
}

/** «Мои курсы» with no course: what a course is, and «Новый курс». */
function NoCourse() {
    return (
        <main className="courses">
            <div className="courses-column courses-column-empty">
                <h1 className="courses-title">Мои курсы</h1>
                <div className="courses-empty">
                    <div className="courses-empty-mark">
                        <CoursesIcon />
                    </div>
                    <div className="courses-empty-text">
                        <h2 className="courses-empty-title">Курс — это разговор с тьютором и маршрут к вашей цели</h2>
                        <div className="courses-empty-line">
                            Вы говорите, чему и зачем хотите научиться. Тьютор уточняет детали в чате и ведёт вас к цели
                            маленькими шагами.
                        </div>
                    </div>
                    <ul className="courses-points">
                        {points.map(([icon, text]) => (
                            <li key={text} className="courses-point">
                                {icon}
                                <span>{text}</span>
                            </li>
                        ))}
                    </ul>
                    <a className="courses-new-first" href="/">
                        <NewCourseIcon />
                        <span>Новый курс</span>
                    </a>
                </div>
            </div>
        </main>
    );
}
