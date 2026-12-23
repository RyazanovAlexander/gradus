// The conversation of a course's chat, as the stream of its events gives it (DECISIONS.md, entry
// 29): what is drawn — the learner's messages, the tutor's turns, and what to do about a call that
// ended without an answer —, the widgets the tutor showed with the learner's answers to them, the
// ready replies, the drafts of the goal and which are confirmed, the lessons the tutor opened and the
// learner's asks for one (entry 32), the solutions handed in and the lessons skipped, the tutor's
// runs and its verdicts, the drafts of kits the tutor showed and which are confirmed (entry 45), the
// proposals of the finish and the finishes confirmed (entry 34), the
// message the model is writing, whether a call is under way, the last share of the learner's
// subscription, and the last state of the course's IDE (entry 35). The screen draws it; this file
// holds no look.
import {
    type Entry,
    type IDEState,
    isOwnKitCard,
    type OwnKitCard,
    type Quota,
    type Window as QuotaWindow,
    type StreamEvent,
} from './api';
import type { Text } from './i18n';
import { ownFolder } from './paths';
import {
    type Answer,
    answerOf,
    type FinishInput,
    type GoalInput,
    type LessonInput,
    runOf,
    verdictOf,
    type Widget,
    widgetOf,
} from './widget';

/**
 * A part of a tutor's turn, in the order of the journal: a message, or a card, under the seq of the
 * call of its tool. A card is drawn once its widget is shown; a verdict's, once gradus kept it; that of
 * a draft of a kit, once its result has brought it.
 */
export type Part =
    | { kind: 'text'; seq: number; text: string }
    | { kind: 'widget'; seq: number }
    | { kind: 'kit'; seq: number }
    | { kind: 'verdict'; seq: number };

/**
 * One thing in the column of the chat, under the seq of the entry it begins with. A turn is all that
 * one call of the model said and showed: its messages and cards, as many of each as it made. An outcome
 * is a call that ended with no answer, and whether it wrote a draft of a kit, which stays.
 */
export type Item =
    | { kind: 'learner'; seq: number; text: string }
    | { kind: 'turn'; call: number; seq: number; parts: Part[] }
    | { kind: 'outcome'; seq: number; outcome: string; detail: string; drafted: boolean };

/**
 * A call of a tool: its widget, null for one gradus does not draw; whether it is shown, which its
 * result says, or refused, which a result that failed says; and the learner's last answer to it,
 * with the seq of its entry, 0 for none.
 */
export type Shown = {
    widget: Widget | null;
    shown: boolean;
    answer: Answer | null;
    answered: number;
    refused?: boolean;
};

/**
 * What a run gave, as its result says it (internal/workspace/workspace.go, said): its id; the code
 * it exited with, null when it was killed at its limit; its output, or only its end, `truncated`,
 * when it was long. A result not of that shape is all output, with no id and no code.
 */
export type Ran = { id: string; code: number | null; killed: boolean; output: string; truncated: boolean };

/**
 * A run of the tutor (DECISIONS.md, entry 32): the call of the model it came in, its command and
 * its folder, and what it gave, null while it runs; one that gradus refused did not run.
 */
export type Run = { call: number; command: string[]; dir: string; ran: Ran | null; refused: boolean };

/**
 * A verdict of the tutor, give_verdict: the call it came in, whether the solution is right, the ids
 * of the runs it names, whether gradus kept it, which its result says, and then whether it was checked
 * by a run — judged by eye it may name runs too, of commands that only read —, the lesson it is on, by the seq of the call of start_lesson that opened it, and the
 * task of the lesson it is on with how many the lesson has (DECISIONS.md, entry 40), 0 of 0 for one
 * on the lesson whole.
 */
export type Verdict = {
    call: number;
    passed: boolean;
    runs: string[];
    kept: boolean;
    executed: boolean;
    lesson: number;
    task: number;
    of: number;
};

/** A solution handed in, a check: the seq of its entry, its lesson, and the call it started, null until that starts. */
export type Check = { seq: number; lesson: number; call: number | null };

