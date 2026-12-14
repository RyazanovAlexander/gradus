// The settings of gradus, as the owner chose them on 2026-12-14 (DECISIONS.md, entry 27;
// draft/mockup/Settings.dc.html): the title, and a card of the model — a tile for each provider the
// model may be called through, the model and, for an API, its base URL. A choice is kept as soon as
// it is made, with no button: a tile when it is chosen, a field when it is left or by Enter; the
// card says it is kept. A provider that needs a model is kept only once it has one. The key of an
// API is never asked for here: the page says only whether the API kept is called with the key of
// the environment, which gradus gives the API it started with alone.
import { type KeyboardEvent, useEffect, useRef, useState } from 'react';

import './settings.css';
import {
    type Choice,
    ChoiceRefused,
    getSettings,
    type ProviderName,
    providers,
    type Settings as Read,
    saveSettings,
} from './api';

/** Reads the settings; by default from gradus's server. */
export type ReadSettings = () => Promise<Read>;

/** Keeps a choice and gives the settings back; by default on gradus's server. */
export type SaveSettings = (choice: Choice) => Promise<Read>;

/** A tile of a provider: its name and what it is. */
const tiles: Record<ProviderName, { name: string; about: string }> = {
    'claude-code': { name: 'Claude Code', about: 'Ваш Claude Code, по вашей подписке' },
    codex: { name: 'Codex', about: 'Ваш Codex, по вашей подписке' },
    openai: { name: 'API OpenAI', about: 'OpenAI, OpenRouter, Ollama, llama.cpp' },
    anthropic: { name: 'API Anthropic', about: 'Anthropic или Ollama' },
};

/** What the field of the model says while it is empty: the model the provider takes without one, or what to give. */
const modelPlaceholders: Record<ProviderName, string> = {
    'claude-code': 'модель Claude Code по умолчанию',
    codex: 'название модели у OpenAI',
    openai: 'название модели у провайдера',
    anthropic: 'название модели у провайдера',
};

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
}: {
    readSettings?: ReadSettings;
    writeSettings?: SaveSettings;
}) {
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
                <h1 className="settings-title">Настройки</h1>
                {loaded.kind === 'failed' && (
                    <p role="alert" className="settings-note">
                        Не удалось загрузить настройки. Обновите страницу.
                    </p>
                )}
                {loaded.kind === 'ready' && <ModelCard initial={loaded.settings} writeSettings={writeSettings} />}
            </div>
        </main>
    );
}

function ModelCard({ initial, writeSettings }: { initial: Read; writeSettings: SaveSettings }) {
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
                    Модель
                </h2>
                <span role="status" className="settings-saved">
                    {saving.kind === 'saved' && (
                        <>
                            <svg aria-hidden="true" width="16" height="16" viewBox="0 0 20 20">
                                <path d="M4 10.5 L8 14.5 L16 6" />
                            </svg>
                            Сохранено
                        </>
                    )}
                </span>
            </div>
            <fieldset className="settings-tiles">
                <legend className="visually-hidden">Через что тьютор зовёт модель</legend>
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
                    <label htmlFor="settings-model-name">Модель</label>
                    <input
                        id="settings-model-name"
                        className="settings-input"
                        value={drafts[provider].model}
                        placeholder={modelPlaceholders[provider]}
                        spellCheck={false}
                        autoComplete="off"
                        aria-invalid={saving.kind === 'no-model' || undefined}
                        onChange={(event) => edit('model', event.target.value)}
                        onBlur={() => keep(choiceOf(provider))}
                        onKeyDown={keepOnEnter}
                    />
                </div>
                <div className="settings-field">
                    <label htmlFor="settings-base-url">Адрес API</label>
                    <input
                        id="settings-base-url"
                        className="settings-input"
                        value={api ? drafts[provider].baseURL : ''}
                        placeholder={defaultBaseURLs[provider] ?? 'только для API'}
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
                    Укажите модель: без неё {tiles[provider].name} не позвать, и выбор не сохранён.
                </p>
            )}
            {saving.kind === 'refused' && (
                <p role="alert" className="settings-problem">
                    Не сохранено: {saving.message}
                </p>
            )}
            {saving.kind === 'failed' && (
                <p role="alert" className="settings-problem">
                    Не удалось сохранить. Попробуйте ещё раз.
                </p>
            )}
            {/* One text, as the board draws it: two would be shaped apart. */}
            <p className="settings-hint">
                {`${provider === 'claude-code' ? 'Пусто — модель Claude Code по умолчанию. ' : ''}Новый выбор — со следующего ответа тьютора.`}
            </p>
            {/* Whether the API kept is called with the key: gradus gives it to the API it started with alone. */}
            {api && provider === saved.provider && (
                <span className="settings-chip">
                    <svg aria-hidden="true" width="14" height="14" viewBox="0 0 20 20">
                        <circle cx="7" cy="13" r="3.5" />
                        <path d="M9.5 10.5 L16 4 M13.5 6.5 L15.5 8.5" />
                    </svg>
                    {saved.key
                        ? 'Ключ — из переменной GRADUS_API_KEY'
                        : 'Запросы — без ключа: GRADUS_API_KEY не задана или оставлена API, с которым запущен gradus'}
                </span>
            )}
        </section>
    );
}
