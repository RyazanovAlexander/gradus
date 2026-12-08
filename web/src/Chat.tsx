// The course's chat, as the interface mockup draws it in draft/mockup/Main.dc.html: the course's
// name in a header over one column of messages. For now the column is empty: the conversation
// with the tutor comes with the model. The name is the request until the tutor drafts a goal
// (DECISIONS.md, entry 28), and the header cuts it to one line.
import { useEffect, useState } from 'react';

import './chat.css';
import { type Course, CourseNotFound, getCourse } from './api';

type State = { kind: 'loading' } | { kind: 'ready'; course: Course } | { kind: 'missing' } | { kind: 'failed' };

/** Reads the course with the id; by default from gradus's server. */
export type Read = (id: string) => Promise<Course>;

export function Chat({ id, read = getCourse }: { id: string; read?: Read }) {
    const [state, setState] = useState<State>({ kind: 'loading' });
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
    return (
        <div className="chat">
            <header className="chat-head">
                <h1 className="chat-title">{state.kind === 'ready' ? state.course.name : ''}</h1>
            </header>
            <main className="chat-messages">
                {state.kind === 'missing' && <p className="chat-note">Курс не найден.</p>}
                {state.kind === 'failed' && (
                    <p role="alert" className="chat-note">
                        Не удалось открыть курс. Обновите страницу.
                    </p>
                )}
            </main>
        </div>
    );
}