export type Conversation = {
    /** The seq of the last entry taken: an entry given again, as a stream that comes back may, is passed over. */
    last: number;
    items: Item[];
    /** The calls of tools by their seq. */
    widgets: Record<number, Shown>;
    /** The ready replies of the tutor's last call, while the learner has sent nothing after it. */
    replies: { call: number; texts: string[] } | null;
    /** The drafts of the goal shown, and those confirmed, each in order, by the seq of the call of its tool. */
    drafts: number[];
    confirmed: number[];
    /** The seq of the learner's last goal.confirmed, 0 for none: a proposal of the finish before it was about another goal. */
    goal: number;
    /** The proposals of the finish shown, in the order of their calls, by the seq of the call of its tool. */
    proposals: number[];
    /** The finishes confirmed, in order: the proposal each confirmed, and the seq and time of its entry. */
    finishes: { tool: number; seq: number; at: string }[];
    /** The lessons shown, by the seq of the call of start_lesson, in the order of their calls. */
    lessons: number[];
    /** The learner's asks for the next lesson, by the seq of their entries. */
    asked: number[];
    /** Whether the learner's last ask for a lesson waits for its call to end. */
    preparing: boolean;
    /** The tutor's runs and its verdicts, by the seq of the call of their tools. */
    runs: Record<number, Run>;
    verdicts: Record<number, Verdict>;
    /**
     * The pages of the lessons shown (DECISIONS.md, entry 24), by the seq of the call of show_page: the
     * lesson each is on, by the seq of the call of start_lesson, 0 for one the page cannot tell.
     */
    pages: Record<number, number>;
    /** The calls of write_kit, by the seq of the call of the tool: whether each wrote (DECISIONS.md, entry 45), and in which call. */
    writes: Record<number, { call: number; wrote: boolean }>;
    /** The cards of the drafts of kits shown (DECISIONS.md, entry 45), by the seq of the call of show_kit. */
    kits: Record<number, OwnKitCard>;
    /** The cards confirmed, in order, by the seq of the call of show_kit. */
    kitsConfirmed: number[];
    /**
     * The failures of kits the tutor deals with now (DECISIONS.md, entry 45), whose output gradus gives it
     * whole: the last given of each kit, until a card of the kit is confirmed or another lesson opens. Such
     * a failure gradus takes no second time.
     */
    kitFailures: KitFailure[];
    /**
     * The call in which the tutor works on a kit: from its first read_kit or write_kit until it shows a
     * card, or ends; 0 for none.
     */
    kitting: number;
    /** The solutions handed in, in order; the lessons a verdict that it is right closed, and those skipped. */
    checks: Check[];
    passed: number[];
    skipped: number[];
    /**
     * The tasks of each lesson of steps that are done or skipped (DECISIONS.md, entry 40), by their
     * index from 0, by the lesson: those a verdict on a task found right, those an earlier gradus's
     * verdict marked done, and those skipped. The current task is the first that is neither.
     */
    tasks: Record<number, number[]>;
    /** The seq of the learner's last check or skip of each lesson, by the lesson. */
    handed: Record<number, number>;
    /** Whether the learner's last solution handed in waits for its call to end: the tutor checks it. */
    checking: boolean;
    /**
     * The seq of the call under way, 0 for none, or null while it is not known: before the stream
     * says it, and after a turn of the learner until the call it starts begins, or the stream says
     * that none did.
     */
    call: number | null;
    /** The message the model is writing, so far. */
    writing: { call: number; text: string } | null;
    quota: Quota | null;
    /** The state of the course's IDE as the stream last gave it, null until it has. */
    ide: IDEState | null;
    /** Whether the stream has given the entries the journal held when the page came, and said what runs. */
    live: boolean;
    /** How many calls of the model ended after that: each may have changed the route. */
    settled: number;
};

/**
 * A failure of a kit of the learner's own given to the tutor: of the build or of the example of the version
 * whose files have the hash. `at` is, letter for letter, the `startedAt` of the state of that build, or the
 * `at` of that example: another failure has another.
 */
export type KitFailure = { kit: string; hash: string; stage: string; at: string };

export const empty: Conversation = {
    last: 0,
    items: [],
    widgets: {},
    replies: null,
    drafts: [],
    confirmed: [],
    goal: 0,
    proposals: [],
    finishes: [],
    lessons: [],
    asked: [],
    preparing: false,
    runs: {},
    verdicts: {},
    pages: {},
    writes: {},
    kits: {},
    kitsConfirmed: [],
    kitFailures: [],
    kitting: 0,
    checks: [],
    passed: [],
    skipped: [],
    tasks: {},
    handed: {},
    checking: false,
    call: null,
    writing: null,
    quota: null,
    ide: null,
    live: false,
    settled: 0,
};

const text = (data: Record<string, unknown>, key: string) => (typeof data[key] === 'string' ? data[key] : '');
const number = (data: Record<string, unknown>, key: string) => (typeof data[key] === 'number' ? data[key] : 0);

/** The conversation once the event has come. */
export function reduce(state: Conversation, event: StreamEvent): Conversation {
    switch (event.kind) {
        case 'entry':
            return event.entry.seq <= state.last ? state : take(state, event.entry);
        case 'call':
            return {
                ...state,
                live: true,
                call: event.call,
                // None runs: an ask for a lesson, or a solution handed in, waits for no call.
                preparing: event.call === 0 ? false : state.preparing,
                checking: event.call === 0 ? false : state.checking,
                writing: state.writing?.call === event.call ? state.writing : null,
            };
        case 'delta':
            if (event.call !== state.call) {
                return state;
            }
            return { ...state, writing: { call: event.call, text: (state.writing?.text ?? '') + event.text } };
        case 'partial':
            return event.call === state.call ? { ...state, writing: { call: event.call, text: event.text } } : state;
        case 'quota':
            return { ...state, quota: event.quota };
        case 'ide':
            return { ...state, ide: event.ide };
        case 'lost':
            // What runs is not known until the stream comes back and says it.
            return { ...state, call: null };
        case 'closed':
            return { ...state, call: null, writing: null, preparing: false, checking: false };
        case 'deleted':
            return state;
    }
}

/** The items with the part added to the turn of the call: the last item, if it is that turn, else a turn of its own. */
function said(items: Item[], call: number, part: Part): Item[] {
    const last = items.at(-1);
    if (last?.kind === 'turn' && last.call === call) {
        return [...items.slice(0, -1), { ...last, parts: [...last.parts, part] }];
    }
    return [...items, { kind: 'turn', call, seq: part.seq, parts: [part] }];
}

