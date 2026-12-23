// The IDE of the lesson (DECISIONS.md, entry 35), in the main area of the lesson's screen, as the
// boards of the lesson with the IDE draw it (draft/mockup/README.md, "The lesson with the IDE"):
// code-server of the course's container in an iframe, edge to edge, once it runs; until then, and
// once it has fallen, a card of its state in its place, in the colours of gradus, each with the one
// action the board gives it.
//
// The state is the course's stream's, and the answer of the server to an action where the stream
// may not give it (comesAlone). The screen asks the server to start the container when the image is
// built, once each time it comes to that state: when the screen comes with the image built, and when
// a build ends. Checking Docker again is a start too: with the image built it starts the container,
// and otherwise the server answers with the image's state. The image is built only by the learner's
// action here; a container that fell is started again only by theirs.
//
// A kit gradus may not use now — of the learner's own, not confirmed or not to be read, or gone
// (DECISIONS.md, entry 45) — has a card too, which says so and leads to the kit. Over an IDE that runs
// from the version confirmed earlier it is a strip, and the frame under it is not loaded again as the
// strip comes and goes: the learner's edits are in it.
//
// A failure of a kit of the learner's own — its build, or its container, which did not start when gradus
// checked the kit either — has the learner's actions of the kit's card in the chat (KitFailure.tsx).
import { createContext, Fragment, type ReactNode, useCallback, useContext, useEffect, useRef, useState } from 'react';

import './theme.css';
import './ide.css';
import {
    buildEnvironment as buildOnServer,
    type IDEState,
    type KitWhy,
    putBackKit,
    type Started,
    startIDE as startOnServer,
} from './api';
import { Output, Progress } from './Building';
import { useAction, useHeldFocus } from './environment';
import { useText } from './i18n';
import { EnvironmentImageIcon, EnvironmentStartingIcon, EnvironmentWarningIcon, WaitsIcon } from './icons';
import {
    causeSaid,
    comesAlone,
    crashedOf,
    type DockerSaid,
    factsOf,
    failedOf,
    kitSaid,
    noDockerSaid,
    noLimitsSaid,
    tailOf,
    unsupportedSaid,
    viewOf,
} from './ide';
import { Said, warned } from './KitCard';
import {
    BuildFailed,
    exampleFailureOf,
    type Failure,
    GiveButton,
    giveFailedOf,
    type PutBackKit,
    type Telling,
} from './KitFailure';
import { ownFolder } from './paths';

// What the frame of the kit's web interface may do (DECISIONS.md, entry 45), whose origin is not
// gradus's: allow-same-origin leaves it that origin of its own, where code-server keeps its state
// and its service worker. It may open a link in a tab of its own and save a file, and may neither
// take the tab from gradus nor open a dialog over it.
const SANDBOX =
    'allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox allow-downloads';

// What a browser gives a frame of another origin only by the page's leave: the clipboard, which the
// terminal's paste reads, and the layout of the learner's keyboard, by which code-server reads its keys.
const ALLOWED = 'clipboard-read; clipboard-write; keyboard-map';

/** Starts the IDE of the course with the id; by default on gradus's server. */
export type StartIDE = (id: string) => Promise<Started>;

/** Builds the image of the kit's containers; by default on gradus's server. */
export type BuildEnvironment = (kit: string) => Promise<Started>;

/** The path a show waits to open once the IDE runs, which a card of its state names. */
const Waiting = createContext<string | null>(null);

/**
 * The IDE of the lesson, or the card of its state; waiting is the path of the lesson's files the
 * learner asked to show while the IDE did not run (DECISIONS.md, entry 35, the paths of the lesson's
 * files), which each card says will open. `telling` is the tutor a failure of the course's kit is given to, null
 * where there is none, and `refused` is told that the kit, or the failure, is another by now than the card shows.
 */
