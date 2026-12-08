// The conversation of a course's chat, as the stream of its events gives it (DECISIONS.md, entry
// 29): what is drawn — the learner's messages, the tutor's, and what to do about a call that ended
// without an answer —, the message the model is writing, whether a call is under way, and the last
// share of the learner's subscription. The screen draws it; this file holds no look.
import type { Entry, Quota, StreamEvent } from './api';

/** One thing in the column of the chat, under the seq of the entry it comes from. */
export type Item =
    | { kind: 'learner'; seq: number; text: string }
    | { kind: 'tutor'; seq: number; text: string }
    | { kind: 'outcome'; seq: number; outcome: string; detail: string };

export type Conversation = {
    /** The seq of the last entry taken: an entry given again, as a stream that comes back may, is passed over. */
    last: number;
    items: Item[];
    /**
     * The seq of the call under way, 0 for none, or null while it is not known: before the stream
     * says it, and after a turn of the learner until the call it starts begins, or the stream says
     * that none did.
     */
    call: number | null;
    /** The message the model is writing, so far. */
    writing: { call: number; text: string } | null;
    quota: Quota | null;
};

export const empty: Conversation = { last: 0, items: [], call: null, writing: null, quota: null };

const text = (data: Record<string, unknown>, key: string) => (typeof data[key] === 'string' ? data[key] : '');

/** The conversation once the event has come. */
export function reduce(state: Conversation, event: StreamEvent): Conversation {
    switch (event.kind) {
        case 'entry':
            return event.entry.seq <= state.last ? state : take(state, event.entry);
        case 'call':
            return {
                ...state,
                call: event.call,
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
            return { ...state, call: null, writing: null };
    }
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
            return { ...next, call: null, items: [...state.items, { kind: 'learner', seq, text: text(data, 'text') }] };
        case 'call.started':
            return { ...next, call: seq, writing: null };
        case 'call.message':
            return {
                ...next,
                items: [...state.items, { kind: 'tutor', seq, text: text(data, 'text') }],
                writing: state.writing?.call === data.call ? null : state.writing,
            };
        case 'call.ended': {
            const ended = {
                ...next,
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
