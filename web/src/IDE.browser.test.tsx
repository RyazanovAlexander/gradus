// The IDE of the lesson in Chromium: the cards of its states with the words and the look of the
// boards of the lesson with the IDE (draft/mockup/LessonNoDocker.dc.html and the others), their
// actions — check Docker again, build the image, build it again, restart the container —, the state
// an answer of the server gives, and the iframe once code-server runs. The server is the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';

import './frame.css';
import { type IDEState, ServerError, type Started, TutorBusy } from './api';
import { type BuildEnvironment, IDE, type StartIDE } from './IDE';
import css from './ide.css?raw';
import type { Telling } from './KitFailure';
import { inEnglish, noRussianWords } from './languages.setup';

beforeEach(async () => {
    await page.viewport(1440, 900);
});

afterEach(() => {
    cleanup();
    vi.useRealTimers();
});

const id = '2026-12-08-153012-k7f2';

/** The IDE in a main area of the lesson's size: the window's width but the chat's, under the top line. */
function renderIDE(
    state: IDEState | null,
    {
        start = vi.fn<StartIDE>(async () => ({ status: 202, state: { state: 'starting' } })),
        build = vi.fn<BuildEnvironment>(async () => ({ status: 202, state: { state: 'building' } })),
        ...own
    }: Partial<Omit<Parameters<typeof IDE>[0], 'id' | 'state'>> = {},
) {
    const shown = (next: IDEState | null) => (
        <div className="frame">
            <div style={{ width: '976px', height: '835px', display: 'flex', flexDirection: 'column' }}>
                <IDE id={id} state={next} start={start} build={build} {...own} />
            </div>
        </div>
    );
    const { rerender } = render(shown(state));
    return { give: (next: IDEState) => act(() => rerender(shown(next))) };
}

const ide = () => screen.getByRole('region', { name: /^(IDE урока|The lesson’s IDE)$/ });
const card = () => within(ide());
const heading = () => card().getByRole('heading', { level: 2 });

