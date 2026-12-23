// The cards of the tutor's widgets in the course's chat (DECISIONS.md, entry 29), as the interface
// mockup draws them in draft/mockup/Main.dc.html: a scale, a choice, a free text and the course's
// goal.
//
// The mockup draws the scale once its answers are sent: that they were sent, and a button that
// changes them. The rest is the owner's decision of 2026-12-08: before it is sent, a card has its
// fields — the scale's sliders, each at the first step until moved, the choice's radio buttons or,
// for a choice of several, check boxes, the free text's field — and a button that sends the
// answers; sent, it shows the last answer of the journal, and the button that changes the answers,
// or a change of one of its fields, opens it again, with a button that cancels beside the one that
// sends. A card sent waits for its answer to come by the stream before it says it was sent.
//
// The course's goal is a draft the learner confirms with a button that confirms it, which calls the
// tutor to build the route, or asks to change with a button that opens the field of the chat; the
// draft confirmed says so; a draft a later one replaced says that. Its kit, which the mockup draws
// as a line of the card, is named by the kit's name (DECISIONS.md, entry 41); a draft written
// before the kits names none, and has no such line.
//
// The card of a lesson, start_lesson, is drawn as draft/mockup/Course.dc.html draws it (LessonCard);
// the card of a verdict, give_verdict, which the mockup does not draw, as the owner decided
// (VerdictCard). The card of a proposal of the finish, propose_finish, is drawn as
// draft/mockup/FinishChat.dc.html draws it (FinishCard).
import { type ReactNode, useEffect, useId, useRef, useState } from 'react';

import './theme.css';
import './finish.css';
import { CourseNotFound, type Entry, type RouteNode, ServerError, TutorBusy } from './api';
import { exitOf, type Run, type Shown, type Verdict } from './conversation';
import { WithFormulas } from './Formula';
import { failureOf } from './failure';
import { finishTime, unproven } from './finish';
import { counts } from './graph';
import { type Text, useText } from './i18n';
import { CheckIcon, ForwardIcon } from './icons';
import { Markdown } from './Markdown';
import { WaitingBar, WaitingRing } from './Waiting';
import {
    type Answer,
    type ChoiceAnswer,
    type ChoiceInput,
    type FinishInput,
    type GoalInput,
    type LessonInput,
    MAX_TEXT,
    type ScaleAnswer,
    type ScaleInput,
    type TextAnswer,
} from './widget';

/** Sends the answer to the widget; resolves to the entry the server wrote. */
export type AnswerTo = (answer: Answer) => Promise<Entry>;

/**
 * A card of a scale, a choice or a free text, shown: its answer, if any, and how to send one. `last`
 * is the seq of the last entry the stream gave.
 */
export function AnswerCard({
    shown,
    last,
    closed,
    send,
}: {
    shown: Shown;
    last: number;
    closed: boolean;
    send: AnswerTo;
}) {
    const t = useText();
    const widget = shown.widget;
    switch (widget?.name) {
        case 'ask_scale':
            return (
                <Answering<ScaleAnswer>
                    title={widget.input.title}
                    journal={shown.answer as ScaleAnswer | null}
                    answered={shown.answered}
                    last={last}
                    blank={{ steps: widget.input.topics.map(() => 0) }}
                    complete={() => true}
                    closed={closed}
                    send={send}
                    fields={(value, change) => <ScaleFields input={widget.input} value={value} change={change} />}
                />
            );
        case 'ask_choice':
            return (
                <Answering<ChoiceAnswer>
                    title={widget.input.title}
                    hint={widget.input.multiple ? t.widgets.several : undefined}
                    journal={shown.answer as ChoiceAnswer | null}
                    answered={shown.answered}
                    last={last}
                    blank={{ chosen: [] }}
                    complete={(value) => value.chosen.length > 0}
                    closed={closed}
                    send={send}
                    fields={(value, change, title) => (
                        <ChoiceFields input={widget.input} value={value} change={change} title={title} />
                    )}
                />
            );
        case 'ask_text':
            return (
                <Answering<TextAnswer>
                    title={widget.input.title}
                    journal={shown.answer as TextAnswer | null}
                    answered={shown.answered}
                    last={last}
                    blank={{ text: '' }}
                    complete={(value) => isAnswerText(value.text)}
                    closed={closed}
                    // The text goes as gradus keeps it, trimmed, so that its spaces count for nothing.
                    send={(answer) => send('text' in answer ? { text: answer.text.trim() } : answer)}
                    fields={(value, change, title) => <TextField value={value} change={change} title={title} />}
                />
            );
    }
    return null;
}