function take(state: Conversation, entry: Entry): Conversation {
    const next = { ...state, last: entry.seq };
    const { data, seq } = entry;
    switch (entry.type) {
        case 'course.created':
            return {
                ...next,
                call: null,
                items: [...state.items, { kind: 'learner', seq, text: text(data, 'request') }],
            };
        case 'message.sent':
            return {
                ...next,
                call: null,
                replies: null,
                items: [...state.items, { kind: 'learner', seq, text: text(data, 'text') }],
            };
        case 'call.started': {
            // A call a solution handed in caused is the check's.
            const cause = number(data, 'cause');
            const checks = state.checks.map((check) =>
                check.seq === cause && check.call === null ? { ...check, call: seq } : check,
            );
            return { ...next, call: seq, writing: null, replies: null, checks };
        }
        case 'call.message': {
            const call = number(data, 'call');
            return {
                ...next,
                items: said(state.items, call, { kind: 'text', seq, text: text(data, 'text') }),
                writing: state.writing?.call === call ? null : state.writing,
            };
        }
        case 'call.tool': {
            const call = number(data, 'call');
            // A run and a verdict are no widgets: input not of their shape, gradus refused.
            if (data.name === 'run') {
                const input = runOf(data.input);
                return input === null
                    ? next
                    : { ...next, runs: { ...state.runs, [seq]: { call, ...input, ran: null, refused: false } } };
            }
            if (data.name === 'give_verdict') {
                const input = verdictOf(data.input);
                return input === null
                    ? next
                    : {
                          ...next,
                          verdicts: {
                              ...state.verdicts,
                              [seq]: { call, ...input, kept: false, executed: false, lesson: 0, task: 0, of: 0 },
                          },
                      };
            }
            if (data.name === 'read_kit' || data.name === 'write_kit') {
                // Past its card, the tutor's work on a kit is not waited for again in the same call.
                const shown = state.items.some(
                    (item) =>
                        item.kind === 'turn' &&
                        item.call === call &&
                        item.parts.some((part) => part.kind === 'kit' && state.kits[part.seq] !== undefined),
                );
                const working = { ...next, kitting: shown ? state.kitting : call };
                return data.name === 'read_kit'
                    ? working
                    : { ...working, writes: { ...state.writes, [seq]: { call, wrote: false } } };
            }
            if (data.name === 'show_kit') {
                return { ...next, items: said(state.items, call, { kind: 'kit', seq }) };
            }
            const widget = widgetOf(data.name, data.input);
            const widgets = { ...state.widgets, [seq]: { widget, shown: false, answer: null, answered: 0 } };
            // The ready replies are no card: they stand over the field.
            if (widget === null || widget.name === 'offer_replies') {
                return { ...next, widgets };
            }
            return { ...next, widgets, items: said(state.items, number(data, 'call'), { kind: 'widget', seq }) };
        }
        case 'call.result': {
            const tool = number(data, 'tool');
            const ok = data.failed === false;
            const run = state.runs[tool];
            if (run !== undefined) {
                return ran(next, tool, run, ok, text(data, 'text'));
            }
            const verdict = state.verdicts[tool];
            if (verdict !== undefined) {
                return ok ? kept(next, tool, verdict, text(data, 'text')) : next;
            }
            const write = state.writes[tool];
            if (write !== undefined) {
                return ok ? { ...next, writes: { ...state.writes, [tool]: { ...write, wrote: true } } } : next;
            }
            if (ok && isOwnKitCard(data.card)) {
                // gradus gives a card to a draft of show_kit alone: a result with none showed nothing.
                return { ...next, kits: { ...state.kits, [tool]: data.card }, kitting: 0 };
            }
            const after = shown(next, tool, number(data, 'call'), ok);
            if (ok && after !== next && state.widgets[tool]?.widget?.name === 'show_page') {
                // The page is on the lesson whose folder its result names, as a verdict is.
                const folder = pageFolder(text(data, 'text'));
                const lesson = folder === null ? 0 : (lessonIn(state, folder) ?? 0);
                return { ...after, pages: { ...state.pages, [tool]: lesson } };
            }
            return after;
        }
        case 'widget.answered': {
            const tool = number(data, 'tool');
            const called = state.widgets[tool];
            const answer = called?.widget ? answerOf(called.widget, data.answer) : null;
            // A call of the model follows the answer, as one follows a message.
            const answered = { ...next, call: null, replies: null };
            if (called === undefined || answer === null) {
                return answered;
            }
            return { ...answered, widgets: { ...state.widgets, [tool]: { ...called, answer, answered: seq } } };
        }
        case 'lesson.asked':
            // The learner's turn, which calls the tutor for the next lesson (DECISIONS.md, entry 32): it
            // is not drawn, as a confirmation of the goal is not.
            return { ...next, call: null, replies: null, asked: [...state.asked, seq], preparing: true };
        case 'lesson.checked': {
            // The check, the learner's turn, which calls the tutor to check the solution
            // (DECISIONS.md, entry 32): not drawn, as an ask for a lesson is not; the tutor checks
            // it until its call ends.
            const check = { seq, lesson: number(data, 'lesson'), call: null };
            const handed = { ...state.handed, [check.lesson]: seq };
            return { ...next, call: null, replies: null, checks: [...state.checks, check], handed, checking: true };
        }
        case 'lesson.skipped': {
            // The skip, the learner's turn, which calls the tutor: not drawn. It closes the lesson
            // skipped whole, and one of steps on its last task (DECISIONS.md, entry 40): before, the
            // tasks before the one skipped are done or skipped, so the last one is the last left.
            const lesson = number(data, 'lesson');
            const step = typeof data.step === 'number' ? data.step : 0;
            const handed = { ...state.handed, [lesson]: seq };
            const after = step === 0 ? next : passTasks(next, lesson, [step - 1]);
            const closes = step === 0 || currentTask(after, lesson) >= tasksOf(state, lesson);
            const skipped = closes ? [...state.skipped, lesson] : state.skipped;
            return { ...after, call: null, replies: null, skipped, handed };
        }
        case 'goal.confirmed': {
            // A call of the model follows, which builds the route (DECISIONS.md, entry 32).
            const tool = number(data, 'tool');
            const confirmed = state.drafts.includes(tool) ? [...state.confirmed, tool] : state.confirmed;
            return { ...next, call: null, replies: null, confirmed, goal: seq };
        }
        case 'kit.confirmed': {
            // A kit confirmed by its card, the learner's turn, which calls the tutor (DECISIONS.md, entry
            // 45): not drawn, as a confirmation of the goal is not: the card says it.
            const tool = number(data, 'tool');
            const kitsConfirmed = state.kits[tool] === undefined ? state.kitsConfirmed : [...state.kitsConfirmed, tool];
            const kitFailures = state.kitFailures.filter((failure) => failure.kit !== data.kit);
            return { ...next, call: null, replies: null, kitsConfirmed, kitFailures };
        }
        case 'kit.failed': {
            // A failure of a kit given to the tutor, the learner's turn, which calls it: not drawn.
            const given = {
                kit: text(data, 'kit'),
                hash: text(data, 'hash'),
                stage: text(data, 'stage'),
                at: text(data, 'at'),
            };
            const kitFailures = [...state.kitFailures.filter((failure) => failure.kit !== given.kit), given];
            return { ...next, call: null, replies: null, kitFailures };
        }
        case 'finish.confirmed': {
            // The confirmation of the finish, the learner's turn, which calls no model
            // (DECISIONS.md, entry 34): the call under way stays as it was, and is none. It is not
            // drawn: the proposal's card says it.
            const tool = number(data, 'tool');
            if (!state.proposals.includes(tool)) {
                return next;
            }
            return { ...next, replies: null, finishes: [...state.finishes, { tool, seq, at: entry.at }] };
        }
        case 'call.ended': {
            const ended = {
                ...next,
                preparing: false,
                checking: false,
                settled: state.live ? state.settled + 1 : state.settled,
                call: state.call === data.call ? 0 : state.call,
                writing: state.writing?.call === data.call ? null : state.writing,
                kitting: state.kitting === data.call ? 0 : state.kitting,
            };
            const outcome = text(data, 'outcome');
            if (outcome === 'answered') {
                return ended;
            }
            const drafted = Object.values(state.writes).some((write) => write.wrote && write.call === data.call);
            return {
                ...ended,
                items: [...state.items, { kind: 'outcome', seq, outcome, detail: text(data, 'detail'), drafted }],
            };
        }
    }
    // A type this screen does not draw, as a later one: taken, and not drawn.
    return next;
}

