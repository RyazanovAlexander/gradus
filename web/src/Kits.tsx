// The kits built into gradus, as the interface mockup draws them in draft/mockup/Kits.dc.html
// (DECISIONS.md, entries 36 and 41): the title, what a kit is, the filter of the kits by their
// categories — all of them, and a button for each category with the number of its kits —, and a
// tile for each kit shown — its picture, which the server gives from the kit's own file and which
// names the kit, the kit's name its text, its categories, and what it is for, with no name over it
// —, the whole tile a link to the kit's page. The address names the category shown, so that the
// browser's back from a kit returns to it. The page only shows the kits: it creates no course and
// chooses no kit, which the model chooses.
import { useEffect, useState } from 'react';

import './theme.css';
import './kits.css';
import { type KitTile, kitPicture, listKits } from './api';
import { useLanguage, useText } from './i18n';
import { categoriesOf, categoryAsked, kitsOf, kitsPathOf } from './kitCategories';
import { kitPath } from './paths';

/** Reads the kits; by default from gradus's server. */
export type ReadKits = () => Promise<KitTile[]>;

type State = { kind: 'loading' } | { kind: 'ready'; kits: KitTile[] } | { kind: 'failed' };

export function Kits({ readKits = listKits }: { readKits?: ReadKits }) {
    const t = useText();
    const { language } = useLanguage();
    const [state, setState] = useState<State>({ kind: 'loading' });
    // A page drawn with no browser, as the server's render of a test, has no address to read.
    const [asked, setAsked] = useState(() =>
        typeof window === 'undefined' ? null : categoryAsked(window.location.search),
    );

    useEffect(() => {
        let current = true;
        readKits().then(
            (kits) => current && setState({ kind: 'ready', kits }),
            () => current && setState({ kind: 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [readKits]);

    /** Shows the category, or all the kits for none, and names it in the address in place of the one before. */
    const choose = (category: string | null) => {
        setAsked(category);
        window.history.replaceState(window.history.state, '', kitsPathOf(category));
    };

    const kits = state.kind === 'ready' ? state.kits : [];
    const filters = categoriesOf(kits, language);
    // A category no kit names, as an address of an older version may ask for, shows them all.
    const shown = filters.some(({ id }) => id === asked) ? asked : null;

    return (
        <main className="kits">
            <div className="kits-column">
                <div className="kits-head">
                    <h1 className="kits-title">{t.kits.title}</h1>
                    <div className="kits-line">{t.kits.line}</div>
                </div>
                {state.kind === 'failed' && (
                    <p role="alert" className="kits-note">
                        {t.kits.failed}
                    </p>
                )}
                {state.kind === 'ready' && (
                    <>
                        <fieldset aria-label={t.kits.categories} className="kits-filter">
                            <FilterButton
                                name={t.kits.all}
                                count={kits.length}
                                pressed={shown === null}
                                onClick={() => choose(null)}
                            />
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
                        <ul aria-label={t.kits.list} className="kits-grid">
                            {kitsOf(kits, shown).map((kit) => (
                                <li key={kit.id}>
                                    <a className="kits-tile" href={kitPath(kit.id)}>
                                        <div className="kits-tile-art">
                                            <img alt={kit.name} src={kitPicture(kit.id)} />
                                        </div>
                                        <div className="kits-tile-text">
                                            <div className="kits-tile-categories">
                                                {kit.categories.map((category) => (
                                                    <span key={category.id} className="kits-tile-category">
                                                        {category.name}
                                                    </span>
                                                ))}
                                            </div>
                                            <div className="kits-tile-purpose">{kit.purpose}</div>
                                        </div>
                                    </a>
                                </li>
                            ))}
                        </ul>
                    </>
                )}
            </div>
        </main>
    );
}

/** A button of the filter: what it shows, how many kits, and whether it is the one shown. */
function FilterButton({
    name,
    count,
    pressed,
    onClick,
}: {
    name: string;
    count: number;
    pressed: boolean;
    onClick: () => void;
}) {
    return (
        <button type="button" className="kits-filter-button" aria-pressed={pressed} onClick={onClick}>
            {name}
            <span className="kits-filter-count">{count}</span>
        </button>
    );
}
