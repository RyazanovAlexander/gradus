// The menu of what the learner may delete, a course (CourseMenu.tsx) or a kit of their own
// (KitDeletion.tsx), and the dialog that asks first (DECISIONS.md, entries 37 and 45). The button of three
// dots is the one draft/mockup/CourseList.dc.html draws on its pinned card, shown always. Its menu is the
// board's with one item, the action that deletes: the board's others — a new tab, the pinning, the settings
// of a course, the archive — are not built. The dialog is drawn after that of a new course of
// draft/mockup/Courses.dc.html; the button that deletes is filled with the colour the mockup's "The look"
// gives that action. Whose they are gives the words, and does the deletion.
import { type ReactNode, useEffect, useId, useLayoutEffect, useRef, useState } from 'react';

import './theme.css';
import './course-menu.css';
import { useText } from './i18n';
import { CloseIcon, MoreIcon } from './icons';
import { WaitingRing } from './Waiting';

/**
 * The button of three dots, named by the label, and its menu, whose one item asks to delete: `onDelete` is
 * given the button, where the focus returns once the dialog is closed. `muted`, the item does nothing.
 */
export function DeleteMenu({
    label,
    muted = false,
    onDelete,
}: {
    label: string;
    muted?: boolean;
    onDelete: (button: HTMLElement | null) => void;
}) {
    const t = useText();
    const [open, setOpen] = useState(false);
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
                aria-label={label}
                aria-haspopup="menu"
                aria-expanded={open}
                aria-controls={open ? menuId : undefined}
                onClick={() => setOpen((was) => !was)}
            >
                <MoreIcon />
            </button>
            {open && (
                <div ref={menu} id={menuId} role="menu" aria-label={label} className="course-menu-list">
                    <button
                        ref={item}
                        type="button"
                        role="menuitem"
                        className="course-menu-item course-menu-delete"
                        aria-disabled={muted || undefined}
                        onClick={() => {
                            if (!muted) {
                                setOpen(false);
                                onDelete(button.current);
                            }
                        }}
                    >
                        {t.deletion.delete}
                    </button>
                </div>
            )}
        </div>
    );
}

/** The action of the dialog: its word, what is said while it runs, and whether it is outlined, not filled, or closed. */
export type DialogAction = {
    label: string;
    running: string;
    plain?: boolean;
    disabled?: boolean;
    run: () => void;
};

/**
 * The dialog that asks before something is deleted: a modal dialog of the browser, over the dimmed page,
 * which the cross, the button that `leave` names and Escape close with nothing touched. While the action
 * runs, `busy`, nothing closes it, and a ring turns in its button (DECISIONS.md, entry 39); one that `failed`
 * is said in those words and may be asked again. What it says is its children; `live`, a reader of the screen
 * hears them as they come.
 */
export function DeleteDialog({
    title,
    leave,
    action,
    busy,
    failed,
    live = false,
    closed,
    children,
}: {
    title: string;
    leave: string;
    action: DialogAction;
    busy: boolean;
    failed: string | null;
    live?: boolean;
    closed: () => void;
    children: ReactNode;
}) {
    const t = useText();
    const dialog = useRef<HTMLDialogElement>(null);
    const heading = useRef<HTMLHeadingElement>(null);
    const safe = useRef<HTMLButtonElement>(null);
    const titleId = useId();
    const text = useId();

    useEffect(() => {
        const shown = dialog.current;
        if (shown !== null && !shown.open) {
            shown.showModal();
        }
    }, []);
    // The safer action has the focus: Enter does not delete. The action that runs closes the buttons, and the
    // focus goes with them: once it is over the title has it, which may say something else by then.
    const ran = useRef(false);
    useEffect(() => {
        if (busy) {
            ran.current = true;
        } else {
            (ran.current ? heading : safe).current?.focus();
        }
    }, [busy]);
    // An action closed under the finger, while it asks what goes, gives the focus to the safer one too: Enter
    // held would press it again once it is open, and it may be another by then.
    useLayoutEffect(() => {
        if (action.disabled) {
            safe.current?.focus();
        }
    }, [action.disabled]);
    // The browser heeds a refusal to close on Escape once, and closes on the second: the key is kept from it.
    useEffect(() => {
        if (!busy) {
            return;
        }
        const keep = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                event.preventDefault();
            }
        };
        document.addEventListener('keydown', keep, true);
        return () => document.removeEventListener('keydown', keep, true);
    }, [busy]);

    const close = () => dialog.current?.close();
    return (
        <dialog
            ref={dialog}
            className="course-dialog"
            aria-labelledby={titleId}
            aria-describedby={text}
            onCancel={(event) => {
                if (busy) {
                    event.preventDefault();
                }
            }}
            onClose={closed}
        >
            <div className="course-dialog-head">
                <h2 ref={heading} id={titleId} tabIndex={-1} className="course-dialog-title">
                    {title}
                </h2>
                <button
                    type="button"
                    className="course-dialog-close"
                    aria-label={t.deletion.close}
                    disabled={busy}
                    onClick={close}
                >
                    <CloseIcon />
                </button>
            </div>
            <div id={text} className="course-dialog-text" aria-live={live ? 'polite' : undefined}>
                {children}
            </div>
            {failed !== null && (
                <p role="alert" className="course-dialog-failed">
                    {failed}
                </p>
            )}
            <div className="course-dialog-actions">
                <button ref={safe} type="button" className="course-dialog-cancel" disabled={busy} onClick={close}>
                    {leave}
                </button>
                <button
                    type="button"
                    className={action.plain ? 'course-dialog-cancel course-dialog-again' : 'course-dialog-delete'}
                    disabled={busy || action.disabled}
                    onClick={(event) => {
                        // The second press of a double one was meant for what the button did before.
                        if (event.detail <= 1) {
                            action.run();
                        }
                    }}
                >
                    {busy ? (
                        <>
                            <span className="course-dialog-delete-word" aria-hidden="true">
                                {action.label}
                            </span>
                            <WaitingRing />
                            <span className="visually-hidden">{action.running}</span>
                        </>
                    ) : (
                        action.label
                    )}
                </button>
            </div>
            {/* The button loses the focus once it is closed, so the deletion is said here too: a
                status always in the dialog, which a screen reader reads when its words come. */}
            <p role="status" className="visually-hidden">
                {busy ? action.running : ''}
            </p>
        </dialog>
    );
}