/** Whether the server refused what was sent, and so wrote nothing. */
function refused(error: unknown): boolean {
    return (error instanceof ServerError && error.status >= 400) || error instanceof CourseNotFound;
}

const encoder = new TextEncoder();

/** A free text that may be sent: not blank, and not longer than gradus keeps. */
function isAnswerText(text: string): boolean {
    const trimmed = text.trim();
    return trimmed !== '' && encoder.encode(trimmed).length <= MAX_TEXT;
}

/**
 * The card of a widget the learner answers. `journal` is the last answer the journal keeps, and
 * `answered` the seq of its entry; `draft` the answer being changed, null while the card shows the
 * journal's. A card never answered is changed from `blank`.
 */
function Answering<A extends Answer>({
    title,
    hint,
    journal,
    answered,
    last,
    blank,
    complete,
    closed,
    send,
    fields,
}: {
    title: string;
    hint?: string | undefined;
    journal: A | null;
    answered: number;
    last: number;
    blank: A;
    complete: (value: A) => boolean;
    closed: boolean;
    send: AnswerTo;
    fields: (value: A, change: (value: A) => void, title: string) => ReactNode;
}) {
    const t = useText();
    const [draft, setDraft] = useState<A | null>(null);
    // The seq of the answer on its way, 0 until the server has answered: the card says it was sent
    // once the stream has gone past it.
    const [pending, setPending] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    // An answer whose sending failed when the server may have written it all the same — the answer
    // was lost, or was no entry —: the seq of the card's last answer then. Should the stream give a
    // later one, it was sent.
    const [unsure, setUnsure] = useState<number | null>(null);
    const busy = useRef(false);
    const heading = useId();

    useEffect(() => {
        if (pending !== null && pending > 0 && last >= pending) {
            // The answer the stream gave is the card's now; one it did not take keeps the draft.
            if (answered >= pending) {
                setDraft(null);
            }
            setPending(null);
        }
    }, [answered, last, pending]);

    useEffect(() => {
        if (unsure !== null && answered > unsure) {
            setDraft(null);
            setFailure(null);
            setUnsure(null);
        }
    }, [answered, unsure]);

    const value = draft ?? journal ?? blank;
    const sent = draft === null && journal !== null;
    const unavailable = closed || pending !== null || !complete(value);

    const submit = async () => {
        if (unavailable || busy.current) {
            return;
        }
        busy.current = true;
        setPending(0);
        setFailure(null);
        setUnsure(null);
        const before = answered;
        try {
            const entry = await send(value);
            setPending(entry.seq);
        } catch (error) {
            setPending(null);
            // A refusal of the server wrote nothing; another failure may have come after the write.
            if (!refused(error)) {
                setUnsure(before);
            }
            setFailure(
                failureOf(error, t, {
                    busy: t.widgets.busy,
                    failed:
                        error instanceof ServerError && error.status === 413 ? t.widgets.tooLong : t.widgets.sendFailed,
                }),
            );
        } finally {
            busy.current = false;
        }
    };

    return (
        <section className="chat-card" aria-labelledby={heading}>
            <h2 id={heading} className="chat-card-title">
                <WithFormulas text={title} />
            </h2>
            {hint !== undefined && <p className="chat-card-hint">{hint}</p>}
            {fields(value, setDraft, heading)}
            {sent ? (
                <div className="chat-card-foot chat-card-sent">
                    <div className="chat-card-done">
                        <CheckIcon />
                        <span>{t.widgets.sent}</span>
                    </div>
                    <button type="button" className="chat-card-button" onClick={() => setDraft(journal)}>
                        {t.widgets.change}
                    </button>
                </div>
            ) : (
                <div className="chat-card-foot">
                    <button type="button" className="chat-card-send" aria-disabled={unavailable} onClick={submit}>
                        {t.widgets.submit}
                    </button>
                    {journal !== null && pending === null && (
                        <button type="button" className="chat-card-button" onClick={() => setDraft(null)}>
                            {t.widgets.cancel}
                        </button>
                    )}
                </div>
            )}
            {failure !== null && (
                <p role="alert" className="chat-card-error">
                    {failure}
                </p>
            )}
        </section>
    );
}

