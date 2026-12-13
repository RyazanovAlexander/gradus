// The start screen, the first screen of gradus (DECISIONS.md, entry 25), as the interface mockup
// draws it in draft/mockup/Start.dc.html: the title, one field for the request — what the learner
// wants to learn and why — and examples of requests, each of which puts its full text into the
// field and the focus there, with the caret at the end, so that what it put is seen, heard and edited
// at once: the focus goes beyond the mockup, which leaves it on the example. It is the frame's
// <main>.
//
// Sending the request, by the button that starts the course or by Enter — Shift+Enter breaks its
// line, and the field grows with it (GrowingField) —, creates a course and opens
// its chat (DECISIONS.md, entry 28). While the field is empty, or the request is on its way, that
// button is marked aria-disabled and drawn muted, by the owner's decision; with a request it is
// amber, as in the mockup. A request that fails says so under the field, where the mockup has
// nothing; the page brought back from the chat by the browser's Back can send again.
import { type FormEvent, useEffect, useId, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import './start.css';
import { createCourse, ServerError } from './api';
import { GrowingField } from './GrowingField';
import { ExampleIcon, SendIcon } from './icons';
import { chatPath, type Open, openPage } from './paths';

/**
 * The examples of the mockup, pick1–pick3 of its script: what a button says, and the request it
 * puts into the field. They show what a request is, a subject and a goal; they are no part of a
 * course.
 */
export const examples = [
    {
        label: 'Конкурентность в Go для собеседования на Staff',
        request:
            'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Это нужно для собеседования на позицию Staff Golang.',
    },
    {
        label: 'Go с нуля: написать свой HTTP-сервис',
        request: 'Хочу выучить Go с нуля и написать свой HTTP-сервис.',
    },
    {
        label: 'Профилирование и ускорение кода на Go',
        request: 'Научи меня профилировать и ускорять код на Go.',
    },
] as const;

export function Start({ open = openPage }: { open?: Open }) {
    const [request, setRequest] = useState('');
    const [sending, setSending] = useState(false);
    // What went wrong with the last request, or null.
    const [failure, setFailure] = useState<string | null>(null);
    // A second press while the first request is on its way sends nothing: the state may not have
    // been drawn yet when it comes.
    const busy = useRef(false);
    const field = useId();
    const input = useRef<HTMLTextAreaElement>(null);
    const unavailable = request.trim() === '' || sending;
    // The page the browser brings back by its Back from the chat is the one that sent the request,
    // kept whole in its cache: it can send again.
    useEffect(() => {
        const restore = (event: PageTransitionEvent) => {
            if (event.persisted) {
                busy.current = false;
                setSending(false);
            }
        };
        window.addEventListener('pageshow', restore);
        return () => window.removeEventListener('pageshow', restore);
    }, []);
    // The value is in the field once React has drawn it; only then can the caret go to its end, even
    // when the value was already there and the caret elsewhere.
    const pick = (text: string) => {
        flushSync(() => setRequest(text));
        input.current?.focus();
        input.current?.setSelectionRange(text.length, text.length);
    };
    const send = async (event: FormEvent) => {
        event.preventDefault();
        if (unavailable || busy.current) {
            return;
        }
        busy.current = true;
        setSending(true);
        setFailure(null);
        try {
            const course = await createCourse(request);
            // A course just created has no route yet: it opens its chat (DECISIONS.md, entry 32).
            open(chatPath(course.id));
        } catch (error) {
            busy.current = false;
            setSending(false);
            setFailure(
                error instanceof ServerError && error.status === 413
                    ? 'Запрос слишком длинный: сократите его.'
                    : 'Не удалось создать курс. Попробуйте ещё раз.',
            );
        }
    };
    return (
        <main className="start">
            <h1 className="start-title">Чему хотите научиться?</h1>
            <form className="start-field" onSubmit={send}>
                <label htmlFor={field} className="visually-hidden">
                    Что и зачем вы хотите изучить
                </label>
                <GrowingField
                    ref={input}
                    id={field}
                    className="start-input"
                    placeholder="Опишите, что и зачем хотите изучить"
                    value={request}
                    onChange={(event) => setRequest(event.target.value)}
                />
                <button type="submit" className="start-send" aria-label="Начать курс" aria-disabled={unavailable}>
                    <SendIcon />
                </button>
            </form>
            {failure !== null && (
                <p role="alert" className="start-error">
                    {failure}
                </p>
            )}
            <div className="start-examples">
                {examples.map((example) => (
                    <button
                        key={example.label}
                        type="button"
                        className="start-example"
                        onClick={() => pick(example.request)}
                    >
                        <ExampleIcon />
                        <span>{example.label}</span>
                    </button>
                ))}
            </div>
        </main>
    );
}
