// The card the learner confirms a kit of their own by (DECISIONS.md, entry 45), as the interface mockup
// draws it in draft/mockup/KitOwn.dc.html: what changed since the version confirmed before; what the
// tutor will be able to run; what the build downloads and from where, as the kit says it, or that it does
// not say; the boundary of the container in gradus's words, with those of each name that widens it; every
// file of the kit, opened in its place; and, right over the action, that the build runs the kit's
// Dockerfile with a way to the network, and that gradus does not check what the kit says of it.
//
// The kit may be one the model wrote or one of a stranger, and it is not confirmed yet: its words are
// drawn as text alone, never as Markdown or HTML, and a character of a file that is not seen by its code.
// The card is as wide as its place, not as the window: the page of the kit (OwnKit.tsx), or the chat of the
// course whose tutor wrote it (ChatKit.tsx). It asks the server for nothing: its place gives it the contents
// of the files, and the action.
import { type ReactNode, useId, useMemo, useState } from 'react';

import './theme.css';
import './ide.css';
import './kits.css';
import './kitCard.css';
import type { OwnKitCard, OwnKitFile } from './api';
import { type Text, useLanguage, useText } from './i18n';
import { FileOpenIcon, WaitsIcon } from './icons';
import { factsOf } from './ide';
import { synopsis } from './Kit';
import { chunksOf, pieces } from './unseen';

/**
 * A text of the interface with a name in it — a folder, a file —, where the text has its last {}: the name is
 * drawn as code, and as text alone. The name of a kit in the text before it may hold {} too.
 */
export function Said({ text, name }: { text: string; name: string }) {
    const at = text.lastIndexOf('{}');
    return (
        <>
            {text.slice(0, at)}
            <code className="kit-word">{name}</code>
            {text.slice(at + 2)}
        </>
    );
}

/**
 * The picture of a kit gradus vouches for nothing in: an SVG of the kit's own in an image, where it runs no
 * script and loads nothing.
 */
export function KitPicture({ picture }: { picture: string }) {
    return (
        <div className="kit-own-picture">
            <img alt="" src={`data:image/svg+xml;charset=utf-8,${encodeURIComponent(picture)}`} />
        </div>
    );
}

/** What is said with a warning's mark: over the action of the card, or over the card. */
export function Warning({ children, alert = false }: { children: ReactNode; alert?: boolean }) {
    return (
        <div className="kit-warning" role={alert ? 'alert' : undefined}>
            <WaitsIcon size={20} />
            <div>{children}</div>
        </div>
    );
}

type Parts = {
    card: OwnKitCard;
    texts?: Record<string, string>;
    head: ReactNode;
    busy?: boolean;
    failure?: string | null;
    onConfirm: () => void;
};

/**
 * The card on the page of a kit: of the kit, with the contents of its files that are text, by their paths,
 * for those that can be opened. Its head is the page's; `failure` says that the action failed. While
 * `busy` the action does nothing.
 */
export function KitCard(parts: Parts) {
    const t = useText();
    return (
        <section aria-label={t.ownKit.label} className="kit-card kit-confirm">
            <KitParts {...parts} />
        </section>
    );
}

/**
 * The parts of the card, one under another, on the page and in the chat, whose own are `changes`, what is
 * said of the files the kit differs in from the version it replaces, and `more`, what stands beside the
 * action; and `folded`, the files the learner need not look for are under one line.
 */
export function KitParts({
    card,
    texts = {},
    head,
    busy = false,
    failure = null,
    onConfirm,
    changes,
    more,
    folded = false,
}: Parts & { changes?: ReactNode; more?: ReactNode; folded?: boolean }) {
    const t = useText();
    return (
        <div className="kit-confirm-parts">
            {head}
            {changes ?? (card.replaces !== null && <Changes changes={card.replaces} title={t.ownKit.changed} />)}
            <Commands card={card} />
            <Build card={card} />
            <Boundary card={card} />
            <Files card={card} texts={texts} folded={folded} />
            <Warning>
                <strong>{t.ownKit.warn}</strong>
                {` ${warned(card.hosts, t)}`}
            </Warning>
            <div className="kit-confirm-act">
                <div className="kit-confirm-buttons">
                    {/* A press begun on the card of other files confirms nothing: the action is another one by then. */}
                    <button
                        key={card.hash}
                        type="button"
                        className="ide-action"
                        aria-disabled={busy}
                        onClick={busy ? undefined : onConfirm}
                    >
                        {t.ownKit.confirm}
                    </button>
                    {more}
                </div>
                {failure !== null && (
                    <p role="alert" className="ide-failure">
                        {failure}
                    </p>
                )}
                <p className="kit-confirm-note">{t.ownKit.confirmNote}</p>
            </div>
        </div>
    );
}