/** The scale: each topic with its step in words and a slider over the steps. */
function ScaleFields({
    input,
    value,
    change,
}: {
    input: ScaleInput;
    value: ScaleAnswer;
    change: (value: ScaleAnswer) => void;
}) {
    const id = useId();
    return (
        <div className="chat-card-grid chat-scale">
            {input.topics.map((topic, i) => {
                const step = value.steps[i] ?? 0;
                return (
                    <div key={topic} className="chat-scale-topic">
                        <div className="chat-scale-head">
                            <label htmlFor={`${id}-${i}`} className="chat-scale-label">
                                {topic}
                            </label>
                            <span className="chat-scale-step">{input.steps[step]}</span>
                        </div>
                        <input
                            id={`${id}-${i}`}
                            type="range"
                            className="chat-scale-input"
                            min={0}
                            max={input.steps.length - 1}
                            step={1}
                            value={step}
                            aria-valuetext={input.steps[step]}
                            onChange={(event) => {
                                const steps = [...value.steps];
                                steps[i] = Number(event.target.value);
                                change({ steps });
                            }}
                        />
                    </div>
                );
            })}
        </div>
    );
}

/** The choice: radio buttons for a choice of one, check boxes for a choice of several. */
function ChoiceFields({
    input,
    value,
    change,
    title,
}: {
    input: ChoiceInput;
    value: ChoiceAnswer;
    change: (value: ChoiceAnswer) => void;
    title: string;
}) {
    const name = useId();
    const options = input.options.map((option, i) => (
        <label key={option} className="chat-option">
            <input
                type={input.multiple ? 'checkbox' : 'radio'}
                className="chat-option-input"
                name={name}
                checked={value.chosen.includes(i)}
                onChange={(event) => {
                    if (!input.multiple) {
                        change({ chosen: [i] });
                        return;
                    }
                    const rest = value.chosen.filter((each) => each !== i);
                    // The options chosen keep the order of the card.
                    const chosen = event.target.checked ? [...rest, i].sort((a, b) => a - b) : rest;
                    change({ chosen });
                }}
            />
            <span>
                <WithFormulas text={option} />
            </span>
        </label>
    ));
    // A group of radio buttons or of check boxes, named by the card's title.
    return (
        <fieldset className="chat-choice" aria-labelledby={title}>
            {options}
        </fieldset>
    );
}

/** The free text: a field of several lines. */
function TextField({
    value,
    change,
    title,
}: {
    value: TextAnswer;
    change: (value: TextAnswer) => void;
    title: string;
}) {
    const t = useText();
    return (
        <textarea
            className="chat-text"
            aria-labelledby={title}
            placeholder={t.widgets.answer}
            rows={3}
            value={value.text}
            onChange={(event) => change({ text: event.target.value })}
        />
    );
}

/** What a draft of the goal is now: conversation.ts, markOf. */
export type Mark = 'draft' | 'confirmed' | 'replaced';

