// The cards of the tutor's widgets in the course's chat, in Chromium: where a call puts them in the
// column, a scale, a choice and a free text before they are sent, sent, and opened again, the card
// of the course's goal drafted, confirmed and replaced, the change of the goal, the ready replies,
// and the course's name by its goal. The stream and the server are the test's own.
import { act, cleanup, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type Course, type Entry, ServerError, type StreamEvent, TutorBusy } from './api';
import { type AnswerWidget, Chat, type Confirm, type Send } from './Chat';
import { Frame } from './Frame';
import { texts } from './i18n';
import type { ReadKits } from './Kits';

const AMEND = texts.ru.chat.amend;

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
});

const course: Course = { id: 'c', name: 'Составь мне курс по конкурентности в Go', created: '2026-12-08T15:30:12Z' };

const at = '2026-12-08T15:30:12.345+03:00';
const entry = (seq: number, type: string, data: Record<string, unknown>, by: Entry['by'] = 'gradus'): Entry => ({
    seq,
    at,
    by,
    type,
    data,
});

const scale = {
    title: 'Насколько уверенно вы владеете темами',
    steps: ['не знаком', 'слышал', 'пользуюсь уверенно'],
    topics: ['Каналы и select', 'context и отмена'],
};
const one = { title: 'Где вы пишете на Go?', options: ['Сервисы', 'Утилиты', 'Нигде'] };
const several = { title: 'Что вы уже применяли?', options: ['Mutex', 'Cond', 'errgroup'], multiple: true };
const formulas = { title: "Чему равна $(x^2)'$?", options: ['$2x$', '**x** за $5', '$\\frac{x^3}{3}$'] };
const free = { title: 'Расскажите о последней гонке, которую вы нашли' };
const goal = (subject: string) => ({
    subject,
    why: 'Уверенно писать конкурентный код на Go',
    term: 'Месяц',
    finish: ['Нахожу гонку, дедлок и утечку горутин в чужом коде'],
});

/** The call of a tool numbered seq in the call, and its result shown. */
const tool = (seq: number, call: number, name: string, input: unknown): Entry[] => [
    entry(seq, 'call.tool', { call, name, input }, 'model'),
    entry(seq + 1, 'call.result', { call, tool: seq, text: 'shown', failed: false }),
];

/** The chat of the course with a stream of the test's own, and its server's calls replaced. */
async function opened({
    send = vi.fn<Send>(),
    answer = vi.fn<AnswerWidget>(),
    confirm = vi.fn<Confirm>(),
    read = vi.fn(async () => course),
    readKits = vi.fn<ReadKits>(async () => ({ kits: [] })),
}: {
    send?: Send;
    answer?: AnswerWidget;
    confirm?: Confirm;
    read?: () => Promise<Course>;
    readKits?: ReadKits;
} = {}) {
    let on: ((event: StreamEvent) => void) | null = null;
    const watch = vi.fn((_: string, listener: (event: StreamEvent) => void) => {
        on = listener;
        return () => {};
    });
    render(
        <Frame>
            <Chat
                id={course.id}
                read={read}
                watch={watch}
                send={send}
                answer={answer}
                confirm={confirm}
                readKits={readKits}
            />
        </Frame>,
    );
    await vi.waitFor(() => expect(watch).toHaveBeenCalled());
    const give = (...events: StreamEvent[]) =>
        act(() => {
            for (const event of events) {
                on?.(event);
            }
        });
    const entries = (...list: Entry[]) => give(...list.map((each): StreamEvent => ({ kind: 'entry', entry: each })));
    return { give, entries, read };
}

/** The course created, and the call 2 that showed the tools, ended. */
async function showing(calls: Entry[], options: Parameters<typeof opened>[0] = {}) {
    const s = await opened(options);
    await s.entries(
        entry(1, 'course.created', { request: course.name }, 'learner'),
        entry(2, 'call.started', { cause: 1, provider: 'openai' }),
        ...calls,
        entry(90, 'call.ended', { call: 2, outcome: 'answered' }),
    );
    await s.give({ kind: 'call', call: 0 });
    return s;
}

const card = (name: string) => screen.getByRole('region', { name });
const button = (name: string) => screen.getByRole('button', { name });
const unavailable = (name: string) => button(name).getAttribute('aria-disabled') === 'true';
const field = () => screen.getByRole('textbox', { name: 'Сообщение тьютору' }) as HTMLInputElement;

