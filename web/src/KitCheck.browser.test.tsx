// The check of a kit of the learner's own by its example in Chromium: what is said of each way it may end, on
// the card of the chat and on the page of the kit, in both languages; the limit of time in words; what the
// example wrote as text alone, its last lines; and the action that checks again, sent once, and refused. The
// look is that of draft/mockup/ChatKit.dc.html, which the comparison by snapshots, tools/screens/, holds.
import { act, cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { type ExampleState, type IDEState, KitNotFound, ServerError, type Started } from './api';
import { KitCheck, passedOf } from './KitCheck';
import { inEnglish, noRussianWords } from './languages.setup';

afterEach(cleanup);

const card = { id: 'own-haskell', commands: [{ run: ['cabal', 'test'], flags: [], paths: false }], limitSeconds: 120 };
const bare = { ...card, commands: [], limitSeconds: 0 };
const built = (example?: ExampleState): IDEState => ({ state: 'built', ...(example && { example }) });

function drawn(
    image: IDEState | null,
    {
        of = card,
        inChat = true,
        run = vi.fn(async (): Promise<Started> => ({ status: 202, state: image as IDEState })),
    } = {},
) {
    const onState = vi.fn();
    const onRefused = vi.fn();
    const at = (state: IDEState | null) => (
        <KitCheck card={of} image={state} run={run} inChat={inChat} onState={onState} onRefused={onRefused} />
    );
    const { container, rerender } = render(at(image));
    return { container, run, onState, onRefused, give: (state: IDEState | null) => rerender(at(state)) };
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
            `Пример набора не прошёлЕго команда завершилась с кодом 1. Последние строки вывода:${output.join('')}Курсам это не мешает, и ошибка может быть в самом примере. Если причина в наборе, напишите тьютору, что показано выше.Проверить снова`,
            `The kit’s example failedIts command exited with code 1. The last lines of its output:${output.join('')}Courses go on all the same, and the mistake may be in the example itself. If the kit is the cause, write to the tutor what is shown above.Check again`,
        ],
        [
            'failed and wrote nothing',
            { state: 'failed', code: 3, output: [] },
            'Пример набора не прошёлЕго команда завершилась с кодом 3.Курсам это не мешает, и ошибка может быть в самом примере. Если причина в наборе, напишите тьютору, что показано выше.Проверить снова',
            'The kit’s example failedIts command exited with code 3.Courses go on all the same, and the mistake may be in the example itself. If the kit is the cause, write to the tutor what is shown above.Check again',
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
            'Пример набора не уложился в 2 минутыgradus остановил его команду. Возможно, компьютер был занят: проверьте ещё раз. Последние строки вывода:slowПроверить снова',
            'The kit’s example did not finish in 2 minutesgradus stopped its command. The computer may have been busy: check again. The last lines of its output:slowCheck again',
        ],
        [
            'did not end in time, and wrote nothing',
            { state: 'timeout', output: [] },
            'Пример набора не уложился в 2 минутыgradus остановил его команду. Возможно, компьютер был занят: проверьте ещё раз.Проверить снова',
            'The kit’s example did not finish in 2 minutesgradus stopped its command. The computer may have been busy: check again.Check again',
        ],
        [
            'had no container',
            { state: 'no-start', code: 127, error: 'it ended with 127', output: ['not found'] },
            'Контейнер набора не запустилсяit ended with 127not foundПока он не запускается, IDE курсов на этом наборе не откроется. Если причина в наборе, напишите тьютору, что показано выше.Проверить снова',
            'The kit’s container did not startit ended with 127not foundUntil it does, the IDE of courses on this kit will not open. If the kit is the cause, write to the tutor what is shown above.Check again',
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
        const { container } = drawn(built(example), { inChat: false });
        expect(container.querySelector('p:last-of-type')?.textContent).toBe(note);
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