/** The course's goal: a draft of the goal, as the mark says it is now, and its kit by its name, if it names one. */
export function GoalCard({
    goal,
    kit,
    mark,
    last,
    closed,
    confirm,
    amend,
}: {
    goal: GoalInput;
    kit?: string | undefined;
    mark: Mark;
    last: number;
    closed: boolean;
    confirm: () => Promise<Entry>;
    amend: () => void;
}) {
    const t = useText();
    // The seq of the confirmation on its way, 0 until the server has answered: the card is drawn
    // anew once the stream has gone past it.
    const [pending, setPending] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    const busy = useRef(false);
    const heading = useId();
    const unavailable = closed || pending !== null;

    useEffect(() => {
        if (pending !== null && pending > 0 && last >= pending) {
            setPending(null);
        }
    }, [last, pending]);

    const submit = async () => {
        if (unavailable || busy.current) {
            return;
        }
        busy.current = true;
        setPending(0);
        setFailure(null);
        try {
            setPending((await confirm()).seq);
        } catch (error) {
            setPending(null);
            setFailure(failureOf(error, t, { busy: t.widgets.goalBusy, failed: t.widgets.goalFailed }));
        } finally {
            busy.current = false;
        }
    };

    return (
        <section className="chat-card" aria-labelledby={heading}>
            <div className="chat-goal-head">
                <h2 id={heading} className="chat-card-title">
                    {t.widgets.goalTitle}
                </h2>
                <span className={`chat-goal-mark chat-goal-${mark}`}>{t.widgets.goalMarks[mark]}</span>
            </div>
            <div className="chat-card-grid chat-goal">
                <dl className="chat-goal-fields">
                    <div className="chat-goal-field">
                        <dt className="chat-goal-label">{t.widgets.subject}</dt>
                        <dd className="chat-goal-value">{goal.subject}</dd>
                    </div>
                    <div className="chat-goal-field">
                        <dt className="chat-goal-label">{t.widgets.why}</dt>
                        <dd className="chat-goal-value">{goal.why}</dd>
                    </div>
                    <div className="chat-goal-field">
                        <dt className="chat-goal-label">{t.widgets.term}</dt>
                        <dd className="chat-goal-value">{goal.term}</dd>
                    </div>
                    {kit !== undefined && (
                        <div className="chat-goal-field">
                            <dt className="chat-goal-label">{t.widgets.kit}</dt>
                            <dd className="chat-goal-value">{kit}</dd>
                        </div>
                    )}
                </dl>
                <div className="chat-goal-finish">
                    <div className="chat-goal-label">{t.widgets.goalFinish}</div>
                    <ul className="chat-goal-list">
                        {goal.finish.map((ability) => (
                            <li key={ability}>{ability}</li>
                        ))}
                    </ul>
                </div>
            </div>
            {mark === 'draft' && (
                <>
                    <div className="chat-goal-actions">
                        <button
                            type="button"
                            className="chat-goal-confirm"
                            aria-disabled={unavailable}
                            onClick={submit}
                        >
                            {t.widgets.confirmGoal}
                        </button>
                        <button
                            type="button"
                            className="chat-card-button"
                            aria-disabled={closed}
                            onClick={() => !closed && amend()}
                        >
                            {t.widgets.amend}
                        </button>
                    </div>
                    <p className="chat-goal-note">{t.widgets.goalNote}</p>
                </>
            )}
            {failure !== null && (
                <p role="alert" className="chat-card-error">
                    {failure}
                </p>
            )}
        </section>
    );
}

/** How a lesson no longer open ended: conversation.ts, endOf. */
export type End = 'passed' | 'skipped' | 'closed';

/** What the learner may do with the open lesson: check its solution or skip it, as LessonActs gives them. */
export type LessonActs = {
    /** Checks or skips: each calls the tutor, and is passed over while it is unavailable. */
    act: (what: 'check' | 'skip') => Promise<void>;
    /** What is on its way, and the seq of its entry, 0 until the server has answered. */
    pending: { what: 'check' | 'skip'; seq: number } | null;
    failure: string | null;
    /** Closed while a call runs, a check is under way or a press is on its way. */
    unavailable: boolean;
};

