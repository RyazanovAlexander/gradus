// The page of a kit built into gradus, as the interface mockup draws it in draft/mockup/Kit.dc.html
// (DECISIONS.md, entries 36 and 41): the way back to the kits, the kit's name, what it is for and
// its description, from the kit's file; its examples of courses, a card for each, whose action
// opens the start screen with its request in the field, to edit and send — it creates no course —;
// its environment — the state of the image of the courses' containers, built or not, as gradus says
// when the page opens, with no action that builds it, by the heading, and the kit's own description
// of its environment, if it has one, drawn as the chat draws the tutor's words when it is Markdown,
// framed when it is HTML —; and what the tutor may run, a synopsis of each command with the flags
// it takes and whether paths may follow them, and their limit of time. The words the kit's data
// does not hold — the headings, the quotes of a request, the sentence on the image, what the
// synopsis means — are the board's.
import { type ReactNode, useEffect, useId, useRef, useState } from 'react';

import './theme.css';
import './kits.css';
import { getEnvironment, getKit, type IDEState, type Kit, type KitCommand, KitNotFound, kitEnvironment } from './api';
import { type Text, useLanguage, useText } from './i18n';
import { BackIcon, CheckIcon } from './icons';
import { kitsBack } from './kitCategories';
import { Markdown } from './Markdown';
import { kitsPath, startPath } from './paths';
import { pageTheme } from './theme';

/** Reads the kit with the id, and the state of its image; by default from gradus's server. */
export type ReadKit = (id: string) => Promise<Kit>;
export type ReadEnvironment = (kit: string) => Promise<IDEState>;
/** The address of the description of the kit's environment in HTML; by default gradus's. */
export type EnvironmentAddress = (id: string) => string;

type State = { kind: 'loading' } | { kind: 'ready'; kit: Kit } | { kind: 'missing' } | { kind: 'failed' };

/** The state of the image as the page shows it: built, not built, or not known, while it is read or when it cannot be. */
export type Image = 'built' | 'not-built' | null;

