// The conversation of a course's chat, as the stream of its events gives it (DECISIONS.md, entry
// 29): what is drawn — the learner's messages, the tutor's turns, and what to do about a call that
// ended without an answer —, the widgets the tutor showed with the learner's answers to them, the
// ready replies, the drafts of the goal and which are confirmed, the lessons the tutor opened and the
// learner's asks for one (entry 32), the message the model is writing, whether a call is under way,
// and the last share of the learner's subscription. The screen draws it; this file holds no look.
import type { Entry, Quota, StreamEvent } from './api';
import { type Answer, answerOf, type GoalInput, type LessonInput, type Widget, widgetOf } from './widget';

/**
 * A part of a tutor's turn, in the order of the journal: a message, or a card, under the seq of the
 * call of its tool. A card is drawn once its widget is shown.
 */
export type Part = { kind: 'text'; seq: number; text: string } | { kind: 'widget'; seq: number };

/**
 * One thing in the column of the chat, under the seq of the entry it begins with. A turn is all that
 * one call of the model said and showed: its messages and cards, as many of each as it made.
 */
export type Item =
    | { kind: 'learner'; seq: number; text: string }
    | { kind: 'turn'; call: number; seq: number; parts: Part[] }
    | { kind: 'outcome'; seq: number; outcome: string; detail: string };

/**
 * A call of a tool: its widget, null for one gradus does not draw; whether it is shown, which its
 * result says; and the learner's last answer to it, with the seq of its entry, 0 for none.
 */
export type Shown = { widget: Widget | null; shown: boolean; answer: Answer | null; answered: number };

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
    /** The lessons shown, by the seq of the call of start_lesson, in order. */
    lessons: number[];
    /** The learner's asks for the next lesson, «Продолжить урок», by the seq of their entries. */
    asked: number[];
    /** Whether the learner's last ask for a lesson waits for its call to end. */
    preparing: boolean;
    /**
     * The seq of the call under way, 0 for none, or null while it is not known: before the stream
     * says it, and after a turn of the learner until the call it starts begins, or the stream says
     * that none did.
     */
    call: number | null;
    /** The message the model is writing, so far. */
    writing: { call: number; text: string } | null;
    quota: Quota | null;
    /** Whether the stream has given the entries the journal held when the page came, and said what runs. */
    live: boolean;
    /** How many calls of the model ended after that: each may have changed the route. */
    settled: number;
};

export const empty: Conversation = {
    last: 0,
    items: [],
    widgets: {},
    replies: null,
    drafts: [],
    confirmed: [],
    lessons: [],
    asked: [],
    preparing: false,
    call: null,
    writing: null,
    quota: null,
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
                // None runs: an ask for a lesson waits for no call.
                preparing: event.call === 0 ? false : state.preparing,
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
        case 'lost':
            // What runs is not known until the stream comes back and says it.
            return { ...state, call: null };
        case 'closed':
            return { ...state, call: null, writing: null, preparing: false };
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
        case 'call.started':
            return { ...next, call: seq, writing: null, replies: null };
        case 'call.message': {
            const call = number(data, 'call');
            return {
                ...next,
                items: said(state.items, call, { kind: 'text', seq, text: text(data, 'text') }),
                writing: state.writing?.call === call ? null : state.writing,
            };
        }
        case 'call.tool': {
            const widget = widgetOf(data.name, data.input);
            const widgets = { ...state.widgets, [seq]: { widget, shown: false, answer: null, answered: 0 } };
            // The ready replies are no card: they stand over the field.
            if (widget === null || widget.name === 'offer_replies') {
                return { ...next, widgets };
            }
            return { ...next, widgets, items: said(state.items, number(data, 'call'), { kind: 'widget', seq }) };
        }
        case 'call.result':
            return shown(next, number(data, 'tool'), number(data, 'call'), data.failed === false);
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
        case 'goal.confirmed': {
            // A call of the model follows, which builds the route (DECISIONS.md, entry 32).
            const tool = number(data, 'tool');
            const confirmed = state.drafts.includes(tool) ? [...state.confirmed, tool] : state.confirmed;
            return { ...next, call: null, replies: null, confirmed };
        }
        case 'call.ended': {
            const ended = {
                ...next,
                preparing: false,
                settled: state.live ? state.settled + 1 : state.settled,
                call: state.call === data.call ? 0 : state.call,
                writing: state.writing?.call === data.call ? null : state.writing,
            };
            const outcome = text(data, 'outcome');
            if (outcome === 'answered') {
                return ended;
            }
            return {
                ...ended,
                items: [...state.items, { kind: 'outcome', seq, outcome, detail: text(data, 'detail') }],
            };
        }
    }
    // A type this screen does not draw, as a later one: taken, and not drawn.
    return next;
}

