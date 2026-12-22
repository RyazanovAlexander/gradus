// The check of a kit of the learner's own by its example in Chromium: what is said of each way it may end, on
// the card of the chat and on the page of the kit, in both languages; the limit of time in words; what the
// example wrote as text alone, its last lines; and the actions that give the failure to the tutor and check
// again, one of them at a time, sent once, and refused. The look is that of draft/mockup/ChatKit.dc.html, which the comparison by snapshots, tools/screens/, holds.
import { act, cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { type ExampleState, type IDEState, KitNotFound, ServerError, type Started, TutorBusy } from './api';
import { KitCheck, passedOf } from './KitCheck';
import type { Telling } from './KitFailure';
import { inEnglish, noRussianWords } from './languages.setup';

afterEach(cleanup);

const card = { id: 'own-haskell', commands: [{ run: ['cabal', 'test'], flags: [], paths: false }], limitSeconds: 120 };
const bare = { ...card, commands: [], limitSeconds: 0 };
const at = '2026-12-22T12:00:00.123456789Z';
/** The image built, and the example as given, which ended at a time of its own unless it runs. */
const built = (example?: ExampleState): IDEState => ({
    state: 'built',
    version: 'aa',
    ...(example && { example: example.state === 'running' ? example : { at, ...example } }),
});
/** The tutor of a course that writes the kit, who has none of its failures unless the test says so. */
const tutor = (over: Partial<Telling> = {}): Telling => ({
    given: () => false,
    give: vi.fn(async () => {}),
    closed: false,
    settled: 0,
    ...over,
});

function drawn(
    image: IDEState | null,
    {
        of = card,
        telling = tutor() as Telling | null,
        run = vi.fn(async (): Promise<Started> => ({ status: 202, state: image as IDEState })),
    } = {},
) {
    const onState = vi.fn();
    const onRefused = vi.fn();
    const drawn = (state: IDEState | null, to = telling) => (
        <KitCheck card={of} image={state} run={run} telling={to} onState={onState} onRefused={onRefused} />
    );
    const { container, rerender } = render(drawn(image));
    const give = (state: IDEState | null, to = telling) => rerender(drawn(state, to));
    return { container, run, onState, onRefused, give };
}

const output = ['a line', '<img src=x onerror="window.hacked = true"> **b**'];
const failed: ExampleState = { state: 'failed', code: 1, output };

describe('KitCheck', () => {
    it.each<[string, ExampleState | undefined, string, string]>([
        [
            'runs',
            { state: 'running' },
            'gradus проверяет набор: выполняет его пример.',
            'gradus is checking the kit: it runs its example.',
        ],
        ['passed', { state: 'passed', output }, '', ''],
        [
            'failed',
            failed,
            `Пример набора не прошёлЕго команда завершилась с кодом 1. Последние строки вывода:${output.join('')}Курсам это не мешает, и ошибка может быть в самом примере. Тьютор получит код и конец вывода, поправит набор и покажет новую карточку.Отдать тьюторуПроверить снова`,
            `The kit’s example failedIts command exited with code 1. The last lines of its output:${output.join('')}Courses go on all the same, and the mistake may be in the example itself. The tutor will get the code and the end of the output, mend the kit and show a new card.Give it to the tutorCheck again`,
        ],
        [
            'failed and wrote nothing',
            { state: 'failed', code: 3, output: [] },
            'Пример набора не прошёлЕго команда завершилась с кодом 3.Курсам это не мешает, и ошибка может быть в самом примере. Тьютор получит код и конец вывода, поправит набор и покажет новую карточку.Отдать тьюторуПроверить снова',
            'The kit’s example failedIts command exited with code 3.Courses go on all the same, and the mistake may be in the example itself. The tutor will get the code and the end of the output, mend the kit and show a new card.Give it to the tutorCheck again',
        ],
        [
            'failed, by a gradus started since',
            { state: 'failed', code: 1 },
            'Пример набора не прошёлЕго команда завершилась с кодом 1.Курсам это не мешает, и ошибка может быть в самом примере. Проверьте снова, чтобы увидеть вывод.Проверить снова',
            'The kit’s example failedIts command exited with code 1.Courses go on all the same, and the mistake may be in the example itself. Check again to see its output.Check again',
        ],
        [
            'did not end in time',
            { state: 'timeout', output: ['slow'] },
            'Пример набора не уложился в 2 минутыgradus остановил его команду. Возможно, компьютер был занят: проверьте ещё раз. Последние строки вывода:slowТьютор получит конец вывода, поправит набор и покажет новую карточку.Отдать тьюторуПроверить снова',
            'The kit’s example did not finish in 2 minutesgradus stopped its command. The computer may have been busy: check again. The last lines of its output:slowThe tutor will get the end of the output, mend the kit and show a new card.Give it to the tutorCheck again',
        ],
        [
            'did not end in time, and wrote nothing',
            { state: 'timeout', output: [] },
            'Пример набора не уложился в 2 минутыgradus остановил его команду. Возможно, компьютер был занят: проверьте ещё раз.Тьютор получит конец вывода, поправит набор и покажет новую карточку.Отдать тьюторуПроверить снова',
            'The kit’s example did not finish in 2 minutesgradus stopped its command. The computer may have been busy: check again.The tutor will get the end of the output, mend the kit and show a new card.Give it to the tutorCheck again',
        ],
        [
            'had no container',
            { state: 'no-start', code: 127, error: 'it ended with 127', output: ['not found'] },
            'Контейнер набора не запустилсяit ended with 127not foundПока он не запускается, IDE курсов на этом наборе не откроется. Тьютор получит код и конец вывода, поправит набор и покажет новую карточку.Отдать тьюторуПроверить снова',
            'The kit’s container did not startit ended with 127not foundUntil it does, the IDE of courses on this kit will not open. The tutor will get the code and the end of the output, mend the kit and show a new card.Give it to the tutorCheck again',
        ],
        [
            'had no container, by a gradus started since',
            { state: 'no-start', code: 127 },
            'Контейнер набора не запустилсяПока он не запускается, IDE курсов на этом наборе не откроется. Проверьте снова, чтобы увидеть вывод.Проверить снова',
            'The kit’s container did not startUntil it does, the IDE of courses on this kit will not open. Check again to see its output.Check again',
        ],
        [
            'has not run',
            undefined,
            'Пример набора ещё не проверен.Проверить',
            'The kit’s example has not been checked yet.Check',
        ],
        [
            'could not be run',
            { state: 'unknown', error: 'no space left' },
            'Не удалось проверить набор.no space leftПроверить снова',
            'The kit could not be checked.no space leftCheck again',
        ],
    ])('says of an example that %s what follows, in both languages', (_, example, ru, en) => {
        expect(drawn(built(example)).container.textContent).toBe(ru);
        cleanup();
        inEnglish();
        expect(drawn(built(example)).container.textContent).toBe(en);
        noRussianWords();
    });

    it.each<[ExampleState, string]>([
        [
            failed,
            'Курсам это не мешает, и ошибка может быть в самом примере. Если причина в наборе, покажите эти строки тьютору в чате курса на этом наборе.',
        ],
        [{ state: 'failed', code: 1, output: [] }, 'Курсам это не мешает, и ошибка может быть в самом примере.'],
        [
            { state: 'failed', code: 1 },
            'Курсам это не мешает, и ошибка может быть в самом примере. Проверьте снова, чтобы увидеть вывод.',
        ],
        [
            { state: 'no-start', code: 1 },
            'Пока он не запускается, IDE курсов на этом наборе не откроется. Проверьте снова, чтобы увидеть вывод.',
        ],
        [
            { state: 'no-start', error: 'x', output: [] },
            'Пока он не запускается, IDE курсов на этом наборе не откроется. Если причина в наборе, покажите эти строки тьютору в чате курса на этом наборе.',
        ],
    ])('says on the page of the kit, where no tutor is, where to tell of it: %o', (example, note) => {
        const { container } = drawn(built(example), { telling: null });
        expect(container.querySelector('p:last-of-type')?.textContent).toBe(note);
        expect(screen.queryByRole('button', { name: 'Отдать тьютору' })).toBeNull();
    });

    it.each<[ExampleState, string]>([
        [failed, 'Курсам это не мешает, и ошибка может быть в самом примере. '],
        [{ state: 'failed', code: 1 }, 'Курсам это не мешает, и ошибка может быть в самом примере. '],
        [{ state: 'timeout', output: [] }, ''],
        [{ state: 'no-start', output: [] }, 'Пока он не запускается, IDE курсов на этом наборе не откроется. '],
    ])(
        'says that the tutor has the failure, its output there or not, and offers to check alone: %o',
        (example, said) => {
            const has = vi.fn(() => true);
            const { container } = drawn(built(example), { telling: tutor({ given: has }) });
            expect(container.querySelector('p:last-of-type')?.textContent).toBe(
                `${said}Эта ошибка у тьютора. Поправленный набор придёт в чат новой карточкой, её нужно будет подтвердить.`,
            );
            expect(screen.getAllByRole('button').map((button) => button.textContent)).toEqual(['Проверить снова']);
            expect(has).toHaveBeenCalledWith({ kit: 'own-haskell', hash: 'aa', stage: 'example', at });
        },
    );

    it('gives the failure once for two presses, and does not check meanwhile', async () => {
        let done: () => void = () => {};
        const give = vi.fn(() => new Promise<void>((resolve) => (done = resolve)));
        const { run, onState } = drawn(built(failed), { telling: tutor({ give }) });
        const button = screen.getByRole('button', { name: 'Отдать тьютору' });
        const again = screen.getByRole('button', { name: 'Проверить снова' });
        act(() => {
            button.click();
            button.click();
            again.click();
        });
        act(() => again.click());
        expect(give).toHaveBeenCalledExactlyOnceWith({ kit: 'own-haskell', hash: 'aa', stage: 'example', at });
        expect(run).not.toHaveBeenCalled();
        expect(again).toHaveAttribute('aria-disabled', 'true');
        await act(async () => done());
        expect(again).toHaveAttribute('aria-disabled', 'false');
        expect(onState).not.toHaveBeenCalled();
    });

    it('gives nothing while the learner’s turn may not be taken, and checks all the same', () => {
        const telling = tutor({ closed: true });
        const { run } = drawn(built(failed), { telling });
        const button = screen.getByRole('button', { name: 'Отдать тьютору' });
        expect(button).toHaveAttribute('aria-disabled', 'true');
        act(() => button.click());
        expect(telling.give).not.toHaveBeenCalled();
        act(() => screen.getByRole('button', { name: 'Проверить снова' }).click());
        expect(run).toHaveBeenCalledTimes(1);
    });

    it('says why the failure was not given, until a call of the tutor ends, or asks what the kit is', async () => {
        const give = vi
            .fn(async () => {})
            .mockRejectedValueOnce(new TutorBusy(409, 'busy'))
            .mockRejectedValueOnce(new TypeError('no server'))
            .mockRejectedValueOnce(new TutorBusy(409, 'the output is lost', 'lost'));
        const on = drawn(built(failed), { telling: tutor({ give }) });
        const press = () => act(async () => screen.getByRole('button', { name: 'Отдать тьютору' }).click());
        await press();
        expect(screen.getByRole('alert').textContent).toBe('Сейчас не отдать: тьютор ещё отвечает.');
        on.give(built(failed), tutor({ give, settled: 1 }));
        expect(screen.queryByRole('alert')).toBeNull();
        await press();
        expect(screen.getByRole('alert').textContent).toBe('Не удалось отдать ошибку. Попробуйте ещё раз.');
        expect(on.onRefused).not.toHaveBeenCalled();
        await press();
        expect(screen.queryByRole('alert')).toBeNull();
        expect(on.onRefused).toHaveBeenCalledTimes(1);
    });

    it.each([
        [1, '1 секунду', '1 second'],
        [30, '30 секунд', '30 seconds'],
        [60, '1 минуту', '1 minute'],
        [90, '90 секунд', '90 seconds'],
        [92, '92 секунды', '92 seconds'],
        [120, '2 минуты', '2 minutes'],
        [300, '5 минут', '5 minutes'],
        [660, '11 минут', '11 minutes'],
        [1260, '21 минуту', '21 minutes'],
    ])('names the limit of %i seconds: %s, %s', (limitSeconds, ru, en) => {
        const of = { ...card, limitSeconds };
        drawn(built({ state: 'timeout', output: [] }), { of });
        expect(screen.getByRole('status').textContent).toBe(`Пример набора не уложился в ${ru}`);
        cleanup();
        inEnglish();
        drawn(built({ state: 'timeout', output: [] }), { of });
        expect(screen.getByRole('status').textContent).toBe(`The kit’s example did not finish in ${en}`);
    });

    it('speaks of the container alone of a kit of no command, which has no example', () => {
        const { give } = drawn(built(), { of: bare });
        const status = screen.getByRole('status');
        expect(status.textContent).toBe('Контейнер набора ещё не проверен.');
        give(built({ state: 'running' }));
        expect(status.textContent).toBe('gradus проверяет набор: запускает его контейнер.');
        expect(passedOf(built({ state: 'passed' }), bare)).toBe('starts');
        expect(passedOf(built({ state: 'passed' }), card)).toBe('passed');
        expect(passedOf(built(failed), card)).toBeNull();
        expect(passedOf(null, card)).toBeNull();
    });

    it('draws what the example wrote as text alone, its last lines', () => {
        const many = [...Array.from({ length: 30 }, (_, i) => `line ${i}`), ...output];
        const { container } = drawn(built({ ...failed, output: many }));
        const lines = [...container.querySelectorAll('.ide-output-line')].map((line) => line.textContent);
        expect(lines).toEqual(many.slice(-12));
        expect(container.querySelector('img, strong strong, .ide-output strong')).toBeNull();
        expect('hacked' in window).toBe(false);
    });

    it('says what changes in a status that is there before, and nothing while there is no image', () => {
        const { container, give } = drawn(null);
        const status = screen.getByRole('status');
        expect(status.textContent).toBe('');
        // Empty, it takes no place among what stands around it.
        expect(getComputedStyle(status).position).toBe('absolute');
        for (const state of ['not-built', 'building', 'failed', 'no-docker']) {
            give({ state });
            expect(container.textContent).toBe('');
        }
        give(built({ state: 'running' }));
        expect(status.textContent).toBe('gradus проверяет набор: выполняет его пример.');
        expect(screen.queryByRole('button')).toBeNull();
        give(built(failed));
        expect(screen.getByRole('status')).toBe(status);
        expect(status.textContent).toBe('Пример набора не прошёл');
        expect(status.contains(screen.getByText('a line'))).toBe(false);
    });

    it('checks again once for two presses, and gives the state it is answered with', async () => {
        let answer: (started: Started) => void = () => {};
        const run = vi.fn(() => new Promise<Started>((resolve) => (answer = resolve)));
        const { onState } = drawn(built(failed), { run });
        const again = screen.getByRole('button', { name: 'Проверить снова' });
        act(() => {
            again.click();
            again.click();
        });
        expect(again).toHaveAttribute('aria-disabled', 'true');
        expect(run).toHaveBeenCalledExactlyOnceWith('own-haskell');
        const running = built({ state: 'running' });
        await act(async () => answer({ status: 202, state: running }));
        expect(onState).toHaveBeenCalledExactlyOnceWith(running);
    });

    it('says that it could not, until the example is in another state, and gives an image that is gone', async () => {
        const run = vi
            .fn(async (): Promise<Started> => ({ status: 409, state: { state: 'not-built' } }))
            .mockRejectedValueOnce(new TypeError('no server'))
            // The image is there, and the example was not run: gradus stops.
            .mockResolvedValueOnce({ status: 409, state: built(failed) });
        const { give, onState, onRefused } = drawn(built(failed), { run });
        const press = () => act(async () => screen.getByRole('button', { name: 'Проверить снова' }).click());
        for (let i = 0; i < 2; i++) {
            await press();
            expect(screen.getByRole('alert').textContent).toBe('Не удалось проверить. Попробуйте ещё раз.');
        }
        expect(onState).not.toHaveBeenCalled();
        give(built({ state: 'running' }));
        expect(screen.queryByRole('alert')).toBeNull();
        give(built(failed));
        await press();
        expect(onState).toHaveBeenCalledExactlyOnceWith({ state: 'not-built' });
        expect(onRefused).not.toHaveBeenCalled();
    });

    it.each([new KitNotFound('gone'), new ServerError(409, 'not confirmed', 'unconfirmed')])(
        'tells that gradus may not use the kit now: %s',
        async (error) => {
            const { onRefused } = drawn(built(), { run: vi.fn(() => Promise.reject(error)) });
            await act(async () => screen.getByRole('button', { name: 'Проверить' }).click());
            expect(onRefused).toHaveBeenCalledTimes(1);
            expect(screen.queryByRole('alert')).toBeNull();
        },
    );
});
