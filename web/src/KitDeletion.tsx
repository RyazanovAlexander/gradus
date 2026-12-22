// The deletion of a kit of the learner's own (DECISIONS.md, entry 45): the menu «…» of its tile and of its
// page, and the dialog that asks first, of the look every deletion has (DeleteMenu.tsx), as the interface
// mockup draws its states in draft/mockup/KitDeletion.dc.html. The dialog says what goes with the kit, which it
// asks gradus as it opens, and which courses are on it, and stay; and, the kit deleted, what of it may be in
// Docker still. The names of the kit, of its folder and of the courses are drawn as text alone.
//
// The dialog is the page's, not the tile's: the kit leaves the page as soon as gradus has taken it out of
// use, and what became of it is said later.
import { useEffect, useRef, useState } from 'react';

import './theme.css';
import './course-menu.css';
import './kitCard.css';
import './waiting.css';
import { deleteKit, getKitDeletion, type KitDeletion, type KitLeft, KitNotFound } from './api';
import { DeleteDialog, DeleteMenu } from './DeleteMenu';
import { useText } from './i18n';
import { Said } from './KitCard';
import { ownFolder } from './paths';

/** What the dialog asks of gradus's server; a test gives its own. */
export type KitDeletionServer = {
    read: (id: string) => Promise<KitDeletion>;
    remove: (id: string) => Promise<KitLeft | null>;
};

export const kitDeletionServer: KitDeletionServer = { read: getKitDeletion, remove: deleteKit };

/** How many of the courses on the kit the dialog names. */
const NAMED = 5;

/** The menu of the actions of the kit of the name: `onDelete` and `muted` are those of DeleteMenu. */
export function KitMenu({
    name,
    muted = false,
    onDelete,
}: {
    name: string;
    muted?: boolean;
    onDelete: (button: HTMLElement | null) => void;
}) {
    const t = useText();
    return <DeleteMenu label={t.kitDeletion.actions(name)} muted={muted} onDelete={onDelete} />;
}

/** What the dialog says: what goes with the kit, null while it is not known; or, the kit deleted, what is left of it. */
type Known = { kind: 'asks'; goes: KitDeletion | null } | { kind: 'left'; left: KitLeft };

/**
 * The dialog that deletes the kit with the id. `closed` is called when the learner leaves it with nothing
 * deleted, `deleted` once the kit is — or was found gone —: where something of it may be left in Docker, once
 * they have closed the dialog that says so.
 */
export function KitDeletionDialog({
    id,
    name,
    server,
    closed,
    deleted,
}: {
    id: string;
    name: string;
    server: KitDeletionServer;
    closed: () => void;
    deleted: () => void;
}) {
    const t = useText();
    const [known, setKnown] = useState<Known>({ kind: 'asks', goes: null });
    const [busy, setBusy] = useState(false);
    const [failed, setFailed] = useState<string | null>(null);
    const [asked, setAsked] = useState(0);
    const gone = useRef(deleted);
    useEffect(() => {
        gone.current = deleted;
    });

    // biome-ignore lint/correctness/useExhaustiveDependencies: asked asks anew
    useEffect(() => {
        let current = true;
        server.read(id).then(
            (goes) => current && setKnown({ kind: 'asks', goes }),
            (error: unknown) => {
                if (!current) {
                    return;
                }
                if (error instanceof KitNotFound) {
                    gone.current();
                } else {
                    setFailed(t.kitDeletion.unread);
                }
            },
        );
        return () => {
            current = false;
        };
    }, [id, server, asked]);

    const remove = async () => {
        setBusy(true);
        setFailed(null);
        let left: KitLeft | null = null;
        try {
            left = await server.remove(id);
        } catch (error) {
            // A kit that is not there is deleted already, and nothing of it is left.
            if (!(error instanceof KitNotFound)) {
                setFailed(known.kind === 'left' ? t.kitDeletion.leftFailed : t.kitDeletion.failed);
                setBusy(false);
                return;
            }
        }
        if (left === null) {
            // The dialog stays as it is until the page has left the kit.
            gone.current();
            return;
        }
        setKnown({ kind: 'left', left });
        setBusy(false);
    };

    const running = t.kitDeletion.deleting;
    const again = { label: t.kitDeletion.again, running, plain: true };
    const unread = known.kind === 'asks' && known.goes === null && failed !== null;
    return (
        <DeleteDialog
            title={known.kind === 'left' ? t.kitDeletion.deleted : t.kitDeletion.title}
            leave={known.kind === 'left' ? t.kitDeletion.close : t.kitDeletion.cancel}
            action={
                known.kind === 'left'
                    ? { ...again, run: () => void remove() }
                    : unread
                      ? {
                            ...again,
                            run: () => {
                                setFailed(null);
                                setAsked((n) => n + 1);
                            },
                        }
                      : {
                            label: t.deletion.delete,
                            running,
                            disabled: known.goes === null,
                            run: () => void remove(),
                        }
            }
            busy={busy}
            failed={failed}
            live
            closed={known.kind === 'left' ? deleted : closed}
        >
            {known.kind === 'left' ? (
                <Left left={known.left} />
            ) : known.goes === null ? (
                !unread && (
                    <>
                        <span className="waiting-bone waiting-bone-line" aria-hidden="true" />
                        <span className="waiting-bone waiting-bone-line waiting-bone-short" aria-hidden="true" />
                    </>
                )
            ) : (
                <Goes name={name} folder={ownFolder(id) ?? id} goes={known.goes} />
            )}
        </DeleteDialog>
    );
}

/** What goes with the kit, and the courses on it, which stay. */
function Goes({ name, folder, goes }: { name: string; folder: string; goes: KitDeletion }) {
    const t = useText();
    const line = goes.docker ? t.kitDeletion.line(name) : t.kitDeletion.lineOfFolder(name);
    const more = goes.courses.length - NAMED;
    return (
        <>
            <p className="course-dialog-line">
                <Said text={line} name={`kits/${folder}`} />
            </p>
            {goes.kept && (
                <p className="course-dialog-line">
                    <Said text={t.kitDeletion.kept} name={`kits/.kept/${folder}`} />
                </p>
            )}
            {goes.building && <p className="course-dialog-line">{t.kitDeletion.building}</p>}
            {goes.courses.length > 0 && (
                <>
                    <p className="course-dialog-line">{t.kitDeletion.courses}</p>
                    <ul className="kit-deletion-courses">
                        {goes.courses.slice(0, NAMED).map((course) => (
                            <li key={course.id}>{course.name}</li>
                        ))}
                        {more > 0 && <li className="kit-deletion-more">{t.kitDeletion.more(more)}</li>}
                    </ul>
                    <p className="course-dialog-line">{t.kitDeletion.coursesStay}</p>
                </>
            )}
        </>
    );
}

/** What of the kit deleted may be in Docker still, which did not answer, or refused. */
function Left({ left }: { left: KitLeft }) {
    const t = useText();
    const names = left.volume === undefined ? left.images : [...left.images, left.volume];
    return (
        <>
            <p className="course-dialog-line">{left.silent ? t.kitDeletion.silent : t.kitDeletion.refused}</p>
            <pre className="kit-deletion-names">{names.join('\n')}</pre>
            <p className="course-dialog-line">{left.silent ? t.kitDeletion.silentNext : t.kitDeletion.refusedNext}</p>
        </>
    );
}