describe('IDE, the cards of its states', () => {
    it('draws a card as the boards do: its mark, «Среда курса» over its heading, in gradus’s colours', () => {
        renderIDE({ state: 'no-docker' });
        const section = screen.getByRole('region', { name: 'IDE урока' });
        const box = section.firstElementChild as HTMLElement;
        const look = getComputedStyle(box);
        expect([look.backgroundColor, look.borderTopColor, look.borderRadius, look.padding]).toEqual([
            'rgb(24, 27, 32)',
            'rgb(47, 53, 62)',
            '16px',
            '24px 28px 28px',
        ]);
        // At most 640 px, in the middle of the main area, under its padding.
        const { left, top, width } = box.getBoundingClientRect();
        expect([left, top, width]).toEqual([(976 - 640) / 2, 48, 640]);
        expect(heading().textContent).toBe('Нужен Docker');
        expect([getComputedStyle(heading()).fontSize, getComputedStyle(heading()).lineHeight]).toEqual([
            '20px',
            '28px',
        ]);
        const label = card().getByText('Среда курса');
        expect([getComputedStyle(label).fontSize, getComputedStyle(label).color]).toEqual([
            '13px',
            'rgb(163, 171, 182)',
        ]);
        const mark = box.querySelector('svg') as SVGElement;
        expect([mark.getAttribute('width'), getComputedStyle(mark).stroke]).toEqual(['32', 'rgb(242, 184, 102)']);
        const command = card().getByText('docker info');
        expect([getComputedStyle(command).backgroundColor, getComputedStyle(command).fontSize]).toEqual([
            'rgb(11, 13, 16)',
            '13px',
        ]);
        const button = card().getByRole('button', { name: 'Проверить снова' });
        expect(getComputedStyle(button).backgroundColor).toBe('rgb(242, 184, 102)');
        expect(button.getBoundingClientRect().height).toBe(44);
        expect(card().getByText('Чат с тьютором работает и без IDE.')).not.toBeNull();
    });

    it('says which limits Docker cannot hold, and has it asked again at the learner’s word', async () => {
        const start = vi.fn<StartIDE>(async () => ({ status: 202, state: { state: 'starting' } }));
        const { give } = renderIDE(
            { state: 'no-limits', lacks: ['memory', 'pids'], error: 'Docker cannot' },
            { start },
        );
        expect(heading().textContent).toBe('Docker не ограничивает контейнеры');
        expect(card().getByText(/ни память контейнера, ни число процессов в нём/)).not.toBeNull();
        expect(card().getByText(/контроллеры memory и pids ему здесь недоступны/)).not.toBeNull();
        expect(card().getByText('docker info').tagName).toBe('CODE');
        expect(card().queryByText('Docker cannot')).toBeNull();
        expect(start).not.toHaveBeenCalled();
        await act(async () => card().getByRole('button', { name: 'Проверить снова' }).click());
        expect(start).toHaveBeenCalledExactlyOnceWith(id);

        give({ state: 'no-limits', lacks: ['pids'] });
        expect(card().getByText(/не может ограничить число процессов в контейнере/)).not.toBeNull();
        expect(card().queryByText(/память/)).toBeNull();
    });

    it('says what stands in Docker’s place, and has it asked again at the learner’s word', async () => {
        const start = vi.fn<StartIDE>(async () => ({
            status: 409,
            state: { state: 'unsupported', cause: 'rootless' },
        }));
        renderIDE({ state: 'unsupported', cause: 'podman', error: 'the docker program here is Podman’s' }, { start });
        expect(heading().textContent).toBe('Вместо Docker здесь Podman');
        expect(card().getByText(/gradus запускает его только в Docker/)).not.toBeNull();
        expect(card().getByText('docker version').tagName).toBe('CODE');
        expect(card().queryByText(/the docker program/)).toBeNull();
        expect(start).not.toHaveBeenCalled();
        await act(async () => card().getByRole('button', { name: 'Проверить снова' }).click());
        expect(start).toHaveBeenCalledExactlyOnceWith(id);
        // The answer finds another in its place.
        expect(heading().textContent).toBe('Docker работает без прав root');
        expect(card().getByText('docker context use default').tagName).toBe('CODE');
        expect(card().getByRole('button', { name: 'Проверить снова' })).not.toBeNull();
    });

    it('says what to do with no access to Docker, and that its group is root on the machine', () => {
        renderIDE({ state: 'no-access' });
        expect(heading().textContent).toBe('Нет доступа к Docker');
        expect(card().getByText('sudo usermod -aG docker $USER')).not.toBeNull();
        expect(
            card().getByText(
                'Группа docker даёт права администратора на этой машине — так у любого пользователя Docker.',
            ),
        ).not.toBeNull();
        const word = card().getByText('docker', { exact: true });
        expect(getComputedStyle(word).fontSize).toBe('14px');
        expect(card().getByRole('button', { name: 'Проверить снова' })).not.toBeNull();
    });

    it('says what the environment is before it is built, how long, how much, and from where', () => {
        // The hosts and the facts of the build are the kit's, as the server gives them in the words of the
        // interface.
        const { give } = renderIDE({
            state: 'not-built',
            kit: 'beads',
            build: { contents: 'Среда курса — счёты.', time: 'минута', download: 'около 1 МБ', disk: 'около 2,4 ГБ' },
            hosts: [
                { what: 'Костяшки', hosts: ['beads.example', 'cdn.beads.example'] },
                { what: 'gcc', hosts: ['snapshot.debian.org'] },
            ],
        });
        expect(heading().textContent).toBe('Соберите среду курса');
        const terms = card()
            .getAllByRole('term')
            .map((term) => term.textContent);
        expect(terms).toEqual(['Сборка', 'Время', 'Загрузка', 'На диске', 'Костяшки', 'gcc']);
        expect(card().getByText('beads.example, cdn.beads.example')).not.toBeNull();
        const gcc = card().getByText('snapshot.debian.org');
        expect([getComputedStyle(gcc).fontSize, getComputedStyle(gcc).color]).toEqual(['12px', 'rgb(213, 218, 227)']);
        expect(card().getByText('около 2,4 ГБ')).not.toBeNull();
        expect(card().getByRole('button', { name: 'Собрать среду' })).not.toBeNull();
        expect(
            card().getByText(
                'Среда курса — счёты. Пока идёт курс, у контейнера нет сети, а из ваших файлов он видит только папку с кодом курса.',
            ),
        ).not.toBeNull();
        expect(
            card().getByText('один раз на этой машине, для всех курсов набора; заново — когда меняется набор'),
        ).not.toBeNull();
        // A kit that gives no facts: the general words, and no line of them.
        give({ state: 'not-built', kit: 'beads', build: { disk: '' } });
        expect(
            card()
                .getAllByRole('term')
                .map((term) => term.textContent),
        ).toEqual(['Сборка']);
        expect(
            card().getByText(/^Среда курса — контейнер его набора: в нём работают код урока и проверки тьютора\. Пока/),
        ).not.toBeNull();
        expect(card().getByText('Пока среда собирается, чат и карточка урока работают.')).not.toBeNull();
        expect(card().queryByText(/^Внутри/)).toBeNull();
    });

    it('says what a wider boundary opens in gradus’s words, after the words on the boundary', () => {
        renderIDE({ state: 'not-built', kit: 'beads', widen: ['namespaces', 'tun', 'aslr', 'perf'] });
        const boundary = card().getByText(
            /у контейнера нет сети, а из ваших файлов он видит только папку с кодом курса\.$/,
        );
        const namespaces = card().getByText(
            'Внутри контейнера можно создавать свои сети: интерфейсы, мосты, задержки и потери, захват трафика, правила фильтра. Сети наружу у контейнера по-прежнему нет.',
        );
        const tun = card().getByText('Внутри своих сетей можно создавать устройства TUN и TAP.');
        const aslr = card().getByText(
            'Программа внутри контейнера может отключить у себя случайное размещение адресов в памяти, ASLR, — так работают ThreadSanitizer, MemorySanitizer и отладчик gdb.',
        );
        const perf = card().getByText(
            'Программа внутри контейнера может считать аппаратные события процессов контейнера — такты, инструкции, промахи кэша, — как это делает perf. Счётчики всей машины и программ вне контейнера ей по-прежнему недоступны.',
        );
        expect(namespaces.className).toBe('ide-text');
        expect(namespaces.getBoundingClientRect().top).toBeGreaterThanOrEqual(boundary.getBoundingClientRect().bottom);
        expect(tun.getBoundingClientRect().top).toBeGreaterThanOrEqual(namespaces.getBoundingClientRect().bottom);
        expect(aslr.getBoundingClientRect().top).toBeGreaterThanOrEqual(tun.getBoundingClientRect().bottom);
        expect(perf.getBoundingClientRect().top).toBeGreaterThanOrEqual(aslr.getBoundingClientRect().bottom);
        const facts = card().getAllByRole('term')[0] as HTMLElement;
        expect(facts.getBoundingClientRect().top).toBeGreaterThanOrEqual(perf.getBoundingClientRect().bottom);
    });

    it('draws a build: its step and how long it has run, a bar of the steps done, and its last lines', () => {
        vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] });
        vi.setSystemTime(new Date('2026-12-10T10:01:03Z'));
        const output = Array.from({ length: 14 }, (_, i) => `#${i} line`);
        const { give } = renderIDE({
            state: 'building',
            step: { n: 4, of: 8, name: 'Go 1.27.4' },
            startedAt: '2026-12-10T10:00:00Z',
            output,
        });
        expect(heading().textContent).toBe('Среда собирается');
        expect(card().getByText('Шаг 4 из 8: Go 1.27.4')).not.toBeNull();
        expect(card().getByText('1:03')).not.toBeNull();
        const bar = card().getByRole('progressbar', { name: 'Сборка среды' });
        expect([bar.getAttribute('aria-valuenow'), bar.getAttribute('aria-valuemax')]).toEqual(['3', '8']);
        const done = bar.firstElementChild as HTMLElement;
        expect(done.getBoundingClientRect().width).toBe((bar.getBoundingClientRect().width * 3) / 8);
        // The last twelve lines, wrapped, in monospace.
        const lines = card().getAllByText(/^#\d+ line$/);
        expect(lines.map((line) => line.textContent)).toEqual(output.slice(2));
        expect(getComputedStyle(lines[0] as HTMLElement).whiteSpace).toBe('pre-wrap');
        expect(card().getByText('Вывод сборки')).not.toBeNull();
        expect(card().queryByRole('button')).toBeNull();
        // The time goes on, a second at a time.
        act(() => {
            vi.advanceTimersByTime(2000);
        });
        expect(card().getByText('1:05')).not.toBeNull();
        give({ state: 'building', startedAt: '2026-12-10T10:00:00Z' });
        expect(card().getByText('Сборка началась')).not.toBeNull();
        expect(card().queryByText('Вывод сборки')).toBeNull();
    });

    it('says where a build failed, with its last lines, in red', () => {
        renderIDE({
            state: 'failed',
            step: { n: 3, of: 8, name: 'gcc 14.2.0 и libc6-dev 2.41' },
            output: ['#7 [3/8] RUN apt-get update', '#7 ERROR: process did not complete successfully'],
            exitCode: 1,
        });
        expect(heading().textContent).toBe('Среда не собралась');
        expect(card().getByText('Сборка остановилась на шаге 3 из 8. Последние строки её вывода:')).not.toBeNull();
        expect(card().getByText('#7 ERROR: process did not complete successfully')).not.toBeNull();
        expect(getComputedStyle(card().getByText('Среда курса')).color).toBe('rgb(255, 155, 143)');
        const mark = screen.getByRole('region', { name: 'IDE урока' }).querySelector('svg') as SVGElement;
        expect(getComputedStyle(mark).stroke).toBe('rgb(255, 155, 143)');
        expect(card().getByRole('button', { name: 'Собрать снова' })).not.toBeNull();
    });

    it('says that the container fell, with its code, or that it did not start, and why', () => {
        const { give } = renderIDE({
            state: 'crashed',
            interface: 'code-server',
            exitCode: 137,
            error: 'code-server ended with 137',
        });
        expect(heading().textContent).toBe('IDE остановилась');
        expect(card().getByText('Контейнер курса неожиданно завершился, код выхода 137.')).not.toBeNull();
        expect(card().queryByText('code-server ended with 137')).toBeNull();
        expect(
            card().getByText(
                'Код урока цел: сохранённые файлы лежат в папке курса. Правки, не сохранённые в открытых вкладках, могли пропасть.',
            ),
        ).not.toBeNull();
        expect(card().getByRole('button', { name: 'Перезапустить' })).not.toBeNull();
        give({ state: 'crashed', interface: 'code-server', error: 'the container did not start: no space left' });
        expect(card().getByText('Контейнер курса не запустился.')).not.toBeNull();
        expect(card().getByText('the container did not start: no space left')).not.toBeNull();
        // A kit of another interface, or of none, is told in the general words.
        give({ state: 'crashed', exitCode: 1 });
        expect(heading().textContent).toBe('Контейнер курса остановился');
        expect(card().getByText('Код урока цел: его файлы лежат в папке курса.')).not.toBeNull();
    });

    it('says of a Docker that does not see the temporary folder what to do, beside its words', () => {
        const error = 'the docker program could not read the profile';
        const said = 'docker: opening seccomp profile (/tmp/gradus-seccomp-1.json) failed';
        const unseen: IDEState = { state: 'crashed', interface: 'code-server', error, output: [said] };
        const { give } = renderIDE({ ...unseen, cause: 'profile' });
        const text = card().getByText(/^Контейнер курса не запустился\. Docker не видит временную папку/);
        expect(text.textContent).toMatch(/установленным из snap\.$/);
        expect(card().getByText(said)).not.toBeNull();
        expect(card().queryByText(error)).toBeNull();
        expect(card().getByText('mkdir -p ~/gradus-tmp && TMPDIR=~/gradus-tmp gradus').tagName).toBe('CODE');
        expect(card().getByRole('button', { name: 'Перезапустить' })).not.toBeNull();
        give(unseen);
        expect(card().getByText(error)).not.toBeNull();
        expect(card().queryByText(/временную папку/)).toBeNull();
        expect(ide().querySelector('code.ide-command')).toBeNull();
        cleanup();
        inEnglish();
        renderIDE({ state: 'crashed', cause: 'profile' });
        expect(ide().textContent).toContain('It is so with Docker installed as a snap.');
        noRussianWords();
    });

    it('says the IDE starts while the container starts, and while the image is built', () => {
        const { give } = renderIDE({ state: 'starting', interface: 'code-server', address: `/ide/${id}/` });
        expect(heading().textContent).toBe('IDE запускается');
        expect(
            card().getByText('Запускаем контейнер курса и code-server в нём. Обычно это несколько секунд.'),
        ).not.toBeNull();
        expect(card().queryByRole('button')).toBeNull();
        give({ state: 'built' });
        expect(heading().textContent).toBe('IDE запускается');
        give({ state: 'starting', interface: 'web', address: `/ide/${id}/` });
        expect(
            card().getByText('Запускаем контейнер курса и веб-интерфейс набора в нём. Обычно это несколько секунд.'),
        ).not.toBeNull();
    });

    it('draws nothing while the state is not known', () => {
        const { give } = renderIDE(null);
        expect(screen.getByRole('region', { name: 'IDE урока' }).childElementCount).toBe(0);
        give({ state: 'later' });
        expect(screen.getByRole('region', { name: 'IDE урока' }).childElementCount).toBe(0);
    });

    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });
});

