// The card of a draft of a kit in the course's chat (DECISIONS.md, entry 45), as the interface mockup draws
// it in draft/mockup/ChatKit.dc.html: under the head — the kit's picture, its name, what it is for and what
// the card is now —, a card that waits has the parts of the page of a kit (KitCard.tsx), with the action that
// confirms it and builds it, and the one that asks for a change; one confirmed, the build of its image and
// the check of its example while the kit in the learner's folder is that very one, with the learner's actions
// on a failure of either (KitFailure.tsx), or that the kit is gone, deleted since; one replaced or out of date,
// why it confirms nothing.
//
// The journal holds the card with no contents of the files: the card that waits asks for them, again each
// time a call of the model ends, which may have changed the draft, and when the learner comes back to the
// page; the refusal of that answer says that the card no longer holds, before the learner acts. Every word
// of the kit is drawn as text alone, and its picture as on its page.
import { useEffect, useId, useRef, useState } from 'react';

import './theme.css';
import './chat.css';
import './kitChat.css';
import {
    buildEnvironment,
    confirmDraft,
    type DraftFiles,
    type Entry,
    getDraftFiles,
    getEnvironment,
    type IDEState,
    type OwnKitCard,
    putBackKit,
    runExample,
    ServerError,
    type WatchEnvironment,
    watchEnvironment,
} from './api';
import { useEnvironment, useHeldFocus } from './environment';
import { MarksFault } from './Faults';
import { failureOf } from './failure';
import { useLanguage, useText } from './i18n';
import { CheckIcon } from './icons';
import { viewOf } from './ide';
import { KitBuild, type KitBuildServer } from './KitBuild';
import { Changes, KitParts, KitPicture, Said, Warning } from './KitCard';
import { KitCheck, passedOf, type RunExample } from './KitCheck';
import type { Telling } from './KitFailure';
import { kitPath, ownFolder } from './paths';
import { useReturns } from './returns';

/** What the card asks of gradus's server; a test gives its own. */
export type ChatKitServer = KitBuildServer & {
    files: (id: string, tool: number) => Promise<DraftFiles>;
    confirm: (id: string, tool: number, hash: string) => Promise<Entry>;
    runExample: RunExample;
    watch: WatchEnvironment;
};

export const chatKitServer: ChatKitServer = {
    files: getDraftFiles,
    confirm: confirmDraft,
    readEnvironment: getEnvironment,
    build: buildEnvironment,
    putBack: putBackKit,
    runExample,
    watch: watchEnvironment,
};

/** What a card is now: conversation.ts, kitMarkOf. */
export type KitMark = 'waits' | 'confirmed' | 'replaced';

/** How many digits of the hash of files kept name their folder (kits/replace.go). */
const KEPT_DIGITS = 12;

/**
 * The card of the draft the call of show_kit numbered `tool` showed. `live` says that the journal is told to
 * its end, and with it what the card is; `settled` grows each time a call of the model ends. `builds` says
 * that the build of the image is this card's to show: the last one confirmed, whose files are the kit's in
 * the learner's folder; `latest`, that it is the last one confirmed, whatever the folder holds; `unread`, that
 * this could not be learnt; `absent`, that the learner's folder holds no such kit any more. `ide` is a word for the state of the same kit in the course's IDE, empty for
 * none: another one says that a build began, or ended, beside the card. `telling` is the tutor a failure of the
 * kit is given to, null where there is none. `gone` asks for it anew, as when gradus
 * says that the kit is another by now.
 * `confirm` sends the confirmation, as the chat sends every turn of the learner; `amend` and `again` open
 * the field with the beginning of a request.
 */
