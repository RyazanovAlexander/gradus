// The course's chat, as the interface mockup draws it in draft/mockup/Main.dc.html: the course's
// name in a header over one column of messages — the learner's in bubbles on the right, the tutor's
// as plain text on the left — and the field «Напишите тьютору» under it. The name is the request
// until the tutor drafts a goal (DECISIONS.md, entry 28), and the header cuts it to one line.
//
// What happens in the course comes by its stream (DECISIONS.md, entry 29): the journal, then each
// entry as it is written, the message the model is writing piece by piece, and the share of the
// learner's subscription, which only Claude Code reports. The field is closed while a call runs; a
// call that ended without an answer is followed by a line of what to do about it. The tutor's text
// is drawn as text, its line breaks kept: how its Markdown is drawn is not decided yet (entry 24).
//
// Where gradus departs from the mockup by the owner's decision: «Отправить» is muted while the field
// is empty or closed, as «Начать курс» of the start screen is; the share of the subscription is a
// line over the field, which the mockup has no place for (entry 27). The widgets and the ready
// replies are not drawn yet.
import { type FormEvent, useEffect, useId, useReducer, useRef, useState } from 'react';

import './chat.css';
import {
    type Course,
    CourseNotFound,
    type Entry,
    getCourse,
    ServerError,
    sendMessage,
    TutorBusy,
    type Watch,
    watchCourse,
} from './api';
import { advice, empty, quotaLine, reduce } from './conversation';
import { SendIcon } from './icons';

type State = { kind: 'loading' } | { kind: 'ready'; course: Course } | { kind: 'missing' } | { kind: 'failed' };

/** Reads the course with the id; by default from gradus's server. */
export type Read = (id: string) => Promise<Course>;

/** Sends the learner's message to the course with the id; by default to gradus's server. */
export type Send = (id: string, text: string) => Promise<Entry>;

export function Chat({
    id,
    read = getCourse,
    watch = watchCourse,
    send = sendMessage,
}: {
    id: string;
    read?: Read;
    watch?: Watch;
    send?: Send;
}) {
    const [state, setState] = useState<State>({ kind: 'loading' });
    const [conversation, dispatch] = useReducer(reduce, empty);
    const [lost, setLost] = useState(false);
    const [message, setMessage] = useState('');
    // The seq of the message on its way, 0 until the server has answered: the field stays closed
    // until the stream has given it; then the conversation keeps it closed until the call it
    // started begins, or the stream says that none did.
    const [sending, setSending] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    // A message whose sending failed when the server may have written it all the same: the answer
    // was lost, or was no entry. Should the stream give it, it was sent.
    const [unsure, setUnsure] = useState<{ after: number; text: string } | null>(null);
    // A second press while the message is on its way sends nothing: the state may not have been
    // drawn yet when it comes.
    const busy = useRef(false);
    const field = useId();
    const input = useRef<HTMLInputElement>(null);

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

    const waiting = sending !== null && (sending === 0 || conversation.last < sending);
    const closed = conversation.call !== 0 || waiting || lost;
    const unavailable = closed || message.trim() === '';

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
    const count = conversation.items.length;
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
            setMessage('');
        }
    }, [conversation.items, unsure]);

    const submit = async (event: FormEvent) => {
        event.preventDefault();
        if (unavailable || busy.current) {
            return;
        }
        busy.current = true;
        setSending(0);
        setFailure(null);
        setUnsure(null);
        const after = conversation.last;
        try {
            const entry = await send(id, message);
            setMessage('');
            setSending(entry.seq);
        } catch (error) {
            setSending(null);
            // A refusal of the server wrote nothing; another failure may have come after the write.
            const refused = (error instanceof ServerError && error.status >= 400) || error instanceof CourseNotFound;
            if (!refused) {
                setUnsure({ after, text: message.trim() });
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

    const quota = conversation.quota === null ? null : quotaLine(conversation.quota);
    return (
        <div className="chat">
            <header className="chat-head">
                <h1 className="chat-title">{ready ? state.course.name : ''}</h1>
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
                        case 'tutor':
                            return (
                                <div key={item.seq} className="chat-turn">
                                    <div className="chat-tutor">{item.text}</div>
                                </div>
                            );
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
                {conversation.writing !== null && conversation.writing.text !== '' ? (
                    <div className="chat-turn">
                        <div className="chat-tutor">{conversation.writing.text}</div>
                    </div>
                ) : (
                    conversation.call !== null && conversation.call !== 0 && <p className="chat-note">Тьютор пишет…</p>
                )}
                {lost && (
                    <p role="alert" className="chat-note">
                        Связь с gradus потеряна. Обновите страницу.
                    </p>
                )}
            </main>
            {ready && (
                <div className="chat-compose">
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
