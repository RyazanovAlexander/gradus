// The page of a kit built into gradus, as the interface mockup draws it in draft/mockup/Kit.dc.html
// (DECISIONS.md, entry 36): the way back to the kits, the kit's name, what it is for and its
// description, from the kit's file; its environment, a diagram of layers — this machine, Docker with
// the state of the image of the courses' containers, built or not, as gradus says when the page
// opens, with no action that builds it, and the course's container, in which the image's layers
// hold the steps of the image, in order, the versions among them —; and what the tutor may run, a
// synopsis of each command with the flags it takes and whether paths may follow them, and their
// limit of time. The words the kit's data does not hold — the frames, the layers, what the synopsis
// means — are the board's.
import { type ReactNode, useEffect, useState } from 'react';

import './theme.css';
import './kits.css';
import { getEnvironment, getKit, type IDEState, type Kit, type KitCommand, type KitLayer, KitNotFound } from './api';
import { type Text, useText } from './i18n';
import {
    BackIcon,
    CheckIcon,
    KitArrowDownIcon,
    KitBrowserIcon,
    KitCacheIcon,
    KitContainerIcon,
    KitDockerIcon,
    KitFolderIcon,
    KitGradusIcon,
    KitIDEIcon,
    KitLockIcon,
    KitMachineIcon,
    KitNoNetworkIcon,
    KitShieldIcon,
    KitSystemIcon,
    KitToolchainIcon,
    KitToolsIcon,
} from './icons';
import { kitsPath } from './paths';

/** Reads the kit with the id, and the state of the image; by default from gradus's server. */
export type ReadKit = (id: string) => Promise<Kit>;
export type ReadEnvironment = () => Promise<IDEState>;

type State = { kind: 'loading' } | { kind: 'ready'; kit: Kit } | { kind: 'missing' } | { kind: 'failed' };

/** The state of the image as the page shows it: built, not built, or not known, while it is read or when it cannot be. */
type Image = 'built' | 'not-built' | null;

export function KitPage({
    id,
    readKit = getKit,
    readEnvironment = getEnvironment,
}: {
    id: string;
    readKit?: ReadKit;
    readEnvironment?: ReadEnvironment;
}) {
    const t = useText();
    const [state, setState] = useState<State>({ kind: 'loading' });
    const [image, setImage] = useState<Image>(null);

    useEffect(() => {
        let current = true;
        readKit(id).then(
            (kit) => current && setState({ kind: 'ready', kit }),
            (error: unknown) => current && setState({ kind: error instanceof KitNotFound ? 'missing' : 'failed' }),
        );
        // Built is the state built; any other, a build under way among them, is not (DECISIONS.md, entry 36).
        readEnvironment().then(
            (environment) => current && setImage(environment.state === 'built' ? 'built' : 'not-built'),
            () => {},
        );
        return () => {
            current = false;
        };
    }, [id, readKit, readEnvironment]);

    return (
        <main className="kit">
            <div className="kit-column">
                <div className="kit-head">
                    <a className="kit-back" href={kitsPath}>
                        <BackIcon />
                        <span>{t.kit.back}</span>
                    </a>
                    {state.kind === 'ready' && (
                        <>
                            <h1 className="kit-title">{state.kit.name}</h1>
                            <div className="kit-purpose">{state.kit.purpose}</div>
                        </>
                    )}
                    {state.kind === 'missing' && <p className="kit-note">{t.kit.missing}</p>}
                    {state.kind === 'failed' && (
                        <p role="alert" className="kit-note">
                            {t.kit.failed}
                        </p>
                    )}
                </div>
                {state.kind === 'ready' && <KitBody kit={state.kit} image={image} />}
            </div>
        </main>
    );
}

/**
 * The layers of the diagram from the top, each with its icon and its name, in the words given: the
 * toolchain's is the kit's own name.
 */
const layersOf = (t: Text): { layer: KitLayer; icon: ReactNode; name: (kit: Kit) => string }[] => [
    { layer: 'ide', icon: <KitIDEIcon />, name: () => 'IDE' },
    { layer: 'tools', icon: <KitToolsIcon />, name: () => t.kit.tools },
    { layer: 'toolchain', icon: <KitToolchainIcon />, name: (kit) => kit.name },
    { layer: 'system', icon: <KitSystemIcon />, name: () => t.kit.system },
];

function KitBody({ kit, image }: { kit: Kit; image: Image }) {
    const t = useText();
    return (
        <>
            <p className="kit-description">{kit.description}</p>
            <section aria-label={t.kit.environmentLabel} className="kit-card">
                <h2 className="kit-card-title">{t.kit.environment}</h2>
                <p>{t.kit.environmentLine}</p>
                <Diagram kit={kit} image={image} />
            </section>
            <section aria-label={t.kit.runsLabel} className="kit-card">
                <h2 className="kit-card-title">{t.kit.runs}</h2>
                <p>{t.kit.runsLine}</p>
                <Synopsis kit={kit} />
                {/* The words after each code one text, as the board writes them: two are shaped apart. */}
                <div className="kit-legend">
                    <span>
                        <code>[ ]</code>
                        {` — ${t.kit.optional}`}
                    </span>
                    <span>
                        <code>=…</code>
                        {` — ${t.kit.withValue} `}
                        <code>-count=1</code>
                    </span>
                    <span>
                        <code>{t.kit.paths}</code>
                        {` — ${t.kit.pathsMean}`}
                    </span>
                </div>
            </section>
        </>
    );
}

