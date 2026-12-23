// The menu of a course's actions, and the dialog that deletes the course (DECISIONS.md, entry 37), of the
// look every deletion has (DeleteMenu.tsx): on every card of the list, beside the course's name on its page
// and in the head of its chat. The dialog, which no board draws, says the course's name, that it is erased
// whole and cannot be brought back, and, while the tutor answers, that the answer is interrupted.
import { useRef, useState } from 'react';

import { CourseNotFound, deleteCourse } from './api';
import { DeleteDialog, DeleteMenu } from './DeleteMenu';
import { failureOf } from './failure';
import { useText } from './i18n';

/** Deletes the course with the id; by default on gradus's server. */
export type DeleteCourse = (id: string) => Promise<void>;

/**
 * The button of three dots and its menu, which opens the dialog that deletes the course. `deleted`
 * is called once the course is deleted — or found already gone —, and the screen leaves it or drops
 * its card. `answering` says that the tutor answers now, which the deletion interrupts.
 */
export function CourseMenu({
    id,
    name,
    deleted,
    answering = false,
    remove = deleteCourse,
}: {
    id: string;
    name: string;
    deleted: () => void;
    answering?: boolean;
    remove?: DeleteCourse;
}) {
    const t = useText();
    const [state, setState] = useState<'closed' | 'asking' | 'deleting'>('closed');
    const [failure, setFailure] = useState<string | null>(null);
    const button = useRef<HTMLElement>(null);
    const confirm = () => {
        setState('deleting');
        setFailure(null);
        remove(id).then(deleted, (error: unknown) => {
            // A course that is not there is deleted already: from another page, say.
            if (error instanceof CourseNotFound) {
                deleted();
                return;
            }
            setFailure(failureOf(error, t, { busy: t.deletion.failed, failed: t.deletion.failed }));
            setState('asking');
        });
    };
    return (
        <>
            <DeleteMenu
                label={t.deletion.actions(name)}
                onDelete={(from) => {
                    button.current = from;
                    setFailure(null);
                    setState('asking');
                }}
            />
            {state !== 'closed' && (
                <DeleteDialog
                    title={t.deletion.title}
                    leave={t.deletion.cancel}
                    action={{ label: t.deletion.delete, running: t.deletion.deleting, run: confirm }}
                    busy={state === 'deleting'}
                    failed={failure}
                    closed={() => {
                        setState('closed');
                        button.current?.focus();
                    }}
                >
                    <p className="course-dialog-line">{t.deletion.line(name)}</p>
                    {answering && <p className="course-dialog-line">{t.deletion.answering}</p>}
                </DeleteDialog>
            )}
        </>
    );
}