/** The conversation once the result of the call of a tool numbered tool, in the call, has come. */
function shown(state: Conversation, tool: number, call: number, ok: boolean): Conversation {
    const called = state.widgets[tool];
    if (!ok && called !== undefined && !called.shown) {
        // Refused: never shown, and no lesson a verdict could be on.
        return { ...state, widgets: { ...state.widgets, [tool]: { ...called, refused: true } } };
    }
    if (!ok || called?.widget == null || called.shown) {
        return state;
    }
    const widget = called.widget;
    const next = { ...state, widgets: { ...state.widgets, [tool]: { ...called, shown: true } } };
    switch (widget.name) {
        case 'offer_replies': {
            const before = state.replies?.call === call ? state.replies.texts : [];
            const texts = [...before, ...widget.input.replies.filter((reply) => !before.includes(reply))];
            return { ...next, replies: { call, texts } };
        }
        case 'draft_goal':
            return { ...next, drafts: [...state.drafts, tool] };
        case 'start_lesson':
            // In the order of their calls, as gradus keeps the lessons: the last is that of the latest call.
            return { ...next, lessons: [...state.lessons, tool].sort((a, b) => a - b), kitFailures: [] };
        case 'propose_finish':
            // In the order of their calls, as gradus keeps them: only the latest may be confirmed.
            return { ...next, proposals: [...state.proposals, tool].sort((a, b) => a - b) };
    }
    return next;
}

/** The conversation once the result of the run numbered tool has come: what it gave, or that it was refused. */
function ran(state: Conversation, tool: number, run: Run, ok: boolean, result: string): Conversation {
    if (run.ran !== null || run.refused) {
        return state;
    }
    const done: Run = ok ? { ...run, ran: readRun(run.command, result) } : { ...run, refused: true };
    return { ...state, runs: { ...state.runs, [tool]: done } };
}

/**
 * What a run gave, read from its result as internal/workspace/workspace.go says it: «Run <id>:
 * <command>», then « exited with code N» or « was killed at its limit of …», then «, with no
 * output.» or the output after the first line. A result of another shape is all output.
 */