/** What gradus says of the hosts of the build, by what the kit says of them: null if nothing. */
export function warned(hosts: readonly unknown[] | null, t: Text): string {
    if (hosts === null) {
        return t.ownKit.warnUnsaid;
    }
    return hosts.length === 0 ? t.ownKit.warnNothing : t.ownKit.warnNamed;
}

function Part({ title, children }: { title: string; children: ReactNode }) {
    const id = useId();
    return (
        <section aria-labelledby={id} className="kit-confirm-part">
            <h3 id={id} className="kit-confirm-title">
                {title}
            </h3>
            {children}
        </section>
    );
}

/** The files that differ from those of the version the kit replaces, under a title, with a note if there is one. */
export function Changes({
    changes,
    title,
    note,
}: {
    changes: NonNullable<OwnKitCard['replaces']>;
    title: ReactNode;
    note?: ReactNode;
}) {
    const t = useText();
    const lists = [
        { name: t.ownKit.edited, paths: changes.changed },
        { name: t.ownKit.added, paths: changes.added },
        { name: t.ownKit.removed, paths: changes.removed },
    ].filter(({ paths }) => paths.length > 0);
    return (
        <div className="kit-changes">
            <strong>{title}</strong>
            <dl>
                {lists.map(({ name, paths }) => (
                    <div key={name} className="kit-changes-line">
                        <dt>{name}</dt>
                        <dd>
                            {paths.map((path) => (
                                <code key={path} className="kit-word">
                                    {path}
                                </code>
                            ))}
                        </dd>
                    </div>
                ))}
            </dl>
            {note !== undefined && <p className="kit-confirm-note">{note}</p>}
        </div>
    );
}

/** What the tutor will be able to run, as a terminal prints it, or that it runs nothing. */
function Commands({ card }: { card: OwnKitCard }) {
    const t = useText();
    return (
        <Part title={t.ownKit.commands}>
            {card.commands.length === 0 ? (
                <p>{t.ownKit.noCommands}</p>
            ) : (
                <div className="kit-terminal kit-confirm-terminal">
                    {card.commands.map((command, i) => (
                        // biome-ignore lint/suspicious/noArrayIndexKey: the commands are in teacher.yaml's order, and two may share their words
                        <div key={i} className="kit-confirm-command">
                            <span className="kit-terminal-prompt">$</span>{' '}
                            <span className="kit-terminal-command">{command.run.join(' ')}</span>{' '}
                            <span className="kit-terminal-args">{synopsis(command, t)}</span>
                        </div>
                    ))}
                    <div className="kit-terminal-comment">{t.kit.eachRuns(t.kit.limit(card.limitSeconds))}</div>
                </div>
            )}
        </Part>
    );
}

/** What the build downloads and from where, its time and its size, as the kit says them. */
function Build({ card }: { card: OwnKitCard }) {
    const t = useText();
    const { language } = useLanguage();
    const facts = factsOf(
        {
            time: card.build.time[language],
            download: card.build.download[language],
            disk: card.build.disk[language],
        },
        t.ide,
    );
    const hosts = card.hosts ?? [];
    return (
        <Part title={t.ownKit.build}>
            {card.hosts === null && <p>{t.ownKit.noHosts}</p>}
            {card.hosts?.length === 0 && <p>{t.ownKit.noDownloads}</p>}
            {hosts.length > 0 && (
                <dl className="ide-hosts-list">
                    {hosts.map(({ what, hosts }, i) => (
                        // biome-ignore lint/suspicious/noArrayIndexKey: the lines are in kit.yaml's order, and two may share their words
                        <div key={i} className="kit-confirm-host">
                            <dt>{what[language]}</dt>
                            <dd>{hosts.join(', ')}</dd>
                        </div>
                    ))}
                </dl>
            )}
            {facts.length > 0 && (
                <div className="kit-confirm-facts">
                    {facts.map(({ name, value }) => (
                        <span key={name}>
                            <span className="kit-confirm-fact">{name}</span>
                            {` ${value}`}
                        </span>
                    ))}
                </div>
            )}
            {(hosts.length > 0 || facts.length > 0) && <p className="kit-confirm-note">{t.ownKit.says}</p>}
        </Part>
    );
}

