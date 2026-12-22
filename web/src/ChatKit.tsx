// The card of a draft of a kit in the course's chat (DECISIONS.md, entry 45), as the interface mockup draws
// it in draft/mockup/ChatKit.dc.html: under the head — the kit's picture, its name, what it is for and what
// the card is now —, a card that waits has the parts of the page of a kit (KitCard.tsx), with the action that
// confirms it and builds it, and the one that asks for a change; one confirmed, the build of its image while
// the kit in the learner's folder is that very one; one replaced or out of date, why it confirms nothing.
//
// The journal holds the card with no contents of the files: the card that waits asks for them, again each
// time a call of the model ends, which may have changed the draft, and when the learner comes back to the
// page; the refusal of that answer says that the card no longer holds, before the learner acts. Every word
// of the kit is drawn as text alone, and its picture as on its page.
import { useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from 'react';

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
    ServerError,
    TutorBusy,
    type WatchEnvironment,
    watchEnvironment,
} from './api';
import { MarksFault } from './Faults';
import { useLanguage, useText } from './i18n';
import { CheckIcon } from './icons';
import { viewOf } from './ide';
import { KitBuild, type KitBuildServer } from './KitBuild';
import { Changes, KitParts, KitPicture, Said, Warning } from './KitCard';
import { kitPath, ownFolder } from './paths';
import { useReturns } from './returns';

/** What the card asks of gradus's server; a test gives its own. */
export type ChatKitServer = KitBuildServer & {
    files: (id: string, tool: number) => Promise<DraftFiles>;
    confirm: (id: string, tool: number, hash: string) => Promise<Entry>;
    watch: WatchEnvironment;
};

export const chatKitServer: ChatKitServer = {
    files: getDraftFiles,
    confirm: confirmDraft,
    readEnvironment: getEnvironment,
    build: buildEnvironment,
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
 * the learner's folder; `unread`, that this could not be learnt. `gone` asks for it anew, as when gradus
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
    unread: kitsUnread,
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
    unread: boolean;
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
    const { image, take, watchAgain } = useBuild(card, builds, pressed, server, gone);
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

    // What had the focus in the card — the action pressed, a file open — goes with what stood there: the focus
    // is taken to the name of the kit. React tells no blur of an element it takes away.
    const lead = useRef<HTMLHeadingElement>(null);
    const held = useRef<Element | null>(null);
    useLayoutEffect(() => {
        if (held.current !== null && !held.current.isConnected) {
            held.current = null;
            lead.current?.focus();
        }
    });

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
            setFailure(error instanceof TutorBusy ? t.chatKit.busy : t.ownKit.confirmFailed);
        } finally {
            pressed.current = false;
            setBusy(false);
        }
    };

    // The server's word comes before the stream's: a later card, or a confirmation, on its way.
    const state = waits ? stateOf(refused) : mark;
    const view = image === null ? null : viewOf(image);
    const head = (
        <div className={state === 'replaced' ? 'kit-chat-head kit-chat-old' : 'kit-chat-head'}>
            <KitPicture picture={card.picture} />
            <div className="kit-chat-names">
                <div className="kit-chat-top">
                    <span className="chat-goal-label">{t.chatKit.kit}</span>
                    <span className={`chat-goal-mark kit-chat-${state}`}>{t.chatKit.marks[state]}</span>
                </div>
                <h2 id={heading} ref={lead} tabIndex={-1} className="chat-card-title">
                    {card.name}
                </h2>
                <div className="kit-chat-purpose">{card.purpose[language]}</div>
            </div>
        </div>
    );
    return (
        <section
            aria-labelledby={heading}
            className="chat-card kit-confirm kit-chat"
            onFocus={(event) => {
                held.current = event.target;
            }}
            onBlur={() => {
                held.current = null;
            }}
        >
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
                    {state === 'confirmed' && (
                        <div className="kit-chat-build">
                            <div className="kit-chat-line">
                                <Standing view={view} built={image?.state === 'built'} />
                                {(image === null || image.state === 'built') && (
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
                            {kitsUnread && (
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
                                    onState={(next) => {
                                        take(next);
                                        watchAgain();
                                    }}
                                    onRefused={gone}
                                    folded
                                    failedNote={<p>{t.chatKit.failedNote}</p>}
                                />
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

/** The state of the image in a word, a status that a reader of the screen hears as it changes. */
function Standing({ view, built }: { view: ReturnType<typeof viewOf> | null; built: boolean }) {
    const t = useText();
    const words =
        view === 'building'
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
                    {t.chatKit.built}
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

/**
 * The state of the image of the card's kit, while it is `watched`: one stream of it, closed once no build is
 * under way or to come, since the browser holds six connections to gradus at most. A build is to come while
 * the confirmation is `pressed`, whose entry comes before it. The stream is opened anew by `watchAgain`,
 * after an action, and when the learner comes back. `gone` is called when the stream is refused, or gives the
 * state of other files than the card's, which is not its own to show: the kit is another by now.
 */
function useBuild(
    { id, hash }: OwnKitCard,
    watched: boolean,
    pressed: { readonly current: boolean },
    server: ChatKitServer,
    gone: () => void,
) {
    const [image, setImage] = useState<IDEState | null>(null);
    const [round, setRound] = useState(0);
    const watchAgain = useCallback(() => setRound((n) => n + 1), []);
    useReturns(watchAgain);
    const left = useRef(gone);
    useEffect(() => {
        left.current = gone;
    });
    /** Takes the state if it is of the card's own files, and says whether it was. */
    const take = useCallback(
        (next: IDEState) => {
            const own = next.version === undefined || next.version === hash;
            setImage(own ? next : null);
            if (!own) {
                left.current();
            }
            return own;
        },
        [hash],
    );
    // biome-ignore lint/correctness/useExhaustiveDependencies: a round is a stream opened anew
    useEffect(() => {
        if (!watched) {
            setImage(null);
            return;
        }
        let stop: (() => void) | null = null;
        let over = false;
        const close = () => {
            over = true;
            stop?.();
            stop = null;
        };
        stop = server.watch(id, (next) => {
            if (over) {
                return;
            }
            if (next === null) {
                close();
                left.current();
                return;
            }
            const more = next.state === 'building' || (next.state === 'not-built' && pressed.current);
            if (!take(next) || !more) {
                close();
            }
        });
        if (over) {
            stop();
        }
        return close;
    }, [id, watched, server, round, take, pressed]);
    return { image, take, watchAgain };
}