export function readRun(command: string[], said: string): Ran {
    const other: Ran = { id: '', code: null, killed: false, output: said, truncated: false };
    const head = /^Run (run-[0-9a-f]+): /.exec(said);
    const id = head?.[1];
    const line = command.join(' ');
    if (head === null || id === undefined || !said.startsWith(line, head[0].length)) {
        return other;
    }
    const rest = said.slice(head[0].length + line.length);
    const exited = /^ exited with code (-?\d+)/.exec(rest);
    const killed = rest.startsWith(' was killed at its limit of ');
    if (exited === null && !killed) {
        return other;
    }
    const code = exited === null ? null : Number(exited[1]);
    const out = rest.indexOf('\n');
    if (out < 0) {
        return { id, code, killed, output: '', truncated: false };
    }
    const truncated = /\. The last \d+ bytes of its output:$/.test(rest.slice(0, out));
    return { id, code, killed, output: rest.slice(out + 1), truncated };
}

/**
 * The conversation once gradus has kept the verdict numbered tool, whose result is `result`: on the
 * lesson the result names by its folder, which is that lesson's alone (DECISIONS.md, entry 32) —
 * one the same call opened, whose result may come after the verdict's, among them —, or, for a
 * result of an earlier gradus that names none, on the last lesson shown; drawn in the turn of its
 * call. A verdict that the solution is right closes the lesson; one on a task (DECISIONS.md, entry
 * 40) closes it when its result says so: passed when every task was right, skipped when one was
 * skipped.
 */
function kept(state: Conversation, tool: number, verdict: Verdict, result: string): Conversation {
    const folder = verdictFolder(result);
    // A result of an older gradus names no folder: the verdict is on the last lesson, as gradus
    // reads it, while that lesson is open — not passed, not skipped.
    const last = state.lessons.at(-1);
    const open = last !== undefined && !state.passed.includes(last) && !state.skipped.includes(last);
    const lesson = folder === null ? (open ? last : undefined) : lessonIn(state, folder);
    if (verdict.kept || lesson === undefined) {
        return state;
    }
    const task = verdictTask(result);
    // A result that says no mark: by whether the verdict names runs, as gradus reads it.
    const executed = verdictExecuted(result) ?? verdict.runs.length > 0;
    const ends = task === null ? (verdict.passed ? 'passed' : null) : closedBy(result);
    // The tasks it closes: the one it found right, or those an earlier gradus's verdict marked done.
    const marks = 'steps' in verdict && Array.isArray(verdict.steps) ? (verdict.steps as boolean[]) : [];
    const done = task === null ? marks.flatMap((mark, i) => (mark ? [i] : [])) : verdict.passed ? [task.task - 1] : [];
    return {
        ...passTasks(state, lesson, done),
        verdicts: {
            ...state.verdicts,
            [tool]: { ...verdict, kept: true, executed, lesson, task: task?.task ?? 0, of: task?.of ?? 0 },
        },
        passed: ends === 'passed' ? [...state.passed, lesson] : state.passed,
        skipped: ends === 'skipped' ? [...state.skipped, lesson] : state.skipped,
        items: said(state.items, verdict.call, { kind: 'verdict', seq: tool }),
    };
}

/** The conversation with the tasks of the lesson, by their indexes from 0, done or skipped. */
function passTasks(state: Conversation, lesson: number, tasks: number[]): Conversation {
    if (tasks.length === 0) {
        return state;
    }
    const passed = new Set([...(state.tasks[lesson] ?? []), ...tasks]);
    return { ...state, tasks: { ...state.tasks, [lesson]: [...passed].sort((a, b) => a - b) } };
}

/**
 * The index from 0 of the current task of the lesson opened by the call of start_lesson numbered
 * lesson, as the server reads it (internal/lesson, Progress.Current): the first task neither done nor
 * skipped, the number of its tasks when none is left, and 0 for a lesson of no steps.
 */
export function currentTask(state: Conversation, lesson: number): number {
    const passed = state.tasks[lesson] ?? [];
    const n = tasksOf(state, lesson);
    let i = 0;
    while (i < n && passed.includes(i)) {
        i++;
    }
    return i;
}

/** How many tasks the lesson opened by the call of start_lesson numbered lesson has: its steps, 0 for none or a lesson not shown. */
function tasksOf(state: Conversation, lesson: number): number {
    const widget = state.widgets[lesson]?.widget;
    return widget?.name === 'start_lesson' ? (widget.input.steps?.length ?? 0) : 0;
}

/**
 * The parts of a turn in the order they are drawn: the journal's, but a verdict after the tutor's
 * words that follow it, up to the next card drawn (the owner's decision of 2026-12-08) — the tutor
 * may give the verdict before it says it. A widget or a kit not shown draws nothing, so holds back no
 * verdict. `writing`, the message the model is writing in the turn, is its last words, under the
 * seq 0, so that a verdict stands after it as it will once it is written.
 */
export function arranged(state: Conversation, parts: Part[], writing: string | null = null): Part[] {
    const all: Part[] = writing === null ? parts : [...parts, { kind: 'text', seq: 0, text: writing }];
    const out: Part[] = [];
    let held: Part[] = [];
    for (const part of all) {
        if (part.kind === 'verdict') {
            held.push(part);
        } else if (part.kind === 'text') {
            out.push(part);
        } else if (
            part.kind === 'kit'
                ? state.kits[part.seq] !== undefined
                : state.widgets[part.seq]?.shown && state.widgets[part.seq]?.widget != null
        ) {
            out.push(...held, part);
            held = [];
        }
    }
    return [...out, ...held];
}

/** The verdict kept of the call of give_verdict numbered seq, if it is one. */
export function keptVerdict(state: Conversation, seq: number): Verdict | null {
    const verdict = state.verdicts[seq];
    return verdict?.kept ? verdict : null;
}