describe('IDE, its actions', () => {
    it('checks Docker again by a start, and shows the state of the image the server answers with', async () => {
        const start = vi.fn<StartIDE>(async () => ({ status: 409, state: { state: 'not-built' } }));
        renderIDE({ state: 'no-docker' }, { start });
        card().getByRole('button', { name: 'Проверить снова' }).click();
        await vi.waitFor(() => expect(heading().textContent).toBe('Соберите среду курса'));
        expect(start).toHaveBeenCalledExactlyOnceWith(id);
    });

    it('builds the image, and leaves the building to the stream', async () => {
        let answered: (started: Started) => void = () => {};
        const build = vi.fn<BuildEnvironment>(() => new Promise((resolve) => (answered = resolve)));
        const { give } = renderIDE({ state: 'not-built', kit: 'beads' }, { build });
        const button = card().getByRole('button', { name: 'Собрать среду' });
        button.click();
        // A second press while the first is on its way asks nothing more.
        button.click();
        // The image built is that of the course's kit, which the state names.
        expect(build).toHaveBeenCalledExactlyOnceWith('beads');
        give({ state: 'building', step: { n: 2, of: 8, name: '' }, output: ['#6 [2/8] RUN rm'] });
        // The answer comes after the stream's later state: the stream's stays.
        await act(async () => answered({ status: 202, state: { state: 'building' } }));
        expect(card().getByText('Шаг 2 из 8')).not.toBeNull();
    });

    it('builds again after a failure, and shows Docker gone if the server says so', async () => {
        const build = vi.fn<BuildEnvironment>(async () => ({ status: 409, state: { state: 'no-docker' } }));
        renderIDE({ state: 'failed', output: ['ERROR'] }, { build });
        card().getByRole('button', { name: 'Собрать снова' }).click();
        await vi.waitFor(() => expect(heading().textContent).toBe('Нужен Docker'));
    });

    it('builds the image of the course’s kit again after an answer that names no kit', async () => {
        // The server's answer to a build is the image's state alone, with no kit.
        const build = vi.fn<BuildEnvironment>(async () => ({
            status: 409,
            state: { state: 'failed', error: 'gradus is stopping' },
        }));
        renderIDE({ state: 'failed', kit: 'beads', output: ['ERROR'] }, { build });
        card().getByRole('button', { name: 'Собрать снова' }).click();
        await vi.waitFor(() => expect(card().getByText('gradus is stopping')).not.toBeNull());
        card().getByRole('button', { name: 'Собрать снова' }).click();
        await vi.waitFor(() => expect(build).toHaveBeenCalledTimes(2));
        expect(build.mock.calls).toEqual([['beads'], ['beads']]);
    });

    it('starts a container that fell again, and says when the server cannot be reached', async () => {
        const start = vi.fn<StartIDE>(async () => {
            throw new Error('the server answered 502');
        });
        renderIDE({ state: 'crashed', exitCode: 137 }, { start });
        card().getByRole('button', { name: 'Перезапустить' }).click();
        const said = await card().findByRole('alert');
        expect(said.textContent).toBe('Не удалось запустить IDE. Попробуйте ещё раз.');
        expect(getComputedStyle(said).color).toBe('rgb(255, 155, 143)');
        expect(start).toHaveBeenCalledExactlyOnceWith(id);
    });

    it('says when a build could not be asked for', async () => {
        const build = vi.fn<BuildEnvironment>(async () => {
            throw new Error('the server answered 500');
        });
        renderIDE({ state: 'not-built' }, { build });
        card().getByRole('button', { name: 'Собрать среду' }).click();
        expect((await card().findByRole('alert')).textContent).toBe('Не удалось начать сборку. Попробуйте ещё раз.');
    });

    it('starts the container itself once the image is built, and shows the IDE once it runs', async () => {
        const start = vi.fn<StartIDE>(async () => ({ status: 202, state: { state: 'starting' } }));
        const { give } = renderIDE({ state: 'building' }, { start });
        expect(start).not.toHaveBeenCalled();
        give({ state: 'built' });
        await vi.waitFor(() => expect(start).toHaveBeenCalledExactlyOnceWith(id));
        give({ state: 'running', address: `/ide/${id}/` });
        const frame = screen.getByTitle('IDE урока');
        expect(frame.getAttribute('src')).toBe(`/ide/${id}/`);
        // Its own origin, and neither the tab nor a dialog; the clipboard and the keyboard, which another origin lacks.
        expect(frame.getAttribute('sandbox')?.split(' ').sort()).toEqual([
            'allow-downloads',
            'allow-forms',
            'allow-popups',
            'allow-popups-to-escape-sandbox',
            'allow-same-origin',
            'allow-scripts',
        ]);
        expect(frame.getAttribute('allow')).toBe('clipboard-read; clipboard-write; keyboard-map');
        expect([frame.getBoundingClientRect().width, frame.getBoundingClientRect().height]).toEqual([976, 835]);
        // Running with no address is not known to be running: its card stays.
        give({ state: 'running' });
        expect(heading().textContent).toBe('IDE запускается');
    });

    it('starts the container once the image is built though a press of the learner’s is on its way', async () => {
        const build = vi.fn<BuildEnvironment>(() => new Promise(() => {}));
        const start = vi.fn<StartIDE>(async () => ({ status: 202, state: { state: 'starting' } }));
        const { give } = renderIDE({ state: 'not-built' }, { build, start });
        card().getByRole('button', { name: 'Собрать среду' }).click();
        give({ state: 'built' });
        await vi.waitFor(() => expect(start).toHaveBeenCalledExactlyOnceWith(id));
    });

    it('says what failed on the card it failed on, and no longer once the state has changed', async () => {
        const start = vi.fn<StartIDE>(async () => {
            throw new Error('the server answered 502');
        });
        const { give } = renderIDE({ state: 'crashed', exitCode: 137 }, { start });
        card().getByRole('button', { name: 'Перезапустить' }).click();
        await card().findByRole('alert');
        give({ state: 'starting' });
        expect(card().queryByRole('alert')).toBeNull();
        give({ state: 'crashed', exitCode: 137 });
        expect(card().queryByRole('alert')).toBeNull();
    });

    it('says when the container could not be started once the image is built', async () => {
        const start = vi.fn<StartIDE>(async () => {
            throw new Error('the server answered 503');
        });
        renderIDE({ state: 'built' }, { start });
        expect((await card().findByRole('alert')).textContent).toBe('Не удалось запустить IDE. Попробуйте ещё раз.');
        expect(start).toHaveBeenCalledTimes(1);
        // No state will come that asks again: the learner does, by the same start.
        start.mockResolvedValueOnce({ status: 202, state: { state: 'starting' } });
        card().getByRole('button', { name: 'Попробовать снова' }).click();
        await vi.waitFor(() => expect(start).toHaveBeenCalledTimes(2));
        await vi.waitFor(() => expect(card().queryByRole('alert')).toBeNull());
        expect(card().queryByRole('button')).toBeNull();
    });
});

