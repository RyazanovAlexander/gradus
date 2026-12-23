// The kits, as the interface mockup draws them in draft/mockup/Kits.dc.html and, with the learner's own
// among them, in KitsOwn.dc.html (DECISIONS.md, entries 36, 41 and 45): the title, what a kit is, the
// filter of the kits — all of them, the learner's own, if there are any, and a button for each category
// with the number of its kits —, and a tile for each kit shown — its picture, which the server gives from
// the kit's own file and which names the kit, the kit's name its text, its categories, and what it is
// for, with no name over it —, the whole tile a link to the kit's page. A kit of the learner's own has a
// mark that says so, and a line when it waits to be confirmed, cannot be read or, confirmed, did not pass its
// own example, and beside the link, under the picture, the menu «…» that deletes it (KitDeletion.tsx); the words of it are drawn
// as text alone. The address names what is shown, so that the browser's back from a kit returns to it. The page only shows the kits: it creates no course and chooses no kit, which the model chooses; the
// action that creates a kit opens the start screen with the beginning of a request, since a kit is
// written in the chat of a course.
//
// The folder of the learner's kits is changed outside gradus, so the page asks anew each time the learner
// comes back to it, and never by a timer; what it shows stays until the answer, and without one.
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';

import './theme.css';
import './kits.css';
import './kitCard.css';
import { type KitList, type KitTile, kitPicture, listKits } from './api';
import { FolderFault, MarksFault } from './Faults';
import { type Text, useLanguage, useText } from './i18n';
import { OwnIcon, UnreadFolderIcon, WaitsIcon } from './icons';
import { KitDeletionDialog, type KitDeletionServer, KitMenu, kitDeletionServer } from './KitDeletion';
import { type Choice, categoriesOf, choiceAsked, isOwn, kitsOf, kitsPathOf, own } from './kitCategories';
import { kitPath, ownFolder, startPath } from './paths';
import { useReturns } from './returns';

/** Reads the kits; by default from gradus's server. */
export type ReadKits = () => Promise<KitList>;

type State = { kind: 'loading' } | { kind: 'ready'; list: KitList } | { kind: 'failed' };

/** The kit whose deletion is asked for: its place among the tiles shown, and the button of its menu. */
type Asked = { kit: KitTile; place: number; button: HTMLElement | null };

export function Kits({
    readKits = listKits,
    deletion = kitDeletionServer,
}: {
    readKits?: ReadKits;
    deletion?: KitDeletionServer;
}) {
    const t = useText();
    const { language } = useLanguage();
    const [state, setState] = useState<State>({ kind: 'loading' });
    // A page drawn with no browser, as the server's render of a test, has no address to read.
    const [asked, setAsked] = useState(() =>
        typeof window === 'undefined' ? null : choiceAsked(window.location.search),
    );

    // The answers are taken in the order they were asked for: an earlier one that comes later is passed over.
    const last = useRef(0);
    const read = useCallback(() => {
        last.current++;
        const mine = last.current;
        readKits().then(
            (list) => mine === last.current && setState({ kind: 'ready', list }),
            // What is shown stays when the server could not be reached: the next return asks again.
            () => mine === last.current && setState((was) => (was.kind === 'ready' ? was : { kind: 'failed' })),
        );
    }, [readKits]);
    useEffect(() => {
        read();
        return () => {
            last.current++;
        };
    }, [read]);
    useReturns(read);

    /** Shows the choice, and names it in the address in place of the one before. */
    const choose = (choice: Choice) => {
        setAsked(choice);
        window.history.replaceState(window.history.state, '', kitsPathOf(choice));
    };

    const [asks, setAsks] = useState<Asked | null>(null);
    // The focus of the tile deleted goes to the tile in its place, or the last one.
    const grid = useRef<HTMLUListElement>(null);
    const freed = useRef<number | null>(null);
    useLayoutEffect(() => {
        const tiles = grid.current?.children;
        if (freed.current !== null && tiles !== undefined) {
            tiles[Math.min(freed.current, tiles.length - 1)]?.querySelector('a')?.focus();
            freed.current = null;
        }
    });
    /** Drops the tile of the kit deleted at once, and asks what the kits are now. */
    const dropped = ({ kit, place }: Asked) => {
        setAsks(null);
        setState((was) =>
            was.kind === 'ready'
                ? { kind: 'ready', list: { ...was.list, kits: was.list.kits.filter(({ id }) => id !== kit.id) } }
                : was,
        );
        freed.current = place;
        read();
    };

    const list = state.kind === 'ready' ? state.list : null;
    const kits = list?.kits ?? [];
    const filters = categoriesOf(kits, language);
    const owned = kits.filter(isOwn).length;
    // A category no kit names, as an address of an older version may ask for, shows them all, and so does
    // the choice of the learner's own kits once there are none.
    const there = asked === own ? owned > 0 : filters.some(({ id }) => id === asked);
    const shown = there ? asked : null;

    return (
        <main className="kits">
            <div className="kits-column">
                <div className="kits-head">
                    <div className="kits-top">
                        <h1 className="kits-title">{t.kits.title}</h1>
                        <a className="kits-new" href={startPath(t.kits.createRequest)}>
                            {t.kits.create}
                        </a>
                    </div>
                    <div className="kits-line">{t.kits.line}</div>
                </div>
                {state.kind === 'failed' && (
                    <p role="alert" className="kits-note">
                        {t.kits.failed}
                    </p>
                )}
                {list?.fault !== undefined && <FolderFault fault={list.fault} />}
                {list?.marksFault !== undefined && <MarksFault fault={list.marksFault} />}
                {list !== null && (
                    <>
                        <fieldset aria-label={t.kits.categories} className="kits-filter">
                            <FilterButton
                                name={t.kits.all}
                                count={kits.length}
                                pressed={shown === null}
                                onClick={() => choose(null)}
                            />
                            {owned > 0 && (
                                <FilterButton
                                    name={t.kits.own}
                                    count={owned}
                                    pressed={shown === own}
                                    onClick={() => choose(own)}
                                    marked
                                />
                            )}
                            {filters.map((filter) => (
                                <FilterButton
                                    key={filter.id}
                                    name={filter.name}
                                    count={filter.count}
                                    pressed={shown === filter.id}
                                    onClick={() => choose(filter.id)}
                                />
                            ))}
                        </fieldset>
                        <ul ref={grid} aria-label={t.kits.list} className="kits-grid">
                            {kitsOf(kits, shown).map((kit, place) => (
                                <li key={kit.id}>
                                    <Tile kit={kit} />
                                    {isOwn(kit) && (
                                        <KitMenu
                                            name={kit.name}
                                            onDelete={(button) => setAsks({ kit, place, button })}
                                        />
                                    )}
                                </li>
                            ))}
                        </ul>
                    </>
                )}
                {asks !== null && (
                    <KitDeletionDialog
                        id={asks.kit.id}
                        name={asks.kit.name}
                        server={deletion}
                        closed={() => {
                            setAsks(null);
                            asks.button?.focus();
                            // A deletion that failed may have taken the kit out of use all the same.
                            read();
                        }}
                        deleted={() => dropped(asks)}
                    />
                )}
            </div>
        </main>
    );
}