/**
 * The check and the skip of the open lesson, which the card of a lesson in the chat and the tasks of
 * the lesson's screen (Tasks.tsx) both give: each waits for the stream to go past its entry, as the
 * card of the course's goal does; a refusal reads the route again, and a press whose answer was lost
 * is taken as sent once the stream gives a later check or skip of the lesson.
 */
export function useLessonActs({
    last,
    closed,
    checking,
    handed,
    check,
    skip,
    stale,
}: {
    last: number;
    closed: boolean;
    checking: boolean;
    /** The seq of the learner's last check or skip of the lesson the stream gave, 0 for none. */
    handed: number;
    check: () => Promise<Entry>;
    skip: () => Promise<Entry>;
    stale: () => void;
}): LessonActs {
    const t = useText();
    // What is on its way, and the seq of its entry, 0 until the server has answered: the card waits
    // for the stream to go past it, as the card of the course's goal does.
    const [pending, setPending] = useState<{ what: 'check' | 'skip'; seq: number } | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    // A press whose sending failed when the server may have written it all the same: the answer was
    // lost, or was no entry. Should the stream give one of this lesson after `handed` was this, it
    // was sent, and the failure goes.
    const [unsure, setUnsure] = useState<number | null>(null);
    const busy = useRef(false);
    const unavailable = closed || checking || pending !== null;

    useEffect(() => {
        if (pending !== null && pending.seq > 0 && last >= pending.seq) {
            setPending(null);
        }
    }, [last, pending]);

    useEffect(() => {
        if (unsure !== null && handed > unsure) {
            setUnsure(null);
            setFailure(null);
        }
    }, [handed, unsure]);

    const act = async (what: 'check' | 'skip') => {
        if (unavailable || busy.current) {
            return;
        }
        busy.current = true;
        setPending({ what, seq: 0 });
        setFailure(null);
        setUnsure(null);
        try {
            const entry = await (what === 'check' ? check() : skip());
            setPending({ what, seq: entry.seq });
        } catch (error) {
            setPending(null);
            if (error instanceof TutorBusy) {
                // The lesson may have been replaced or closed since the route was read.
                stale();
            }
            // A refusal of the server wrote nothing; another failure may have come after the write.
            if (!refused(error)) {
                setUnsure(handed);
            }
            setFailure(failed(what, error, t));
        } finally {
            busy.current = false;
        }
    };

    return { act, pending, failure, unavailable };
}

/**
 * The card of a lesson (DECISIONS.md, entry 32), as draft/mockup/Course.dc.html draws it: a mark
 * that it is the lesson of the current node and the title of the lesson's node, its theory and its
 * task under their labels — the task, on a lesson of steps, under that of what the lesson is about —,
 * drawn by their Markdown as the tutor's text is, the steps of the task — its
 * tasks (DECISIONS.md, entry 40) — as a numbered list when it has them: of an open lesson, up to its
 * current one, and how many come after it, hidden until it is done; of a lesson no longer open, all
 * of them. Their marks are the lesson's screen's (Tasks.tsx). Then a button that checks, which
 * hands the solution in, and
 * one that skips, which closes the lesson; each calls the tutor, and both are closed while a call
 * runs. From the check until its call ends the card says that the tutor checks the solution. A
 * lesson no longer open says how it ended, by the owner's decisions: passed after a verdict that
 * the solution is right, skipped after the skip, else closed — replaced by another, or closed by a
 * change of the route —, with no buttons.
 */
