// The page of a kit of the learner's own (DECISIONS.md, entries 41 and 45), as the interface mockup draws
// it in draft/mockup/KitOwn.dc.html, and its README says in words for the states no board draws. A kit
// that waits for the learner has its head and the card they confirm it by, and nothing the kit offers — no
// example of a course, no description of its environment —: gradus tells nothing of it yet. Confirmed, it
// is the page of a kit (Kit.tsx) with the build of its image, which is the learner's action here, and the check of its example: its
// environment stands first when the page finds the image not built. A kit gradus cannot read has the
// reason. Each has the menu «…» that deletes the kit (KitDeletion.tsx), after which the page leaves for the kits.
//
// The folder is changed outside gradus, by an editor, so the page asks anew each time the learner comes
// back to it, and never by a timer; what it shows stays until the answer, with the files opened on it.
import { type ReactNode, type RefObject, useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';

import './theme.css';
import './ide.css';
import './kits.css';
import './kitCard.css';
import {
    buildEnvironment,
    confirmKit,
    getConfirmation,
    getEnvironment,
    getKit,
    type IDEState,
    type Kit,
    type KitConfirmation,
    KitNotFound,
    kitEnvironment,
    type OwnKitCard,
    putBackKit,
    runExample,
    ServerError,
    type Started,
    type WatchEnvironment,
    watchEnvironment,
} from './api';
import { Output } from './Building';
import { useEnvironment, useHeldFocus } from './environment';
import { MarksFault } from './Faults';
import { useLanguage, useText } from './i18n';
import { BackIcon, OwnIcon, WaitsIcon } from './icons';
import { viewOf } from './ide';
import { Built, Described, type EnvironmentAddress, Examples, type ReadEnvironment, type ReadKit, Runs } from './Kit';
import { KitBuild } from './KitBuild';
import { KitCard, KitPicture, Said, Warning } from './KitCard';
import { KitCheck, passedOf, type RunExample } from './KitCheck';
import { KitDeletionDialog, type KitDeletionServer, KitMenu, kitDeletionServer } from './KitDeletion';
import type { PutBackKit } from './KitFailure';
import { kitsBack } from './kitCategories';
import { kitsPath, type Open, ownFolder, replacePage } from './paths';
import { useReturns } from './returns';

/** What the page asks of gradus's server; a test gives its own. */
export type OwnKitServer = {
    readConfirmation: (id: string) => Promise<KitConfirmation>;
    confirm: (id: string, hash: string) => Promise<IDEState>;
    readKit: ReadKit;
    readEnvironment: ReadEnvironment;
    build: (id: string) => Promise<Started>;
    putBack: PutBackKit;
    runExample: RunExample;
    watch: WatchEnvironment;
    environmentAddress: EnvironmentAddress;
    deletion: KitDeletionServer;
};

const gradus: OwnKitServer = {
    readConfirmation: getConfirmation,
    confirm: confirmKit,
    readKit: getKit,
    readEnvironment: getEnvironment,
    build: buildEnvironment,
    putBack: putBackKit,
    runExample,
    watch: watchEnvironment,
    environmentAddress: kitEnvironment,
    deletion: kitDeletionServer,
};

type State =
    | { kind: 'loading' }
    | { kind: 'shown'; confirmation: KitConfirmation }
    | { kind: 'missing' }
    | { kind: 'failed' };

export function OwnKitPage({
    id,
    server = gradus,
    leave = replacePage,
}: {
    id: string;
    server?: OwnKitServer;
    leave?: Open;
}) {
    const t = useText();
    const { language } = useLanguage();
    const [state, setState] = useState<State>({ kind: 'loading' });
    // Grows each time the learner comes back, so that the page of the kit is asked for anew too.
    const [visit, setVisit] = useState(0);
    const [busy, setBusy] = useState(false);
    const [failure, setFailure] = useState<string | null>(null);
    // The files changed while the learner read the card.
    const [stale, setStale] = useState(false);
    const [back] = useState(() =>
        typeof window === 'undefined' ? kitsPath : kitsBack(document.referrer, window.location.origin),
    );
    const folder = ownFolder(id) ?? id;

    const shown = useRef<KitConfirmation | null>(null);
    const show = useCallback((next: State) => {
        shown.current = next.kind === 'shown' ? next.confirmation : null;
        setState(next);
    }, []);

    // The answers are taken in the order they were asked for: an earlier one that comes later is passed over.
    const last = useRef(0);
    const read = useCallback(async () => {
        last.current++;
        const mine = last.current;
        let next: State;
        try {
            next = { kind: 'shown', confirmation: await server.readConfirmation(id) };
        } catch (error) {
            next = { kind: error instanceof KitNotFound ? 'missing' : 'failed' };
        }
        if (mine !== last.current) {
            return;
        }
        const before = shown.current;
        if (next.kind === 'failed' && before !== null) {
            // What is shown stays when the server could not be reached: the next return asks again.
            return;
        }
        // The learner may have read the card of the files as they were: they are led to the head of the
        // new one, which says so, and away from the action, which confirms what they have not read.
        const after = next.kind === 'shown' ? next.confirmation : null;
        const waited = before?.standing === 'unconfirmed' && after?.standing === 'unconfirmed';
        if (waited && before.card?.hash !== after.card?.hash) {
            setStale(true);
            setLed((n) => n + 1);
        }
        show(next);
    }, [id, server, show]);

    useEffect(() => {
        void read();
        return () => {
            last.current++;
        };
    }, [read]);
    const confirming = useRef(false);
    useReturns(() => {
        if (!confirming.current) {
            void read();
            setVisit((n) => n + 1);
        }
    });

    const confirmation = state.kind === 'shown' ? state.confirmation : null;
    const ready = confirmation?.standing === 'ready';

    // The page of the kit, as gradus gives it once the kit is confirmed, of these very files.
    const hash = confirmation?.card?.hash;
    const [kit, setKit] = useState<{ hash: string; kit: Kit } | null>(null);
    const [unread, setUnread] = useState(false);
    // biome-ignore lint/correctness/useExhaustiveDependencies: a visit asks for the page anew, which may have failed
    useEffect(() => {
        if (!ready || hash === undefined) {
            return;
        }
        let current = true;
        server.readKit(id).then(
            (read) => {
                if (current) {
                    setKit({ hash, kit: read });
                    setUnread(false);
                }
            },
            () => current && setUnread(true),
        );
        return () => {
            current = false;
        };
    }, [ready, hash, id, server, visit]);

    // The state of the environment, once the kit is confirmed; null while it is not known. With its stream
    // refused, the kit is perhaps no longer confirmed: the page asks what it is.
    const { image, take, watchAgain } = useEnvironment({ id, hash }, ready, server.watch, () => void read());

    // The environment stands first on the page that finds the image not built, and stays there once it is:
    // the learner who follows the build is not left without it. The next page has it in its place.
    const [first, setFirst] = useState(false);
    if (ready && image !== null && image.state !== 'built' && !first) {
        setFirst(true);
    }
    if (!ready && first) {
        setFirst(false);
    }

    // The focus, and the page with it, before it is drawn: to the environment once the kit is confirmed, to
    // the head of the card, or of the reason, when it is refused or the card is of other files.
    const lead = useRef<HTMLHeadingElement>(null);
    const [led, setLed] = useState(0);
    useLayoutEffect(() => {
        if (led > 0) {
            lead.current?.focus();
        }
    }, [led]);
    // The earlier version put back is another kit for the page, which has no environment to show until it is
    // read: the focus comes to the environment once it is there, unless the learner went on meanwhile.
    const due = useRef(false);
    useLayoutEffect(() => {
        if (due.current && image !== null) {
            due.current = false;
            if (document.activeElement === null || document.activeElement === document.body) {
                lead.current?.focus();
            }
        }
    }, [image]);

    const confirm = async (card: OwnKitCard) => {
        if (confirming.current) {
            return;
        }
        confirming.current = true;
        setBusy(true);
        setFailure(null);
        setStale(false);
        try {
            const environment = await server.confirm(id, card.hash);
            // What was read before the confirmation says that the kit waits for it.
            last.current++;
            take(environment);
            show({ kind: 'shown', confirmation: { id, standing: 'ready', card } });
            setLed((n) => n + 1);
        } catch (error) {
            if (error instanceof KitNotFound || (error instanceof ServerError && error.why !== '')) {
                await read();
                setStale(error instanceof ServerError && error.why === 'changed');
                setLed((n) => n + 1);
            } else {
                setFailure(t.ownKit.confirmFailed);
            }
        } finally {
            confirming.current = false;
            setBusy(false);
        }
    };

    // The kit whose deletion the learner is asked of, by its name then, and the button of its menu.
    const [asks, setAsks] = useState<{ name: string; button: HTMLElement | null } | null>(null);
    // The return of the earlier version and the deletion do not go together: while one runs, the other waits.
    const [returning, setReturning] = useState(false);
    const putBack: PutBackKit = async (...asked) => {
        setReturning(true);
        try {
            return await server.putBack(...asked);
        } finally {
            setReturning(false);
        }
    };

    const card = confirmation?.card;
    const page = kit !== null && kit.hash === hash ? kit.kit : null;
    const environment = image !== null && card !== undefined && (
        <Environment
            key="environment"
            card={card}
            image={image}
            heading={lead}
            server={{ ...server, putBack }}
            onState={(next) => {
                take(next);
                watchAgain();
            }}
            onReturned={(next) => {
                due.current = true;
                take(next);
            }}
            onRefused={() => {
                void read();
                watchAgain();
            }}
        >
            {page !== null && <Described kit={page} environmentAddress={server.environmentAddress} />}
        </Environment>
    );
    return (
        <main className="kit">
            <div className="kit-column">
                <div className="kit-head">
                    <a className="kit-back" href={back}>
                        <BackIcon />
                        <span>{t.kit.back}</span>
                    </a>
                    {confirmation !== null && (
                        <Head
                            name={card?.name ?? folder}
                            purpose={card?.purpose[language] ?? ''}
                            standing={confirmation.standing}
                            picture={confirmation.standing === 'unconfirmed' ? card?.picture : undefined}
                            menu={
                                <KitMenu
                                    name={card?.name ?? folder}
                                    muted={busy || returning}
                                    onDelete={(button) => setAsks({ name: card?.name ?? folder, button })}
                                />
                            }
                        />
                    )}
                    {state.kind === 'missing' && <p className="kit-note">{t.kit.missing}</p>}
                    {state.kind === 'failed' && (
                        <p role="alert" className="kit-note">
                            {t.kit.failed}
                        </p>
                    )}
                </div>
                {confirmation?.marksFault !== undefined && <MarksFault fault={confirmation.marksFault} />}
                {confirmation?.standing === 'unreadable' && (
                    <section aria-label={t.ownKit.unreadTitle} className="kit-card kit-unread">
                        <h2 ref={lead} tabIndex={-1} className="kit-card-title">
                            {t.ownKit.unreadTitle}
                        </h2>
                        <Output lines={[confirmation.error ?? '']} label={null} />
                        <p>
                            <Said text={t.ownKit.unreadText} name={`kits/${folder}`} />
                        </p>
                    </section>
                )}
                {confirmation?.standing === 'unconfirmed' && card !== undefined && (
                    <KitCard
                        card={card}
                        texts={confirmation.texts ?? {}}
                        busy={busy}
                        failure={failure}
                        onConfirm={() => void confirm(card)}
                        head={
                            <div className="kit-confirm-head">
                                <h2 ref={lead} tabIndex={-1} className="kit-card-title">
                                    {t.ownKit.title}
                                </h2>
                                {stale && <Warning alert>{t.ownKit.stale}</Warning>}
                                <p>
                                    <Said text={t.ownKit.lead} name={`kits/${folder}`} />
                                </p>
                            </div>
                        }
                    />
                )}
                {ready && page === null && unread && (
                    <p role="alert" className="kit-note">
                        {t.kit.failed}
                    </p>
                )}
                {ready && first && environment}
                {ready && page !== null && (
                    <>
                        <p className="kit-description">{page.description}</p>
                        <Examples kit={page} />
                    </>
                )}
                {ready && !first && environment}
                {ready && page !== null && <Runs kit={page} />}
                {asks !== null && (
                    <KitDeletionDialog
                        id={id}
                        name={asks.name}
                        server={server.deletion}
                        closed={() => {
                            setAsks(null);
                            asks.button?.focus();
                            // A deletion that failed may have taken the kit out of use all the same.
                            void read();
                        }}
                        deleted={() => leave(back)}
                    />
                )}
            </div>
        </main>
    );
}

/** The head of the page: the kit's name with the mark that it is the learner's, what it waits for, its menu, what it is for. */
function Head({
    name,
    purpose,
    standing,
    picture,
    menu,
}: {
    name: string;
    purpose: string;
    standing: KitConfirmation['standing'];
    picture: string | undefined;
    menu: ReactNode;
}) {
    const t = useText();
    const said = (
        <div className="kit-own-names">
            <div className="kit-own-row">
                <div className="kit-own-title">
                    <h1 className="kit-title">{name}</h1>
                    <span className="kit-own">
                        <OwnIcon />
                        {t.ownKit.own}
                    </span>
                    {standing !== 'ready' && (
                        <span
                            className={standing === 'unreadable' ? 'kit-standing kit-standing-unread' : 'kit-standing'}
                        >
                            <WaitsIcon />
                            {standing === 'unreadable' ? t.ownKit.unread : t.ownKit.waits}
                        </span>
                    )}
                </div>
                {menu}
            </div>
            {purpose !== '' && <div className="kit-purpose">{purpose}</div>}
        </div>
    );
    if (picture === undefined) {
        return said;
    }
    return (
        <div className="kit-own-head">
            <KitPicture picture={picture} />
            {said}
        </div>
    );
}

/**
 * The environment of a kit the learner confirmed, on its page: the state of its image — building, failed,
 * not built, or Docker missing or refusing —, with the learner's action that builds it, builds it again,
 * puts the earlier version of a kit that did not build back, or asks Docker anew; built, how the example of the kit ended, with the action that checks it again; and, once
 * gradus gives it, the kit's description of it.
 */
function Environment({
    card,
    image,
    heading,
    server,
    onState,
    onReturned,
    onRefused,
    children,
}: {
    card: OwnKitCard;
    image: IDEState;
    heading: RefObject<HTMLHeadingElement | null>;
    server: OwnKitServer;
    onState: (state: IDEState) => void;
    onReturned: (state: IDEState) => void;
    onRefused: () => void;
    children: ReactNode;
}) {
    const t = useText();
    const view = viewOf(image);
    const passed = passedOf(image, card);
    const ready = { passed: t.kitCheck.builtHerePassed, starts: t.kitCheck.builtHereStarts };
    // An action takes itself away once it is pressed: the focus goes to the heading.
    const focus = useHeldFocus(heading);
    return (
        <section aria-label={t.kit.environmentLabel} className="kit-card" {...focus}>
            <div className="kit-card-head">
                <h2 ref={heading} tabIndex={-1} className="kit-card-title">
                    {t.kit.environment}
                </h2>
                <span role="status">
                    {view === 'building' || view === 'failed' ? (
                        <span className="kit-chip">
                            <span>{view === 'building' ? t.ownKit.building : t.ownKit.buildFailed}</span>
                        </span>
                    ) : (
                        <Built
                            image={image.state === 'built' ? 'built' : 'not-built'}
                            said={passed === null ? undefined : ready[passed]}
                        />
                    )}
                </span>
            </div>
            <p>{t.ownKit.environmentLine}</p>
            <KitBuild
                id={card.id}
                image={image}
                server={server}
                onState={onState}
                onReturned={onReturned}
                onRefused={onRefused}
            />
            <KitCheck card={card} image={image} run={server.runExample} onState={onState} onRefused={onRefused} />
            {children}
        </section>
    );
}