/** The tile of a kit, a link to its page. */
function Tile({ kit }: { kit: KitTile }) {
    const t = useText();
    const unread = kit.standing === 'unreadable';
    const standing = standingOf(kit, t);
    return (
        <a className="kits-tile" href={kitPath(kit.id)}>
            <div className="kits-tile-art">
                {unread ? (
                    <div className="kits-tile-folder">
                        <UnreadFolderIcon />
                        {/* One text, as the board writes it: two are shaped apart. */}
                        <code className="kit-word">{`kits/${ownFolder(kit.id) ?? kit.id}`}</code>
                    </div>
                ) : (
                    <img alt={kit.name} src={kitPicture(kit.id, kit.hash)} />
                )}
                {isOwn(kit) && (
                    <span className="kits-tile-own">
                        <OwnIcon />
                        {t.ownKit.own}
                    </span>
                )}
            </div>
            <div className={isOwn(kit) ? 'kits-tile-text kits-tile-by-menu' : 'kits-tile-text'}>
                {kit.categories.length > 0 && (
                    <div className="kits-tile-categories">
                        {kit.categories.map((category) => (
                            <span key={category.id} className="kits-tile-category">
                                {category.name}
                            </span>
                        ))}
                    </div>
                )}
                <div className="kits-tile-purpose">{unread ? t.kits.unread : kit.purpose}</div>
                {standing !== null && (
                    <div className={standing.fault ? 'kits-tile-standing kits-tile-unread' : 'kits-tile-standing'}>
                        <WaitsIcon />
                        {standing.said}
                    </div>
                )}
            </div>
        </a>
    );
}

/**
 * What the tile of a kit of the learner's own says under what it is for: what the learner has to do before
 * the kit is used, and only then how its example ended, if it did not pass. Null for any other.
 */
function standingOf(kit: KitTile, t: Text): { said: string; fault: boolean } | null {
    switch (kit.standing) {
        case 'unreadable':
            return { said: t.ownKit.unread, fault: true };
        case 'unconfirmed':
            return { said: t.ownKit.waits, fault: false };
    }
    switch (kit.example) {
        case 'failed':
        case 'timeout':
            return { said: t.kits.exampleFailed, fault: true };
        case 'no-start':
            return { said: t.kits.noStart, fault: true };
        default:
            return null;
    }
}

/** A button of the filter: what it shows, how many kits, whether it is the one shown, and whether it has the mark of the learner's own. */
function FilterButton({
    name,
    count,
    pressed,
    onClick,
    marked = false,
}: {
    name: string;
    count: number;
    pressed: boolean;
    onClick: () => void;
    marked?: boolean;
}) {
    return (
        <button type="button" className="kits-filter-button" aria-pressed={pressed} onClick={onClick}>
            {marked && <OwnIcon />}
            {name}
            <span className="kits-filter-count">{count}</span>
        </button>
    );
}
