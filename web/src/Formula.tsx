// The formulas of the tutor's words, as DECISIONS.md, entry 24, decided on 2026-12-23: formulas.ts finds
// them, and Temml draws them into MathML (drawFormula.ts), a chunk of its own, loaded once, when the
// first formula is drawn. Until it comes, when it cannot be had, and for LaTeX Temml does not read, the
// formula is its source as the tutor wrote it. One the model is still writing is its source too, until it
// is closed.
import { createContext, useContext, useEffect, useLayoutEffect, useMemo, useRef, useSyncExternalStore } from 'react';

import { type FormulaOf, splitFormulas } from './formulas';

type Draw = typeof import('./drawFormula').drawFormula;

let loading: Promise<void> | null = null;
let loaded: Draw | null = null;
const waiting = new Set<() => void>();

/** Loads what draws the formulas, once; a load that failed is tried again by the next formula. */
function load(): Promise<void> {
    loading ??= import('./drawFormula').then(
        ({ drawFormula }) => {
            loaded = drawFormula;
            for (const then of waiting) {
                then();
            }
        },
        () => {
            loading = null;
        },
    );
    return loading;
}

function whenLoaded(then: () => void): () => void {
    waiting.add(then);
    return () => {
        waiting.delete(then);
    };
}

/** What draws a formula, or null before it is loaded. */
export const formulasLoaded = () => loaded;

/** Told when a formula is drawn, which may be after the words around it: the conversation is followed to its end. */
export const GrownContext = createContext<(() => void) | null>(null);

/** A formula, drawn, or its source. */
export function Formula({ tex, display, source }: FormulaOf) {
    const draw = useSyncExternalStore(whenLoaded, formulasLoaded, () => null);
    const grown = useContext(GrownContext);
    const host = useRef<HTMLSpanElement>(null);
    useEffect(() => {
        if (draw === null) {
            void load();
        }
    }, [draw]);
    const drawn = useMemo(
        () => (draw === null || display === 'open' ? null : draw(tex, display === 'block')),
        [draw, tex, display],
    );
    useLayoutEffect(() => {
        if (drawn !== null) {
            host.current?.replaceChildren(...drawn);
            grown?.();
        }
    }, [drawn, grown]);

    if (drawn === null) {
        return <code className={display === 'inline' ? undefined : 'md-formula-source'}>{source}</code>;
    }
    return <span ref={host} className={display === 'inline' ? 'md-formula' : 'md-formula md-formula-block'} />;
}

/** Words drawn as text with their formulas drawn: of a card, which has no Markdown. */
export function WithFormulas({ text }: { text: string }) {
    const parts = useMemo(() => splitFormulas(text), [text]);
    return parts.map((part, i) =>
        // The parts of a text never change but with it: their place is their key.
        // biome-ignore lint/suspicious/noArrayIndexKey: see above
        typeof part === 'string' ? part : <Formula key={i} {...part} />,
    );
}