/** The boundary of the container, and what the kit asks beyond it, in gradus's own words (entry 44). */
function Boundary({ card }: { card: OwnKitCard }) {
    const t = useText();
    return (
        <Part title={t.ownKit.boundary}>
            <p>{t.ownKit.boundaryText}</p>
            {card.widen.length > 0 && (
                <div className="kit-widened">
                    <strong>{t.ownKit.widened}</strong>
                    {card.widen.map((name) => (
                        <p key={name}>{t.widen[name]}</p>
                    ))}
                </div>
            )}
        </Part>
    );
}

/**
 * Every file of the kit, one that is text opened in its place. Folded, its Dockerfile, which the build runs,
 * and the files with characters not seen stay in sight, and the others are under one line with their number
 * and size.
 */
function Files({ card, texts, folded }: { card: OwnKitCard; texts: Record<string, string>; folded: boolean }) {
    const t = useText();
    const inSight = (file: OwnKitFile) => !folded || file.path === 'image/Dockerfile' || file.unseen;
    const rest = card.files.filter((file) => !inSight(file));
    const line = (file: OwnKitFile) => (
        <File
            key={file.path}
            file={file}
            mark={
                card.replaces?.added.includes(file.path)
                    ? t.ownKit.fileNew
                    : card.replaces?.changed.includes(file.path)
                      ? t.ownKit.fileChanged
                      : null
            }
            text={file.text && Object.hasOwn(texts, file.path) ? texts[file.path] : undefined}
        />
    );
    return (
        <Part title={t.ownKit.files}>
            <div className="kit-files">
                {card.files.filter(inSight).map(line)}
                {rest.length > 0 && (
                    <details className="kit-file kit-files-rest">
                        <summary className="kit-file-line">
                            <FileOpenIcon />
                            <span className="kit-file-name kit-files-more">{t.chatKit.moreFiles(rest.length)}</span>
                            <span className="kit-file-size">
                                {t.ownKit.size(rest.reduce((sum, { size }) => sum + size, 0))}
                            </span>
                        </summary>
                        {rest.map(line)}
                    </details>
                )}
            </div>
        </Part>
    );
}

function File({ file, mark, text }: { file: OwnKitFile; mark: string | null; text: string | undefined }) {
    const t = useText();
    const [open, setOpen] = useState(false);
    const line = (
        <>
            <span className="kit-file-name">
                <code className="kit-word">{file.path}</code>
                {mark !== null && <span className="kit-file-mark">{mark}</span>}
                {file.unseen && <span className="kit-file-mark kit-file-unseen">{t.ownKit.fileUnseen}</span>}
                {!file.text && <span className="kit-file-mark kit-file-binary">{t.ownKit.fileNotText}</span>}
            </span>
            <span className="kit-file-size">{t.ownKit.size(file.size)}</span>
        </>
    );
    if (text === undefined) {
        return (
            <div className="kit-file">
                <div className="kit-file-line kit-file-closed">{line}</div>
            </div>
        );
    }
    return (
        <details className="kit-file" onToggle={(event) => setOpen(event.currentTarget.open)}>
            <summary className="kit-file-line">
                <FileOpenIcon />
                {line}
            </summary>
            {/* Drawn once it is opened: a kit holds up to 1 MB of them. */}
            {open && (
                <>
                    {file.unseen && <p className="kit-file-note">{t.ownKit.unseenNote}</p>}
                    <Contents path={file.path} text={text} />
                </>
            )}
        </details>
    );
}

/** The contents of a file, each character that is not seen by its code. */
function Contents({ path, text }: { path: string; text: string }) {
    const chunks = useMemo(() => chunksOf(text).map(pieces), [text]);
    // The contents scroll in a box of their own with nothing in it to focus, and the learner reads them
    // before they confirm the kit, so the box takes the focus itself. Chromium and Firefox give it to
    // such a box unasked, WebKit does not. SonarCloud's rule against it, typescript:S6845, is silenced
    // on this line.
    return (
        <section
            aria-label={path}
            className="kit-file-text"
            // biome-ignore lint/a11y/noNoninteractiveTabindex: the contents scroll, and the keyboard reaches them
            tabIndex={0} // NOSONAR: the box scrolls, see above
        >
            {chunks.map((chunk, i) => (
                // biome-ignore lint/suspicious/noArrayIndexKey: the pieces are of one text, drawn whole
                <pre key={i}>
                    {chunk.map((piece, j) =>
                        piece.unseen ? (
                            // biome-ignore lint/suspicious/noArrayIndexKey: the pieces are of one text, drawn whole
                            <mark key={j}>{piece.text}</mark>
                        ) : (
                            piece.text
                        ),
                    )}
                </pre>
            ))}
        </section>
    );
}
