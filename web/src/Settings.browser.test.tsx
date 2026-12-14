// The settings in Chromium, in the frame of the screens: a tile for each provider, the fields of the
// model and of the base URL, a choice kept as soon as it is made — a tile at once, a field when it is
// left or by Enter —, what the card says while it waits for a model, when gradus refuses a choice
// and when it cannot keep it, and whether there is a key. The look is that of
// draft/mockup/Settings.dc.html; the comparison by snapshots, tools/screens/, holds the rest of it.
// The server is the test's own.
import { cleanup, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type Choice, ChoiceRefused, type Settings as Read, ServerError } from './api';
import { Frame } from './Frame';
import { LanguageProvider } from './i18n';
import { inEnglish, noRussianWords } from './languages.setup';
import { type ReadSettings, type SaveLanguage, type SaveSettings, type SaveTheme, Settings } from './Settings';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
});

const accentColour = 'rgb(242, 184, 102)';
const surfaceColour = 'rgb(24, 27, 32)';

const claudeCode: Read = { provider: 'claude-code', model: '', baseURL: '', key: false, language: 'ru', theme: 'dark' };

/** A server that keeps whatever it is given, and the choices it was given. */
function server(start: Read = claudeCode) {
    let kept = start;
    const read: ReadSettings = async () => kept;
    const save = vi.fn<SaveSettings>(async (choice: Choice) => {
        kept = { ...choice, key: kept.key, language: kept.language, theme: kept.theme };
        return kept;
    });
    return { read, save };
}

function renderSettings(
    read: ReadSettings,
    save: SaveSettings,
    keep: SaveLanguage = vi.fn(),
    paint: SaveTheme = vi.fn(),
) {
    render(
        <LanguageProvider>
            <Frame screen={{ kind: 'settings' }}>
                <Settings readSettings={read} writeSettings={save} writeLanguage={keep} writeTheme={paint} />
            </Frame>
        </LanguageProvider>,
    );
}

const tile = (name: string) => screen.getByRole('radio', { name });
const model = () => screen.getByRole('textbox', { name: 'Модель' });
const baseURL = () => screen.getByRole('textbox', { name: 'Адрес API' });
const saved = () => within(screen.getByRole('region', { name: 'Модель' })).getByRole('status');