/** The runs a verdict rests on, in the order it names them, each once: those of its call with the ids named. */
export function runsOf(state: Conversation, verdict: Verdict): Run[] {
    const runs = Object.values(state.runs).filter((run) => run.call === verdict.call && run.ran !== null);
    return [...new Set(verdict.runs)].flatMap((id) => runs.filter((run) => run.ran?.id === id).slice(0, 1));
}

/** How a run ended, in the words given: the code it exited with, or its limit; null when its result did not say. */
export function exitOf(ran: Ran, say: Text['conversation']): string | null {
    if (ran.killed) {
        return say.killed;
    }
    return ran.code === null ? null : say.exit(ran.code);
}

/** How a lesson no longer open ended: passed by a verdict that it is right, skipped, or closed otherwise. */
export function endOf(state: Conversation, lesson: number): 'passed' | 'skipped' | 'closed' {
    if (state.passed.includes(lesson)) {
        return 'passed';
    }
    return state.skipped.includes(lesson) ? 'skipped' : 'closed';
}

/** The goal of the draft numbered seq, if it is one shown. */
export function goalOf(state: Conversation, seq: number): GoalInput | null {
    const widget = state.widgets[seq]?.widget;
    return state.drafts.includes(seq) && widget?.name === 'draft_goal' ? widget.input : null;
}

/**
 * Whether the tutor of the course writes kits (DECISIONS.md, entry 45): until a goal is confirmed, and of a
 * goal of no kit, or of one of the learner's own. The tutor of a course on a kit of the binary has no tool
 * that does.
 */
export function writesKits(state: Conversation): boolean {
    const kit = goalOf(state, state.confirmed.at(-1) ?? 0)?.kit;
    return kit === undefined || ownFolder(kit) !== null;
}

/** Whether the tutor has the failure, by the journal: that very one, not an earlier one of the same kit. */
export function isGiven(state: Conversation, failure: KitFailure): boolean {
    return state.kitFailures.some((given) => sameFailure(given, failure));
}

/** Whether the two are one failure: of the same files, at the same stage, at the same time. */
export function sameFailure(one: KitFailure, other: KitFailure): boolean {
    return one.kit === other.kit && one.hash === other.hash && one.stage === other.stage && one.at === other.at;
}

/** The lesson of the call of start_lesson numbered seq, if it is one shown. */
export function lessonOf(state: Conversation, seq: number): LessonInput | null {
    const widget = state.widgets[seq]?.widget;
    return state.lessons.includes(seq) && widget?.name === 'start_lesson' ? widget.input : null;
}

/**
 * Where the chat of the lesson's screen begins, as an index of the items (the owner's decision of
 * 2026-12-08): at the tutor's turn that opened the open lesson, whose call of start_lesson is
 * numbered `open`; with none open, or one not shown yet, after the learner's last ask for the next
 * lesson; with neither, at the first item, the whole conversation.
 */
export function fromLesson(state: Conversation, open: number | null): number {
    if (open !== null) {
        const opened = state.items.findIndex(
            (item) => item.kind === 'turn' && item.parts.some((part) => part.kind === 'widget' && part.seq === open),
        );
        if (opened >= 0) {
            return opened;
        }
    }
    const asked = state.asked.at(-1);
    if (asked === undefined) {
        return 0;
    }
    const after = state.items.findIndex((item) => item.seq > asked);
    return after < 0 ? state.items.length : after;
}

/**
 * The tutor's words in the turn that opened the lesson whose call of start_lesson is numbered open,
 * in their order: what the lesson's area shows beside its theory. None for a lesson whose turn the
 * conversation does not hold.
 */
export function openingWords(state: Conversation, open: number): string[] {
    const turn = state.items.find(
        (item) => item.kind === 'turn' && item.parts.some((part) => part.kind === 'widget' && part.seq === open),
    );
    return turn?.kind === 'turn' ? turn.parts.flatMap((part) => (part.kind === 'text' ? [part.text] : [])) : [];
}

/** How many turns of the tutor the conversation holds: what the lesson's screen counts as unread while its chat is out of sight. */
export function turnsOf(state: Conversation): number {
    return state.items.filter((item) => item.kind === 'turn').length;
}

/** The seq of the turn of the tutor after the first n, which turnsOf counts; null if there is none. */
export function turnAfter(state: Conversation, n: number): number | null {
    return state.items.filter((item) => item.kind === 'turn').at(n)?.seq ?? null;
}

/**
 * The course's name that its goal gives (DECISIONS.md, entry 28): the subject of the draft confirmed
 * last or, while none is, of the latest draft; null before the first draft.
 */
export function nameOf(state: Conversation): string | null {
    const seq = state.confirmed.at(-1) ?? state.drafts.at(-1);
    return seq === undefined ? null : (goalOf(state, seq)?.subject ?? null);
}

/**
 * The page of a lesson the call of show_page numbered seq made, if it is one shown: its title, the
 * lesson it is on, by the seq of the call of start_lesson, 0 for one the page cannot tell, and the
 * page that stands for it now, `latest`: the last one shown in its lesson under its title, which
 * took its place (DECISIONS.md, entry 24), or itself.
 */
