// The kits built into gradus, as the interface mockup draws them in draft/mockup/Kits.dc.html
// (DECISIONS.md, entry 36): the title, what a kit is, and a tile for each kit — its picture, which
// the server gives from the kit's own file, its name and what it is for —, the whole tile a link to
// the kit's page. The page only shows the kits: it creates no course and chooses no kit, which the
// model chooses.
import { useEffect, useState } from 'react';

import './theme.css';
import './kits.css';
import { type KitTile, kitPicture, listKits } from './api';
import { useText } from './i18n';
import { kitPath } from './paths';

/** Reads the kits; by default from gradus's server. */
export type ReadKits = () => Promise<KitTile[]>;

type State = { kind: 'loading' } | { kind: 'ready'; kits: KitTile[] } | { kind: 'failed' };

export function Kits({ readKits = listKits }: { readKits?: ReadKits }) {
    const t = useText();
    const [state, setState] = useState<State>({ kind: 'loading' });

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
                    <ul aria-label={t.kits.list} className="kits-grid">
                        {state.kits.map((kit) => (
                            <li key={kit.id}>
                                <a className="kits-tile" href={kitPath(kit.id)}>
                                    <div aria-hidden="true" className="kits-tile-art">
                                        <img alt="" src={kitPicture(kit.id)} />
                                    </div>
                                    <div className="kits-tile-text">
                                        <h2 className="kits-tile-name">{kit.name}</h2>
                                        <div className="kits-tile-purpose">{kit.purpose}</div>
                                    </div>
                                </a>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </main>
    );
}