export function IDE({
    waiting = null,
    ...props
}: {
    id: string;
    state: IDEState | null;
    start?: StartIDE;
    build?: BuildEnvironment;
    putBack?: PutBackKit;
    telling?: Telling | null;
    refused?: () => void;
    waiting?: string | null;
}) {
    return (
        <Waiting.Provider value={waiting}>
            <Area {...props} />
        </Waiting.Provider>
    );
}

function Area({
    id,
    state,
    start = startOnServer,
    build = buildOnServer,
    putBack = putBackKit,
    telling = null,
    refused = () => {},
}: {
    id: string;
    state: IDEState | null;
    start?: StartIDE;
    build?: BuildEnvironment;
    putBack?: PutBackKit;
    telling?: Telling | null;
    refused?: () => void;
}) {
    const t = useText();
    // The state shown: the stream's, or an answer's that came after it.
    const [shown, setShown] = useState<IDEState | null>(state);
    useEffect(() => {
        if (state !== null) {
            setShown(state);
        }
    }, [state]);
    const view = viewOf(shown);
    // The words of code-server, where the kit's web interface is it; general ones for another.
    const codeServer = (shown?.interface ?? state?.interface) === 'code-server';
    // What failed is said on the card it failed on, and goes with it.
    const [failure, setFailure] = useState<{ view: string; said: string } | null>(null);
    useEffect(() => {
        setFailure((was) => (was === null || was.view === view ? was : null));
    }, [view]);
    // A press of the learner's on its way: another asks nothing more.
    const pressed = useRef(false);

    const act = useCallback(async (action: () => Promise<Started>, failed: string, on: string) => {
        setFailure(null);
        try {
            const answer = await action();
            if (comesAlone(answer.state)) {
                setShown(answer.state);
            }
        } catch {
            setFailure({ view: on, said: failed });
        }
    }, []);
    const press = (action: () => Promise<Started>, failed: string) => async () => {
        if (pressed.current) {
            return;
        }
        pressed.current = true;
        try {
            await act(action, failed, view);
        } finally {
            pressed.current = false;
        }
    };
    const startContainer = press(() => start(id), t.ide.startFailed);
    // The image of the course's kit, which its state names (DECISIONS.md, entry 41).
    // An answer the card shows by itself is the image's alone, with no kit: the stream's names it.
    const kit = shown?.kit ?? state?.kit ?? '';
    const own = ownFolder(kit) !== null;
    const buildImage = press(() => build(kit), t.ide.buildFailed);

    // Once each time the image is built — the screen came with it so, or a build ended —, whatever
    // the learner pressed meanwhile.
    const asked = useRef(false);
    useEffect(() => {
        if (shown?.state !== 'built') {
            asked.current = false;
            return;
        }
        if (!asked.current) {
            asked.current = true;
            void act(() => start(id), t.ide.startFailed, 'starting');
        }
    }, [shown, act, start, id, t]);

    if (view === 'unknown' || shown === null) {
        return <section aria-label={t.ide.label} className="ide" />;
    }
    if (view === 'running' && shown.address) {
        return (
            <section aria-label={t.ide.label} className="ide ide-running">
                {/* There with nothing to say too: a reader of the screen says what comes into it. */}
                <div role="status" className="ide-strip-place">
                    {shown.why !== undefined && <KitStrip why={shown.why} kit={shown.kit ?? ''} />}
                    {shown.lacks?.includes('swap') && <Strip words={t.ide.noSwapLimit} />}
                </div>
                <iframe
                    key={shown.address}
                    className="ide-frame"
                    title={t.ide.label}
                    src={shown.address}
                    sandbox={SANDBOX}
                    allow={ALLOWED}
                />
            </section>
        );
    }
    const failed = failure?.view === view && (
        <p role="alert" className="ide-failure">
            {failure.said}
        </p>
    );
    const action = (label: string, onClick: () => void) => (
        <button type="button" className="ide-action" onClick={onClick}>
            {label}
        </button>
    );
    // A Docker no container starts on, for the reason said, which the learner has gradus ask again.
    const docker = ({ title, text, remedy, command }: DockerSaid) => (
        <Card icon={<EnvironmentWarningIcon />} title={title}>
            <p className="ide-text">{text}</p>
            <p className="ide-text">{remedy}</p>
            <code className="ide-command">{command}</code>
            {action(t.ide.checkAgain, () => void startContainer())}
            {failed}
            <p className="ide-note">{t.ide.chatWorks}</p>
        </Card>
    );
    switch (view) {
        case 'kit': {
            const why = shown.why ?? 'unconfirmed';
            const { title, text, name, action, href } = kitSaid(why, shown.kit ?? '', t.ide);
            return (
                <Card icon={<EnvironmentWarningIcon />} title={title} fault={why !== 'unconfirmed'}>
                    <p className="ide-text">
                        <Said text={text} name={name} />
                    </p>
                    <KitLink className="ide-action" href={href} words={action} />
                    <p className="ide-note">{t.ide.codeSafe}</p>
                </Card>
            );
        }
        case 'no-docker':
            return docker(noDockerSaid(t.ide));
        case 'unsupported':
            return docker(unsupportedSaid(shown.cause, t.ide));
        case 'no-limits':
            return docker(noLimitsSaid(shown.lacks ?? [], t.ide));
        case 'no-access':
            return (
                <Card icon={<EnvironmentWarningIcon />} title={t.ide.noAccess}>
                    <p className="ide-text">
                        {t.ide.noAccessText} <span className="ide-word">docker</span>.
                    </p>
                    <p className="ide-text">{t.ide.noAccessDo}</p>
                    <code className="ide-command">sudo usermod -aG docker $USER</code>
                    <p className="ide-note">{t.ide.noAccessNote}</p>
                    {action(t.ide.checkAgain, () => void startContainer())}
                    {failed}
                    <p className="ide-note">{t.ide.chatWorks}</p>
                </Card>
            );
        case 'not-built': {
            const hosts = shown.hosts ?? state?.hosts;
            return (
                <Card icon={<EnvironmentImageIcon />} title={t.ide.notBuilt}>
                    <p className="ide-text">
                        {`${(shown.build ?? state?.build)?.contents ?? t.ide.notBuiltKit} ${t.ide.notBuiltText}`}
                    </p>
                    {/* What the kit's wider boundary opens, after the words on the boundary (DECISIONS.md, entry 44). */}
                    {(shown.widen ?? state?.widen ?? []).map((name) => (
                        <p key={name} className="ide-text">
                            {t.widen[name]}
                        </p>
                    ))}
                    <dl className="ide-facts">
                        <dt>{t.ide.facts.build}</dt>
                        <dd>{t.ide.facts.buildValue}</dd>
                        {factsOf(shown.build ?? state?.build, t.ide).map(({ name, value }) => (
                            <Fragment key={name}>
                                <dt>{name}</dt>
                                <dd>{value}</dd>
                            </Fragment>
                        ))}
                    </dl>
                    {hosts !== undefined && hosts.length > 0 && (
                        <div className="ide-hosts">
                            <div className="ide-hosts-title">{t.ide.hosts}</div>
                            <dl className="ide-hosts-list">
                                {hosts.map(({ what, hosts }, i) => (
                                    // biome-ignore lint/suspicious/noArrayIndexKey: the lines are in kit.yaml's order, and two may share their words
                                    <Fragment key={i}>
                                        <dt>{what}</dt>
                                        <dd>{hosts.join(', ')}</dd>
                                    </Fragment>
                                ))}
                            </dl>
                        </div>
                    )}
                    {/* The exact versions and the checks of sums are of the kits of the binary: gradus checks none
                        of it in a kit of the learner's own, and says what its confirmation says (entry 45). */}
                    <p className="ide-note">{own ? `${t.ownKit.warn} ${warned(hosts ?? null, t)}` : t.ide.hostsNote}</p>
                    {action(t.ide.build, () => void buildImage())}
                    {failed}
                    <p className="ide-note">{t.ide.buildingNote}</p>
                </Card>
            );
        }
        case 'building':
            return (
                <Card icon={<EnvironmentImageIcon />} title={t.ide.building}>
                    <Progress state={shown} />
                    <Output lines={tailOf(shown.output)} />
                    <p className="ide-note">{t.ide.buildingText}</p>
                </Card>
            );
        case 'failed': {
            if (own) {
                return (
                    <Card icon={<EnvironmentWarningIcon />} title={t.ide.failed} fault>
                        <BuildFailed
                            kit={kit}
                            image={shown}
                            telling={telling}
                            server={{ build, putBack }}
                            onState={(next) => {
                                if (comesAlone(next)) {
                                    setShown(next);
                                }
                            }}
                            // The course's stream gives the state of the version that is back.
                            onReturned={() => {}}
                            onRefused={refused}
                        />
                        <p className="ide-note">{t.ide.chatWorks}</p>
                    </Card>
                );
            }
            const { said, lines } = failedOf(shown, t.ide);
            return (
                <Card icon={<EnvironmentWarningIcon />} title={t.ide.failed} fault>
                    <p className="ide-text">{said}</p>
                    <Output lines={lines} />
                    <p className="ide-text">{t.ide.failedText}</p>
                    {action(t.ide.buildAgain, () => void buildImage())}
                    {failed}
                    <p className="ide-note">{t.ide.chatWorks}</p>
                </Card>
            );
        }
        case 'crashed': {
            const { said, error } = crashedOf(shown, t.ide);
            const cause = causeSaid(shown, t.ide);
            const title = codeServer ? t.ide.fallen : t.ide.fallenOther;
            // The container did not start, and did not when gradus checked the kit either: the kit is at fault.
            // One that ran and fell later may have fallen by what the learner ran there, and one whose cause
            // gradus knows did not start for what the machine is.
            const never = own && cause === null && shown.ran !== true && shown.example?.state === 'no-start';
            const example = never ? exampleFailureOf(kit, shown) : null;
            if (
                example !== null &&
                telling !== null &&
                (shown.example?.output !== undefined || telling.given(example))
            ) {
                return (
                    <Card icon={<EnvironmentWarningIcon />} title={title} fault>
                        <p className="ide-text">{said}</p>
                        <Output lines={[...(shown.error ? [shown.error] : []), ...tailOf(shown.output)]} label={null} />
                        <NeverStarted failure={example} telling={telling} restart={startContainer} refused={refused} />
                        {failed}
                        <p className="ide-note">{t.ide.chatWorks}</p>
                    </Card>
                );
            }
            return (
                <Card icon={<EnvironmentWarningIcon />} title={title} fault>
                    <p className="ide-text">{cause === null ? said : `${said} ${cause.text}`}</p>
                    {cause === null && error !== null && <Output lines={[error]} label={null} />}
                    {cause !== null && (
                        <>
                            <Output lines={cause.lines} label={null} />
                            <p className="ide-text">{cause.remedy}</p>
                            <code className="ide-command">{cause.command}</code>
                        </>
                    )}
                    <p className="ide-text">{codeServer ? t.ide.fallenText : t.ide.fallenOtherText}</p>
                    {action(t.ide.restart, () => void startContainer())}
                    {failed}
                    <p className="ide-note">{t.ide.chatWorks}</p>
                </Card>
            );
        }
        default:
            // Starting, or about to start: the workbench replaces the card once code-server answers. A
            // start that failed — gradus stopping, the server not reached — is asked for again by the
            // learner: no state will come that asks for it.
            return (
                <Card icon={<EnvironmentStartingIcon />} title={t.ide.starting}>
                    <p className="ide-text">{codeServer ? t.ide.startingText : t.ide.startingOtherText}</p>
                    {failed}
                    {failed && action(t.ide.tryAgain, () => void startContainer())}
                </Card>
            );
    }
}

