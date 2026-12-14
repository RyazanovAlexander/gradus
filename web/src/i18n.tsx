// The language of the interface (DECISIONS.md, entry 24): English, the one with none chosen, or
// Russian, kept in the settings of gradus. The server writes it into <html lang> of the page it
// gives, so the interface draws its first word in it, with no request; the page of the settings
// changes it in place, and <html lang> with it. A page the browser brings back from its cache asks
// the settings again: the language may have changed while it was away. It changes the words of the
// interface alone: the tutor answers in the learner's own language, whatever this one is.
import { createContext, type ReactNode, useContext, useEffect, useMemo, useState } from 'react';

import { getSettings } from './api';
import type { Language } from './language';
import { en, type Text } from './text/en';
import { ru } from './text/ru';

export { type Language, languages } from './language';
export type { Text } from './text/en';

/** The words of the interface in each of its languages. */
export const texts: Record<Language, Text> = { en, ru };

/** The language the page was given in, <html lang>; English with no page, or in any other. */
export function pageLanguage(): Language {
    return typeof document !== 'undefined' && document.documentElement.lang === 'ru' ? 'ru' : 'en';
}

/** Reads the language the settings keep; by default from gradus's server. */
export type ReadLanguage = () => Promise<Language>;

const readLanguage: ReadLanguage = async () => (await getSettings()).language;

type Chosen = { language: Language; choose: (language: Language) => void };

const LanguageContext = createContext<Chosen | null>(null);

/** Makes the language the page's, <html lang>, while there is a page. */
function markPage(language: Language) {
    if (typeof document !== 'undefined') {
        document.documentElement.lang = language;
    }
}

/**
 * Holds the language of the interface for the screens under it, from `initial`, by default the
 * page's: `choose` changes it for them all, and <html lang> with it. When the browser brings the
 * page back from its cache, the language the settings keep is read again, by `read`, and chosen if
 * it is another; a page that cannot read it keeps its own.
 */
export function LanguageProvider({
    initial,
    read = readLanguage,
    children,
}: {
    initial?: Language | undefined;
    read?: ReadLanguage;
    children: ReactNode;
}) {
    const [language, setLanguage] = useState<Language>(() => initial ?? pageLanguage());
    useEffect(() => {
        const restored = (event: PageTransitionEvent) => {
            if (!event.persisted) {
                return;
            }
            read().then(
                (kept) => {
                    markPage(kept);
                    setLanguage(kept);
                },
                () => {},
            );
        };
        window.addEventListener('pageshow', restored);
        return () => window.removeEventListener('pageshow', restored);
    }, [read]);
    const chosen = useMemo<Chosen>(
        () => ({
            language,
            choose: (next) => {
                markPage(next);
                setLanguage(next);
            },
        }),
        [language],
    );
    return <LanguageContext.Provider value={chosen}>{children}</LanguageContext.Provider>;
}

/** The language of the interface and its change; a screen drawn alone, as in a test, is in the page's. */
export function useLanguage(): Chosen {
    return useContext(LanguageContext) ?? { language: pageLanguage(), choose: () => {} };
}

/** The words of the interface in its language. */
export function useText(): Text {
    return texts[useLanguage().language];
}