describe('IDE of a kit gradus may not use now', () => {
    const waits: IDEState = { state: 'no-kit', kit: 'own-haskell', why: 'unconfirmed' };
    const runs: IDEState = {
        state: 'running',
        kit: 'own-haskell',
        interface: 'code-server',
        address: `/ide/${id}/`,
    };
    const link = () => card().getByRole('link');

    it('says which kit it is, what follows from it and where to go, in the IDE’s place', () => {
        const cards: [IDEState, string, string, string, string][] = [
            [
                waits,
                'Набор курса ждёт подтверждения',
                'Набор kits/haskell сейчас не подтверждён: обычно потому, что его файлы изменились. Пока вы его не подтвердите, IDE не запускается, а тьютор не выполняет команды.',
                'Открыть набор',
                '/kits/own-haskell',
            ],
            [
                { ...waits, why: 'unreadable' },
                'Набор курса не читается',
                'gradus не может прочитать набор kits/haskell. Причина — на его странице. Когда набор прочитается, курс продолжится.',
                'Открыть набор',
                '/kits/own-haskell',
            ],
            [
                { ...waits, why: 'gone' },
                'Набора курса больше нет',
                'Папки kits/haskell нет среди ваших наборов. Верните её на место, и курс продолжится. Или попросите тьютора в чате пересмотреть цель: он выберет другой набор.',
                'Открыть «Наборы»',
                '/kits',
            ],
            [
                { ...waits, kit: 'forth', why: 'gone' },
                'Набора курса больше нет',
                'В этой версии gradus нет набора forth. Запустите версию, где он есть, и курс продолжится. Или попросите тьютора в чате пересмотреть цель: он выберет другой набор.',
                'Открыть «Наборы»',
                '/kits',
            ],
        ];
        for (const [state, title, text, words, href] of cards) {
            const start = vi.fn<StartIDE>();
            renderIDE(state, { start });
            expect(heading().textContent).toBe(title);
            const said = [...ide().querySelectorAll('.ide-card p')].map((each) => each.textContent);
            expect(said).toEqual([
                text,
                'Чат с тьютором работает и без IDE. Код урока цел: его файлы лежат в папке курса.',
            ]);
            expect(card().getByText(/^(kits\/haskell|forth)$/).tagName).toBe('CODE');
            // In a tab of its own, so that the lesson stays as it is.
            expect([link().textContent, link().getAttribute('href'), link().getAttribute('target')]).toEqual([
                words,
                href,
                '_blank',
            ]);
            expect(link().title).toBe('Откроется в новой вкладке');
            const mark = getComputedStyle(ide().querySelector('.ide-mark') as Element).stroke;
            expect(mark).toBe(state.why === 'unconfirmed' ? 'rgb(242, 184, 102)' : 'rgb(255, 155, 143)');
            expect(start).not.toHaveBeenCalled();
            cleanup();
        }
    });

    it('promises nothing of what the build of a kit of the learner’s own downloads', () => {
        const build = 'Сборка выполнит Dockerfile набора с доступом в интернет и в вашу локальную сеть.';
        const hosts = [{ what: 'Образ', hosts: ['registry.example'] }];
        const cases: [Pick<IDEState, 'hosts'>, string][] = [
            [{ hosts }, 'Адреса назвал сам набор, gradus их не проверяет.'],
            [{}, 'Откуда она скачивает, набор не говорит.'],
            [{ hosts: [] }, 'Набор говорит, что она ничего не скачивает, но gradus этого не проверяет.'],
        ];
        for (const [named, said] of cases) {
            renderIDE({ state: 'not-built', kit: 'own-haskell', ...named });
            expect(card().getByText(`${build} ${said}`)).not.toBeNull();
            expect(card().queryByText(/точных версий/)).toBeNull();
            expect(card().queryByText('Откуда скачивается') !== null).toBe(named.hosts === hosts);
            cleanup();
        }
        renderIDE({ state: 'not-built', kit: 'go', hosts });
        expect(card().getByText(/точных версий/)).not.toBeNull();
        expect(card().queryByText(/Dockerfile/)).toBeNull();
    });

    it('says over an IDE that runs that Docker holds no limit of swap, beside what it says of the kit', () => {
        const { give } = renderIDE({ ...runs, lacks: ['swap'] });
        const strip = card().getByRole('status');
        const swap =
            'Docker на этой машине не ограничивает swap: программа, которой не хватит памяти контейнера, займёт его и может замедлить всю машину.';
        expect(strip.textContent).toBe(swap);
        expect(within(strip).queryByRole('link')).toBeNull();
        expect(getComputedStyle(strip.querySelector('svg') as Element).stroke).toBe('rgb(242, 184, 102)');
        expect(screen.getByTitle('IDE урока')).not.toBeNull();
        give({ ...runs, lacks: ['swap'], why: 'unconfirmed' });
        expect(strip.textContent).toBe(
            `Набор курса ждёт подтверждения. IDE работает на версии, подтверждённой раньше, а тьютор пока не выполняет команды.Открыть набор${swap}`,
        );
        give(runs);
        expect(strip.textContent).toBe('');
    });

    it('says it over an IDE that runs, whose frame stays the same as the words come and go', async () => {
        const { give } = renderIDE(runs);
        const frame = screen.getByTitle('IDE урока') as HTMLIFrameElement;
        // A frame loaded again, or moved in the page, loses its window: what is written there tells.
        const inside = frame.contentWindow as Window & { edited?: string };
        await new Promise((loaded) => frame.addEventListener('load', loaded, { once: true }));
        (frame.contentWindow as typeof inside).edited = 'not saved';
        const strip = card().getByRole('status');
        expect(strip.textContent).toBe('');
        expect(frame.getBoundingClientRect().height).toBe(835);

        give({ ...runs, why: 'unconfirmed' });
        expect(card().getByRole('status')).toBe(strip);
        expect(strip.textContent).toBe(
            'Набор курса ждёт подтверждения. IDE работает на версии, подтверждённой раньше, а тьютор пока не выполняет команды.Открыть набор',
        );
        expect(link().getAttribute('href')).toBe('/kits/own-haskell');
        expect(link().getAttribute('target')).toBe('_blank');
        const box = strip.getBoundingClientRect();
        expect(box.height).toBeGreaterThan(20);
        expect([frame.getBoundingClientRect().top, frame.getBoundingClientRect().height]).toEqual([
            box.bottom,
            835 - box.height,
        ]);
        expect(screen.queryByRole('heading', { level: 2 })).toBeNull();

        give({ ...runs, why: 'unreadable' });
        expect(strip.textContent).toMatch(/^Набор курса не читается\. IDE работает на версии/);
        give({ ...runs, why: 'gone' });
        expect(strip.textContent).toMatch(/^Набора курса больше нет\. IDE работает на версии/);
        expect(link().getAttribute('href')).toBe('/kits');
        expect(getComputedStyle(strip.querySelector('svg') as Element).stroke).toBe('rgb(255, 155, 143)');

        give(runs);
        expect(strip.textContent).toBe('');
        expect(screen.getByTitle('IDE урока')).toBe(frame);
        expect((frame.contentWindow as typeof inside).edited).toBe('not saved');
    });

    it('keeps the card of a container that starts, and has a card where a container has no web interface', () => {
        const { give } = renderIDE({ ...runs, state: 'starting', why: 'unconfirmed' });
        expect(heading().textContent).toBe('IDE запускается');
        give({ state: 'running', kit: 'own-haskell', why: 'unconfirmed', address: `/ide/${id}/` });
        expect(heading().textContent).toBe('Набор курса ждёт подтверждения');
        expect(screen.queryByTitle('IDE урока')).toBeNull();
    });

    it('holds a folder’s long name and the strip in a narrow place, the link under the words', () => {
        const narrow = (state: IDEState) =>
            render(
                <div className="frame">
                    <div style={{ width: '400px', height: '600px', display: 'flex', flexDirection: 'column' }}>
                        <IDE id={id} state={state} start={vi.fn()} />
                    </div>
                </div>,
            );
        narrow({ ...waits, kit: `own-${'очень-длинное-имя'.repeat(6)}` });
        expect(ide().scrollWidth).toBe(400);
        cleanup();
        narrow({ ...runs, why: 'unconfirmed' });
        expect(ide().scrollWidth).toBe(400);
        const words = card().getByText(/^Набор курса ждёт/);
        expect(link().getBoundingClientRect().top).toBeGreaterThanOrEqual(words.getBoundingClientRect().bottom);
        expect(link().getBoundingClientRect().left).toBe(words.getBoundingClientRect().left);
    });
});