export function KitPage({
    id,
    readKit = getKit,
    readEnvironment = getEnvironment,
    environmentAddress = kitEnvironment,
}: {
    id: string;
    readKit?: ReadKit;
    readEnvironment?: ReadEnvironment;
    environmentAddress?: EnvironmentAddress;
}) {
    const t = useText();
    const [state, setState] = useState<State>({ kind: 'loading' });
    const [image, setImage] = useState<Image>(null);
    // The way back keeps the category the page of kits showed, which its address names.
    const [back] = useState(() =>
        typeof window === 'undefined' ? kitsPath : kitsBack(document.referrer, window.location.origin),
    );

    useEffect(() => {
        let current = true;
        readKit(id).then(
            (kit) => current && setState({ kind: 'ready', kit }),
            (error: unknown) => current && setState({ kind: error instanceof KitNotFound ? 'missing' : 'failed' }),
        );
        // Built is the state of the kit's own image built; any other, a build under way among them, is
        // not (DECISIONS.md, entries 36 and 41).
        readEnvironment(id).then(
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
                    <a className="kit-back" href={back}>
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
                {state.kind === 'ready' && (
                    <KitBody kit={state.kit} image={image} environmentAddress={environmentAddress} />
                )}
            </div>
        </main>
    );
}

function KitBody({
    kit,
    image,
    environmentAddress,
}: {
    kit: Kit;
    image: Image;
    environmentAddress: EnvironmentAddress;
}) {
    const t = useText();
    return (
        <>
            <p className="kit-description">{kit.description}</p>
            <Examples kit={kit} />
            <section aria-label={t.kit.environmentLabel} className="kit-card">
                <div className="kit-card-head">
                    <h2 className="kit-card-title">{t.kit.environment}</h2>
                    <Built image={image} />
                </div>
                <p>{t.kit.environmentLine}</p>
                <Described kit={kit} environmentAddress={environmentAddress} />
            </section>
            <Runs kit={kit} />
        </>
    );
}

/** That the image is built on this machine, in the words `said` if they are given, or not yet; nothing while it is not known. */
export function Built({ image, said }: { image: Image; said?: string | undefined }) {
    const t = useText();
    if (image === null) {
        return null;
    }
    return (
        <span className="kit-chip">
            {image === 'built' && <CheckIcon />}
            <span>{image === 'built' ? (said ?? t.kit.built) : t.kit.notBuilt}</span>
        </span>
    );
}

/** What the kit's wider boundary opens, and the kit's own description of its environment, if it has one. */
export function Described({ kit, environmentAddress }: { kit: Kit; environmentAddress: EnvironmentAddress }) {
    const t = useText();
    const { language } = useLanguage();
    return (
        <>
            {/* In gradus's words, not the kit's (DECISIONS.md, entry 44). */}
            {kit.widen.map((name) => (
                <p key={name}>{t.widen[name]}</p>
            ))}
            {kit.environment?.form === 'markdown' && (
                <Markdown text={kit.environment.text} className="kit-environment" />
            )}
            {/* A frame of its own for each kit and language: the document is in the language of the interface. */}
            {kit.environment?.form === 'html' && (
                <EnvironmentFrame key={`${kit.id} ${language}`} src={environmentAddress(kit.id)} />
            )}
        </>
    );
}

/** What the tutor may run, with what the synopsis means; nothing for a kit of no command (DECISIONS.md, entry 41). */
export function Runs({ kit }: { kit: Kit }) {
    const t = useText();
    if (kit.commands.length === 0) {
        return null;
    }
    return (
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
    );
}

/**
 * The examples of courses on the kit, a card for each: its level, its title, its request, its topics,
 * and the link that opens the start screen with the request in its field, which a reader of the
 * screen hears with the title of its course; nothing for a kit of no example.
 */
export function Examples({ kit }: { kit: Kit }) {
    const t = useText();
    const id = useId();
    if (kit.examples.length === 0) {
        return null;
    }
    return (
        <section aria-label={t.kit.courses} className="kit-card">
            <h2 className="kit-card-title">{t.kit.courses}</h2>
            <p>{t.kit.coursesLine}</p>
            <ul aria-label={t.kit.examples} className="kit-examples">
                {kit.examples.map((example, i) => (
                    // biome-ignore lint/suspicious/noArrayIndexKey: the examples are in kit.yaml's order, and two may share their words
                    <li key={i} className="kit-example">
                        <span className="kit-example-level">{example.level}</span>
                        <h3 id={`${id}-${i}`} className="kit-example-title">
                            {example.title}
                        </h3>
                        <p className="kit-example-request">{t.kit.quoted(example.request)}</p>
                        <ul aria-label={t.kit.topics} className="kit-example-topics">
                            {example.topics.map((topic, j) => (
                                // biome-ignore lint/suspicious/noArrayIndexKey: the topics are in kit.yaml's order, and may repeat
                                <li key={j}>{topic}</li>
                            ))}
                        </ul>
                        <a
                            className="kit-example-start"
                            href={startPath(example.request)}
                            aria-describedby={`${id}-${i}`}
                        >
                            {t.kit.start}
                        </a>
                    </li>
                ))}
            </ul>
        </section>
    );
}

/**
 * Gives the document of a kit's description the theme of the interface (DECISIONS.md, entry 41): the
 * theme as data-theme on its root, and every colour of the interface, the custom properties of the
 * page's root, with its colour scheme, as a style at the end of its head, so that the frame stays as
 * clear as the card under it. It never scrolls: the frame is as tall as it. The document runs no
 * script; the page, of the same origin, dresses it.
 */
export function dress(document: Document): void {
    const look = getComputedStyle(window.document.documentElement);
    const declarations = [`color-scheme: ${look.colorScheme || 'normal'}`, 'overflow: hidden'];
    for (const name of Array.from(look)) {
        if (name.startsWith('--')) {
            declarations.push(`${name}: ${look.getPropertyValue(name).trim()}`);
        }
    }
    document.documentElement.dataset.theme = pageTheme();
    let style = document.getElementById(dressing);
    if (!style) {
        style = document.createElement('style');
        style.id = dressing;
        (document.head ?? document.documentElement).appendChild(style);
    }
    // In a layer of its own, under the kit's own styles: a variable the kit names as the interface
    // does is the kit's.
    style.textContent = `@layer gradus { :root { ${declarations.join('; ')}; } }`;
}

/** The id of the style dress puts into the document of a kit's description. */
const dressing = 'gradus-theme';

/**
 * The description of a kit's environment in HTML: the kit's own document, in a frame of the
 * interface's origin that runs no script, its policy the server's. Once it is loaded the page dresses
 * it in the theme, again whenever the theme changes, and gives the frame the height of the document,
 * whenever that changes — the window narrowed, say —; until then the frame is not seen.
 */
function EnvironmentFrame({ src }: { src: string }) {
    const t = useText();
    const frame = useRef<HTMLIFrameElement>(null);
    const [height, setHeight] = useState<number | null>(null);

    useEffect(() => {
        const iframe = frame.current;
        if (!iframe) {
            return;
        }
        let sizing: ResizeObserver | undefined;
        let ready = false;
        const loaded = () => {
            const document = iframe.contentDocument;
            if (!document) {
                // Not the kit's document — a page of the browser's own, of another origin —: nothing
                // to dress or to show, and the frame takes no room.
                setHeight(0);
                return;
            }
            ready = true;
            dress(document);
            const root = document.documentElement;
            // The document resized — by the width of the window, say —, the frame takes its height.
            const measure = () => setHeight(root.getBoundingClientRect().height);
            sizing?.disconnect();
            sizing = new ResizeObserver(measure);
            sizing.observe(root);
            measure();
        };
        // The theme changes in place, on <html data-theme> of the page.
        const theming = new MutationObserver(() => {
            if (ready && iframe.contentDocument) {
                dress(iframe.contentDocument);
            }
        });
        theming.observe(window.document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
        iframe.addEventListener('load', loaded);
        // The document may have loaded before this ran.
        const document = iframe.contentDocument;
        if (document?.readyState === 'complete' && document.URL !== 'about:blank') {
            loaded();
        }
        return () => {
            iframe.removeEventListener('load', loaded);
            theming.disconnect();
            sizing?.disconnect();
        };
    }, []);

    return (
        <iframe
            ref={frame}
            className="kit-environment-frame"
            title={t.kit.environmentFrame}
            src={src}
            sandbox="allow-same-origin"
            referrerPolicy="no-referrer"
            style={height === null ? { visibility: 'hidden' } : { height }}
        />
    );
}

/**
 * The arguments of a command as its synopsis gives them: each flag in brackets, one that takes a
 * value with an ellipsis for it, and the paths last, if they may follow; and after them, as a comment
 * of the terminal, that the command only reads, if it does.
 */
export function synopsis(command: KitCommand, t: Text): ReactNode[] {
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
    if (command.reads === true) {
        parts.push(
            <span key="reads" className="kit-terminal-part kit-terminal-value">
                {t.kit.onlyReads}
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