/**
 * What is said of a container of the course that never starts, by the check of its kit, and the learner's
 * actions: to give the tutor the failure of that check, unless it has it, and to start the container again.
 */
function NeverStarted({
    failure,
    telling,
    restart,
    refused,
}: {
    failure: Failure;
    telling: Telling;
    restart: () => Promise<void>;
    refused: () => void;
}) {
    const t = useText();
    const given = telling.given(failure);
    const { press, busy, failure: failed } = useAction(`${failure.at} ${given} ${telling.settled}`, () => {}, refused);
    const again = press(async () => {
        await restart();
        return null;
    }, t.ide.startFailed);
    return (
        <>
            <p className="ide-text">
                {`${t.kitFailure.crashed} ${given ? t.kitFailure.given : t.kitFailure.crashedNote}`}
            </p>
            <div className="kit-actions">
                {!given && (
                    <GiveButton
                        filled
                        muted={busy || telling.closed}
                        onClick={press(async () => {
                            await telling.give(failure);
                            return null;
                        }, giveFailedOf(t))}
                    />
                )}
                <button
                    type="button"
                    className="chat-card-button"
                    aria-disabled={busy}
                    onClick={busy ? undefined : () => void again()}
                >
                    {t.ide.restart}
                </button>
            </div>
            {failed !== null && (
                <p role="alert" className="ide-failure">
                    {failed}
                </p>
            )}
        </>
    );
}