describe('IDE, a file waiting to be shown', () => {
    const waitingFor = (state: IDEState, waiting: string | null) =>
        render(
            <div className="frame">
                <IDE
                    id={id}
                    state={state}
                    start={vi.fn<StartIDE>(async () => ({ status: 202, state }))}
                    waiting={waiting}
                />
            </div>,
        );

    it('says on the card of each state which file opens once the IDE runs, by its name', () => {
        for (const state of [
            { state: 'starting' },
            { state: 'not-built' },
            { state: 'no-docker' },
            { state: 'crashed', exitCode: 137 },
        ]) {
            waitingFor(state, '01-pprof-cpu/NOTES.md');
            const line = card().getByText(/^Откроется/);
            expect(line.textContent).toBe('Откроется NOTES.md');
            expect(within(line).getByText('NOTES.md').tagName).toBe('CODE');
            cleanup();
        }
    });

    it('says nothing of a file when none waits, nor over the running IDE', () => {
        waitingFor({ state: 'starting' }, null);
        expect(screen.queryByText(/^Откроется/)).toBeNull();
        cleanup();
        waitingFor({ state: 'running', address: `/ide/${id}/` }, 'a.go');
        expect(screen.queryByText(/^Откроется/)).toBeNull();
    });
});

describe('IDE in English', () => {
    it('draws each card of its states in English on a page given in English', () => {
        inEnglish();
        const states: [IDEState, string][] = [
            [{ state: 'no-docker' }, 'Docker is needed'],
            [{ state: 'no-access' }, 'No access to Docker'],
            [{ state: 'unsupported', cause: 'podman' }, 'Podman is here in place of Docker'],
            [{ state: 'unsupported', cause: 'rootless' }, 'Docker runs without root'],
            [{ state: 'no-limits', lacks: ['memory', 'pids'] }, 'Docker does not limit containers'],
            [{ state: 'no-limits', lacks: ['memory'] }, 'Docker does not limit containers'],
            [{ state: 'no-limits', lacks: ['pids'] }, 'Docker does not limit containers'],
            [{ state: 'not-built' }, 'Build the course’s environment'],
            [
                {
                    state: 'building',
                    step: { n: 2, of: 8, name: 'No Copilot, sudo or fixuid' },
                    startedAt: new Date().toISOString(),
                    output: ['#5 RUN apt-get'],
                },
                'The environment is building',
            ],
            [
                { state: 'failed', step: { n: 3, of: 8, name: 'gcc' }, output: ['#7 ERROR'] },
                'The environment did not build',
            ],
            [{ state: 'crashed', interface: 'code-server', exitCode: 137 }, 'The IDE stopped'],
            [{ state: 'crashed', exitCode: 137 }, 'The course’s container stopped'],
            [{ state: 'starting' }, 'The IDE is starting'],
            [{ state: 'no-kit', kit: 'own-haskell', why: 'unconfirmed' }, 'The course’s kit waits to be confirmed'],
            [{ state: 'no-kit', kit: 'own-haskell', why: 'unreadable' }, 'The course’s kit cannot be read'],
            [{ state: 'no-kit', kit: 'own-haskell', why: 'gone' }, 'The course’s kit is gone'],
            [{ state: 'no-kit', kit: 'forth', why: 'gone' }, 'The course’s kit is gone'],
        ];
        for (const [state, title] of states) {
            renderIDE(state);
            const english = within(screen.getByRole('region', { name: 'The lesson’s IDE' }));
            expect(english.getByRole('heading', { level: 2 }).textContent).toBe(title);
            expect(english.getByText('The course’s environment')).not.toBeNull();
            noRussianWords();
            cleanup();
        }
        renderIDE({ state: 'building', step: { n: 2, of: 8, name: 'gcc' }, output: ['x'] });
        expect(screen.getByText('Step 2 of 8: gcc')).not.toBeNull();
        expect(screen.getByRole('progressbar', { name: 'The build of the environment' })).not.toBeNull();
        expect(screen.getByText('The build’s output')).not.toBeNull();
        cleanup();
        renderIDE({
            state: 'running',
            interface: 'code-server',
            address: `/ide/${id}/`,
            kit: 'own-haskell',
            why: 'unconfirmed',
        });
        expect(screen.getByRole('status').textContent).toBe(
            'The course’s kit waits to be confirmed. The IDE runs on the version confirmed earlier, and the tutor runs no commands for now.Open the kit',
        );
        noRussianWords();
        cleanup();
        renderIDE({ state: 'running', address: `/ide/${id}/`, lacks: ['swap'] });
        expect(screen.getByRole('status').textContent).toMatch(/^Docker on this machine does not limit swap: /);
        noRussianWords();
    });
});

