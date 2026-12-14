// The settings of gradus, as the owner chose them on 2026-12-14 (DECISIONS.md, entries 24 and 27;
// draft/mockup/Settings.dc.html): the title, and a card of the model — a tile for each provider the
// model may be called through, the model and, for an API, its base URL. A choice is kept as soon as
// it is made, with no button: a tile when it is chosen, a field when it is left or by Enter; the
// card says it is kept. A provider that needs a model is kept only once it has one. The key of an
// API is never asked for here: the page says only whether the API kept is called with the key of
// the environment, which gradus gives the API it started with alone. Under it, a card of the language
// of the interface, English or Russian, each named in its own: a choice is kept by the server, then
// every screen is in it, as the pages the server gives from then on. Under that, a card of the theme
// of the interface, dark or light, each drawn as a small screen of its colours: a choice is kept by
// the server, then every screen is in it, and the IDE of a lesson and the code in the chat with them.
import { type KeyboardEvent, useEffect, useRef, useState } from 'react';

import './theme.css';
import './settings.css';
import {
    type Choice,
    ChoiceRefused,
    getSettings,
    type ProviderName,
    providers,
    type Settings as Read,
    saveLanguage,
    saveSettings,
    saveTheme,
} from './api';
import { type Language, languages, useLanguage, useText } from './i18n';
import { markTheme, pageTheme, type Theme, themes } from './theme';

/** Reads the settings; by default from gradus's server. */
export type ReadSettings = () => Promise<Read>;

/** Keeps a choice and gives the settings back; by default on gradus's server. */
export type SaveSettings = (choice: Choice) => Promise<Read>;

/** Keeps the language of the interface and gives the settings back; by default on gradus's server. */
export type SaveLanguage = (language: Language) => Promise<Read>;

/** Keeps the theme of the interface and gives the settings back; by default on gradus's server. */
export type SaveTheme = (theme: Theme) => Promise<Read>;

/** Each language of the interface, named in its own words. */
const languageNames: Record<Language, string> = { en: 'English', ru: 'Русский' };

/** The address an API is called at with no base URL given: gradus's own, cmd/gradus. */
const defaultBaseURLs: Partial<Record<ProviderName, string>> = {
    openai: 'https://api.openai.com/v1',
    anthropic: 'https://api.anthropic.com',
};

const isAPI = (provider: ProviderName) => provider === 'openai' || provider === 'anthropic';

/** An engine of the learner's takes its own model without one; Codex and an API need it. */
const needsModel = (provider: ProviderName) => provider !== 'claude-code';

type Draft = { model: string; baseURL: string };

type Loaded = { kind: 'loading' } | { kind: 'ready'; settings: Read } | { kind: 'failed' };

type Saving =
    | { kind: 'idle' }
    | { kind: 'saving' }
    | { kind: 'saved' }
    | { kind: 'no-model' }
    | { kind: 'refused'; message: string }
    | { kind: 'failed' };

