// The course's chat, as the interface mockup draws it in draft/mockup/Main.dc.html: the course's
// name in a header over one column of messages — the learner's in bubbles on the right, the tutor's
// turns on the left —, the ready replies and the field «Напишите тьютору» under it. The name is the
// request until the tutor drafts a goal, then the goal's subject (DECISIONS.md, entry 28), and the
// header cuts it to one line.
//
// What happens in the course comes by its stream (DECISIONS.md, entry 29): the journal, then each
// entry as it is written, the message the model is writing piece by piece, and the share of the
// learner's subscription, which only Claude Code reports. A turn of the tutor is all that one call
// of the model said and showed, its messages and the cards of its widgets in the order of the
// journal (Widgets.tsx). The field, the cards' sending and the ready replies are closed while a call
// runs; a call that ended without an answer is followed by a line of what to do about it. The
// tutor's text is drawn as text, its line breaks kept: how its Markdown is drawn is not decided yet
// (entry 24).
//
// Where gradus departs from the mockup by the owner's decision: «Отправить» is muted while the field
// is empty or closed, as «Начать курс» of the start screen is; the share of the subscription is a
// line over the field, which the mockup has no place for (entry 27). Once the course has a route, a
// link «Маршрут» in the header leads to the course's page, which the chat opens by itself when the
// call that built the first route ends (entry 32).
import { type FormEvent, useEffect, useId, useReducer, useRef, useState } from 'react';

import './chat.css';
import {
    answerWidget,
    type Course,
    CourseNotFound,
    confirmGoal,
    type Entry,
    getCourse,
    getRoute,
    type Route,
    ServerError,
    sendMessage,
    TutorBusy,
    type Watch,
    watchCourse,
} from './api';
import { advice, type Conversation, empty, goalOf, type Item, markOf, nameOf, quotaLine, reduce } from './conversation';
import { SendIcon } from './icons';
import { coursePath, type Open, openPage } from './paths';
import { AnswerCard, GoalCard } from './Widgets';
import { type Answer, isAnswered } from './widget';

type State = { kind: 'loading' } | { kind: 'ready'; course: Course } | { kind: 'missing' } | { kind: 'failed' };

/** Reads the course with the id; by default from gradus's server. */
export type Read = (id: string) => Promise<Course>;

/** Sends the learner's message to the course with the id; by default to gradus's server. */
export type Send = (id: string, text: string) => Promise<Entry>;

/** Sends the learner's answer to the widget numbered tool of the course with the id. */
export type AnswerWidget = (id: string, tool: number, answer: Answer) => Promise<Entry>;

/** Confirms the draft of the goal numbered tool of the course with the id. */
export type Confirm = (id: string, tool: number) => Promise<Entry>;

/** Reads the route of the course with the id; by default from gradus's server. */
export type ReadRoute = (id: string) => Promise<Route>;

/** What «Изменить» of «Цель курса» opens the field with. */
export const AMEND = 'Изменить в цели: ';

/** A text with nothing to send: blank, or only what «Изменить» opened the field with. */
const blank = (text: string) => text.trim() === '' || text.trim() === AMEND.trim();

