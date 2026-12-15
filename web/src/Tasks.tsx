// The tasks of the lesson's screen, a tab of its panel (DECISIONS.md, entries 32 and 35, as the owner
// decided on 2026-12-13): the mark of the current node and the title of the lesson's node, the task
// drawn by its Markdown — on a lesson of steps under the label of what the lesson is about, since it
// stands above every task —, and, when the tutor gave the lesson steps, its tasks one at a time (entry
// 40): those the tutor's verdicts found right, marked done, and those skipped, the current one on a
// card, and how many come after it, hidden until it is done. Under them, always in sight however
// long the conversation beside it grows, the actions that hand the current task in and skip it, with
// its number of how many.
import { type Entry, type OpenLesson, progressOf } from './api';
import { useText } from './i18n';
import { StepDoneIcon } from './icons';
import { Markdown } from './Markdown';
import { WaitingBar, WaitingRing } from './Waiting';
import { useLessonActs } from './Widgets';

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
    const t = useText();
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
    const { done, skipped, current } = progressOf(lesson);
    const later = steps.length - current - 1;
    const handing = checking || pending?.what === 'check';

    return (
        <div className="tasks">
            <div className="tasks-head">
                <div className="tasks-mark">{t.tasks.mark}</div>
                <h2 className="tasks-title">{title}</h2>
            </div>
            <div className="tasks-scroll">
                <div>
                    <div className="tasks-label">{steps.length > 0 ? t.tasks.about : t.tasks.task}</div>
                    <Markdown text={lesson.task} />
                </div>
                {steps.length > 0 && (
                    <ol className="tasks-steps" aria-label={t.tasks.steps}>
                        {steps.slice(0, current + 1).map((step, i) => {
                            const marked = done[i] === true;
                            const passed = !marked && skipped[i] === true;
                            const state = marked
                                ? ' tasks-step-done'
                                : passed
                                  ? ' tasks-step-skipped'
                                  : i === current
                                    ? ' tasks-step-current'
                                    : '';
                            return (
                                <li
                                    // The steps of one lesson never change: their place is their key.
                                    // biome-ignore lint/suspicious/noArrayIndexKey: see above
                                    key={i}
                                    className={`tasks-step${state}`}
                                    aria-current={i === current ? 'step' : undefined}
                                >
                                    {marked ? (
                                        <span className="tasks-dot" role="img" aria-label={t.tasks.done}>
                                            <StepDoneIcon />
                                        </span>
                                    ) : passed ? (
                                        <span className="tasks-dot" role="img" aria-label={t.tasks.skipped}>
                                            {i + 1}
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
                {later > 0 && <p className="tasks-later">{t.tasks.later(later)}</p>}
            </div>
            <div className="tasks-foot">
                <div className="tasks-actions">
                    <button
                        type="button"
                        className="tasks-check"
                        aria-disabled={unavailable}
                        onClick={() => void act('check')}
                    >
                        {handing && <WaitingRing />}
                        {t.tasks.check}
                    </button>
                    <button
                        type="button"
                        className="tasks-skip"
                        aria-disabled={unavailable}
                        onClick={() => void act('skip')}
                    >
                        {t.tasks.skip}
                    </button>
                    {steps.length > 0 && (
                        <span className="tasks-count">{t.tasks.taskOf(current + 1, steps.length)}</span>
                    )}
                </div>
                {handing && <WaitingBar className="tasks-checking" label={t.tasks.checking} />}
                {failure !== null && (
                    <p role="alert" className="tasks-error">
                        {failure}
                    </p>
                )}
            </div>
        </div>
    );
}
