// The card the learner confirms a kit of their own by (DECISIONS.md, entry 45), as the interface mockup
// draws it in draft/mockup/KitOwn.dc.html: what changed since the version confirmed before; what the
// tutor will be able to run; what the build downloads and from where, as the kit says it, or that it does
// not say; the boundary of the container in gradus's words, with those of each name that widens it; every
// file of the kit, opened in its place; and, right over the action, that the build runs the kit's
// Dockerfile with a way to the network, and that gradus does not check what the kit says of it.
//
// The kit may be one the model wrote or one of a stranger, and it is not confirmed yet: its words are
// drawn as text alone, never as Markdown or HTML, and a character of a file that is not seen by its code.
// The card is as wide as its place, not as the window. It asks the server for nothing: its place gives it
// the contents of the files, and the action.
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
 * A text of the interface with a name in it — a folder, a file —, where the text has {}: the name is
 * drawn as code, and as text alone.
 */
export function Said({ text, name }: { text: string; name: string }) {
    const [before = '', after = ''] = text.split('{}');
    return (
        <>
            {before}
            <code className="kit-word">{name}</code>
            {after}
        </>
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

/**
 * The card: of the kit, with the contents of its files that are text, by their paths, for those that can
 * be opened. Its head is its place's, the page's or the chat's; so are `more`, what stands beside the
 * action, and `failure`, that the action failed. While `busy` the action does nothing.
 */
export function KitCard({
    card,
    texts = {},
    head,
    busy = false,
    failure = null,
    more,
    onConfirm,
}: {
    card: OwnKitCard;
    texts?: Record<string, string>;
    head: ReactNode;
    busy?: boolean;
    failure?: string | null;
    more?: ReactNode;
    onConfirm: () => void;
}) {
    const t = useText();
    return (
        <section aria-label={t.ownKit.label} className="kit-card kit-confirm">
            <div className="kit-confirm-parts">
                {head}
                {card.replaces !== null && <Changes changes={card.replaces} />}
                <Commands card={card} />
                <Build card={card} />
                <Boundary card={card} />
                <Files card={card} texts={texts} />
                <Warning>
                    <strong>{t.ownKit.warn}</strong> {warned(card.hosts, t)}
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
        </section>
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

/** The files that differ from those the learner confirmed before. */
function Changes({ changes }: { changes: NonNullable<OwnKitCard['replaces']> }) {
    const t = useText();
    const lists = [
        { name: t.ownKit.edited, paths: changes.changed },
        { name: t.ownKit.added, paths: changes.added },
        { name: t.ownKit.removed, paths: changes.removed },
    ].filter(({ paths }) => paths.length > 0);
    return (
        <div className="kit-changes">
            <strong>{t.ownKit.changed}</strong>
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

/** Every file of the kit, one that is text opened in its place. */
function Files({ card, texts }: { card: OwnKitCard; texts: Record<string, string> }) {
    const t = useText();
    return (
        <Part title={t.ownKit.files}>
            <div className="kit-files">
                {card.files.map((file) => (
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
                ))}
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
    return (
        // biome-ignore lint/a11y/noNoninteractiveTabindex: the contents scroll, and the keyboard reaches them
        <section aria-label={path} className="kit-file-text" tabIndex={0}>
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