/**
 * The diagram of the environment: the browser over the frames of this machine, of Docker, with the
 * state of the image, and of the course's container, in which the layers that hold a step lie from
 * the top, each step on its layer in the Dockerfile's order; what is mounted under the layers, and
 * gradus and the course's folder under Docker.
 */
function Diagram({ kit, image }: { kit: Kit; image: Image }) {
    const t = useText();
    return (
        <div className="kit-diagram">
            <div className="kit-browser">
                <span className="kit-actor">
                    <KitBrowserIcon />
                    {t.kit.browser}
                </span>
                <KitArrowDownIcon />
            </div>
            <div className="kit-frame kit-machine">
                <div className="kit-frame-head">
                    <span className="kit-frame-name">
                        <KitMachineIcon />
                        {t.kit.machine}
                    </span>
                </div>
                <div className="kit-frame kit-docker">
                    <div className="kit-frame-head">
                        <span className="kit-frame-name">
                            <KitDockerIcon />
                            Docker
                        </span>
                        {image === 'built' && (
                            <span className="kit-chip">
                                <CheckIcon />
                                <span>{t.kit.built}</span>
                            </span>
                        )}
                        {image === 'not-built' && (
                            <span className="kit-chip">
                                <span>{t.kit.notBuilt}</span>
                            </span>
                        )}
                    </div>
                    <div className="kit-frame kit-container">
                        <div className="kit-frame-head">
                            <span className="kit-frame-name">
                                <KitContainerIcon />
                                {t.kit.container}
                            </span>
                            <span className="kit-guard">
                                <KitNoNetworkIcon />
                                {t.kit.noNetwork}
                            </span>
                            <span className="kit-guard">
                                <KitLockIcon />
                                {t.kit.readOnly}
                            </span>
                            <span className="kit-guard">
                                <KitShieldIcon />
                                {t.kit.noRoot}
                            </span>
                        </div>
                        <ul aria-label={t.kit.layers} className="kit-layers">
                            {layersOf(t).map(({ layer, icon, name }) => {
                                const steps = kit.steps.filter((step) => step.layer === layer);
                                return (
                                    steps.length > 0 && (
                                        <li key={layer} className={`kit-layer kit-layer-${layer}`}>
                                            <span className="kit-layer-name">
                                                {icon}
                                                {name(kit)}
                                            </span>
                                            <ul className="kit-blocks">
                                                {steps.map((step, i) => (
                                                    // biome-ignore lint/suspicious/noArrayIndexKey: the steps are in the Dockerfile's order, and two may share a name
                                                    <li key={i} className="kit-block">
                                                        {step.name}
                                                    </li>
                                                ))}
                                            </ul>
                                        </li>
                                    )
                                );
                            })}
                        </ul>
                        <div className="kit-frame-foot">
                            <span className="kit-block kit-dim">
                                <KitFolderIcon />
                                {t.kit.workspaceMount}
                            </span>
                            <span className="kit-block kit-dim">
                                <KitCacheIcon />
                                {t.kit.cacheMount(kit.name)}
                            </span>
                        </div>
                    </div>
                </div>
                <div className="kit-frame-foot">
                    <span className="kit-block">
                        <KitGradusIcon />
                        gradus
                    </span>
                    <span className="kit-block">
                        <KitFolderIcon />
                        {t.kit.workspace}
                    </span>
                </div>
            </div>
        </div>
    );
}

/**
 * The arguments of a command as its synopsis gives them: each flag in brackets, one that takes a
 * value with an ellipsis for it, and the paths last, if they may follow.
 */
function synopsis(command: KitCommand, t: Text): ReactNode[] {
    // Each part is kept whole on its line: a long line breaks between the parts, not in a flag.
    const parts: ReactNode[] = command.flags.map((flag, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: the flags are in teacher.yaml's order, and may repeat
        <span key={i} className="kit-terminal-part">
            {flag.endsWith('=') ? (
                <>
                    {/* One text, as the board writes it: two texts put the glyphs apart by a fraction of a pixel. */}
                    {`[${flag}`}
                    <span className="kit-terminal-value">…</span>]
                </>
            ) : (
                `[${flag}]`
            )}
        </span>
    ));
    if (command.paths) {
        parts.push(
            <span key="paths" className="kit-terminal-part kit-terminal-value">
                {t.kit.pathsArgument}
            </span>,
        );
    }
    return parts.flatMap((part, i) => (i === 0 ? [part] : [' ', part]));
}

/** What the tutor may run, as a terminal prints it: a line for each command, and its limit under them. */
function Synopsis({ kit }: { kit: Kit }) {
    const t = useText();
    return (
        <div className="kit-terminal">
            <div className="kit-terminal-lines">
                {kit.commands.map((command, i) => (
                    // biome-ignore lint/suspicious/noArrayIndexKey: the commands are in teacher.yaml's order, and two may share their words
                    <div key={i} className="kit-terminal-line">
                        <span className="kit-terminal-prompt">$</span>
                        <span className="kit-terminal-command">{command.run.join(' ')}</span>
                        <span className="kit-terminal-args">{synopsis(command, t)}</span>
                    </div>
                ))}
                <div className="kit-terminal-comment">{t.kit.eachRuns(t.kit.limit(kit.limitSeconds))}</div>
            </div>
        </div>
    );
}
