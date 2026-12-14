// The tasks of the lesson's screen, a tab of its panel (DECISIONS.md, entries 32 and 35, as the owner
// decided on 2026-12-13): the mark of the current node and the title of the lesson's node, the task
// drawn by its Markdown, the steps of the task when the tutor gave them, each marked done as the
// tutor's last verdict that marked them says — the first one not done is the current one —, and
// under them, always in sight however long the conversation beside it grows, the actions that hand
// the solution in and skip the lesson, with how many steps are done.
import type { Entry, OpenLesson } from './api';
import { StepDoneIcon } from './icons';
import { Markdown } from './Markdown';
import { useLessonActs } from './Widgets';

/** How many of the task's steps are done, out of how many, the noun in the case its number asks. */
export function stepsDone(done: number, all: number): string {
    const one = all % 10 === 1 && all % 100 !== 11;
    return `${done} из ${all} ${one ? 'шага' : 'шагов'}`;
}

export function Tasks({
    lesson,
    title,
    last,
    closed,
    checking,
    handed,
    check,
    skip,
    stale,
}: {
    lesson: OpenLesson;
    title: string;
    last: number;
    closed: boolean;
    checking: boolean;
    /** The seq of the learner's last check or skip of the lesson the stream gave, 0 for none. */
    handed: number;
    check: () => Promise<Entry>;
    skip: () => Promise<Entry>;
    stale: () => void;
}) {
    const { act, pending, failure, unavailable } = useLessonActs({
        last,
        closed,
        checking,
        handed,
        check,
        skip,
        stale,
    });
    const steps = lesson.steps ?? [];
    // Marks for another number of steps are none: the server gives only those of this lesson.
    const done = lesson.done?.length === steps.length ? lesson.done : [];
    const current = steps.findIndex((_, i) => done[i] !== true);

    return (
        <div className="tasks">
            <div className="tasks-head">
                <div className="tasks-mark">Урок · текущий узел</div>
                <h2 className="tasks-title">{title}</h2>
            </div>
            <div className="tasks-scroll">
                <div>
                    <div className="tasks-label">Задача</div>
                    <Markdown text={lesson.task} />
                </div>
                {steps.length > 0 && (
                    <ol className="tasks-steps" aria-label="Шаги задачи">
                        {steps.map((step, i) => {
                            const marked = done[i] === true;
                            const state = marked ? ' tasks-step-done' : i === current ? ' tasks-step-current' : '';
                            return (
                                <li
                                    // The steps of one lesson never change: their place is their key.
                                    // biome-ignore lint/suspicious/noArrayIndexKey: see above
                                    key={i}
                                    className={`tasks-step${state}`}
                                    aria-current={i === current ? 'step' : undefined}
                                >
                                    {marked ? (
                                        <span className="tasks-dot" role="img" aria-label="Сделан">
                                            <StepDoneIcon />
                                        </span>
                                    ) : (
                                        <span className="tasks-dot" aria-hidden="true">
                                            {i + 1}
                                        </span>
                                    )}
                                    <Markdown className="tasks-step-text" text={step} />
                                </li>
                            );
                        })}
                    </ol>
                )}
            </div>
            <div className="tasks-foot">
                <div className="tasks-actions">
                    <button
                        type="button"
                        className="tasks-check"
                        aria-disabled={unavailable}
                        onClick={() => void act('check')}
                    >
                        Проверить
                    </button>
                    <button
                        type="button"
                        className="tasks-skip"
                        aria-disabled={unavailable}
                        onClick={() => void act('skip')}
                    >
                        Пропустить
                    </button>
                    {steps.length > 0 && (
                        <span className="tasks-count">
                            {stepsDone(done.filter((mark) => mark).length, steps.length)}
                        </span>
                    )}
                </div>
                {(checking || pending?.what === 'check') && (
                    <p className="tasks-checking" aria-live="polite">
                        Тьютор проверяет решение…
                    </p>
                )}
                {failure !== null && (
                    <p role="alert" className="tasks-error">
                        {failure}
                    </p>
                )}
            </div>
        </div>
    );
}