export function pageOf(state: Conversation, seq: number): { title: string; lesson: number; latest: number } | null {
    const titleOf = (each: number): string | null => {
        const called = state.widgets[each];
        return called?.shown === true && called.widget?.name === 'show_page' ? called.widget.input.title : null;
    };
    const title = titleOf(seq);
    const lesson = state.pages[seq];
    if (title === null || lesson === undefined) {
        return null;
    }
    let latest = seq;
    if (lesson !== 0) {
        for (const [each, on] of Object.entries(state.pages)) {
            if (on === lesson && Number(each) > latest && titleOf(Number(each)) === title) {
                latest = Number(each);
            }
        }
    }
    return { title, lesson, latest };
}

/** The proposal of the finish of the call numbered seq, if it is one shown. */
export function proposalOf(state: Conversation, seq: number): FinishInput | null {
    const widget = state.widgets[seq]?.widget;
    return state.proposals.includes(seq) && widget?.name === 'propose_finish' ? widget.input : null;
}

/**
 * What a proposal of the finish is now (DECISIONS.md, entry 34), as gradus's internal/finish says
 * it may be confirmed: one confirmed, `reached`; the latest shown, made after the latest goal
 * confirmed, `proposed`, which the learner may confirm; any other — replaced by a later one, or made
 * before the latest goal and so about another —, `replaced`.
 */
export function finishMarkOf(state: Conversation, seq: number): 'proposed' | 'reached' | 'replaced' {
    if (state.finishes.some((done) => done.tool === seq)) {
        return 'reached';
    }
    return state.proposals.at(-1) === seq && seq > state.goal ? 'proposed' : 'replaced';
}

/** When the learner confirmed the proposal of the finish numbered seq, or null while it is not. */
export function finishedAt(state: Conversation, seq: number): string | null {
    return state.finishes.find((done) => done.tool === seq)?.at ?? null;
}

/**
 * What a draft of the goal is now: the latest one, not confirmed, a draft the learner may confirm;
 * the one confirmed last, the goal; any other, replaced.
 */
export function markOf(state: Conversation, seq: number): 'draft' | 'confirmed' | 'replaced' {
    if (state.confirmed.at(-1) === seq) {
        return 'confirmed';
    }
    return state.drafts.at(-1) === seq ? 'draft' : 'replaced';
}

/**
 * What the card of a draft of a kit of the call numbered seq is now, as gradus's internal/draft says it
 * may be confirmed (DECISIONS.md, entry 45): one confirmed; the latest of its kit, which waits for the
 * learner; any other, replaced. A card of another kit takes the place of none.
 */
export function kitMarkOf(state: Conversation, seq: number): 'waits' | 'confirmed' | 'replaced' {
    if (state.kitsConfirmed.includes(seq)) {
        return 'confirmed';
    }
    const id = state.kits[seq]?.id;
    const later = Object.entries(state.kits).some(([tool, card]) => card.id === id && Number(tool) > seq);
    return later ? 'replaced' : 'waits';
}

/**
 * What the learner can do about a call that ended so, in the screen's own words (DECISIONS.md,
 * entry 29), those given: the outcomes of internal/tutor/outcome.go. One the screen does not know
 * is said as a call that failed. A call that ran out of its turns or its time once it had written a draft
 * of a kit was long for the kit, not for what the learner wrote: the next one goes on from the draft.
 */
export function advice(outcome: string, drafted: boolean, say: Text['conversation']): string {
    if (drafted && Object.hasOwn(say.drafted, outcome)) {
        return say.drafted[outcome] as string;
    }
    return Object.hasOwn(say.advice, outcome) ? (say.advice[outcome] as string) : say.failed;
}

/** When a window resets, in the words given: the time today, else the day and the time. */
function resets(at: Date, now: Date, say: Text['conversation']): string {
    const time = new Intl.DateTimeFormat(say.locale, { hour: '2-digit', minute: '2-digit' }).format(at);
    if (at.toDateString() === now.toDateString()) {
        return say.resetsToday(time);
    }
    return say.resetsOn(new Intl.DateTimeFormat(say.locale, { day: 'numeric', month: 'short' }).format(at), time);
}

/** One window of the subscription as its tip says it: its name, the share used, and when it resets, null for no time said. */
export type ShareWindow = { name: string; share: string; resets: string | null };

/**
 * The share of the subscription as the pill beside the lesson's tokens draws it: the number, the
 * share of the window nearest its limit; the windows, that one first, the others in the order given;
 * whether the subscription refuses calls now; and what a screen reader says of it.
 */
export type Share = { number: string; windows: ShareWindow[]; exhausted: boolean; label: string };

/**
 * The share of the subscription's windows that is used (DECISIONS.md, entries 27 and 42), in the
 * words given. Null when there is nothing to say: no window, and calls not refused. A window the
 * screen has no name for keeps its own.
 */
export function shareOf(quota: Quota, say: Text['conversation'], now: Date = new Date()): Share | null {
    const percent = new Intl.NumberFormat(say.locale, { style: 'percent', maximumFractionDigits: 0 });
    const exhausted = quota.status === 'rejected';
    const nearest = quota.windows.reduce<QuotaWindow | null>(
        (best, w) => (best === null || w.used > best.used ? w : best),
        null,
    );
    const ordered = nearest === null ? [] : [nearest, ...quota.windows.filter((w) => w !== nearest)];
    const windows = ordered.map((w): ShareWindow => {
        const at = w.resetsAt === undefined ? null : new Date(w.resetsAt);
        return {
            name: Object.hasOwn(say.windows, w.name) ? (say.windows[w.name] as string) : w.name,
            share: percent.format(w.used),
            resets: at === null || Number.isNaN(at.getTime()) ? null : resets(at, now, say),
        };
    });
    const limit = say.exhausted.toLocaleLowerCase(say.locale);
    const first = windows[0];
    if (first === undefined) {
        return exhausted ? { number: say.limit, windows, exhausted, label: say.share(limit) } : null;
    }
    const said = `${first.name.toLocaleLowerCase(say.locale)} — ${first.share}`;
    return { number: first.share, windows, exhausted, label: say.share(exhausted ? `${said}, ${limit}` : said) };
}

