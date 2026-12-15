// The menu of a course's actions, and the dialog that deletes the course (DECISIONS.md, entry 37).
// The button of three dots is the one draft/mockup/CourseList.dc.html draws on its pinned card, shown
// always, on every card of the list, beside the course's name on its page and in the head of its
// chat. Its menu is the board's with one item, the action that deletes the course: the board's
// others — a new tab, the pinning, the settings of a course, the archive — are not built. The
// dialog that asks first is drawn after the dialog of a new course of draft/mockup/Courses.dc.html,
// which no board draws for a deletion: the course's name, that it is erased whole and cannot be
// brought back, and, while the tutor answers, that the answer is interrupted; the button that
// deletes it is filled with the colour the mockup's "The look" gives that action.
import { useEffect, useId, useRef, useState } from 'react';

import './theme.css';
import './course-menu.css';
import { CourseNotFound, deleteCourse } from './api';
import { useText } from './i18n';
import { CloseIcon, MoreIcon } from './icons';
import { WaitingRing } from './Waiting';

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
    const [open, setOpen] = useState(false);
    const [asking, setAsking] = useState(false);
    const button = useRef<HTMLButtonElement>(null);
    const menu = useRef<HTMLDivElement>(null);
    const item = useRef<HTMLButtonElement>(null);
    const menuId = useId();

    // The open menu takes the focus to its item, and closes on a press outside it or on Escape, which
    // gives the focus back to its button.
    useEffect(() => {
        if (!open) {
            return;
        }
        item.current?.focus();
        const away = (event: PointerEvent) => {
            const target = event.target as Node;
            if (!menu.current?.contains(target) && !button.current?.contains(target)) {
                setOpen(false);
            }
        };
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                setOpen(false);
                button.current?.focus();
            }
        };
        document.addEventListener('pointerdown', away);
        document.addEventListener('keydown', onKey);
        return () => {
            document.removeEventListener('pointerdown', away);
            document.removeEventListener('keydown', onKey);
        };
    }, [open]);

    return (
        <div className="course-menu">
            <button
                ref={button}
                type="button"
                className="course-menu-button"
                aria-label={t.deletion.actions(name)}
                aria-haspopup="menu"
                aria-expanded={open}
                aria-controls={open ? menuId : undefined}
                onClick={() => setOpen((was) => !was)}
            >
                <MoreIcon />
            </button>
            {open && (
                <div
                    ref={menu}
                    id={menuId}
                    role="menu"
                    aria-label={t.deletion.actions(name)}
                    className="course-menu-list"
                >
                    <button
                        ref={item}
                        type="button"
                        role="menuitem"
                        className="course-menu-item course-menu-delete"
                        onClick={() => {
                            setOpen(false);
                            setAsking(true);
                        }}
                    >
                        {t.deletion.delete}
                    </button>
                </div>
            )}
            {asking && (
                <DeleteDialog
                    id={id}
                    name={name}
                    answering={answering}
                    remove={remove}
                    deleted={deleted}
                    closed={() => {
                        setAsking(false);
                        button.current?.focus();
                    }}
                />
            )}
        </div>
    );
}

type Deletion = 'asking' | 'deleting' | 'failed';

/**
 * The dialog that asks before the course is deleted: a modal dialog of the browser, over the dimmed
 * page, which the cross, the button that cancels and Escape close with nothing touched. While the
 * deletion runs nothing closes it, and a ring turns in its button (DECISIONS.md, entry 39); one that
 * failed says so and may be asked again.
 */
function DeleteDialog({
    id,
    name,
    answering,
    remove,
    deleted,
    closed,
}: {
    id: string;
    name: string;
    answering: boolean;
    remove: DeleteCourse;
    deleted: () => void;
    closed: () => void;
}) {
    const t = useText();
    const dialog = useRef<HTMLDialogElement>(null);
    const cancel = useRef<HTMLButtonElement>(null);
    const [state, setState] = useState<Deletion>('asking');
    const title = useId();
    const line = useId();
    const deleting = state === 'deleting';

    useEffect(() => {
        const shown = dialog.current;
        if (shown !== null && !shown.open) {
            shown.showModal();
        }
        // The safer action has the focus: Enter does not delete.
        cancel.current?.focus();
    }, []);

    const close = () => dialog.current?.close();
    const confirm = () => {
        setState('deleting');
        remove(id).then(deleted, (error: unknown) => {
            // A course that is not there is deleted already: from another page, say.
            if (error instanceof CourseNotFound) {
                deleted();
                return;
            }
            setState('failed');
        });
    };

    return (
        <dialog
            ref={dialog}
            className="course-dialog"
            aria-labelledby={title}
            aria-describedby={line}
            onCancel={(event) => {
                if (deleting) {
                    event.preventDefault();
                }
            }}
            onClose={closed}
        >
            <div className="course-dialog-head">
                <h2 id={title} className="course-dialog-title">
                    {t.deletion.title}
                </h2>
                <button
                    type="button"
                    className="course-dialog-close"
                    aria-label={t.deletion.close}
                    disabled={deleting}
                    onClick={close}
                >
                    <CloseIcon />
                </button>
            </div>
            <div id={line} className="course-dialog-text">
                <p className="course-dialog-line">{t.deletion.line(name)}</p>
                {answering && <p className="course-dialog-line">{t.deletion.answering}</p>}
            </div>
            {state === 'failed' && (
                <p role="alert" className="course-dialog-failed">
                    {t.deletion.failed}
                </p>
            )}
            <div className="course-dialog-actions">
                <button ref={cancel} type="button" className="course-dialog-cancel" disabled={deleting} onClick={close}>
                    {t.deletion.cancel}
                </button>
                <button type="button" className="course-dialog-delete" disabled={deleting} onClick={confirm}>
                    {deleting ? (
                        <>
                            <span className="course-dialog-delete-word" aria-hidden="true">
                                {t.deletion.delete}
                            </span>
                            <WaitingRing />
                            <span className="visually-hidden">{t.deletion.deleting}</span>
                        </>
                    ) : (
                        t.deletion.delete
                    )}
                </button>
            </div>
            {/* The button loses the focus once it is closed, so the deletion is said here too: a
                status always in the dialog, which a screen reader reads when its words come. */}
            <p role="status" className="visually-hidden">
                {deleting ? t.deletion.deleting : ''}
            </p>
        </dialog>
    );
}
