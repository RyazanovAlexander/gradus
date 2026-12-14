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
import { type ReadSettings, type SaveSettings, Settings } from './Settings';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
});

const accentColour = 'rgb(242, 184, 102)';
const surfaceColour = 'rgb(24, 27, 32)';

const claudeCode: Read = { provider: 'claude-code', model: '', baseURL: '', key: false };

/** A server that keeps whatever it is given, and the choices it was given. */
function server(start: Read = claudeCode) {
    let kept = start;
    const read: ReadSettings = async () => kept;
    const save = vi.fn<SaveSettings>(async (choice: Choice) => {
        kept = { ...choice, key: kept.key };
        return kept;
    });
    return { read, save };
}

function renderSettings(read: ReadSettings, save: SaveSettings) {
    render(
        <Frame screen={{ kind: 'settings' }}>
            <Settings readSettings={read} writeSettings={save} />
        </Frame>,
    );
}

const tile = (name: string) => screen.getByRole('radio', { name });
const model = () => screen.getByRole('textbox', { name: 'Модель' });
const baseURL = () => screen.getByRole('textbox', { name: 'Адрес API' });
const saved = () => screen.getByRole('status');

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
        const none = server({ provider: 'openai', model: 'qwen3', baseURL: '', key: false });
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
                    answers.push(() => resolve({ ...choice, key: false }));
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
});