export function ChatKit({
    course,
    tool,
    card,
    mark,
    live,
    settled,
    builds,
    latest,
    unread: kitsUnread,
    absent,
    ide,
    telling,
    closed,
    server,
    confirm,
    amend,
    again,
    gone,
}: {
    course: string;
    tool: number;
    card: OwnKitCard;
    mark: KitMark;
    live: boolean;
    settled: number;
    builds: boolean;
    latest: boolean;
    unread: boolean;
    absent: boolean;
    ide: string;
    telling: Telling | null;
    closed: boolean;
    server: ChatKitServer;
    confirm: () => Promise<Entry>;
    amend: () => void;
    again: () => void;
    gone: () => void;
}) {
    const t = useText();
    const { language } = useLanguage();
    const heading = useId();
    const waits = mark === 'waits';
    const { files, refused, unread, refuse } = useDraftFiles(course, tool, waits && live, settled, server);
    // A second press while the confirmation is on its way sends nothing: the state may not be drawn yet.
    const pressed = useRef(false);
    const { image, take, watchAgain } = useEnvironment(card, builds, server.watch, gone, pressed);
    const [busy, setBusy] = useState(false);
    const [failure, setFailure] = useState<string | null>(null);
    // A call that ended may have been what the confirmation was refused for.
    // biome-ignore lint/correctness/useExhaustiveDependencies: the end of a call
    useEffect(() => setFailure(null), [settled]);

    // The journal may say what became of the card while the answer to its confirmation is on the way.
    const now = useRef(mark);
    useEffect(() => {
        now.current = mark;
    });

    // What had the focus in the card — the action pressed, a file open — leaves it at the name of the kit.
    const lead = useRef<HTMLHeadingElement>(null);
    const focus = useHeldFocus(lead);
    /** Takes the state an action of the environment answers with, and follows what it began. */
    const acted = (next: IDEState) => {
        take(next);
        watchAgain();
    };
    // The earlier version put back from here, which the card says until the page is opened again: the kit in
    // the learner's folder is not the card's any more, and the card has no state of it to show.
    const [returned, setReturned] = useState(false);
    const back = returned && latest && image === null;
    /** The kit, or its failure, is another by now than the card shows. */
    const refresh = () => {
        gone();
        watchAgain();
    };
    // What the course's IDE says of the kit changes with what is done in the IDE's place, on the page of the
    // kit or in another course: the card asks anew.
    const said = useRef(ide);
    useEffect(() => {
        const was = said.current;
        said.current = ide;
        if (was !== '' && ide !== '' && was !== ide) {
            watchAgain();
        }
    }, [ide, watchAgain]);

    const submit = async () => {
        if (closed || files === null || pressed.current) {
            return;
        }
        pressed.current = true;
        setBusy(true);
        setFailure(null);
        try {
            await confirm();
            // Docker has answered: the build is begun, though the stream, opened on the entry, may have
            // given how a build of the same image had ended before.
            watchAgain();
        } catch (error) {
            if (now.current !== 'waits') {
                // The entry came, though its answer was lost.
                watchAgain();
                return;
            }
            if (error instanceof ServerError && error.why !== '') {
                refuse(error.why);
                return;
            }
            setFailure(failureOf(error, t, { busy: t.chatKit.busy, failed: t.ownKit.confirmFailed }));
        } finally {
            pressed.current = false;
            setBusy(false);
        }
    };

    // The server's word comes before the stream's: a later card, or a confirmation, on its way.
    const state = waits ? stateOf(refused) : mark === 'confirmed' && absent ? 'gone' : mark;
    const view = image === null ? null : viewOf(image);
    const head = (
        <div className={state === 'replaced' || state === 'gone' ? 'kit-chat-head kit-chat-old' : 'kit-chat-head'}>
            <KitPicture picture={card.picture} />
            <div className="kit-chat-names">
                <div className="kit-chat-top">
                    <span className="chat-goal-label">{t.chatKit.kit}</span>
                    {state !== 'gone' && (
                        <span className={`chat-goal-mark kit-chat-${state}`}>{t.chatKit.marks[state]}</span>
                    )}
                </div>
                <h2 id={heading} ref={lead} tabIndex={-1} className="chat-card-title">
                    {card.name}
                </h2>
                <div className="kit-chat-purpose">{card.purpose[language]}</div>
            </div>
        </div>
    );
    return (
        <section aria-labelledby={heading} className="chat-card kit-confirm kit-chat" {...focus}>
            {state === 'waits' && (
                <KitParts
                    card={card}
                    texts={files?.texts ?? {}}
                    folded
                    busy={busy || closed || files === null || refused !== null}
                    failure={failure ?? (unread && files === null ? t.chatKit.filesFailed : null)}
                    onConfirm={() => void submit()}
                    head={
                        <>
                            {head}
                            <p>{t.chatKit.lead}</p>
                            {files?.marksFault !== undefined && <MarksFault fault={files.marksFault} />}
                        </>
                    }
                    changes={card.replaces !== null && <Replaces id={card.id} replaces={card.replaces} />}
                    more={
                        <button
                            type="button"
                            className="chat-card-button"
                            aria-disabled={closed}
                            onClick={() => !closed && amend()}
                        >
                            {t.chatKit.amend}
                        </button>
                    }
                />
            )}
            {state !== 'waits' && (
                <div className="kit-confirm-parts">
                    {head}
                    {state === 'replaced' && <p>{t.chatKit.replaced}</p>}
                    {state === 'stale' && (
                        <>
                            <Warning alert>
                                <strong>{t.chatKit.stale}</strong>
                                {` ${t.chatKit.staleText}`}
                            </Warning>
                            <button
                                type="button"
                                className="ide-action"
                                aria-disabled={closed}
                                onClick={() => !closed && again()}
                            >
                                {t.chatKit.again}
                            </button>
                        </>
                    )}
                    {(state === 'confirmed' || state === 'gone') && (
                        <div className="kit-chat-build">
                            <div className={back ? 'kit-chat-line kit-chat-back' : 'kit-chat-line'}>
                                <Standing
                                    view={view}
                                    built={image?.state === 'built'}
                                    passed={passedOf(image, card)}
                                    gone={state === 'gone'}
                                />
                                {state === 'confirmed' && (image === null || image.state === 'built') && (
                                    <a
                                        className="kit-chat-link"
                                        href={kitPath(card.id)}
                                        target="_blank"
                                        rel="noopener"
                                        title={t.ide.newTab}
                                    >
                                        {t.ide.openKit}
                                    </a>
                                )}
                            </div>
                            {state === 'confirmed' && kitsUnread && (
                                <>
                                    <p role="alert" className="ide-failure">
                                        {t.chatKit.stateFailed}
                                    </p>
                                    <button type="button" className="ide-action" onClick={gone}>
                                        {t.ide.checkAgain}
                                    </button>
                                </>
                            )}
                            {image !== null && (
                                <KitBuild
                                    id={card.id}
                                    image={image}
                                    server={server}
                                    telling={telling}
                                    onState={acted}
                                    onReturned={(next) => {
                                        setReturned(true);
                                        take(next);
                                    }}
                                    onRefused={refresh}
                                    folded
                                />
                            )}
                            {state === 'confirmed' && (
                                <>
                                    <KitCheck
                                        card={card}
                                        image={image}
                                        run={server.runExample}
                                        telling={telling}
                                        onState={acted}
                                        onRefused={refresh}
                                    />
                                    {/* There while it says nothing too: a reader of the screen hears what comes into it. */}
                                    <div role="status" className="kit-check">
                                        {back && <p>{t.kitFailure.returned}</p>}
                                    </div>
                                </>
                            )}
                        </div>
                    )}
                </div>
            )}
        </section>
    );
}

