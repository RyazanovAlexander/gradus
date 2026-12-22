// The start screen, the first screen of gradus (DECISIONS.md, entry 25), as the interface mockup
// draws it in draft/mockup/Start.dc.html: the title, one field for the request — what the learner
// wants to learn and why — and examples of requests, each of which puts its full text into the
// field and the focus there, with the caret at the end, so that what it put is seen, heard and edited
// at once: the focus goes beyond the mockup, which leaves it on the example. It is the frame's
// <main>.
//
// A request may come in the address, `/?request=` and its text, from a page of gradus's own origin, as
// the browser's referrer names it: from an example of a course on a kit's page (DECISIONS.md, entry 41,
// "Decided in the task of the examples of courses"), or the beginning of one from the action that
// creates a kit on the page of the kits (entry 45); one that another site's link brings is not taken. The field opens with it, the focus there and the caret at its end, as an example of this
// screen puts its own, and the address is replaced by the screen's own, so that a reload opens the
// field empty and the browser's back returns to the kit, or to the kits. Nothing is sent: the learner edits the
// request and starts the course.
//
// Sending the request, by the button that starts the course or by Enter — Shift+Enter breaks its
// line, and the field grows with it (GrowingField) —, creates a course and opens
// its chat (DECISIONS.md, entry 28). While the field is empty, or the request is on its way, that
// button is marked aria-disabled and drawn muted, by the owner's decision; with a request it is
// amber, as in the mockup. A request that fails says so under the field, where the mockup has
// nothing; the page brought back from the chat by the browser's Back can send again.
import { type FormEvent, useEffect, useId, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import './theme.css';
import './start.css';
import { createCourse, ServerError } from './api';
import { GrowingField } from './GrowingField';
import { useText } from './i18n';
import { ExampleIcon, SendIcon } from './icons';
import { cameFromKit, chatPath, type Open, openPage, requestAsked } from './paths';

// The examples are the mockup's, pick1–pick3 of its script, in the language of the interface
// (text/): what a button says, and the request it puts into the field. They show what a request
// is, a subject and a goal; they are no part of a course.
export function Start({
    open = openPage,
    cameFrom = typeof document === 'undefined' ? '' : document.referrer,
}: {
    open?: Open;
    /** The page the learner came from: by default the browser's referrer. */
    cameFrom?: string;
}) {
    const t = useText();
    const examples = t.start.examples;
    // The request the address brought from a page of the kits, read once, as the page opened.
    const [asked] = useState(() =>
        typeof window === 'undefined' || !cameFromKit(cameFrom, window.location.origin)
            ? null
            : requestAsked(window.location.search),
    );
    const [request, setRequest] = useState(asked ?? '');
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
    useEffect(() => {
        if (asked === null) {
            return;
        }
        input.current?.focus();
        input.current?.setSelectionRange(asked.length, asked.length);
        window.history.replaceState(window.history.state, '', window.location.pathname);
    }, [asked]);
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
            setFailure(error instanceof ServerError && error.status === 413 ? t.start.tooLong : t.start.failed);
        }
    };
    return (
        <main className="start">
            <h1 className="start-title">{t.start.title}</h1>
            <form className="start-field" onSubmit={send}>
                <label htmlFor={field} className="visually-hidden">
                    {t.start.fieldLabel}
                </label>
                <GrowingField
                    ref={input}
                    id={field}
                    className="start-input"
                    placeholder={t.start.placeholder}
                    value={request}
                    onChange={(event) => setRequest(event.target.value)}
                />
                <button type="submit" className="start-send" aria-label={t.start.send} aria-disabled={unavailable}>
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