/** The conversation once the result of the call of a tool numbered tool, in the call, has come. */
function shown(state: Conversation, tool: number, call: number, ok: boolean): Conversation {
    const called = state.widgets[tool];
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
            return { ...next, lessons: [...state.lessons, tool] };
    }
    return next;
}

/** The goal of the draft numbered seq, if it is one shown. */
export function goalOf(state: Conversation, seq: number): GoalInput | null {
    const widget = state.widgets[seq]?.widget;
    return state.drafts.includes(seq) && widget?.name === 'draft_goal' ? widget.input : null;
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
 * The course's name that its goal gives (DECISIONS.md, entry 28): the subject of the draft confirmed
 * last or, while none is, of the latest draft; null before the first draft.
 */
export function nameOf(state: Conversation): string | null {
    const seq = state.confirmed.at(-1) ?? state.drafts.at(-1);
    return seq === undefined ? null : (goalOf(state, seq)?.subject ?? null);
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
 * What the learner can do about a call that ended so, in the screen's own words (DECISIONS.md,
 * entry 29): the outcomes of internal/tutor/outcome.go. One the screen does not know is said as a
 * call that failed.
 */
export function advice(outcome: string): string {
    switch (outcome) {
        case 'not-found':
            return 'Программа провайдера не установлена. Установите её, войдите в неё и напишите тьютору снова.';
        case 'not-signed-in':
            return 'Вы не вошли в программу провайдера. Запустите её, войдите её собственным способом и напишите тьютору снова.';
        case 'too-old':
            return 'Программа провайдера устарела. Обновите её и напишите тьютору снова.';
        case 'locked':
            return 'Вызов остановлен: программа провайдера показала модели больше, чем инструменты gradus. Проверьте её плагины и настройки машины или обновите gradus.';
        case 'turns':
            return 'Тьютору не хватило ходов. Напишите снова, короче.';
        case 'timeout':
            return 'Тьютор не успел ответить за отведённое время. Напишите снова, короче.';
        case 'unauthorized':
            return 'Провайдер не принял ключ. Задайте ключ в GRADUS_API_KEY или проверьте заданный и перезапустите gradus.';
        case 'rate-limited':
            return 'Провайдер ограничивает частоту вызовов. Подождите или проверьте квоту аккаунта и напишите тьютору снова.';
        case 'unreachable':
            return 'Сервер провайдера недоступен. Запустите его или проверьте -base-url и напишите тьютору снова.';
        case 'stopped':
            return 'gradus остановился, пока тьютор отвечал. Запустите gradus и напишите тьютору снова.';
    }
    return 'Вызов не удался. Напишите тьютору снова; если не выйдет, причина — ниже.';
}

/** The names of the windows of a subscription that the screen says in words; another keeps its own. */
const windowNames: Record<string, string> = {
    five_hour: '5 часов',
    seven_day: 'неделя',
};

const time = new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit' });
const day = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short' });

/** When a window resets: the time today, else the day and the time. */
function resets(at: Date, now: Date): string {
    const today = at.toDateString() === now.toDateString();
    return today ? `сброс в ${time.format(at)}` : `сброс ${day.format(at)} в ${time.format(at)}`;
}

/**
 * The line of the share of the subscription's windows that is used (DECISIONS.md, entry 27): each
 * window with its share and when it resets, and whether the subscription refuses calls now. Null
 * when there is nothing to say.
 */
export function quotaLine(quota: Quota, now: Date = new Date()): string | null {
    const windows = quota.windows.map((w) => {
        const name = windowNames[w.name] ?? w.name;
        const share = `${name} — ${Math.round(w.used * 100)} %`;
        const at = w.resetsAt === undefined ? null : new Date(w.resetsAt);
        return at === null || Number.isNaN(at.getTime()) ? share : `${share}, ${resets(at, now)}`;
    });
    if (quota.status === 'rejected') {
        windows.push('лимит исчерпан');
    }
    return windows.length === 0 ? null : `Подписка: ${windows.join('; ')}`;
}
