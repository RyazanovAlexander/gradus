// The start screen, the first screen of gradus (DECISIONS.md, entry 25), as the interface mockup
// draws it in draft/mockup/Start.dc.html: the title, one field for the request — what the learner
// wants to learn and why — and examples of requests, each of which puts its full text into the
// field and the focus there, with the caret at the end, so that what it put is seen, heard and edited
// at once: the focus goes beyond the mockup, which leaves it on the example. It is the frame's
// <main>.
//
// Sending a request creates a course and opens its chat (DECISIONS.md, entry 28), which is not
// built yet: «Начать курс» is shown, takes the focus and does nothing. It is a button marked aria-disabled, drawn muted as the
// unavailable items of the frame are, and the field is in no form, so Enter sends nothing either.
import { useId, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import './start.css';
import { ExampleIcon, SendIcon } from './icons';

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

export function Start() {
    const [request, setRequest] = useState('');
    const field = useId();
    const input = useRef<HTMLInputElement>(null);
    // The value is in the field once React has drawn it; only then can the caret go to its end, even
    // when the value was already there and the caret elsewhere.
    const pick = (text: string) => {
        flushSync(() => setRequest(text));
        input.current?.focus();
        input.current?.setSelectionRange(text.length, text.length);
    };
    return (
        <main className="start">
            <h1 className="start-title">Чему хотите научиться?</h1>
            <div className="start-field">
                <label htmlFor={field} className="visually-hidden">
                    Что и зачем вы хотите изучить
                </label>
                <input
                    ref={input}
                    id={field}
                    type="text"
                    className="start-input"
                    placeholder="Опишите, что и зачем хотите изучить"
                    value={request}
                    onChange={(event) => setRequest(event.target.value)}
                />
                <button type="button" className="start-send" aria-label="Начать курс" aria-disabled="true">
                    <SendIcon />
                </button>
            </div>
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