export function LessonCard({
    lesson,
    title,
    open,
    current,
    end,
    last,
    closed,
    checking,
    handed,
    check,
    skip,
    stale,
}: {
    lesson: LessonInput;
    title: string;
    open: boolean;
    /** The index from 0 of the open lesson's current task, null for a lesson no longer open. */
    current: number | null;
    end: End;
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
    const handing = checking || pending?.what === 'check';
    const steps = lesson.steps ?? [];
    const reached = current === null ? steps.length : Math.min(current + 1, steps.length);

    return (
        <section className="chat-card chat-lesson" aria-label={t.widgets.lesson}>
            <div className="chat-lesson-head">
                <div className={open ? 'chat-lesson-mark chat-lesson-open' : 'chat-lesson-mark'}>
                    {open ? t.widgets.openMark : t.widgets.ends[end]}
                </div>
                <h2 className="chat-card-title">{title}</h2>
            </div>
            <div className="chat-lesson-part">
                <div className="chat-lesson-label">{t.widgets.theory}</div>
                <Markdown text={lesson.theory} />
            </div>
            <div className="chat-lesson-part">
                <div className="chat-lesson-label">{steps.length > 0 ? t.widgets.about : t.widgets.task}</div>
                <Markdown text={lesson.task} />
                {steps.length > 0 && (
                    <ol className="chat-lesson-steps" aria-label={t.widgets.steps}>
                        {steps.slice(0, reached).map((step, i) => (
                            // The steps of one lesson never change: their place is their key.
                            // biome-ignore lint/suspicious/noArrayIndexKey: see above
                            <li key={i}>
                                <Markdown text={step} />
                            </li>
                        ))}
                    </ol>
                )}
                {reached < steps.length && <p className="chat-lesson-later">{t.tasks.later(steps.length - reached)}</p>}
            </div>
            {open && (
                <div className="chat-lesson-actions">
                    <button
                        type="button"
                        className="chat-lesson-check"
                        aria-disabled={unavailable}
                        onClick={() => void act('check')}
                    >
                        {handing && <WaitingRing />}
                        {t.widgets.check}
                    </button>
                    <button
                        type="button"
                        className="chat-lesson-skip"
                        aria-disabled={unavailable}
                        onClick={() => void act('skip')}
                    >
                        {t.widgets.skip}
                    </button>
                </div>
            )}
            {open && handing && <WaitingBar className="chat-lesson-checking" label={t.widgets.checking} />}
            {failure !== null && (
                <p role="alert" className="chat-card-error">
                    {failure}
                </p>
            )}
        </section>
    );
}

/** What the card says when the check or the skip failed. */
function failed(what: 'check' | 'skip', error: unknown, t: Text): string {
    if (what === 'check') {
        return failureOf(error, t, { busy: t.widgets.checkBusy, failed: t.widgets.checkFailed });
    }
    return failureOf(error, t, { busy: t.widgets.skipBusy, failed: t.widgets.skipFailed });
}

/**
 * How the card of a page opens it (DECISIONS.md, entry 35, "by the page of a lesson"): on the
 * lesson's screen, in its area of the page, by `show`; from the course's chat, the lesson's screen
 * on the page, by `href`; a page of a lesson closed since, in a tab of its own, `href` and `newTab`.
 */
export type PageOpen = { show: () => void } | { href: string; newTab: boolean };

/** The card of a page of a lesson the tutor made, show_page: its title, and the action that opens it. */
export function PageCard({ title, open }: { title: string; open: PageOpen }) {
    const t = useText();
    const words = (
        <>
            <span>{t.widgets.openPage}</span>
            <ForwardIcon />
        </>
    );
    return (
        <section className="chat-card chat-page" aria-label={t.widgets.page}>
            <div className="chat-lesson-mark">{t.widgets.page}</div>
            <div className="chat-page-row">
                <h2 className="chat-card-title chat-page-title">{title}</h2>
                {'show' in open ? (
                    <button type="button" className="chat-page-open" onClick={open.show}>
                        {words}
                    </button>
                ) : (
                    <a
                        className="chat-page-open"
                        href={open.href}
                        {...(open.newTab ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
                    >
                        {words}
                    </a>
                )}
            </div>
        </section>
    );
}

/**
 * The card of a verdict gradus kept (DECISIONS.md, entry 32), which the mockup does not draw, by
 * the owner's decision of 2026-12-08: a mark that the verdict was checked by a run, or by eye, for one
 * judged by reading, by a run of a command that only reads among it, after the task it is on of how many, for a
 * verdict on a task (entry 40); right or wrong, large — amber and red, the
 * colours the mockup gives what was proven and what failed —; and under it the runs it names,
 * each its command and how it ended.
 */
export function VerdictCard({ verdict, runs }: { verdict: Verdict; runs: Run[] }) {
    const t = useText();
    return (
        <section className="chat-card chat-verdict" aria-label={t.widgets.verdict}>
            <div className="chat-lesson-mark">
                {[
                    t.widgets.verdict,
                    ...(verdict.task > 0 ? [t.widgets.onTask(verdict.task, verdict.of)] : []),
                    verdict.executed ? t.widgets.byRun : t.widgets.byEye,
                ].join(' · ')}
            </div>
            <div
                className={
                    verdict.passed ? 'chat-verdict-word chat-verdict-right' : 'chat-verdict-word chat-verdict-wrong'
                }
            >
                {verdict.passed ? t.widgets.right : t.widgets.wrong}
            </div>
            {runs.length > 0 && (
                <ul aria-label={t.widgets.runs} className="chat-verdict-runs">
                    {runs.map((run) => {
                        const exit = run.ran === null ? null : exitOf(run.ran, t.conversation);
                        return (
                            <li key={run.ran?.id ?? run.command.join(' ')} className="chat-verdict-run">
                                <code className="chat-verdict-command">{run.command.join(' ')}</code>
                                {exit !== null && <span className="chat-verdict-exit">{exit}</span>}
                            </li>
                        );
                    })}
                </ul>
            )}
        </section>
    );
}

/**
 * What the card of a proposal says when the confirmation of the finish failed: each refusal of the
 * server by what it names (DECISIONS.md, entry 34) — a later proposal, a finish confirmed already,
 * a later goal —, or the tutor still answering, the course used by another gradus, or a failure.
 */
function finishFailure(error: unknown, t: Text): string {
    switch (error instanceof TutorBusy ? error.why : '') {
        case 'replaced':
            return t.widgets.finishReplaced;
        case 'confirmed':
            return t.widgets.finishConfirmed;
        case 'before-goal':
            return t.widgets.finishBeforeGoal;
    }
    return failureOf(error, t, { busy: t.widgets.finishBusy, failed: t.widgets.finishFailed });
}

/** What a proposal of the finish is now: conversation.ts, finishMarkOf. */
export type FinishMark = 'proposed' | 'reached' | 'replaced';

/**
 * The counts of the nodes and those not proven by doing, as the cards of the finish draw them
 * (DECISIONS.md, entry 34): the line of the course's page, with no node current, then a heading of
 * the nodes not proven by doing and the nodes, each with the swatch of its state and the state
 * after a dash; nothing of them when every node is proven.
 */
export function FinishFacts({ nodes }: { nodes: RouteNode[] }) {
    const t = useText();
    return (
        <div className="finish-facts">
            <div className="finish-counts">{counts(nodes, t.graph.counts)}</div>
            <Unproven nodes={nodes} />
        </div>
    );
}

/** The heading of the nodes not proven by doing and the nodes, or nothing when every node is proven. */
export function Unproven({ nodes }: { nodes: RouteNode[] }) {
    const t = useText();
    const left = unproven(nodes, t.finish.states);
    if (left.length === 0) {
        return null;
    }
    return (
        <>
            <div className="finish-label">{t.widgets.unproven}</div>
            <ul aria-label={t.widgets.unproven} className="finish-list">
                {left.map(({ node, kind, state }) => (
                    <li key={node.node} className="finish-item">
                        <span className={`finish-swatch finish-swatch-${kind}`} />
                        <span>
                            {`${node.title} `}
                            <span className="finish-state">{`— ${state}`}</span>
                        </span>
                    </li>
                ))}
            </ul>
        </>
    );
}

/**
 * The course's finish: a proposal of the finish (DECISIONS.md, entry 34), as
 * draft/mockup/FinishChat.dc.html draws it — the tutor's words, the counts of the route and the
 * nodes not proven by doing (`nodes`, null while they are not read), and, as the mark says it is
 * now: the proposal the learner may confirm, with a button that confirms the finish, which calls no
 * model, and one for a learner not ready yet, which opens the field of the chat with the beginning
 * of an answer; the finish reached, with a check and when it was confirmed (`at`); or a proposal
 * replaced, with neither.
 */
export function FinishCard({
    proposal,
    mark,
    nodes,
    at,
    last,
    closed,
    confirm,
    notReady,
    stale,
}: {
    proposal: FinishInput;
    mark: FinishMark;
    nodes: RouteNode[] | null;
    at: string | null;
    last: number;
    closed: boolean;
    confirm: () => Promise<Entry>;
    notReady: () => void;
    stale: () => void;
}) {
    const t = useText();
    // The seq of the confirmation on its way, 0 until the server has answered: the card waits for
    // the stream to go past it, as the card of the course's goal does.
    const [pending, setPending] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    const busy = useRef(false);
    const heading = useId();
    const unavailable = closed || pending !== null;

    useEffect(() => {
        if (pending !== null && pending > 0 && last >= pending) {
            setPending(null);
        }
    }, [last, pending]);

    // What a failure said holds no longer once the proposal is something else — confirmed, replaced
    // —, or the call that refused it has ended.
    const shown = useRef({ mark, closed });
    useEffect(() => {
        if (mark !== shown.current.mark || (shown.current.closed && !closed)) {
            setFailure(null);
        }
        shown.current = { mark, closed };
    }, [mark, closed]);

    const submit = async () => {
        if (unavailable || busy.current) {
            return;
        }
        busy.current = true;
        setPending(0);
        setFailure(null);
        try {
            setPending((await confirm()).seq);
        } catch (error) {
            setPending(null);
            if (error instanceof TutorBusy) {
                // A later proposal, a finish or a goal may have come since the route was read.
                stale();
            }
            setFailure(finishFailure(error, t));
        } finally {
            busy.current = false;
        }
    };

    return (
        <section className="chat-card" aria-labelledby={heading}>
            <div className="chat-goal-head">
                <h2 id={heading} className="chat-card-title">
                    {t.widgets.finishTitle}
                </h2>
                <span className={mark === 'reached' ? 'chat-goal-mark chat-goal-confirmed' : 'chat-goal-mark'}>
                    {t.widgets.finishMarks[mark]}
                </span>
            </div>
            <Markdown className="finish-summary" text={proposal.summary} />
            {nodes !== null && <FinishFacts nodes={nodes} />}
            {mark === 'proposed' && (
                <>
                    <div className="chat-goal-actions">
                        <button
                            type="button"
                            className="chat-goal-confirm"
                            aria-disabled={unavailable}
                            onClick={submit}
                        >
                            {t.widgets.confirmFinish}
                        </button>
                        <button
                            type="button"
                            className="chat-card-button"
                            aria-disabled={closed}
                            onClick={() => !closed && notReady()}
                        >
                            {t.widgets.notReady}
                        </button>
                    </div>
                    <p className="chat-goal-note">{t.widgets.finishNote}</p>
                </>
            )}
            {mark === 'reached' && at !== null && (
                <div className="chat-card-done">
                    <CheckIcon />
                    <span>{t.widgets.reached(finishTime(at, t.finish.locale))}</span>
                </div>
            )}
            {failure !== null && (
                <p role="alert" className="chat-card-error">
                    {failure}
                </p>
            )}
        </section>
    );
}