describe('the cards of the widgets', () => {
    it('puts the texts and cards of one call into one turn, in the order of the journal', async () => {
        await showing([
            entry(3, 'call.message', { call: 2, text: 'Сначала два вопроса.' }, 'model'),
            ...tool(4, 2, 'ask_choice', one),
            ...tool(6, 2, 'ask_scale', scale),
            entry(8, 'call.message', { call: 2, text: 'Ответьте, когда будете готовы.' }, 'model'),
        ]);
        const words = (text: string) => screen.getByText(text).closest('.chat-tutor');
        const before = words('Сначала два вопроса.');
        const turn = before?.parentElement as HTMLElement;
        expect(turn.className).toBe('chat-turn');
        expect([...turn.children]).toEqual([
            before,
            card(one.title),
            card(scale.title),
            words('Ответьте, когда будете готовы.'),
        ]);
        const look = getComputedStyle(card(scale.title));
        expect([look.padding, look.borderRadius, look.backgroundColor, look.borderTopColor]).toEqual([
            '20px',
            '16px',
            'rgb(24, 27, 32)',
            'rgb(47, 53, 62)',
        ]);
        expect(getComputedStyle(turn).rowGap).toBe('14px');
    });

    it('draws no card for a widget whose result failed, and no turn of nothing', async () => {
        await showing([
            entry(3, 'call.tool', { call: 2, name: 'ask_text', input: free }, 'model'),
            entry(4, 'call.result', { call: 2, tool: 3, text: 'Nothing is shown', failed: true }),
        ]);
        expect(screen.queryByRole('region')).toBeNull();
        expect(document.querySelector('.chat-turn')).toBeNull();
    });

    it('writes the message being written into the turn of its call, after its cards', async () => {
        const s = await opened();
        await s.entries(
            entry(1, 'course.created', { request: course.name }, 'learner'),
            entry(2, 'call.started', { cause: 1, provider: 'openai' }),
            ...tool(3, 2, 'ask_text', free),
        );
        await s.give({ kind: 'call', call: 2 }, { kind: 'delta', call: 2, text: 'И ещё' });
        const writing = screen.getByText('И ещё').closest('.chat-tutor') as HTMLElement;
        expect(writing.parentElement).toBe(card(free.title).parentElement);
        expect(card(free.title).compareDocumentPosition(writing) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    });

    it('draws a scale at its first step, sends the steps chosen, and says so once the stream gives the answer', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(91, 'widget.answered', {}, 'learner'));
        const s = await showing(tool(3, 2, 'ask_scale', scale), { answer });
        const slider = screen.getByRole('slider', { name: 'context и отмена' }) as HTMLInputElement;
        expect([slider.value, slider.min, slider.max]).toEqual(['0', '0', '2']);
        expect(slider.getAttribute('aria-valuetext')).toBe('не знаком');
        expect(screen.getAllByText('не знаком')).toHaveLength(2);
        slider.focus();
        await userEvent.keyboard('{ArrowRight}{ArrowRight}');
        expect(slider.getAttribute('aria-valuetext')).toBe('пользуюсь уверенно');
        expect(screen.queryByText('Ответы отправлены')).toBeNull();
        expect(unavailable('Отправить ответы')).toBe(false);

        await userEvent.click(button('Отправить ответы'));
        expect(answer).toHaveBeenCalledWith(course.id, 3, { steps: [0, 2] });
        // The answer starts a call: the field and the card wait for it.
        await vi.waitFor(() => expect(field().readOnly).toBe(true));
        expect(unavailable('Отправить ответы')).toBe(true);
        await s.entries(entry(91, 'widget.answered', { tool: 3, answer: { steps: [0, 2] } }, 'learner'));
        expect(screen.getByText('Ответы отправлены').checkVisibility()).toBe(true);
        expect(slider.value).toBe('2');
        expect(field().readOnly).toBe(true);
        await s.entries(entry(92, 'call.started', { cause: 91, provider: 'openai' }));
        await s.entries(entry(93, 'call.ended', { call: 92, outcome: 'answered' }));
        expect(field().readOnly).toBe(false);
    });

    it('opens a sent card by «Изменить ответы», or by a change of its field, and closes it again by «Отмена»', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(92, 'widget.answered', {}, 'learner'));
        const s = await showing(
            [
                ...tool(3, 2, 'ask_scale', scale),
                entry(5, 'widget.answered', { tool: 3, answer: { steps: [1, 1] } }, 'learner'),
            ],
            { answer },
        );
        const slider = screen.getByRole('slider', { name: 'Каналы и select' }) as HTMLInputElement;
        expect(slider.value).toBe('1');
        const foot = screen.getByText('Ответы отправлены').closest('.chat-card-foot') as HTMLElement;
        expect(getComputedStyle(foot).justifyContent).toBe('space-between');

        await userEvent.click(button('Изменить ответы'));
        expect(screen.queryByText('Ответы отправлены')).toBeNull();
        await userEvent.click(button('Отмена'));
        expect(screen.getByText('Ответы отправлены').checkVisibility()).toBe(true);

        slider.focus();
        await userEvent.keyboard('{ArrowLeft}');
        expect(screen.queryByText('Ответы отправлены')).toBeNull();
        await userEvent.click(button('Отправить ответы'));
        expect(answer).toHaveBeenCalledWith(course.id, 3, { steps: [0, 1] });
        await s.entries(entry(92, 'widget.answered', { tool: 3, answer: { steps: [0, 1] } }, 'learner'));
        expect(screen.getByText('Ответы отправлены').checkVisibility()).toBe(true);
        expect(slider.value).toBe('0');
    });

    it('draws a choice of one as radio buttons, and sends nothing until one is chosen', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(91, 'widget.answered', {}, 'learner'));
        await showing(tool(3, 2, 'ask_choice', one), { answer });
        expect(screen.getByRole('group', { name: one.title })).toBeTruthy();
        expect(screen.queryByText('Можно выбрать несколько')).toBeNull();
        expect(unavailable('Отправить ответы')).toBe(true);
        await userEvent.click(button('Отправить ответы'), { force: true });
        expect(answer).not.toHaveBeenCalled();
        await userEvent.click(screen.getByRole('radio', { name: 'Сервисы' }));
        await userEvent.click(screen.getByRole('radio', { name: 'Утилиты' }));
        expect((screen.getByRole('radio', { name: 'Сервисы' }) as HTMLInputElement).checked).toBe(false);
        await userEvent.click(button('Отправить ответы'));
        expect(answer).toHaveBeenCalledWith(course.id, 3, { chosen: [1] });
        expect(screen.getByRole('radio', { name: 'Утилиты' }).getBoundingClientRect().height).toBeGreaterThan(0);
        expect(screen.getByText('Утилиты').closest('label')?.getBoundingClientRect().height).toBe(44);
    });

    it('draws the formulas of a question and of its options, and no Markdown of theirs', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(91, 'widget.answered', {}, 'learner'));
        await showing(tool(3, 2, 'ask_choice', formulas), { answer });
        await vi.waitFor(() => expect(document.querySelectorAll('.chat-option math')).toHaveLength(2));
        expect(screen.getByRole('heading', { name: /^Чему равна/ }).querySelectorAll('math')).toHaveLength(1);
        const radios = screen.getAllByRole('radio');
        expect(radios.map((radio) => radio.closest('label')?.querySelector('math') !== null)).toEqual([
            true,
            false,
            true,
        ]);
        expect(screen.getByText('**x** за $5').checkVisibility()).toBe(true);
        // The formula is the option's: a click on it chooses the option.
        await userEvent.click(radios[2]?.closest('label')?.querySelector('mfrac') as Element);
        await userEvent.click(button('Отправить ответы'));
        expect(answer).toHaveBeenCalledWith(course.id, 3, { chosen: [2] });
    });

    it('draws a choice of several as check boxes, says so, and sends the options in their order', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(91, 'widget.answered', {}, 'learner'));
        await showing(tool(3, 2, 'ask_choice', several), { answer });
        expect(screen.getByText('Можно выбрать несколько').checkVisibility()).toBe(true);
        await userEvent.click(screen.getByRole('checkbox', { name: 'errgroup' }));
        await userEvent.click(screen.getByRole('checkbox', { name: 'Mutex' }));
        await userEvent.click(screen.getByRole('checkbox', { name: 'Cond' }));
        await userEvent.click(screen.getByRole('checkbox', { name: 'Cond' }));
        await userEvent.click(button('Отправить ответы'));
        expect(answer).toHaveBeenCalledWith(course.id, 3, { chosen: [0, 2] });
    });

    it('draws a free text as a field of several lines, and sends nothing blank', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(91, 'widget.answered', {}, 'learner'));
        const s = await showing(tool(3, 2, 'ask_text', free), { answer });
        const text = screen.getByRole('textbox', { name: free.title }) as HTMLTextAreaElement;
        expect(text.tagName).toBe('TEXTAREA');
        await userEvent.type(text, '   ');
        expect(unavailable('Отправить ответы')).toBe(true);
        await userEvent.type(text, 'В пуле воркеров');
        await userEvent.click(button('Отправить ответы'));
        expect(answer).toHaveBeenCalledWith(course.id, 3, { text: 'В пуле воркеров' });
        await s.entries(entry(91, 'widget.answered', { tool: 3, answer: { text: 'В пуле воркеров' } }, 'learner'));
        expect(text.value).toBe('В пуле воркеров');
        expect(screen.getByText('Ответы отправлены').checkVisibility()).toBe(true);
    });

    it('takes an answer whose sending failed for sent once the stream gives it, and clears the field’s failure', async () => {
        const send = vi.fn<Send>(async () => {
            throw new TutorBusy(409, 'busy');
        });
        const answer = vi.fn<AnswerWidget>(async () => {
            throw new TypeError('network');
        });
        const s = await showing(tool(3, 2, 'ask_choice', one), { send, answer });
        await userEvent.type(field(), 'Вопрос{Enter}');
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Тьютор ещё отвечает: напишите, когда он закончит.',
        );
        await userEvent.click(screen.getByRole('radio', { name: 'Сервисы' }));
        await userEvent.click(button('Отправить ответы'));
        await vi.waitFor(() =>
            expect(screen.getAllByRole('alert').map((alert) => alert.textContent)).toEqual([
                'Не удалось отправить ответы. Попробуйте ещё раз.',
            ]),
        );
        await s.entries(entry(91, 'widget.answered', { tool: 3, answer: { chosen: [0] } }, 'learner'));
        expect(screen.queryByRole('alert')).toBeNull();
        expect(screen.getByText('Ответы отправлены').checkVisibility()).toBe(true);
    });

    it('keeps an answer the server refused open, whatever the stream gives, and says a text too long so', async () => {
        const answer = vi.fn<AnswerWidget>(async () => {
            throw new ServerError(413, 'the answer is too long');
        });
        const s = await showing(tool(3, 2, 'ask_text', free), { answer });
        await userEvent.type(screen.getByRole('textbox', { name: free.title }), 'Длинно');
        await userEvent.click(button('Отправить ответы'));
        expect((await screen.findByRole('alert')).textContent).toBe('Ответ слишком длинный: сократите его.');
        await s.entries(entry(91, 'widget.answered', { tool: 3, answer: { text: 'Другое' } }, 'learner'));
        expect(screen.getByRole('alert').textContent).toBe('Ответ слишком длинный: сократите его.');
        expect((screen.getByRole('textbox', { name: free.title }) as HTMLTextAreaElement).value).toBe('Длинно');
    });

    it('waits no longer than the stream does: a card whose entry changed nothing can be sent again', async () => {
        const answer = vi.fn<AnswerWidget>(async () => entry(91, 'widget.answered', {}, 'learner'));
        const s = await showing(tool(3, 2, 'ask_choice', one), { answer });
        await userEvent.click(screen.getByRole('radio', { name: 'Сервисы' }));
        await userEvent.click(button('Отправить ответы'));
        await vi.waitFor(() => expect(unavailable('Отправить ответы')).toBe(true));
        // An entry this screen does not take as the answer: the card is not held by it.
        await s.entries(entry(91, 'widget.answered', { tool: 3, answer: { chosen: [7] } }, 'learner'));
        await s.give({ kind: 'call', call: 0 });
        expect(unavailable('Отправить ответы')).toBe(false);
    });

    it('sends no answer while a call runs', async () => {
        const answer = vi.fn<AnswerWidget>();
        const s = await opened({ answer });
        await s.entries(
            entry(1, 'course.created', { request: course.name }, 'learner'),
            entry(2, 'call.started', { cause: 1, provider: 'openai' }),
            ...tool(3, 2, 'ask_scale', scale),
        );
        await s.give({ kind: 'call', call: 2 });
        expect(unavailable('Отправить ответы')).toBe(true);
        await userEvent.click(button('Отправить ответы'), { force: true });
        expect(answer).not.toHaveBeenCalled();
    });

    for (const [name, error, said] of [
        ['the tutor answers', new TutorBusy(409, 'busy'), 'Тьютор ещё отвечает: отправьте, когда он закончит.'],
        ['the server fails', new ServerError(500, 'disk'), 'Не удалось отправить ответы. Попробуйте ещё раз.'],
    ] as const) {
        it(`says so under the card when ${name}, keeps the answer, and sends again`, async () => {
            const answer = vi.fn<AnswerWidget>(async () => {
                throw error;
            });
            await showing(tool(3, 2, 'ask_choice', one), { answer });
            await userEvent.click(screen.getByRole('radio', { name: 'Нигде' }));
            await userEvent.click(button('Отправить ответы'));
            expect((await screen.findByRole('alert')).textContent).toBe(said);
            expect(card(one.title).contains(screen.getByRole('alert'))).toBe(true);
            expect((screen.getByRole('radio', { name: 'Нигде' }) as HTMLInputElement).checked).toBe(true);
            expect(field().readOnly).toBe(false);
            expect(unavailable('Отправить ответы')).toBe(false);
        });
    }
});