/** What the result of a verdict kept begins with, before the folder of its lesson as a string of JSON (internal/lesson). */
const keptOn = 'The verdict is kept on the lesson in the folder ';

/** What the result of a page shown begins with, before the folder of its lesson as a string of JSON (internal/pages). */
const shownIn = 'The page is shown in the lesson in the folder ';

/** The folder of the lesson the result of a verdict kept names, null for a result that names none: an earlier gradus's. */
export function verdictFolder(result: string): string | null {
    return folderAfter(keptOn, result);
}

/**
 * The task the result of a verdict kept is on, by its number from 1, and how many the lesson has
 * (internal/lesson, VerdictTask): null for a verdict on the lesson whole, or a result of an earlier gradus.
 */
export function verdictTask(result: string): { task: number; of: number } | null {
    const named = /^, on its task (\d+) of (\d+):/.exec(afterVerdictFolder(result) ?? '');
    if (named === null) {
        return null;
    }
    const [task, of] = [Number(named[1]), Number(named[2])];
    return task >= 1 && task <= of ? { task, of } : null;
}

/**
 * Whether the result of a verdict kept says that it was checked by a run, its mark, and not by eye
 * (internal/lesson, VerdictMark): null for a result that says neither.
 */
export function verdictExecuted(result: string): boolean | null {
    // An earlier gradus's names no folder.
    const rest = afterVerdictFolder(result) ?? /^The verdict is kept(:.*)$/s.exec(result)?.[1] ?? '';
    const mark = /^(?:, on its task \d+ of \d+)?: the solution is (?:right|wrong), (executed|judged)\./.exec(rest)?.[1];
    return mark === undefined ? null : mark === 'executed';
}

/** The result of a verdict kept after the folder it names, a string of JSON as gradus wrote it; null for one that names none. */
function afterVerdictFolder(result: string): string | null {
    if (verdictFolder(result) === null) {
        return null;
    }
    const rest = result.slice(keptOn.length);
    return rest.slice((/^"(?:[^"\\]|\\.)*"/.exec(rest)?.[0] ?? '').length);
}

/**
 * How the result of a verdict on a task says it closed the lesson (internal/lesson): passed when every
 * task is right, skipped when one was skipped, null while the lesson stays open.
 */
function closedBy(result: string): 'passed' | 'skipped' | null {
    if (result.endsWith('so is every task of the lesson: the lesson is closed.')) {
        return 'passed';
    }
    return result.endsWith('done or skipped, and the lesson is closed.') ? 'skipped' : null;
}

/** The folder of the lesson the result of a page shown names, null for a result that names none. */
export function pageFolder(result: string): string | null {
    return folderAfter(shownIn, result);
}

/** The folder as a string of JSON after the beginning `head` of the result, null for a result that has none. */
function folderAfter(head: string, result: string): string | null {
    if (!result.startsWith(head)) {
        return null;
    }
    const quoted = /^"(?:[^"\\]|\\.)*"/.exec(result.slice(head.length));
    if (quoted === null) {
        return null;
    }
    try {
        const folder: unknown = JSON.parse(quoted[0]);
        return typeof folder === 'string' ? folder : null;
    } catch {
        return null;
    }
}

/**
 * The lesson whose folder is `folder`, by the seq of the call of start_lesson: a lesson shown, or
 * else one called whose result has not come yet. Folders are compared as gradus keeps them, cleaned.
 */
function lessonIn(state: Conversation, folder: string): number | undefined {
    const dirOf = (seq: number): string | null => {
        const widget = state.widgets[seq]?.widget;
        return widget?.name === 'start_lesson' ? cleaned(widget.input.dir) : null;
    };
    const wanted = cleaned(folder);
    const shown = state.lessons.findLast((seq) => dirOf(seq) === wanted);
    if (shown !== undefined) {
        return shown;
    }
    const called = Object.keys(state.widgets)
        .map(Number)
        .filter(
            (seq) =>
                state.widgets[seq]?.shown === false && state.widgets[seq]?.refused !== true && dirOf(seq) === wanted,
        );
    return called.length > 0 ? Math.max(...called) : undefined;
}

/**
 * A folder as gradus keeps a lesson's: with slashes, no `.`, no `..` that a name before it takes
 * back, no empty name. A backslash is a slash: gradus keeps one on Windows as a slash and elsewhere
 * as a letter of the name, and the page does not know where gradus runs, so a folder gradus names
 * and one the tutor gave are both read so before they are compared.
 */
export function cleaned(dir: string): string {
    const names: string[] = [];
    for (const name of dir.split(/[/\\]/)) {
        if (name === '..' && names.length > 0 && names.at(-1) !== '..') {
            names.pop();
        } else if (name !== '' && name !== '.') {
            names.push(name);
        }
    }
    return names.length === 0 ? '.' : names.join('/');
}