describe('IDE, a failure of a kit of the learner’s own', () => {
    const at = '2026-12-22T12:00:00.123456789Z';
    const broken: IDEState = {
        state: 'failed',
        kit: 'own-haskell',
        interface: 'code-server',
        version: 'aa',
        step: { n: 2, of: 3, name: 'GHC' },
        startedAt: at,
        output: ['no such file'],
        exitCode: 1,
        previous: { hash: 'bb', standing: 'ready' },
    };
    const fallen: IDEState = {
        state: 'crashed',
        kit: 'own-haskell',
        interface: 'code-server',
        version: 'aa',
        exitCode: 127,
        error: "the container's start ended with 127",
        output: ['code-server: not found'],
        example: { state: 'no-start', at, code: 127, output: ['code-server: not found'] },
    };
    const tutor = (over: Partial<Telling> = {}): Telling => ({
        given: () => false,
        give: vi.fn(async () => {}),
        closed: false,
        settled: 0,
        ...over,
    });
    const buttons = () =>
        card()
            .queryAllByRole('button')
            .map((button) => button.textContent);
    const press = (name: string) => act(async () => card().getByRole('button', { name }).click());

    it('says of its build that failed what the card in the chat does, in both languages', () => {
        renderIDE(broken, { telling: tutor() });
        expect(heading().textContent).toBe('Среда не собралась');
        const text = ide().textContent;
        expect(text).toContain('Сборка остановилась на шаге 2 из 3. Последние строки её вывода:no such file');
        expect(text).toContain('Причина может быть в Dockerfile набора. Тьютор получит шаг, код выхода');
        expect(text).toMatch(/Чат с тьютором работает и без IDE\.$/);
        expect(text).not.toContain('Чаще всего причина в сети');
        expect(buttons()).toEqual(['Отдать тьютору', 'Собрать снова', 'Вернуть прежнюю версию']);
        cleanup();
        inEnglish();
        renderIDE(broken, { telling: tutor() });
        expect(buttons()).toEqual(['Give it to the tutor', 'Build again', 'Put the earlier version back']);
        noRussianWords();
    });

    it('does not lay on the kit a start the machine kept back, though its example did not start either', () => {
        const { exitCode: _, ...unread } = fallen;
        renderIDE({ ...unread, cause: 'profile' }, { telling: tutor() });
        expect(ide().textContent).toContain('Docker не видит временную папку');
        expect(buttons()).toEqual(['Перезапустить']);
    });

    it('leaves a build of a kit of the binary its words and its one action', () => {
        renderIDE({ ...broken, kit: 'go' }, { telling: tutor() });
        expect(ide().textContent).toContain('Чаще всего причина в сети');
        expect(buttons()).toEqual(['Собрать снова']);
    });

    it('gives the failure, and the focus of the action that goes is at the heading', async () => {
        const telling = tutor();
        const { give } = renderIDE(broken, { telling });
        card().getByRole('button', { name: 'Отдать тьютору' }).focus();
        await press('Отдать тьютору');
        expect(telling.give).toHaveBeenCalledExactlyOnceWith({
            kit: 'own-haskell',
            hash: 'aa',
            stage: 'build',
            at,
        });
        vi.spyOn(telling, 'given').mockReturnValue(true);
        give({ ...broken });
        expect(ide().textContent).toContain('Эта ошибка у тьютора.');
        expect(buttons()).toEqual(['Собрать снова', 'Вернуть прежнюю версию']);
        expect(document.activeElement).toBe(heading());
    });

    it('builds again, and shows Docker gone if the server says so', async () => {
        const build = vi.fn<BuildEnvironment>(async () => ({ status: 409, state: { state: 'no-docker' } }));
        renderIDE(broken, { build });
        await press('Собрать снова');
        expect(build).toHaveBeenCalledExactlyOnceWith('own-haskell');
        expect(heading().textContent).toBe('Нужен Docker');
    });

    it('puts the earlier version back, and leaves its state to the stream', async () => {
        const putBack = vi.fn(async (): Promise<IDEState> => ({ state: 'built', version: 'bb' }));
        const start = vi.fn<StartIDE>(async () => ({ status: 202, state: { state: 'starting' } }));
        const { give } = renderIDE(broken, { putBack, start });
        await press('Вернуть прежнюю версию');
        await press('Вернуть');
        expect(putBack).toHaveBeenCalledExactlyOnceWith('own-haskell', 'bb', 'aa');
        expect(start).not.toHaveBeenCalled();
        give({ state: 'built', kit: 'own-haskell', version: 'bb', interface: 'code-server' });
        expect(heading().textContent).toBe('IDE запускается');
        expect(start).toHaveBeenCalledTimes(1);
        expect(document.activeElement).toBe(heading());
    });

    it('asks for the state anew where the kit, or its failure, is another by now', async () => {
        const refused = vi.fn();
        const putBack = vi.fn(() => Promise.reject(new ServerError(409, 'the files are others', 'changed')));
        renderIDE(broken, { putBack, refused });
        await press('Вернуть прежнюю версию');
        await press('Вернуть');
        expect(refused).toHaveBeenCalledTimes(1);
        expect(card().queryByRole('alert')).toBeNull();
    });

    it('says of a container that did not start when the kit was checked either, and gives that', async () => {
        const telling = tutor();
        const start = vi.fn<StartIDE>(() => new Promise(() => {}));
        renderIDE(fallen, { telling, start });
        expect(heading().textContent).toBe('IDE остановилась');
        expect(ide().textContent).toContain(
            "Контейнер курса неожиданно завершился, код выхода 127.the container's start ended with 127code-server: not foundКод урока цел: сохранённые файлы лежат в папке курса. Контейнер не запустился и при проверке набора. Тьютор получит код и конец вывода, поправит набор и покажет новую карточку в чате.Отдать тьюторуПерезапуститьЧат с тьютором",
        );
        await press('Отдать тьютору');
        expect(telling.give).toHaveBeenCalledExactlyOnceWith({
            kit: 'own-haskell',
            hash: 'aa',
            stage: 'example',
            at,
        });
        await press('Перезапустить');
        await press('Отдать тьютору');
        expect(start).toHaveBeenCalledTimes(1);
        expect(telling.give).toHaveBeenCalledTimes(1);
        cleanup();
        inEnglish();
        renderIDE(fallen, { telling });
        expect(ide().textContent).toContain(
            'The container did not start when the kit was checked either. The tutor will get the code and the end of the output, mend the kit and show a new card in the chat.Give it to the tutorRestart',
        );
        noRussianWords();
    });

    it('says so once the tutor has it, its output there or not', () => {
        const { output: _, ...lost } = { ...fallen.example, state: 'no-start' as const };
        for (const example of [fallen.example, lost]) {
            renderIDE({ ...fallen, ...(example && { example }) }, { telling: tutor({ given: () => true }) });
            expect(ide().textContent).toContain('и при проверке набора. Эта ошибка у тьютора.');
            expect(buttons()).toEqual(['Перезапустить']);
            cleanup();
        }
    });

    it.each<[string, Partial<IDEState>]>([
        ['whose example passed', { example: { state: 'passed', at } }],
        ['whose example failed in a container that started', { example: { state: 'failed', at, output: [] } }],
        ['whose output went with an earlier gradus', { example: { state: 'no-start', at, code: 127 } }],
        ['that ran, and fell later', { ran: true, exitCode: 137 }],
        ['of the binary', { kit: 'go' }],
    ])('says of the container of a kit %s what it says of any that fell', (_, over) => {
        renderIDE({ ...fallen, ...over }, { telling: tutor() });
        expect(ide().textContent).toContain('Правки, не сохранённые в открытых вкладках, могли пропасть.');
        expect(buttons()).toEqual(['Перезапустить']);
    });

    it('says why the failure of the container was not given, and that it could not be started', async () => {
        const refused = vi.fn();
        const give = vi
            .fn(async () => {})
            .mockRejectedValueOnce(new TutorBusy(409, 'busy'))
            .mockRejectedValueOnce(new TutorBusy(409, 'lost', 'lost'));
        const start = vi.fn<StartIDE>(() => Promise.reject(new Error('lost')));
        renderIDE(fallen, { telling: tutor({ give }), start, refused });
        await press('Отдать тьютору');
        expect(card().getByRole('alert').textContent).toBe('Сейчас не отдать: тьютор ещё отвечает.');
        await press('Отдать тьютору');
        expect(card().queryByRole('alert')).toBeNull();
        expect(refused).toHaveBeenCalledTimes(1);
        await press('Перезапустить');
        expect(card().getByRole('alert').textContent).toBe('Не удалось запустить IDE. Попробуйте ещё раз.');
    });
});