describe('«Цель курса»', () => {
    it('names a kit of the learner’s own by its name, confirmed or not, and by its folder with no name', async () => {
        const own = { purpose: '', categories: [] };
        const readKits = vi.fn<ReadKits>(async () => ({
            kits: [
                { ...own, id: 'own-haskell', name: 'Haskell', standing: 'unconfirmed' },
                { ...own, id: 'own-ocaml', name: 'ocaml', standing: 'unreadable' },
            ],
        }));
        await showing(
            ['own-haskell', 'own-ocaml', 'own-gone'].flatMap((kit, n) =>
                tool(4 + 2 * n, 2, 'draft_goal', { ...goal('Чистые функции'), kit }),
            ),
            { readKits },
        );
        const cards = screen.getAllByRole('region', { name: 'Цель курса' });
        await vi.waitFor(() => expect(cards[0]?.textContent).toContain('НаборHaskell'));
        expect(cards[1]?.textContent).toContain('Наборocaml');
        expect(cards[2]?.textContent).toContain('Наборgone');
    });

    it('names its kit by its name, or by its id while the name is not known', async () => {
        const readKits = vi.fn<ReadKits>(async () => ({
            kits: [{ id: 'abacus', name: 'Abacus', purpose: 'Устный счёт', categories: [] }],
        }));
        await showing(
            [
                ...tool(4, 2, 'draft_goal', { ...goal('Устный счёт'), kit: 'abacus' }),
                ...tool(6, 2, 'draft_goal', { ...goal('Счёт на логарифмической линейке'), kit: 'slide-rule' }),
            ],
            { readKits },
        );
        const [first, second] = screen.getAllByRole('region', { name: 'Цель курса' });
        await vi.waitFor(() => expect(first?.textContent).toContain('НаборAbacus'));
        expect(second?.textContent).toContain('Наборslide-rule');
        expect(readKits).toHaveBeenCalledTimes(1);
        const labels = [...(first?.querySelectorAll('dt') ?? [])].map((label) => label.textContent);
        expect(labels).toEqual(['Предмет', 'Зачем', 'Срок и время', 'Набор']);
    });

    it('draws the draft, names the course by it, and confirms it', async () => {
        const confirm = vi.fn<Confirm>(async () => entry(91, 'goal.confirmed', {}, 'learner'));
        const readKits = vi.fn<ReadKits>(async () => ({ kits: [] }));
        const s = await showing(
            [
                entry(3, 'call.message', { call: 2, text: 'Вот как я понял задачу.' }, 'model'),
                ...tool(4, 2, 'draft_goal', goal('Конкурентность в Go')),
            ],
            { confirm, readKits },
        );
        const draft = card('Цель курса');
        expect(draft.textContent).toContain('черновик');
        for (const line of ['Предмет', 'Зачем', 'Срок и время', 'Финиш: что вы будете уметь', 'Месяц']) {
            expect(draft.textContent).toContain(line);
        }
        expect(draft.textContent).not.toContain('Набор');
        // A draft written before the kits names none: the kits are not read for it.
        expect(readKits).not.toHaveBeenCalled();
        expect(screen.getByRole('listitem').textContent).toBe(goal('').finish[0]);
        expect(screen.getByText('Цель можно менять по ходу курса так же, как маршрут.').checkVisibility()).toBe(true);
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Конкурентность в Go');
        const look = getComputedStyle(button('Подтвердить и построить маршрут'));
        expect([look.backgroundColor, look.color, look.fontWeight, look.borderRadius]).toEqual([
            'rgb(242, 184, 102)',
            'rgb(15, 17, 20)',
            '600',
            '22px',
        ]);

        await userEvent.click(button('Подтвердить и построить маршрут'));
        expect(confirm).toHaveBeenCalledWith(course.id, 4);
        expect(unavailable('Подтвердить и построить маршрут')).toBe(true);
        await s.entries(entry(91, 'goal.confirmed', { tool: 4 }, 'learner'));
        expect(draft.textContent).toContain('подтверждена');
        expect(screen.queryByRole('button', { name: 'Подтвердить и построить маршрут' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Изменить' })).toBeNull();
        expect(draft.textContent).not.toContain('Маршрут по этой цели');
        // Confirming calls the tutor, which builds the route: the field waits for the call.
        expect(field().readOnly).toBe(true);
        await s.entries(entry(92, 'call.started', { cause: 91, provider: 'openai' }));
        await s.entries(entry(93, 'call.ended', { call: 92, outcome: 'answered' }));
        expect(field().readOnly).toBe(false);
        expect(s.read).toHaveBeenCalledTimes(1);
    });

    it('marks a draft a later one replaced, and names the course by the later', async () => {
        const s = await showing(tool(3, 2, 'draft_goal', goal('Go')));
        await s.entries(
            entry(91, 'message.sent', { text: 'Поменяй предмет' }, 'learner'),
            entry(92, 'call.started', { cause: 91, provider: 'openai' }),
            ...tool(93, 92, 'draft_goal', goal('Go и Rust')),
            entry(95, 'call.ended', { call: 92, outcome: 'answered' }),
        );
        const [first, second] = screen.getAllByRole('region', { name: 'Цель курса' });
        expect(first?.textContent).toContain('заменена');
        expect(first?.querySelector('button')).toBeNull();
        expect(second?.textContent).toContain('черновик');
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Go и Rust');
    });

    for (const [name, error, said] of [
        [
            'refused',
            new TutorBusy(409, 'busy'),
            'Цель сейчас не подтвердить: тьютор ещё отвечает или уже предложил другую.',
        ],
        ['failed', new ServerError(500, 'disk'), 'Не удалось подтвердить цель. Попробуйте ещё раз.'],
    ] as const) {
        it(`says so when the confirmation is ${name}, and lets it be sent again`, async () => {
            const confirm = vi.fn<Confirm>(async () => {
                throw error;
            });
            await showing(tool(3, 2, 'draft_goal', goal('Go')), { confirm });
            await userEvent.click(button('Подтвердить и построить маршрут'));
            expect((await screen.findByRole('alert')).textContent).toBe(said);
            expect(unavailable('Подтвердить и построить маршрут')).toBe(false);
        });
    }

    it('opens the field with «Изменить в цели: » by «Изменить», the cursor at its end, and sends nothing', async () => {
        const send = vi.fn<Send>();
        await showing(tool(3, 2, 'draft_goal', goal('Go')), { send });
        await userEvent.click(button('Изменить'));
        expect(field().value).toBe(AMEND);
        expect(document.activeElement).toBe(field());
        expect(field().selectionStart).toBe(AMEND.length);
        await userEvent.keyboard('срок — две недели');
        await userEvent.click(button('Изменить'));
        expect(field().value).toBe(`${AMEND}срок — две недели`);
        expect(field().selectionStart).toBe(field().value.length);
        await userEvent.clear(field());
        await userEvent.type(field(), 'Срок');
        await userEvent.click(button('Изменить'));
        expect(field().value).toBe(`${AMEND}Срок`);
        expect(send).not.toHaveBeenCalled();
    });

    it('waits no longer than the stream does for a confirmation and the call after it', async () => {
        const confirm = vi.fn<Confirm>(async () => entry(91, 'goal.confirmed', {}, 'learner'));
        const s = await showing(tool(3, 2, 'draft_goal', goal('Go')), { confirm });
        await userEvent.click(button('Подтвердить и построить маршрут'));
        await vi.waitFor(() => expect(unavailable('Подтвердить и построить маршрут')).toBe(true));
        await s.entries(entry(91, 'goal.confirmed', { tool: 42 }, 'learner'));
        // A call of the tutor follows the confirmation.
        expect(unavailable('Подтвердить и построить маршрут')).toBe(true);
        await s.entries(entry(92, 'call.started', { cause: 91, provider: 'openai' }));
        await s.entries(entry(93, 'call.ended', { call: 92, outcome: 'answered' }));
        expect(unavailable('Подтвердить и построить маршрут')).toBe(false);
    });

    it('opens nothing by «Изменить» while a call runs, and sends no field that holds only what it opened it with', async () => {
        const send = vi.fn<Send>();
        const s = await showing(tool(3, 2, 'draft_goal', goal('Go')), { send });
        await userEvent.click(button('Изменить'));
        expect(unavailable('Отправить')).toBe(true);
        await userEvent.type(field(), '{Enter}');
        expect(send).not.toHaveBeenCalled();
        await userEvent.clear(field());
        await s.entries(
            entry(91, 'message.sent', { text: 'Ещё' }, 'learner'),
            entry(92, 'call.started', { cause: 91, provider: 'openai' }),
        );
        expect(unavailable('Изменить')).toBe(true);
        await userEvent.click(button('Изменить'), { force: true });
        expect(field().value).toBe('');
    });

    it('sends no confirmation while a call runs', async () => {
        const confirm = vi.fn<Confirm>();
        const s = await opened({ confirm });
        await s.entries(
            entry(1, 'course.created', { request: course.name }, 'learner'),
            entry(2, 'call.started', { cause: 1, provider: 'openai' }),
            ...tool(3, 2, 'draft_goal', goal('Go')),
        );
        await s.give({ kind: 'call', call: 2 });
        await userEvent.click(button('Подтвердить и построить маршрут'), { force: true });
        expect(confirm).not.toHaveBeenCalled();
    });
});

describe('the ready replies', () => {
    it('stand over the field, send their text as the learner’s message, and go once the learner has sent', async () => {
        const send = vi.fn<Send>(async () => entry(91, 'message.sent', {}, 'learner'));
        const s = await showing(
            tool(3, 2, 'offer_replies', { replies: ['Хватит вопросов, давайте задачу', 'Указать срок'] }),
            {
                send,
            },
        );
        const reply = button('Хватит вопросов, давайте задачу');
        expect(reply.compareDocumentPosition(field()) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        const look = getComputedStyle(reply);
        expect([look.minHeight, look.padding, look.borderRadius, look.fontSize, look.borderTopColor]).toEqual([
            '44px',
            '0px 16px',
            '22px',
            '14px',
            'rgb(74, 82, 94)',
        ]);
        await userEvent.type(field(), 'черновик');
        await userEvent.click(reply);
        expect(send).toHaveBeenCalledWith(course.id, 'Хватит вопросов, давайте задачу');
        // What the learner typed stays in the field.
        expect(field().value).toBe('черновик');
        await vi.waitFor(() => expect(unavailable('Указать срок')).toBe(true));
        await s.entries(entry(91, 'message.sent', { text: 'Хватит вопросов, давайте задачу' }, 'learner'));
        expect(screen.queryByRole('button', { name: 'Указать срок' })).toBeNull();
    });

    it('send nothing while a call runs', async () => {
        const send = vi.fn<Send>();
        const s = await opened({ send });
        await s.entries(
            entry(1, 'course.created', { request: course.name }, 'learner'),
            entry(2, 'call.started', { cause: 1, provider: 'openai' }),
            ...tool(3, 2, 'offer_replies', { replies: ['Да'] }),
        );
        await s.give({ kind: 'call', call: 2 });
        expect(unavailable('Да')).toBe(true);
        await userEvent.click(button('Да'), { force: true });
        expect(send).not.toHaveBeenCalled();
    });

    it('keep a reply whose answer was lost in no field, once the stream gives it', async () => {
        const send = vi.fn<Send>(async () => {
            throw new TypeError('network');
        });
        const s = await showing(tool(3, 2, 'offer_replies', { replies: ['Да'] }), { send });
        await userEvent.type(field(), 'своё');
        await userEvent.click(button('Да'));
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Не удалось отправить сообщение. Попробуйте ещё раз.',
        );
        await s.entries(entry(91, 'message.sent', { text: 'Да' }, 'learner'));
        expect(screen.queryByRole('alert')).toBeNull();
        expect(field().value).toBe('своё');
    });
});