export function Settings({
    readSettings = getSettings,
    writeSettings = saveSettings,
    writeLanguage = saveLanguage,
    writeTheme = saveTheme,
}: {
    readSettings?: ReadSettings;
    writeSettings?: SaveSettings;
    writeLanguage?: SaveLanguage;
    writeTheme?: SaveTheme;
}) {
    const t = useText();
    const [loaded, setLoaded] = useState<Loaded>({ kind: 'loading' });

    useEffect(() => {
        let current = true;
        readSettings().then(
            (settings) => current && setLoaded({ kind: 'ready', settings }),
            () => current && setLoaded({ kind: 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [readSettings]);

    return (
        <main className="settings">
            <div className="settings-column">
                <h1 className="settings-title">{t.settings.title}</h1>
                {loaded.kind === 'failed' && (
                    <p role="alert" className="settings-note">
                        {t.settings.failed}
                    </p>
                )}
                {loaded.kind === 'ready' && (
                    <>
                        <ModelCard initial={loaded.settings} writeSettings={writeSettings} />
                        <LanguageCard initial={loaded.settings.language} writeLanguage={writeLanguage} />
                        <ThemeCard initial={loaded.settings.theme} writeTheme={writeTheme} />
                    </>
                )}
            </div>
        </main>
    );
}

function ModelCard({ initial, writeSettings }: { initial: Read; writeSettings: SaveSettings }) {
    const t = useText();
    const tiles = t.settings.tiles;
    const [saved, setSaved] = useState<Read>(initial);
    const [provider, setProvider] = useState<ProviderName>(initial.provider);
    // What the learner typed for each provider, so that another tile and back keeps it.
    const [drafts, setDrafts] = useState<Record<ProviderName, Draft>>(() => {
        const empty = Object.fromEntries(providers.map((name) => [name, { model: '', baseURL: '' }]));
        return { ...empty, [initial.provider]: { model: initial.model, baseURL: initial.baseURL } } as Record<
            ProviderName,
            Draft
        >;
    });
    const [saving, setSaving] = useState<Saving>({ kind: 'idle' });
    // What gradus said of a choice is in the language it was said in: another language chosen since
    // leaves it unsaid rather than half in each.
    const { language } = useLanguage();
    // biome-ignore lint/correctness/useExhaustiveDependencies: the language changed is what clears it
    useEffect(() => {
        setSaving((shown) => (shown.kind === 'refused' || shown.kind === 'failed' ? { kind: 'idle' } : shown));
    }, [language]);
    // One choice is sent at a time, so that the server keeps them in the order the learner made them:
    // a choice made while another is on its way waits, and only the last of those is sent. `kept` is
    // what the server keeps, from every answer; `edited` says the fields changed since the last
    // choice, which is then not the one an answer would say is kept.
    const kept = useRef<Read>(initial);
    const sending = useRef(false);
    const waiting = useRef<Choice | null>(null);
    const edited = useRef(false);

    const choiceOf = (name: ProviderName, from = drafts): Choice => ({
        provider: name,
        model: from[name].model.trim(),
        baseURL: isAPI(name) ? from[name].baseURL.trim() : '',
    });

    const send = (choice: Choice) => {
        sending.current = true;
        setSaving({ kind: 'saving' });
        const next = (shown: Saving) => {
            sending.current = false;
            const after = waiting.current;
            waiting.current = null;
            if (after !== null) {
                send(after);
            } else {
                setSaving(edited.current && shown.kind === 'saved' ? { kind: 'idle' } : shown);
            }
        };
        writeSettings(choice).then(
            (settings) => {
                kept.current = settings;
                setSaved(settings);
                next({ kind: 'saved' });
            },
            (error: unknown) =>
                next(error instanceof ChoiceRefused ? { kind: 'refused', message: error.message } : { kind: 'failed' }),
        );
    };

    const keep = (choice: Choice) => {
        edited.current = false;
        if (needsModel(choice.provider) && choice.model === '') {
            // The last choice the learner made cannot be kept: none waiting is sent after it.
            waiting.current = null;
            setSaving({ kind: 'no-model' });
            return;
        }
        if (sending.current) {
            waiting.current = choice;
            return;
        }
        const now = kept.current;
        if (choice.provider === now.provider && choice.model === now.model && choice.baseURL === now.baseURL) {
            setSaving((shown) => (shown.kind === 'saved' ? shown : { kind: 'idle' }));
            return;
        }
        send(choice);
    };

    const choose = (name: ProviderName) => {
        setProvider(name);
        keep(choiceOf(name));
    };

    const edit = (field: keyof Draft, value: string) => {
        setDrafts((now) => ({ ...now, [provider]: { ...now[provider], [field]: value } }));
        edited.current = true;
        setSaving((shown) => (shown.kind === 'saving' ? shown : { kind: 'idle' }));
    };

    const keepOnEnter = (event: KeyboardEvent<HTMLInputElement>) => {
        if (event.key === 'Enter') {
            event.preventDefault();
            keep(choiceOf(provider));
        }
    };

    const api = isAPI(provider);
    return (
        <section aria-labelledby="settings-model" className="settings-card">
            <div className="settings-card-head">
                <h2 id="settings-model" className="settings-card-title">
                    {t.settings.model}
                </h2>
                <Saved shown={saving.kind === 'saved'} />
            </div>
            <fieldset className="settings-tiles">
                <legend className="visually-hidden">{t.settings.through}</legend>
                {providers.map((name) => (
                    // The provider's name names its radio; what it is describes it.
                    <label key={name} className={name === provider ? 'settings-tile chosen' : 'settings-tile'}>
                        <span className="settings-tile-name">
                            <span id={`settings-${name}`}>{tiles[name].name}</span>
                            <input
                                type="radio"
                                name="provider"
                                value={name}
                                checked={name === provider}
                                aria-labelledby={`settings-${name}`}
                                aria-describedby={`settings-${name}-about`}
                                onChange={() => choose(name)}
                            />
                        </span>
                        <span id={`settings-${name}-about`} className="settings-tile-about">
                            {tiles[name].about}
                        </span>
                    </label>
                ))}
            </fieldset>
            <div className="settings-fields">
                <div className="settings-field">
                    <label htmlFor="settings-model-name">{t.settings.modelField}</label>
                    <input
                        id="settings-model-name"
                        className="settings-input"
                        value={drafts[provider].model}
                        placeholder={t.settings.placeholders[provider]}
                        spellCheck={false}
                        autoComplete="off"
                        aria-invalid={saving.kind === 'no-model' || undefined}
                        onChange={(event) => edit('model', event.target.value)}
                        onBlur={() => keep(choiceOf(provider))}
                        onKeyDown={keepOnEnter}
                    />
                </div>
                <div className="settings-field">
                    <label htmlFor="settings-base-url">{t.settings.baseURL}</label>
                    <input
                        id="settings-base-url"
                        className="settings-input"
                        value={api ? drafts[provider].baseURL : ''}
                        placeholder={defaultBaseURLs[provider] ?? t.settings.apiOnly}
                        disabled={!api}
                        spellCheck={false}
                        autoComplete="off"
                        onChange={(event) => edit('baseURL', event.target.value)}
                        onBlur={() => keep(choiceOf(provider))}
                        onKeyDown={keepOnEnter}
                    />
                </div>
            </div>
            {saving.kind === 'no-model' && (
                <p role="alert" className="settings-problem">
                    {t.settings.noModel(tiles[provider].name)}
                </p>
            )}
            {saving.kind === 'refused' && (
                <p role="alert" className="settings-problem">
                    {t.settings.refused(saving.message)}
                </p>
            )}
            {saving.kind === 'failed' && (
                <p role="alert" className="settings-problem">
                    {t.settings.saveFailed}
                </p>
            )}
            {/* One text, as the board draws it: two would be shaped apart. */}
            <p className="settings-hint">{t.settings.hint(provider === 'claude-code')}</p>
            {/* Whether the API kept is called with the key: gradus gives it to the API it started with alone. */}
            {api && provider === saved.provider && (
                <span className="settings-chip">
                    <svg aria-hidden="true" width="14" height="14" viewBox="0 0 20 20">
                        <circle cx="7" cy="13" r="3.5" />
                        <path d="M9.5 10.5 L16 4 M13.5 6.5 L15.5 8.5" />
                    </svg>
                    {saved.key ? t.settings.key : t.settings.noKey}
                </span>
            )}
        </section>
    );
}

/** That a card's choice is kept, in the card's head; a region that says it when it comes. */
function Saved({ shown }: { shown: boolean }) {
    const t = useText();
    return (
        <span role="status" className="settings-saved">
            {shown && (
                <>
                    <svg aria-hidden="true" width="16" height="16" viewBox="0 0 20 20">
                        <path d="M4 10.5 L8 14.5 L16 6" />
                    </svg>
                    {t.settings.saved}
                </>
            )}
        </span>
    );
}

type Kept = { kind: 'idle' } | { kind: 'saved' } | { kind: 'failed' };

/**
 * A choice of a card that is sent at once and one at a time — one made while another is on its way
 * waits, the last of them —, from `initial`, the one the settings keep: `write` keeps it on the
 * server, `keptOf` reads it from the settings the server gives back, and `apply` turns every screen
 * to it once the server has kept it. One the server did not keep leaves the interface as it was, and
 * `saving` says so. `chosen` is what the card shows chosen.
 */
function useKeptChoice<T extends string>(
    initial: T,
    write: (value: T) => Promise<Read>,
    keptOf: (settings: Read) => T,
    apply: (value: T) => void,
): { chosen: T; saving: Kept; pick: (value: T) => void } {
    const [chosen, setChosen] = useState<T>(initial);
    const [saving, setSaving] = useState<Kept>({ kind: 'idle' });
    // `kept` is the value the server keeps, from every answer.
    const kept = useRef<T>(initial);
    const sending = useRef(false);
    const waiting = useRef<T | null>(null);

    const send = (next: T) => {
        sending.current = true;
        setSaving({ kind: 'idle' });
        const done = (shown: Kept) => {
            sending.current = false;
            const after = waiting.current;
            waiting.current = null;
            if (after !== null && after !== kept.current) {
                send(after);
                return;
            }
            setChosen(kept.current);
            setSaving(after === null || shown.kind === 'saved' ? shown : { kind: 'idle' });
        };
        write(next).then(
            (settings) => {
                kept.current = keptOf(settings);
                apply(kept.current);
                done({ kind: 'saved' });
            },
            () => done({ kind: 'failed' }),
        );
    };

    const pick = (next: T) => {
        setChosen(next);
        if (sending.current) {
            waiting.current = next;
            return;
        }
        if (next !== kept.current) {
            send(next);
        }
    };

    return { chosen, saving, pick };
}

/**
 * The card of the language of the interface: a choice of the two, each named in its own, the one in
 * the settings keep chosen, and every screen turned to it should the page be in another — the
 * settings changed on another page meanwhile. A choice is kept as useKeptChoice says, every screen
 * turning to it once the server has kept it.
 */
function LanguageCard({ initial, writeLanguage }: { initial: Language; writeLanguage: SaveLanguage }) {
    const t = useText();
    const { language, choose } = useLanguage();
    const { chosen, saving, pick } = useKeptChoice(initial, writeLanguage, (settings) => settings.language, choose);
    // The page was given in another language than the settings keep now: every screen turns to
    // theirs, once, as the card comes; a choice made since is the card's own.
    // biome-ignore lint/correctness/useExhaustiveDependencies: once, as the card comes
    useEffect(() => {
        if (initial !== language) {
            choose(initial);
        }
    }, []);

    return (
        <section aria-labelledby="settings-language" className="settings-card">
            <div className="settings-card-head">
                <h2 id="settings-language" className="settings-card-title">
                    {t.settings.language}
                </h2>
                <Saved shown={saving.kind === 'saved'} />
            </div>
            <fieldset className="settings-languages">
                <legend className="visually-hidden">{t.settings.languageLegend}</legend>
                {languages.map((each) => (
                    <label
                        key={each}
                        lang={each}
                        className={each === chosen ? 'settings-language chosen' : 'settings-language'}
                    >
                        <input
                            type="radio"
                            className="settings-language-radio"
                            name="language"
                            value={each}
                            checked={each === chosen}
                            onChange={() => pick(each)}
                        />
                        {languageNames[each]}
                    </label>
                ))}
            </fieldset>
            {saving.kind === 'failed' && (
                <p role="alert" className="settings-problem">
                    {t.settings.languageFailed}
                </p>
            )}
        </section>
    );
}

/**
 * The card of the theme of the interface: dark or light, each drawn as a small screen of its own
 * colours with its name under it, the one the settings keep chosen, and every screen turned to it
 * should the page be in another. A choice is kept as useKeptChoice says, every screen turning to it
 * once the server has kept it; the server writes it into the IDE of a running lesson too, which takes it as it loads.
 */
function ThemeCard({ initial, writeTheme }: { initial: Theme; writeTheme: SaveTheme }) {
    const t = useText();
    const { chosen, saving, pick } = useKeptChoice(initial, writeTheme, (settings) => settings.theme, markTheme);
    // The page was given in another theme than the settings keep now: it turns to theirs, as the
    // card comes.
    useEffect(() => {
        if (initial !== pageTheme()) {
            markTheme(initial);
        }
    }, [initial]);

    return (
        <section aria-labelledby="settings-theme" className="settings-card">
            <div className="settings-card-head">
                <h2 id="settings-theme" className="settings-card-title">
                    {t.settings.theme}
                </h2>
                <Saved shown={saving.kind === 'saved'} />
            </div>
            <fieldset className="settings-themes">
                <legend className="visually-hidden">{t.settings.themeLegend}</legend>
                {themes.map((each) => (
                    <label key={each} className={each === chosen ? 'settings-theme chosen' : 'settings-theme'}>
                        <input
                            type="radio"
                            className="settings-theme-radio"
                            name="theme"
                            value={each}
                            checked={each === chosen}
                            onChange={() => pick(each)}
                        />
                        {/* A small screen of the theme's own colours, whatever the page's. */}
                        <span aria-hidden="true" className={`settings-theme-preview settings-theme-${each}`}>
                            <span className="settings-theme-rail" />
                            <span className="settings-theme-main">
                                <span className="settings-theme-line" />
                                <span className="settings-theme-card" />
                                <span className="settings-theme-line settings-theme-short" />
                            </span>
                        </span>
                        <span className="settings-theme-name">{t.settings.themes[each]}</span>
                    </label>
                ))}
            </fieldset>
            <p className="settings-hint">{t.settings.themeHint}</p>
            {saving.kind === 'failed' && (
                <p role="alert" className="settings-problem">
                    {t.settings.themeFailed}
                </p>
            )}
        </section>
    );
}