describe('Settings in the browser', () => {
    it('shows the title and the card of the model, a tile for each provider, the one in use chosen', async () => {
        const { read, save } = server();
        renderSettings(read, save);
        expect(screen.getByRole('heading', { level: 1, name: 'Настройки' })).not.toBeNull();
        const card = await screen.findByRole('region', { name: 'Модель' });
        expect(getComputedStyle(card).backgroundColor).toBe(surfaceColour);
        const group = within(card).getByRole('group', { name: 'Через что тьютор зовёт модель' });
        expect(
            within(group)
                .getAllByRole('radio')
                .map((radio) => radio.closest('label')?.textContent),
        ).toEqual([
            'Claude CodeВаш Claude Code, по вашей подписке',
            'CodexВаш Codex, по вашей подписке',
            'API OpenAIOpenAI, OpenRouter, Ollama, llama.cpp',
            'API AnthropicAnthropic или Ollama',
        ]);
        expect((tile('Claude Code') as HTMLInputElement).checked).toBe(true);
        expect(getComputedStyle(tile('Claude Code').closest('label') as HTMLElement).borderColor).toBe(accentColour);
        expect(model().getAttribute('placeholder')).toBe('модель Claude Code по умолчанию');
        expect((baseURL() as HTMLInputElement).disabled).toBe(true);
        expect(baseURL().getAttribute('placeholder')).toBe('только для API');
        expect(card.textContent).toContain(
            'Пусто — модель Claude Code по умолчанию. Новый выбор — со следующего ответа тьютора.',
        );
        expect(card.textContent).not.toContain('GRADUS_API_KEY');
        expect(saved().textContent).toBe('');
        // Every target is at least 44 px high.
        for (const target of [
            ...within(group)
                .getAllByRole('radio')
                .map((radio) => radio.closest('label')),
            model(),
        ]) {
            expect(target?.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
        }
    });

    it('keeps a model of Claude Code when the field is left, and says so', async () => {
        const { read, save } = server();
        renderSettings(read, save);
        await userEvent.fill(await screen.findByRole('textbox', { name: 'Модель' }), ' sonnet ');
        expect(save).not.toHaveBeenCalled();
        await userEvent.tab();
        expect(save).toHaveBeenCalledWith({ provider: 'claude-code', model: 'sonnet', baseURL: '' });
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
        // Leaving it again, unchanged, sends nothing more.
        await userEvent.click(model());
        await userEvent.tab();
        expect(save).toHaveBeenCalledTimes(1);
        // Typing hides that it is kept, until it is kept again.
        await userEvent.fill(model(), 'opus');
        expect(saved().textContent).toBe('');
        await userEvent.keyboard('{Enter}');
        expect(save).toHaveBeenLastCalledWith({ provider: 'claude-code', model: 'opus', baseURL: '' });
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
    });

    it('waits for a model before it keeps Codex, and keeps it by Enter', async () => {
        const { read, save } = server();
        renderSettings(read, save);
        await userEvent.click(await screen.findByText('Codex'));
        expect((tile('Codex') as HTMLInputElement).checked).toBe(true);
        expect(save).not.toHaveBeenCalled();
        expect(screen.getByRole('alert').textContent).toBe(
            'Укажите модель: без неё Codex не позвать, и выбор не сохранён.',
        );
        expect(model().getAttribute('aria-invalid')).toBe('true');
        expect(model().getAttribute('placeholder')).toBe('название модели у OpenAI');
        await userEvent.fill(model(), 'gpt-6.2-sol');
        expect(screen.queryByRole('alert')).toBeNull();
        await userEvent.keyboard('{Enter}');
        expect(save).toHaveBeenCalledWith({ provider: 'codex', model: 'gpt-6.2-sol', baseURL: '' });
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
    });

    it('keeps what was typed for each provider, and keeps a tile at once once it has its model', async () => {
        const { read, save } = server({
            provider: 'openai',
            model: 'qwen3',
            baseURL: 'http://localhost:11434/v1',
            key: false,
            language: 'ru',
            theme: 'dark',
        });
        renderSettings(read, save);
        await screen.findByRole('region', { name: 'Модель' });
        expect((model() as HTMLInputElement).value).toBe('qwen3');
        expect((baseURL() as HTMLInputElement).value).toBe('http://localhost:11434/v1');
        await userEvent.click(screen.getByText('Claude Code'));
        expect(save).toHaveBeenLastCalledWith({ provider: 'claude-code', model: '', baseURL: '' });
        expect((model() as HTMLInputElement).value).toBe('');
        expect((baseURL() as HTMLInputElement).value).toBe('');
        await userEvent.click(screen.getByText('API OpenAI'));
        expect(save).toHaveBeenLastCalledWith({
            provider: 'openai',
            model: 'qwen3',
            baseURL: 'http://localhost:11434/v1',
        });
        expect((model() as HTMLInputElement).value).toBe('qwen3');
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
    });

    it('chooses a tile by the keyboard', async () => {
        const { read, save } = server();
        renderSettings(read, save);
        await screen.findByRole('region', { name: 'Модель' });
        tile('Claude Code').focus();
        await userEvent.keyboard('{ArrowRight}');
        expect((tile('Codex') as HTMLInputElement).checked).toBe(true);
        expect(screen.getByRole('alert').textContent).toContain('Укажите модель');
    });

    it('gives an API its address, and says whether the API kept is called with the key', async () => {
        const { read, save } = server({ ...claudeCode, key: true });
        renderSettings(read, save);
        await userEvent.click(await screen.findByText('API Anthropic'));
        expect((baseURL() as HTMLInputElement).disabled).toBe(false);
        expect(baseURL().getAttribute('placeholder')).toBe('https://api.anthropic.com');
        expect(model().getAttribute('placeholder')).toBe('название модели у провайдера');
        const card = screen.getByRole('region', { name: 'Модель' });
        expect(card.textContent).not.toContain('Пусто — модель Claude Code');
        // Not kept yet: nothing is said of the key.
        expect(card.textContent).not.toContain('GRADUS_API_KEY');
        await userEvent.fill(baseURL(), 'http://localhost:11434');
        await userEvent.fill(model(), 'qwen3');
        await userEvent.tab();
        expect(save).toHaveBeenLastCalledWith({
            provider: 'anthropic',
            model: 'qwen3',
            baseURL: 'http://localhost:11434',
        });
        await waitFor(() => expect(card.textContent).toContain('Ключ — из переменной GRADUS_API_KEY'));
        cleanup();
        const none = server({
            provider: 'openai',
            model: 'qwen3',
            baseURL: '',
            key: false,
            language: 'ru',
            theme: 'dark',
        });
        renderSettings(none.read, none.save);
        await screen.findByRole('region', { name: 'Модель' });
        expect(baseURL().getAttribute('placeholder')).toBe('https://api.openai.com/v1');
        expect(screen.getByRole('region', { name: 'Модель' }).textContent).toContain(
            'Запросы — без ключа: GRADUS_API_KEY не задана или оставлена API, с которым запущен gradus',
        );
    });

    it('says what gradus refused, and when it could not keep the choice', async () => {
        const read: ReadSettings = async () => claudeCode;
        const refuse = vi.fn<SaveSettings>(async () => {
            throw new ChoiceRefused('-model "-p" is not the name of a model', 'model');
        });
        renderSettings(read, refuse);
        await userEvent.fill(await screen.findByRole('textbox', { name: 'Модель' }), '-p');
        await userEvent.tab();
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Не сохранено: -model "-p" is not the name of a model',
        );
        expect(saved().textContent).toBe('');
        cleanup();
        const fail = vi.fn<SaveSettings>(async () => {
            throw new ServerError(500, 'permission denied');
        });
        renderSettings(read, fail);
        await userEvent.fill(await screen.findByRole('textbox', { name: 'Модель' }), 'sonnet');
        await userEvent.keyboard('{Enter}');
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось сохранить. Попробуйте ещё раз.');
    });

    /** A server whose answers wait until the test gives them, in the order the choices came. */
    function held() {
        const answers: ((settings: Read) => void)[] = [];
        const save = vi.fn<SaveSettings>(
            (choice: Choice) =>
                new Promise<Read>((resolve) => {
                    answers.push(() => resolve({ ...choice, key: false, language: 'ru', theme: 'dark' }));
                }),
        );
        const answer = async () => {
            await waitFor(() => expect(answers.length).toBeGreaterThan(0));
            answers.shift()?.({ ...claudeCode });
        };
        return { save, answer, sent: () => answers.length };
    }

    it('sends one choice at a time, the last made while another was on its way after it', async () => {
        const { save, answer } = held();
        renderSettings(async () => claudeCode, save);
        await userEvent.fill(await screen.findByRole('textbox', { name: 'Модель' }), 'sonnet');
        await userEvent.keyboard('{Enter}');
        await userEvent.fill(model(), 'opus');
        await userEvent.keyboard('{Enter}');
        await userEvent.fill(model(), 'haiku');
        await userEvent.keyboard('{Enter}');
        expect(save).toHaveBeenCalledTimes(1);
        await answer();
        await waitFor(() => expect(save).toHaveBeenCalledTimes(2));
        expect(save).toHaveBeenLastCalledWith({ provider: 'claude-code', model: 'haiku', baseURL: '' });
        expect(saved().textContent).toBe('');
        await answer();
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
        expect(save).toHaveBeenCalledTimes(2);
    });

    it('sends a choice back to the kept one while another is on its way', async () => {
        const { save, answer } = held();
        renderSettings(async () => ({ ...claudeCode, provider: 'codex', model: 'gpt-6.2-sol' }), save);
        await userEvent.click(await screen.findByText('Claude Code'));
        await userEvent.click(screen.getByText('Codex'));
        await answer();
        await waitFor(() => expect(save).toHaveBeenCalledTimes(2));
        expect(save.mock.calls.map(([choice]) => choice.provider)).toEqual(['claude-code', 'codex']);
        await answer();
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
    });

    it('does not say a field is kept that changed while its choice was on its way', async () => {
        const { save, answer } = held();
        renderSettings(async () => claudeCode, save);
        await userEvent.fill(await screen.findByRole('textbox', { name: 'Модель' }), 'sonnet');
        await userEvent.keyboard('{Enter}');
        await userEvent.fill(model(), 'opus');
        await answer();
        await new Promise((resolve) => setTimeout(resolve, 50));
        expect(saved().textContent).toBe('');
        await userEvent.keyboard('{Enter}');
        await answer();
        await waitFor(() => expect(saved().textContent).toBe('Сохранено'));
    });

    it('says when the settings cannot be read', async () => {
        renderSettings(async () => {
            throw new ServerError(500, 'permission denied');
        }, vi.fn());
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Не удалось загрузить настройки. Обновите страницу.',
        );
        expect(screen.queryByRole('region', { name: 'Модель' })).toBeNull();
    });

    it('shows the card of the language under the model, the language of the page chosen', async () => {
        renderSettings(async () => claudeCode, vi.fn());
        const card = await screen.findByRole('region', { name: 'Язык' });
        const model = screen.getByRole('region', { name: 'Модель' });
        expect(model.compareDocumentPosition(card) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(getComputedStyle(card).backgroundColor).toBe(surfaceColour);
        const group = within(card).getByRole('group', { name: 'Язык интерфейса' });
        const radios = within(group).getAllByRole('radio') as HTMLInputElement[];
        expect(radios.map((radio) => [radio.closest('label')?.textContent, radio.closest('label')?.lang])).toEqual([
            ['English', 'en'],
            ['Русский', 'ru'],
        ]);
        expect(radios.map((radio) => radio.checked)).toEqual([false, true]);
        const chosen = radios[1]?.closest('label') as HTMLElement;
        expect(getComputedStyle(chosen).backgroundColor).toBe(accentColour);
        expect(chosen.getBoundingClientRect().height).toBe(36);
        expect(within(card).getByRole('status').textContent).toBe('');
    });

    it('turns every screen to the language chosen once gradus has kept it, and says so', async () => {
        const keep = vi.fn<SaveLanguage>(async (language) => ({ ...claudeCode, language }));
        renderSettings(async () => claudeCode, vi.fn(), keep);
        await userEvent.click(await screen.findByRole('radio', { name: 'English' }));
        await screen.findByRole('heading', { level: 1, name: 'Settings' });
        expect(keep.mock.calls).toEqual([['en']]);
        expect(document.documentElement.lang).toBe('en');
        const card = screen.getByRole('region', { name: 'Language' });
        expect(within(card).getByRole('status').textContent).toBe('Saved');
        expect((screen.getByRole('radio', { name: 'English' }) as HTMLInputElement).checked).toBe(true);
        // The rail and the card of the model are in it too, and no Russian word of the interface is left.
        expect(screen.getByRole('link', { name: 'Settings' }).getAttribute('aria-current')).toBe('page');
        const model = screen.getByRole('region', { name: 'Model' });
        expect(within(model).getByRole('textbox', { name: 'Model' }).getAttribute('placeholder')).toBe(
            'Claude Code’s default model',
        );
        noRussianWords();
        // The language in use chosen again is not sent.
        await userEvent.click(screen.getByRole('radio', { name: 'English' }));
        expect(keep).toHaveBeenCalledTimes(1);
    });

    it('leaves the language as it was when gradus could not keep it, and says so', async () => {
        const keep = vi.fn<SaveLanguage>(async () => {
            throw new ServerError(500, 'permission denied');
        });
        renderSettings(async () => claudeCode, vi.fn(), keep);
        await userEvent.click(await screen.findByRole('radio', { name: 'English' }));
        const card = screen.getByRole('region', { name: 'Язык' });
        expect((await within(card).findByRole('alert')).textContent).toBe(
            'Не удалось сохранить язык. Попробуйте ещё раз.',
        );
        expect((screen.getByRole('radio', { name: 'Русский' }) as HTMLInputElement).checked).toBe(true);
        expect(document.documentElement.lang).toBe('ru');
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Настройки');
    });

    it('sends one language at a time, the last chosen while another was on its way after it', async () => {
        const answers: (() => void)[] = [];
        const keep = vi.fn<SaveLanguage>(
            (language) =>
                new Promise((resolve) => {
                    answers.push(() => resolve({ ...claudeCode, language }));
                }),
        );
        renderSettings(async () => claudeCode, vi.fn(), keep);
        await userEvent.click(await screen.findByRole('radio', { name: 'English' }));
        await userEvent.click(screen.getByRole('radio', { name: 'Русский' }));
        await userEvent.click(screen.getByRole('radio', { name: 'English' }));
        expect(keep).toHaveBeenCalledTimes(1);
        answers.shift()?.();
        // English kept, and English the last chosen: nothing more is sent.
        await screen.findByRole('heading', { level: 1, name: 'Settings' });
        expect(keep).toHaveBeenCalledTimes(1);
        await userEvent.click(screen.getByRole('radio', { name: 'Русский' }));
        await userEvent.click(screen.getByRole('radio', { name: 'English' }));
        await userEvent.click(screen.getByRole('radio', { name: 'Русский' }));
        answers.shift()?.();
        await waitFor(() => expect(keep).toHaveBeenCalledTimes(2));
        expect(keep.mock.calls).toEqual([['en'], ['ru']]);
        answers.shift()?.();
        await screen.findByRole('heading', { level: 1, name: 'Настройки' });
        expect((screen.getByRole('radio', { name: 'Русский' }) as HTMLInputElement).checked).toBe(true);
    });

    it('is drawn in English on a page given in English', async () => {
        inEnglish();
        renderSettings(async () => ({ ...claudeCode, provider: 'openai', model: 'qwen3', language: 'en' }), vi.fn());
        const card = await screen.findByRole('region', { name: 'Model' });
        expect(within(card).getByRole('group', { name: 'What the tutor calls the model through' })).not.toBeNull();
        expect(card.textContent).toContain('OpenAI API');
        expect(card.textContent).toContain('A new choice applies from the tutor’s next answer.');
        expect(card.textContent).toContain(
            'Requests go without a key: GRADUS_API_KEY is not set, or is kept for the API gradus started with',
        );
        expect((screen.getByRole('radio', { name: 'English' }) as HTMLInputElement).checked).toBe(true);
        noRussianWords();
    });

    it('turns every screen to the language the settings keep, should the page be given in another', async () => {
        const keep = vi.fn<SaveLanguage>(() => new Promise(() => {}));
        renderSettings(async () => ({ ...claudeCode, language: 'en' }), vi.fn(), keep);
        await screen.findByRole('heading', { level: 1, name: 'Settings' });
        expect((screen.getByRole('radio', { name: 'English' }) as HTMLInputElement).checked).toBe(true);
        expect(document.documentElement.lang).toBe('en');
        // Russian, chosen then, is sent: it is not the language kept.
        await userEvent.click(screen.getByRole('radio', { name: 'Русский' }));
        expect(keep.mock.calls).toEqual([['ru']]);
    });

    it('leaves unsaid what gradus refused once another language is chosen', async () => {
        const refuse = vi.fn<SaveSettings>(async () => {
            throw new ChoiceRefused('Codex нужна модель: её название у OpenAI.', 'model');
        });
        const keep = vi.fn<SaveLanguage>(async (language) => ({ ...claudeCode, language }));
        renderSettings(async () => claudeCode, refuse, keep);
        await userEvent.fill(await screen.findByRole('textbox', { name: 'Модель' }), 'x');
        await userEvent.tab();
        const model = screen.getByRole('region', { name: 'Модель' });
        expect((await within(model).findByRole('alert')).textContent).toBe(
            'Не сохранено: Codex нужна модель: её название у OpenAI.',
        );
        await userEvent.click(screen.getByRole('radio', { name: 'English' }));
        await screen.findByRole('heading', { level: 1, name: 'Settings' });
        expect(within(screen.getByRole('region', { name: 'Model' })).queryByRole('alert')).toBeNull();
    });
    it('shows the card of the theme under the language, each theme a small screen, the one in use chosen', async () => {
        renderSettings(async () => claudeCode, vi.fn());
        const card = await screen.findByRole('region', { name: 'Тема' });
        const language = screen.getByRole('region', { name: 'Язык' });
        expect(language.compareDocumentPosition(card) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(getComputedStyle(card).backgroundColor).toBe(surfaceColour);
        const group = within(card).getByRole('group', { name: 'Тема интерфейса' });
        const radios = within(group).getAllByRole('radio') as HTMLInputElement[];
        expect(radios.map((radio) => radio.closest('label')?.textContent)).toEqual(['Тёмная', 'Светлая']);
        expect(radios.map((radio) => radio.checked)).toEqual([true, false]);
        const previews = [...card.querySelectorAll('.settings-theme-preview')];
        expect(previews.map((preview) => preview.getBoundingClientRect().width)).toEqual([168, 168]);
        expect(getComputedStyle(previews[0] as Element).borderColor).toBe(accentColour);
        expect(within(card).getByText('В ней же IDE урока и код в чате.')).not.toBeNull();
        expect(within(card).getByRole('status').textContent).toBe('');
    });

    it('turns every screen to the theme chosen once gradus has kept it, and says so', async () => {
        const paint = vi.fn<SaveTheme>(async (theme) => ({ ...claudeCode, theme }));
        renderSettings(async () => claudeCode, vi.fn(), vi.fn(), paint);
        const card = await screen.findByRole('region', { name: 'Тема' });
        await userEvent.click(screen.getByRole('radio', { name: 'Светлая' }));
        await waitFor(() => expect(document.documentElement.dataset.theme).toBe('light'));
        expect(paint.mock.calls).toEqual([['light']]);
        expect(within(card).getByRole('status').textContent).toBe('Сохранено');
        // The colours of every screen are the light theme's: the card, its text and the page.
        expect(getComputedStyle(card).backgroundColor).toBe('rgb(255, 255, 255)');
        expect(getComputedStyle(card).color).toBe('rgb(28, 32, 36)');
        expect(getComputedStyle(document.body).backgroundColor).toBe('rgb(247, 248, 250)');
        // The theme in use chosen again is not sent.
        await userEvent.click(screen.getByRole('radio', { name: 'Светлая' }));
        expect(paint).toHaveBeenCalledTimes(1);
        await userEvent.click(screen.getByRole('radio', { name: 'Тёмная' }));
        await waitFor(() => expect(document.documentElement.dataset.theme).toBe('dark'));
        expect(getComputedStyle(card).backgroundColor).toBe(surfaceColour);
    });

    it('leaves the theme as it was when gradus could not keep it, and says so', async () => {
        const paint = vi.fn<SaveTheme>(async () => {
            throw new ServerError(500, 'permission denied');
        });
        renderSettings(async () => claudeCode, vi.fn(), vi.fn(), paint);
        await userEvent.click(await screen.findByRole('radio', { name: 'Светлая' }));
        const card = screen.getByRole('region', { name: 'Тема' });
        expect((await within(card).findByRole('alert')).textContent).toBe(
            'Не удалось сохранить тему. Попробуйте ещё раз.',
        );
        expect((screen.getByRole('radio', { name: 'Тёмная' }) as HTMLInputElement).checked).toBe(true);
        expect(document.documentElement.dataset.theme).toBeUndefined();
    });

    it('sends one theme at a time, the last chosen while another was on its way after it', async () => {
        const answers: (() => void)[] = [];
        const paint = vi.fn<SaveTheme>(
            (theme) =>
                new Promise((resolve) => {
                    answers.push(() => resolve({ ...claudeCode, theme }));
                }),
        );
        renderSettings(async () => claudeCode, vi.fn(), vi.fn(), paint);
        await userEvent.click(await screen.findByRole('radio', { name: 'Светлая' }));
        await userEvent.click(screen.getByRole('radio', { name: 'Тёмная' }));
        expect(paint).toHaveBeenCalledTimes(1);
        answers.shift()?.();
        // Light kept, dark chosen since: dark is sent after it.
        await waitFor(() => expect(paint).toHaveBeenCalledTimes(2));
        expect(paint.mock.calls).toEqual([['light'], ['dark']]);
        expect(document.documentElement.dataset.theme).toBe('light');
        answers.shift()?.();
        await waitFor(() => expect(document.documentElement.dataset.theme).toBe('dark'));
        expect((screen.getByRole('radio', { name: 'Тёмная' }) as HTMLInputElement).checked).toBe(true);
    });

    it('turns the page to the theme the settings keep, should it be given in another', async () => {
        renderSettings(async () => ({ ...claudeCode, theme: 'light' }), vi.fn());
        await screen.findByRole('region', { name: 'Тема' });
        expect((screen.getByRole('radio', { name: 'Светлая' }) as HTMLInputElement).checked).toBe(true);
        await waitFor(() => expect(document.documentElement.dataset.theme).toBe('light'));
    });

    it('draws the card of the theme in English on a page given in English', async () => {
        inEnglish();
        renderSettings(async () => ({ ...claudeCode, language: 'en' }), vi.fn());
        const card = await screen.findByRole('region', { name: 'Theme' });
        const group = within(card).getByRole('group', { name: 'The theme of the interface' });
        expect(
            within(group)
                .getAllByRole('radio')
                .map((radio) => radio.closest('label')?.textContent),
        ).toEqual(['Dark', 'Light']);
        expect(card.textContent).toContain('The lesson’s IDE and the code in the chat take it too.');
        noRussianWords();
    });
});