export function Chat({
    id,
    read = getCourse,
    watch = watchCourse,
    send = sendMessage,
    answer = answerWidget,
    confirm = confirmGoal,
    readRoute = getRoute,
    open = openPage,
}: {
    id: string;
    read?: Read;
    watch?: Watch;
    send?: Send;
    answer?: AnswerWidget;
    confirm?: Confirm;
    readRoute?: ReadRoute;
    open?: Open;
}) {
    const [state, setState] = useState<State>({ kind: 'loading' });
    const [conversation, dispatch] = useReducer(reduce, empty);
    const [lost, setLost] = useState(false);
    const [message, setMessage] = useState('');
    // The seq of the learner's turn on its way — a message or an answer to a widget —, 0 until the
    // server has answered: the field stays closed until the stream has given it; then the
    // conversation keeps it closed until the call it started begins, or the stream says that none
    // did.
    const [sending, setSending] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    // A message whose sending failed when the server may have written it all the same: the answer
    // was lost, or was no entry. Should the stream give it, it was sent; if it came from the field,
    // the field is emptied then.
    const [unsure, setUnsure] = useState<{ after: number; text: string; field: boolean } | null>(null);
    // A second press while the message is on its way sends nothing: the state may not have been
    // drawn yet when it comes.
    const busy = useRef(false);
    const field = useId();
    const input = useRef<HTMLInputElement>(null);
    // How many times «Изменить» of the goal was pressed: each moves the cursor to the end of the field.
    const [amended, setAmended] = useState(0);

    useEffect(() => {
        let current = true;
        setState({ kind: 'loading' });
        read(id).then(
            (course) => current && setState({ kind: 'ready', course }),
            (error: unknown) => current && setState({ kind: error instanceof CourseNotFound ? 'missing' : 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [id, read]);

    const ready = state.kind === 'ready';
    useEffect(() => {
        if (!ready) {
            return;
        }
        return watch(id, (event) => {
            if (event.kind === 'closed') {
                setLost(true);
            }
            dispatch(event);
        });
    }, [id, ready, watch]);

    // Whether the course had a route when the chat was opened: null until it is known, or if it
    // cannot be read. A chat with one leads to the course's page; a chat not known to have one opens
    // the page by itself once a call of the model ends with a route (DECISIONS.md, entry 32), as the
    // call that «Подтвердить и построить маршрут» starts builds it.
    const [routed, setRouted] = useState<boolean | null>(null);
    useEffect(() => {
        let current = true;
        readRoute(id).then(
            (route) => current && setRouted(route.nodes.length > 0),
            () => {},
        );
        return () => {
            current = false;
        };
    }, [id, readRoute]);
    const settled = conversation.settled;
    useEffect(() => {
        if (settled === 0 || routed === true) {
            return;
        }
        let current = true;
        readRoute(id).then(
            (route) => current && route.nodes.length > 0 && open(coursePath(id)),
            () => {},
        );
        return () => {
            current = false;
        };
    }, [id, readRoute, open, routed, settled]);

    const waiting = sending !== null && (sending === 0 || conversation.last < sending);
    const closed = conversation.call !== 0 || waiting || lost;
    const unavailable = closed || blank(message);

    // The newest message is brought into sight, the field over it, and the one being written is
    // followed as it grows: while the learner is at the end of the conversation, not once they
    // have scrolled back to read.
    const following = useRef(true);
    useEffect(() => {
        const track = () => {
            following.current = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 48;
        };
        window.addEventListener('scroll', track, { passive: true });
        return () => window.removeEventListener('scroll', track);
    }, []);
    const count = conversation.last;
    const growing = conversation.writing?.text.length ?? -1;
    useEffect(() => {
        if ((count > 0 || growing >= 0) && following.current) {
            window.scrollTo({ top: document.documentElement.scrollHeight });
        }
    }, [count, growing]);

    useEffect(() => {
        if (
            unsure !== null &&
            conversation.items.some(
                (item) => item.kind === 'learner' && item.seq > unsure.after && item.text === unsure.text,
            )
        ) {
            setUnsure(null);
            setFailure(null);
            if (unsure.field) {
                setMessage('');
            }
        }
    }, [conversation.items, unsure]);

    useEffect(() => {
        if (amended === 0 || input.current === null) {
            return;
        }
        const end = input.current.value.length;
        input.current.focus();
        input.current.setSelectionRange(end, end);
    }, [amended]);

    /** Sends the text as the learner's message: the field's, or a ready reply's. */
    const post = async (text: string, fromField: boolean) => {
        if (closed || blank(text) || busy.current) {
            return;
        }
        busy.current = true;
        setSending(0);
        setFailure(null);
        setUnsure(null);
        const after = conversation.last;
        try {
            const entry = await send(id, text);
            if (fromField) {
                setMessage('');
            }
            setSending(entry.seq);
        } catch (error) {
            setSending(null);
            // A refusal of the server wrote nothing; another failure may have come after the write.
            const refused = (error instanceof ServerError && error.status >= 400) || error instanceof CourseNotFound;
            if (!refused) {
                setUnsure({ after, text: text.trim(), field: fromField });
            }
            setFailure(
                error instanceof TutorBusy
                    ? 'Тьютор ещё отвечает: напишите, когда он закончит.'
                    : error instanceof ServerError && error.status === 413
                      ? 'Сообщение слишком длинное: сократите его.'
                      : 'Не удалось отправить сообщение. Попробуйте ещё раз.',
            );
        } finally {
            busy.current = false;
        }
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        void post(message, true);
    };

    /**
     * Writes an entry of the learner's that calls the tutor — an answer, a confirmation of the goal —:
     * the field waits for it to be written, and then for the call it starts.
     */
    const calling = async (write: () => Promise<Entry>) => {
        setSending(0);
        setFailure(null);
        setUnsure(null);
        try {
            const entry = await write();
            setSending(entry.seq);
            return entry;
        } catch (error) {
            setSending(null);
            throw error;
        }
    };
    /** Sends the answer to the widget numbered tool: a turn of the learner, which calls the tutor. */
    const answerTo = (tool: number) => (given: Answer) => calling(() => answer(id, tool, given));

    const amend = () => {
        if (closed) {
            return;
        }
        setMessage((text) => (text.startsWith(AMEND) ? text : AMEND + text));
        setAmended((n) => n + 1);
    };

    const quota = conversation.quota === null ? null : quotaLine(conversation.quota);
    const replies = conversation.replies?.texts ?? [];
    const writing = conversation.writing !== null && conversation.writing.text !== '' ? conversation.writing : null;
    const last = conversation.items.at(-1);
    // The message being written goes into the turn of its call, or begins it.
    const writingAlone = writing !== null && !(last?.kind === 'turn' && last.call === writing.call);
    const title = ready ? (nameOf(conversation) ?? state.course.name) : '';

    const turn = (item: Extract<Item, { kind: 'turn' }>) => {
        const parts = item.parts.flatMap((part) => {
            if (part.kind === 'text') {
                return [
                    <div key={part.seq} className="chat-tutor">
                        {part.text}
                    </div>,
                ];
            }
            const card = drawCard(conversation, part.seq, {
                last: conversation.last,
                closed,
                answer: answerTo(part.seq),
                confirm: () => calling(() => confirm(id, part.seq)),
                amend,
            });
            return card === null ? [] : [card];
        });
        if (writing !== null && writing.call === item.call && item === last) {
            parts.push(
                <div key="writing" className="chat-tutor">
                    {writing.text}
                </div>,
            );
        }
        // A turn whose widgets were not shown draws nothing, not even its place in the column.
        return parts.length === 0 ? null : (
            <div key={item.seq} className="chat-turn">
                {parts}
            </div>
        );
    };

    return (
        <div className="chat">
            <header className={routed ? 'chat-head chat-head-routed' : 'chat-head'}>
                <h1 className="chat-title">{title}</h1>
                {routed && (
                    <a className="chat-route" href={coursePath(id)}>
                        Маршрут
                    </a>
                )}
            </header>
            <main className="chat-messages">
                {state.kind === 'missing' && <p className="chat-note">Курс не найден.</p>}
                {state.kind === 'failed' && (
                    <p role="alert" className="chat-note">
                        Не удалось открыть курс. Обновите страницу.
                    </p>
                )}
                {conversation.items.map((item) => {
                    switch (item.kind) {
                        case 'learner':
                            return (
                                <div key={item.seq} className="chat-learner">
                                    {item.text}
                                </div>
                            );
                        case 'turn':
                            return turn(item);
                        case 'outcome':
                            return (
                                <div key={item.seq} className="chat-outcome">
                                    <p className="chat-advice">{advice(item.outcome)}</p>
                                    {item.detail !== '' && <p className="chat-detail">{item.detail}</p>}
                                </div>
                            );
                    }
                    return null;
                })}
                {writing !== null && writingAlone ? (
                    <div className="chat-turn">
                        <div className="chat-tutor">{writing.text}</div>
                    </div>
                ) : (
                    writing === null &&
                    conversation.call !== null &&
                    conversation.call !== 0 && <p className="chat-note">Тьютор пишет…</p>
                )}
                {lost && (
                    <p role="alert" className="chat-note">
                        Связь с gradus потеряна. Обновите страницу.
                    </p>
                )}
            </main>
            {ready && (
                <div className="chat-compose">
                    {replies.length > 0 && (
                        <div className="chat-replies">
                            {replies.map((reply) => (
                                <button
                                    key={reply}
                                    type="button"
                                    className="chat-reply"
                                    aria-disabled={closed}
                                    onClick={() => void post(reply, false)}
                                >
                                    {reply}
                                </button>
                            ))}
                        </div>
                    )}
                    {quota !== null && <p className="chat-quota">{quota}</p>}
                    <form className="chat-field" onSubmit={submit}>
                        <label htmlFor={field} className="visually-hidden">
                            Сообщение тьютору
                        </label>
                        <input
                            ref={input}
                            id={field}
                            type="text"
                            className="chat-input"
                            placeholder="Напишите тьютору"
                            value={message}
                            readOnly={closed}
                            aria-disabled={closed}
                            onChange={(event) => setMessage(event.target.value)}
                        />
                        <button type="submit" className="chat-send" aria-label="Отправить" aria-disabled={unavailable}>
                            <SendIcon />
                        </button>
                    </form>
                    {failure !== null && (
                        <p role="alert" className="chat-error">
                            {failure}
                        </p>
                    )}
                </div>
            )}
        </div>
    );
}

/** The card of the call of a tool numbered seq, or null while it is not shown or is no card. */
function drawCard(
    conversation: Conversation,
    seq: number,
    on: {
        last: number;
        closed: boolean;
        answer: (answer: Answer) => Promise<Entry>;
        confirm: () => Promise<Entry>;
        amend: () => void;
    },
) {
    const shown = conversation.widgets[seq];
    if (shown === undefined || !shown.shown || shown.widget === null) {
        return null;
    }
    if (isAnswered(shown.widget)) {
        return <AnswerCard key={seq} shown={shown} last={on.last} closed={on.closed} send={on.answer} />;
    }
    const goal = goalOf(conversation, seq);
    if (goal === null) {
        return null;
    }
    return (
        <GoalCard
            key={seq}
            goal={goal}
            mark={markOf(conversation, seq)}
            last={on.last}
            closed={on.closed}
            confirm={on.confirm}
            amend={on.amend}
        />
    );
}