/**
 * What a card that waits by the journal is by the server's word, why it refuses it: null, it does not. A
 * confirmation it knows of already is on its way in the stream.
 */
function stateOf(refused: string | null): 'waits' | 'replaced' | 'stale' {
    if (refused === null || refused === 'confirmed') {
        return 'waits';
    }
    return refused === 'replaced' ? 'replaced' : 'stale';
}

/** What the draft replaces, in the look of what is added: a version the learner confirmed, or files they never did. */
function Replaces({ id, replaces }: { id: string; replaces: NonNullable<OwnKitCard['replaces']> }) {
    const t = useText();
    if (replaces.confirmed) {
        return <Changes changes={replaces} title={t.chatKit.newVersion} note={t.chatKit.newVersionNote} />;
    }
    const folder = ownFolder(id) ?? id;
    return (
        <Changes
            changes={replaces}
            title={<Said text={t.chatKit.overFiles} name={`kits/${folder}`} />}
            note={
                <Said
                    text={t.chatKit.overFilesNote}
                    name={`kits/.kept/${folder}/${replaces.hash.slice(0, KEPT_DIGITS)}`}
                />
            }
        />
    );
}

/**
 * The state of the image in a word, a status that a reader of the screen hears as it changes; of one built,
 * that the example of the kit passed; or that the kit is gone.
 */
function Standing({
    view,
    built,
    passed,
    gone,
}: {
    view: ReturnType<typeof viewOf> | null;
    built: boolean;
    passed: ReturnType<typeof passedOf>;
    gone: boolean;
}) {
    const t = useText();
    const ready = { passed: t.kitCheck.builtPassed, starts: t.kitCheck.builtStarts };
    const words = gone
        ? t.chatKit.gone
        : view === 'building'
          ? t.ownKit.building
          : view === 'failed'
            ? t.ownKit.buildFailed
            : view === 'not-built'
              ? t.kit.notBuilt
              : null;
    return (
        <div role="status">
            {built && (
                <span className="kit-chat-built">
                    <CheckIcon />
                    {passed === null ? t.chatKit.built : ready[passed]}
                </span>
            )}
            {words !== null && (
                <strong className={view === 'failed' ? 'kit-chat-state kit-chat-failed' : 'kit-chat-state'}>
                    {words}
                </strong>
            )}
        </div>
    );
}

/**
 * The files of the draft of a card that waits, asked for once, again when a call of the model ends and when
 * the learner comes back; why the server refuses them, as it would refuse the confirmation; and that they
 * could not be read. What was read stays until the next answer. `refuse` takes the word of a confirmation
 * refused, over an answer still on its way.
 */
function useDraftFiles(course: string, tool: number, waits: boolean, settled: number, server: ChatKitServer) {
    const [files, setFiles] = useState<DraftFiles | null>(null);
    const [refused, setRefused] = useState<string | null>(null);
    const [unread, setUnread] = useState(false);
    const [asked, setAsked] = useState(0);
    const count = useRef(0);
    useReturns(() => setAsked((n) => n + 1));
    // biome-ignore lint/correctness/useExhaustiveDependencies: a call ended, and a return, ask anew
    useEffect(() => {
        if (!waits) {
            return;
        }
        const mine = ++count.current;
        server.files(course, tool).then(
            (read) => {
                if (mine === count.current) {
                    setFiles(read);
                    setRefused(null);
                    setUnread(false);
                }
            },
            (error: unknown) => {
                if (mine !== count.current) {
                    return;
                }
                const why = error instanceof ServerError ? error.why : '';
                if (why !== '') {
                    setRefused(why);
                }
                setUnread(why === '');
            },
        );
        return () => {
            count.current++;
        };
    }, [course, tool, waits, settled, asked, server]);
    const refuse = (why: string) => {
        count.current++;
        setRefused(why);
    };
    return { files, refused, unread, refuse };
}