/**
 * The way to the course's kit, or to the kits, in a tab of its own: the lesson keeps its IDE, with the
 * edits in it, and what is typed in its chat, and asks for the kit anew once the learner is back.
 */
function KitLink({ className, href, words }: { className: string; href: string; words: string }) {
    const t = useText();
    return (
        <a className={className} href={href} target="_blank" rel="noopener" title={t.ide.newTab}>
            {words}
        </a>
    );
}

/** Over an IDE that runs: that gradus may not use the course's kit now, and the way to it. */
function KitStrip({ why, kit }: { why: KitWhy; kit: string }) {
    const t = useText();
    const { title, action, href } = kitSaid(why, kit, t.ide);
    return (
        <Strip words={`${title}. ${t.ide.livesOn}`} fault={why !== 'unconfirmed'}>
            <KitLink className="ide-strip-link" href={href} words={action} />
        </Strip>
    );
}

/** A line over an IDE that runs, of a fault or not, with the way to what it is of, if it has one. */
function Strip({ words, fault = false, children }: { words: string; fault?: boolean; children?: ReactNode }) {
    return (
        <div className={fault ? 'ide-strip ide-strip-fault' : 'ide-strip'}>
            <WaitsIcon />
            <div className="ide-strip-words">
                <span className="ide-strip-text">{words}</span>
                {children}
            </div>
        </div>
    );
}

/**
 * A card of a state in the IDE's place: its mark, the name of the course's environment over its heading, and what
 * it says. An action that takes itself away leaves the focus at the heading.
 */
function Card({
    icon,
    title,
    fault = false,
    children,
}: {
    icon: ReactNode;
    title: string;
    fault?: boolean;
    children: ReactNode;
}) {
    const t = useText();
    const heading = useRef<HTMLHeadingElement>(null);
    const focus = useHeldFocus(heading);
    return (
        <section aria-label={t.ide.label} className="ide" {...focus}>
            <div className={fault ? 'ide-card ide-card-fault' : 'ide-card'}>
                <div className="ide-head">
                    {icon}
                    <div className="ide-names">
                        <div className="ide-label">{t.ide.environment}</div>
                        <h2 ref={heading} tabIndex={-1} className="ide-title">
                            {title}
                        </h2>
                    </div>
                </div>
                {children}
                <WaitingLine />
            </div>
        </section>
    );
}

/** That the file the learner asked to show opens once the IDE runs: its name, the last of its path. */
function WaitingLine() {
    const t = useText();
    const waiting = useContext(Waiting);
    if (waiting === null) {
        return null;
    }
    return (
        <p className="ide-note ide-waiting">
            {t.ide.opens} <code className="ide-word">{waiting.slice(waiting.lastIndexOf('/') + 1)}</code>
        </p>
    );
}
