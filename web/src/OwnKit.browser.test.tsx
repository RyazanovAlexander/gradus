// The page of a kit of the learner's own in Chromium, in the frame of the screens: the card they confirm
// it by, with every word of the kit's as text alone, its files opened by the keyboard and what is not seen
// in them by its code; the confirmation, sent once, and where the focus goes; the build of its image and
// what the learner may do of it; a kit gradus cannot read; and when the page asks anew. The look is that of
// draft/mockup/KitOwn.dc.html; the comparison by snapshots, tools/screens/, holds the rest of it. The
// server is the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type IDEState, type Kit, type KitConfirmation, KitNotFound, type OwnKitCard, ServerError } from './api';
import { Frame } from './Frame';
import favicon from './favicon.svg?url&no-inline';
import { KitCard } from './KitCard';
import type { KitDeletionServer } from './KitDeletion';
import { inEnglish, noRussianWords } from './languages.setup';
import { OwnKitPage, type OwnKitServer } from './OwnKit';
import type { Open } from './paths';

beforeEach(async () => {
    await page.viewport(1440, 1000);
});

afterEach(cleanup);

const words = (ru: string, en = ru) => ({ ru, en });

const picture =
    '<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90" viewBox="0 0 150 90"><rect width="150" height="90" fill="#00ff00"/></svg>';

const card: OwnKitCard = {
    id: 'own-haskell',
    hash: 'a'.repeat(64),
    name: 'Haskell',
    purpose: words('Изучать Haskell.', 'Learn Haskell.'),
    picture,
    commands: [
        { run: ['cabal', 'test'], flags: ['--offline', '--test-options='], paths: false },
        { run: ['runghc'], flags: [], paths: true },
        { run: ['ghc-doc'], flags: [], paths: false, reads: true },
    ],
    limitSeconds: 120,
    hosts: [{ what: words('Библиотеки', 'Libraries'), hosts: ['hackage.haskell.org', 'example.org'] }],
    build: { contents: words(''), time: words('6 минут', '6 minutes'), download: words(''), disk: words('') },
    widen: ['aslr'],
    files: [
        { path: 'image/Dockerfile', size: 13, hash: 'd', text: true, unseen: false },
        { path: 'example/words.bin', size: 1536, hash: 'b', text: false, unseen: false },
        { path: 'image/start.sh', size: 20, hash: 's', text: true, unseen: true },
    ],
    replaces: {
        hash: 'e'.repeat(64),
        confirmed: true,
        added: ['image/start.sh'],
        changed: ['image/Dockerfile'],
        removed: ['old.txt'],
    },
};

const contents = { 'image/Dockerfile': 'FROM scratch\n', 'image/start.sh': '#!/bin/sh\n# a\u202eb\n' };

const waiting: KitConfirmation = { id: card.id, standing: 'unconfirmed', card, texts: contents };
const ready: KitConfirmation = { ...waiting, standing: 'ready', card: { ...card, replaces: null } };

const kit: Kit = {
    id: card.id,
    name: 'Haskell',
    purpose: 'Изучать Haskell.',
    categories: [{ id: 'languages', name: 'Языки программирования' }],
    description: 'Набор для курсов по Haskell.',
    environment: { form: 'markdown', text: 'Среда с GHC.' },
    examples: [{ title: 'Haskell с нуля', level: 'С нуля', request: 'Хочу Haskell.', topics: ['типы'] }],
    commands: card.commands,
    limitSeconds: 120,
    widen: ['aslr'],
};

const building: IDEState = {
    state: 'building',
    step: { n: 2, of: 4, name: 'GHC' },
    startedAt: new Date(Date.now() - 72_000).toISOString(),
    output: ['downloading'],
};

const running: IDEState = { state: 'built', example: { state: 'running' } };

/** A server of the test's own: a kit that waits, unless the test says otherwise; `say` gives the page a state of the stream. */
function serverOf(over: Partial<OwnKitServer> = {}) {
    let on: (state: IDEState | null) => void = () => {};
    // Whether each stream of the environment asked for is open.
    const streams: boolean[] = [];
    const server = {
        readConfirmation: vi.fn(async () => waiting),
        confirm: vi.fn(async () => building),
        readKit: vi.fn(async () => kit),
        readEnvironment: vi.fn(async (): Promise<IDEState> => ({ state: 'not-built' })),
        build: vi.fn(async () => ({ status: 202, state: building })),
        putBack: vi.fn(async (): Promise<IDEState> => ({ state: 'built', version: 'e'.repeat(64) })),
        runExample: vi.fn(async () => ({ status: 202, state: running })),
        watch: vi.fn((_: string, told: (state: IDEState | null) => void) => {
            on = told;
            streams.push(true);
            const mine = streams.length - 1;
            return () => {
                streams[mine] = false;
            };
        }),
        environmentAddress: () => 'about:blank',
        deletion: {
            read: vi.fn<KitDeletionServer['read']>(async () => ({
                courses: [],
                docker: true,
                building: false,
                kept: false,
            })),
            remove: vi.fn<KitDeletionServer['remove']>(async () => null),
        },
        ...over,
    };
    return { server, streams, say: (state: IDEState | null) => act(() => on(state)) };
}

const open = (server: OwnKitServer, id = card.id, leave: Open = vi.fn()) =>
    render(
        <Frame screen={{ kind: 'kit', id }}>
            <OwnKitPage id={id} server={server} leave={leave} />
        </Frame>,
    );

const confirmed = () => screen.findByRole('button', { name: 'Подтвердить и собрать' });
const environment = () => screen.findByRole('region', { name: 'Среда набора' });
/** The state of the image in the chip, and what is said of the example of the kit. */
const standing = (region: HTMLElement) => within(region).getAllByRole('status')[0]?.textContent;
const checked = (region: HTMLElement) => within(region).getAllByRole('status')[1]?.textContent;
const returns = () => act(async () => void window.dispatchEvent(new Event('focus')));

/** The files of the card in order, each the text of its line. */
const lines = () => [...document.querySelectorAll('.kit-file-line')].map((line) => line.textContent);

describe('OwnKitPage of a kit that waits for the learner', () => {
    it('says what they confirm, and nothing the kit offers', async () => {
        const { server } = serverOf();
        open(server);
        await confirmed();
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Haskell');
        expect(screen.getByText('Пользовательский')).toBeVisible();
        expect(screen.getByText('Ждёт подтверждения')).toBeVisible();
        expect(screen.getByText('kits/haskell')).toBeVisible();
        const shown = screen.getByRole('region', { name: 'Подтверждение набора' });
        const list = shown.querySelector('.kit-changes');
        expect(list?.textContent).toBe(
            'Набор изменился после прошлого подтвержденияИзмененыimage/DockerfileНовыеimage/start.shУдаленыold.txt',
        );
        const commands = within(shown).getByRole('region', { name: 'Что сможет запускать тьютор' });
        expect(commands.textContent).toContain('$ cabal test [--offline] [--test-options=…]');
        expect(commands.textContent).toContain('$ runghc [пути…]$ ghc-doc # только читает#');
        expect(commands.textContent).toContain('не больше 2 минут');
        const build = within(shown).getByRole('region', { name: 'Что скачает сборка' });
        expect(build.textContent).toContain('Библиотекиhackage.haskell.org, example.orgВремя 6 минут');
        expect(within(shown).getByText(/ASLR/)).toBeVisible();
        expect(lines()).toEqual([
            'image/Dockerfileизменён13 Б',
            'example/words.binне текст1,5 КБ',
            'image/start.shновыйневидимые знаки20 Б',
        ]);
        expect(screen.queryByText('Начать курс')).toBeNull();
        expect(screen.queryByRole('region', { name: 'Среда набора' })).toBeNull();
        expect(server.readKit).not.toHaveBeenCalled();
        expect(server.watch).not.toHaveBeenCalled();
    });

    it.each([
        [[{ what: words('Всё'), hosts: ['example.org'] }], 'Адреса назвал сам набор, gradus их не проверяет.', null],
        [null, 'Откуда она скачивает, набор не говорит.', 'Набор не говорит, что и откуда скачивает сборка.'],
        [
            [],
            'Набор говорит, что она ничего не скачивает, но gradus этого не проверяет.',
            'Набор говорит, что сборка ничего не скачивает.',
        ],
    ])('says over the action what the kit says of its hosts, %j', async (hosts, warned, said) => {
        const { server } = serverOf({
            readConfirmation: async () => ({ ...waiting, card: { ...card, hosts, commands: [], replaces: null } }),
        });
        open(server);
        await confirmed();
        const warning = document.querySelector('.kit-confirm .kit-warning');
        expect(warning?.textContent).toBe(
            `Сборка выполнит Dockerfile набора с доступом в интернет и в вашу локальную сеть. ${warned}`,
        );
        if (said !== null) {
            expect(screen.getByText(said)).toBeVisible();
        }
        expect(screen.getByText('Тьютор ничего не запускает: команд в наборе нет.')).toBeVisible();
        expect(document.querySelector('.kit-changes')).toBeNull();
    });

    it.each([
        [1440, 'of many words', 'GHC и cabal, '.repeat(30)],
        [1440, 'of one long word', 'б'.repeat(300)],
        [360, 'of a few words', 'Библиотеки Haskell и их описания'],
        [360, 'of one long word', 'б'.repeat(300)],
    ])('shows the hosts whole beside any words of the kit on them, %i wide, %s', async (width, _, what) => {
        await page.viewport(width, 1000);
        const hosts = ['hackage.haskell.org', 'downloads.haskell.org'];
        const { server } = serverOf({
            readConfirmation: async () => ({ ...waiting, card: { ...card, hosts: [{ what: words(what), hosts }] } }),
        });
        open(server);
        await confirmed();
        const part = (document.querySelector('.kit-confirm') as HTMLElement).getBoundingClientRect();
        const shown = screen.getByText(hosts.join(', ')).getBoundingClientRect();
        const said = screen.getByText(what.trim()).getBoundingClientRect();
        expect(shown.width).toBeGreaterThan(150);
        for (const each of [shown, said]) {
            expect(each.left).toBeGreaterThanOrEqual(part.left);
            expect(each.right).toBeLessThanOrEqual(part.right);
        }
    });

    it('draws every word of the kit as text alone', async () => {
        const hostile = '<img src=x onerror="window.hacked = true"> **b** <script>window.hacked = true</script>';
        const { server } = serverOf({
            readConfirmation: async () => ({
                ...waiting,
                card: {
                    ...card,
                    name: hostile,
                    purpose: words(hostile),
                    hosts: [{ what: words(hostile), hosts: [hostile] }],
                    build: { ...card.build, time: words(hostile) },
                    commands: [{ run: [hostile], flags: [hostile], paths: false }],
                    files: [{ path: hostile, size: 1, hash: 'x', text: true, unseen: false }],
                    replaces: null,
                },
                texts: { [hostile]: hostile },
            }),
        });
        open(server);
        await confirmed();
        await userEvent.click(document.querySelector('summary') as HTMLElement);
        await vi.waitFor(() => expect(document.querySelector('pre')?.textContent).toBe(hostile));
        const main = screen.getByRole('main');
        expect(main.querySelectorAll('img')).toHaveLength(1);
        expect(main.querySelectorAll('script, b, .kit-card strong strong')).toHaveLength(0);
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe(hostile);
        expect(window).not.toHaveProperty('hacked');
    });

    it('draws the picture of the kit where no script of it runs and nothing outside it loads', async () => {
        /** The points of the picture as the page draws it, of a kit whose picture has a script and an image from the address. */
        const drawn = async (address: string) => {
            const script = 'window.top.hacked = true; window.hacked = true';
            const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90"><script>${script}</script><rect width="150" height="90" fill="#00ff00" onload="${script}"/><image href="${address}" width="150" height="90"/></svg>`;
            const { server } = serverOf({
                readConfirmation: async () => ({ ...waiting, card: { ...card, picture: svg } }),
            });
            open(server);
            await confirmed();
            const image = screen.getByRole('main').querySelector('img') as HTMLImageElement;
            await image.decode();
            await new Promise((resolve) => setTimeout(resolve, 200));
            const canvas = document.createElement('canvas');
            canvas.width = 150;
            canvas.height = 90;
            const context = canvas.getContext('2d') as CanvasRenderingContext2D;
            context.drawImage(image, 0, 0);
            cleanup();
            return context.getImageData(0, 0, 150, 90).data;
        };
        // An image that is there, which the page itself may load.
        const address = new URL(favicon, window.location.href).href;
        const outside = new Image();
        outside.src = address;
        await outside.decode();
        const points = await drawn(address);
        expect([...points.slice(0, 4)]).toEqual([0, 255, 0, 255]);
        expect(points).toEqual(await drawn('http://127.0.0.1:9/there-is-none.png'));
        expect(window).not.toHaveProperty('hacked');
    });

    it('opens a file by the keyboard, what is not seen in it by its code, and none that is not text', async () => {
        const { server } = serverOf();
        open(server);
        await confirmed();
        const files = [...document.querySelectorAll('summary')];
        expect(files).toHaveLength(2);
        expect(document.querySelector('pre')).toBeNull();
        files[1]?.focus();
        await userEvent.keyboard('{Enter}');
        const text = await screen.findByRole('region', { name: 'image/start.sh' });
        expect(text.textContent).toBe('#!/bin/sh\n# aU+202Eb\n');
        expect(text.querySelector('mark')?.textContent).toBe('U+202E');
        expect(screen.getByText(/В файле есть знаки, которых не видно/)).toBeVisible();
        // The contents scroll, and the keyboard reaches them.
        await userEvent.keyboard('{Tab}');
        expect(document.activeElement).toBe(text);
        files[1]?.focus();
        await userEvent.keyboard(' ');
        await vi.waitFor(() => expect(document.querySelector('pre')).toBeNull());
    });

    it('puts the marks of a file under its name in a narrow place, and its size at the end of the first line', async () => {
        render(
            <div style={{ width: 388 }}>
                <KitCard
                    card={{
                        ...card,
                        files: [{ path: 'image/start-of-ide.sh', size: 2048, hash: 'x', text: true, unseen: true }],
                        replaces: {
                            hash: 'e',
                            confirmed: true,
                            added: [],
                            changed: ['image/start-of-ide.sh'],
                            removed: [],
                        },
                    }}
                    texts={{ 'image/start-of-ide.sh': 'a' }}
                    head={null}
                    onConfirm={() => {}}
                />
            </div>,
        );
        const box = (of: Element | null) => (of as Element).getBoundingClientRect();
        const name = box(document.querySelector('.kit-file-name code'));
        const unseen = box(document.querySelector('.kit-file-unseen'));
        const size = box(document.querySelector('.kit-file-size'));
        expect(unseen.top).toBeGreaterThanOrEqual(name.bottom);
        expect(unseen.left).toBe(name.left);
        expect(size.top).toBe(name.top);
        const parts = document.querySelector('.kit-confirm') as HTMLElement;
        expect(parts.scrollWidth).toBeLessThanOrEqual(parts.clientWidth);
    });

    // The limit holds the work linear in the file: the last of the three takes 1 to 2 s, up to 4.3 s on a
    // loaded machine, and 19 s once its pieces are copied for each piece found.
    it('opens the largest file at once, of one line, of many and of what is not seen', {
        timeout: 60_000,
    }, async () => {
        const limit = 10_000;
        const large = {
            line: 'x'.repeat(256 << 10),
            lines: 'x = 1\n'.repeat(43_000),
            unseen: 'a\u200b'.repeat(64 << 10),
        };
        const { server } = serverOf({
            readConfirmation: async () => ({
                ...waiting,
                card: {
                    ...card,
                    replaces: null,
                    files: Object.keys(large).map((path) => ({
                        path,
                        size: 256 << 10,
                        hash: '',
                        text: true,
                        unseen: false,
                    })),
                },
                texts: large,
            }),
        });
        open(server);
        await confirmed();
        for (const [i, summary] of [...document.querySelectorAll('summary')].entries()) {
            const began = performance.now();
            summary.click();
            await vi.waitFor(() => expect(document.querySelectorAll('.kit-file-text')).toHaveLength(i + 1), limit);
            await new Promise((drawn) => requestAnimationFrame(() => requestAnimationFrame(drawn)));
            expect(performance.now() - began).toBeLessThan(limit);
        }
    });

    it('says in English what it says in Russian', async () => {
        inEnglish();
        const { server } = serverOf({ readConfirmation: async () => ({ ...waiting, marksFault: 'not JSON' }) });
        open(server);
        await screen.findByRole('button', { name: 'Confirm and build' });
        expect(screen.getByText('Learn Haskell.')).toBeVisible();
        expect(screen.getByText('Custom')).toBeVisible();
        noRussianWords();
    });
});

describe('OwnKitPage as the learner confirms the kit', () => {
    it('sends the hash of the card once, then shows the build, and the focus goes to it', async () => {
        let done: (state: IDEState) => void = () => {};
        const { server, say } = serverOf({
            confirm: vi.fn(() => new Promise<IDEState>((resolve) => (done = resolve))),
        });
        open(server);
        const action = await confirmed();
        act(() => action.click());
        expect(action).toHaveAttribute('aria-disabled', 'true');
        act(() => action.click());
        // The learner who comes back meanwhile does not have the kit asked for: it waits still.
        // A return is told once its events are over, which the confirmation is still on its way for.
        await returns();
        await act(() => new Promise((resolve) => setTimeout(resolve, 80)));
        expect(server.confirm).toHaveBeenCalledExactlyOnceWith('own-haskell', card.hash);
        await act(async () => done(building));
        const region = await environment();
        expect(document.activeElement).toBe(within(region).getByRole('heading', { name: 'Среда' }));
        expect(within(region).getByText('Образ собирается')).toBeVisible();
        expect(within(region).getByText('Шаг 2 из 4: GHC')).toHaveAttribute('aria-live', 'polite');
        expect(within(region).getByText('downloading').closest('[aria-live], [role=status]')).toBeNull();
        expect(within(region).getByText('Сборка идёт и без этой страницы. Её можно закрыть.')).toBeVisible();
        expect(screen.queryByText('Ждёт подтверждения')).toBeNull();
        expect(screen.queryByRole('region', { name: 'Подтверждение набора' })).toBeNull();

        // Its page, the environment first while the image is not built, and still once it is.
        const description = await screen.findByText('Набор для курсов по Haskell.');
        const follows = () => region.compareDocumentPosition(description) & Node.DOCUMENT_POSITION_FOLLOWING;
        expect(follows()).toBeTruthy();
        expect(await within(region).findByText('Среда с GHC.')).toBeVisible();
        say({ state: 'built' });
        expect(standing(region)).toBe('Образ собран на этой машине');
        expect(follows()).toBeTruthy();
        expect(document.activeElement).toBe(within(region).getByRole('heading', { name: 'Среда' }));
        expect(server.readConfirmation).toHaveBeenCalledTimes(1);
    });

    it('shows the card anew, and says so, when the files changed while they read it', async () => {
        const changed = { ...card, hash: 'c'.repeat(64), files: card.files.slice(0, 1) };
        const readConfirmation = vi
            .fn(async () => waiting)
            .mockResolvedValueOnce(waiting)
            .mockResolvedValueOnce({ ...waiting, card: changed });
        const confirm = vi
            .fn(async () => building)
            .mockRejectedValueOnce(new ServerError(409, 'the files are others', 'changed'));
        const { server } = serverOf({ readConfirmation, confirm });
        open(server);
        const dockerfile = async () => (await screen.findAllByText('image/Dockerfile')).at(-1)?.closest('details');
        await confirmed();
        act(() => (document.querySelector('summary') as HTMLElement).click());
        act(() => screen.getByRole('button', { name: 'Подтвердить и собрать' }).click());
        const told = await screen.findByRole('alert');
        expect(told.textContent).toBe(
            'Файлы набора изменились, пока вы читали. Карточка обновлена: посмотрите её ещё раз.',
        );
        expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Проверьте набор' }));
        expect(lines()).toHaveLength(1);
        // A file the learner opened stays open.
        expect(await dockerfile()).toHaveAttribute('open');
        act(() => screen.getByRole('button', { name: 'Подтвердить и собрать' }).click());
        await environment();
        expect(confirm).toHaveBeenLastCalledWith('own-haskell', changed.hash);
    });

    it('says that it could not, and the action may be pressed again', async () => {
        const confirm = vi.fn(async () => building).mockRejectedValueOnce(new TypeError('no server'));
        const { server } = serverOf({ confirm });
        open(server);
        const action = await confirmed();
        act(() => action.click());
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Не удалось подтвердить набор. Попробуйте ещё раз.',
        );
        act(() => action.click());
        await environment();
        expect(confirm).toHaveBeenCalledTimes(2);
    });

    it.each([
        ['unreadable', new ServerError(409, 'it cannot be read', 'unreadable'), 'gradus не может прочитать набор'],
        ['gone', new KitNotFound('there is no kit'), 'Набор не найден.'],
    ])('shows what the kit is by then, %s', async (_, error, said) => {
        const readConfirmation = vi.fn(async () => waiting).mockResolvedValueOnce(waiting);
        if (error instanceof KitNotFound) {
            readConfirmation.mockRejectedValueOnce(error);
        } else {
            readConfirmation.mockResolvedValueOnce({ id: card.id, standing: 'unreadable', error: 'kit.yaml: no' });
        }
        const { server } = serverOf({ readConfirmation, confirm: vi.fn(() => Promise.reject(error)) });
        open(server);
        const action = await confirmed();
        act(() => action.click());
        expect(await screen.findByText(said)).toBeVisible();
        expect(screen.queryByRole('region', { name: 'Подтверждение набора' })).toBeNull();
    });
});

describe('OwnKitPage of a kit confirmed', () => {
    it('is the page of a kit, its environment in its place once the image is built', async () => {
        const { server, say } = serverOf({ readConfirmation: vi.fn(async () => ready) });
        open(server);
        const description = await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'built' });
        const region = await environment();
        expect(region.compareDocumentPosition(description) & Node.DOCUMENT_POSITION_PRECEDING).toBeTruthy();
        expect(screen.getByRole('link', { name: 'Начать курс' })).toBeVisible();
        expect(screen.getByRole('region', { name: 'Что запускает тьютор' })).toBeVisible();
        expect(screen.getByText('Пользовательский')).toBeVisible();
        expect(within(region).getByRole('button').textContent).toBe('Проверить');
    });

    it('checks the kit by its example, over one stream, closed once it ended', async () => {
        const { server, say, streams } = serverOf({ readConfirmation: vi.fn(async () => ready) });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say(building);
        say(running);
        const region = await environment();
        expect(standing(region)).toBe('Образ собран на этой машине');
        expect(checked(region)).toBe('gradus проверяет набор: выполняет его пример.');
        expect(streams).toEqual([true]);
        say({ state: 'built', example: { state: 'failed', code: 2, output: ['wrong'] } });
        expect(streams).toEqual([false]);
        expect(checked(region)).toBe('Пример набора не прошёл');
        expect(within(region).getByText('wrong')).toBeVisible();
        expect(within(region).getByText(/покажите эти строки тьютору в чате курса на этом наборе\.$/)).toBeVisible();
        const again = within(region).getByRole('button', { name: 'Проверить снова' });
        act(() => again.focus());
        act(() => again.click());
        await vi.waitFor(() => expect(checked(region)).toBe('gradus проверяет набор: выполняет его пример.'));
        expect(server.runExample).toHaveBeenCalledExactlyOnceWith('own-haskell');
        expect(document.activeElement).toBe(within(region).getByRole('heading', { name: 'Среда' }));
        expect(streams).toEqual([false, true]);
        say({ state: 'built', example: { state: 'passed' } });
        expect(standing(region)).toBe('Образ собран на этой машине, пример набора прошёл');
        expect(within(region).queryByRole('button')).toBeNull();
        expect(streams).toEqual([false, false]);
    });

    it('says of a kit of no command that its container starts', async () => {
        const { server, say } = serverOf({
            readConfirmation: vi.fn(async () => ({ ...ready, card: { ...card, commands: [], limitSeconds: 0 } })),
        });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'built', example: { state: 'passed' } });
        expect(standing(await environment())).toBe('Образ собран на этой машине, контейнер набора запускается');
    });

    it('shows nothing of the environment of another version, and asks what the kit is', async () => {
        const { server, say } = serverOf({ readConfirmation: vi.fn(async () => ready) });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ ...running, version: card.hash });
        await environment();
        say({ ...running, version: 'b'.repeat(64) });
        expect(screen.queryByRole('region', { name: 'Среда набора' })).toBeNull();
        expect(server.readConfirmation).toHaveBeenCalledTimes(2);
    });

    it('builds the image again after a failure, once, and says what failed', async () => {
        const build = vi
            .fn(async () => ({ status: 202, state: building }))
            .mockRejectedValueOnce(new TypeError('no server'));
        const { server, say } = serverOf({ readConfirmation: vi.fn(async () => ready), build });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'failed', step: { n: 2, of: 4, name: '' }, output: ['curl: (22) 404'], exitCode: 1 });
        const region = await environment();
        expect(standing(region)).toBe('Образ не собрался');
        expect(within(region).getByText(/Сборка остановилась на шаге 2 из 4\. Последние строки/)).toBeVisible();
        expect(within(region).getByText('curl: (22) 404')).toBeVisible();
        const again = within(region).getByRole('button', { name: 'Собрать снова' });
        act(() => {
            again.click();
            again.click();
        });
        expect(build).toHaveBeenCalledTimes(1);
        expect((await within(region).findByRole('alert')).textContent).toBe(
            'Не удалось начать сборку. Попробуйте ещё раз.',
        );
        act(() => again.click());
        expect(await within(region).findByText('Образ собирается')).toBeVisible();
        expect(within(region).queryByRole('alert')).toBeNull();
    });

    it('puts the earlier version of a kit that did not build back, and offers no tutor, who is not there', async () => {
        const earlier: KitConfirmation = { ...ready, card: { ...card, hash: 'e'.repeat(64), replaces: null } };
        const readConfirmation = vi.fn(async () => ready);
        const { server, say, streams } = serverOf({ readConfirmation });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({
            state: 'failed',
            version: card.hash,
            startedAt: '2026-12-22T12:00:00Z',
            output: ['curl: (22) 404'],
            exitCode: 1,
            previous: { hash: 'e'.repeat(64), standing: 'ready' },
        });
        const region = await environment();
        const names = () =>
            within(region)
                .getAllByRole('button')
                .map((button) => button.textContent);
        expect(names()).toEqual(['Собрать снова', 'Вернуть прежнюю версию']);
        expect(within(region).queryByText(/тьютор/i)).toBeNull();
        const again = within(region).getByRole('button', { name: 'Собрать снова' });
        expect(getComputedStyle(again).backgroundColor).toBe('rgb(242, 184, 102)');
        act(() => within(region).getByRole('button', { name: 'Вернуть прежнюю версию' }).click());
        expect(document.activeElement).toBe(within(region).getByRole('group', { name: 'Вернуть прежнюю версию?' }));
        readConfirmation.mockImplementation(async () => earlier as typeof ready);
        const back = within(region).getByRole('button', { name: 'Вернуть' });
        back.focus();
        await act(async () => back.click());
        expect(server.putBack).toHaveBeenCalledExactlyOnceWith('own-haskell', 'e'.repeat(64), card.hash);
        await vi.waitFor(() => expect(streams.at(-1)).toBe(true));
        say({ state: 'built', version: 'e'.repeat(64), example: { state: 'passed', at: 'x' } });
        // The environment is there again, first on the page, and the focus the action held is at its head.
        const now = await environment();
        expect(standing(now)).toBe('Образ собран на этой машине, пример набора прошёл');
        expect(document.activeElement).toBe(within(now).getByRole('heading', { name: 'Среда' }));
        expect(server.build).not.toHaveBeenCalled();
    });

    it('asks what the kit is where the earlier version is not put back: another tab did', async () => {
        const readConfirmation = vi.fn(async () => ready);
        const putBack = vi.fn(() => Promise.reject(new ServerError(409, 'no version is kept', 'none')));
        const { server, say, streams } = serverOf({ readConfirmation, putBack });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'failed', version: card.hash, previous: { hash: 'e', standing: 'ready' } });
        act(() => screen.getByRole('button', { name: 'Вернуть прежнюю версию' }).click());
        await act(async () => screen.getByRole('button', { name: 'Вернуть' }).click());
        await vi.waitFor(() => expect(readConfirmation).toHaveBeenCalledTimes(2));
        expect(streams).toEqual([false, true]);
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('checks Docker again, and builds the image the learner asks for once it answers', async () => {
        const { server, say, streams } = serverOf({ readConfirmation: vi.fn(async () => ready) });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'no-access' });
        const region = await environment();
        expect(within(region).getByText('sudo usermod -aG docker $USER')).toBeVisible();
        // Nothing is under way: the state is asked for anew when the learner comes back.
        expect(streams).toEqual([false]);
        await returns();
        await vi.waitFor(() => expect(streams).toEqual([false, true]));
        say({ state: 'no-docker' });
        expect(within(region).getByText(/Набор подтверждён, но собрать его пока нельзя/)).toBeVisible();
        act(() => within(region).getByRole('button', { name: 'Проверить снова' }).click());
        const build = await within(region).findByRole('button', { name: 'Собрать среду' });
        expect(server.build).not.toHaveBeenCalled();
        act(() => build.click());
        expect(await within(region).findByText('Образ собирается')).toBeVisible();
        expect(server.build).toHaveBeenCalledExactlyOnceWith('own-haskell');
    });

    it('asks what the kit is when its environment is refused: the files changed', async () => {
        const readConfirmation = vi.fn(async () => waiting).mockResolvedValueOnce(ready);
        const { server, say } = serverOf({ readConfirmation });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say(null);
        await confirmed();
        expect(screen.queryByText('Набор для курсов по Haskell.')).toBeNull();
        expect(screen.queryByRole('region', { name: 'Среда набора' })).toBeNull();
    });

    it('asks so too when the build is refused', async () => {
        const readConfirmation = vi.fn(async () => waiting).mockResolvedValueOnce(ready);
        const build = vi.fn(() => Promise.reject(new ServerError(409, 'not confirmed', 'unconfirmed')));
        const { server, say } = serverOf({ readConfirmation, build });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'not-built' });
        act(() => screen.getByRole('button', { name: 'Собрать среду' }).click());
        expect(await confirmed()).toBeVisible();
        expect(build).toHaveBeenCalledTimes(1);
    });
});

describe('OwnKitPage of a kit gradus cannot read, and of none', () => {
    it('gives the reason, and the folder where the learner mends it, the kit named by it', async () => {
        const { server } = serverOf({
            readConfirmation: async () => ({
                id: 'own-Мой набор',
                standing: 'unreadable' as const,
                error: 'the name of the folder <b>is</b> not an id',
                marksFault: 'json: unknown field "kitz"',
            }),
        });
        open(server, 'own-Мой набор');
        expect((await screen.findByRole('heading', { level: 1 })).textContent).toBe('Мой набор');
        expect(screen.getByText('Не читается')).toBeVisible();
        expect(screen.getByText('the name of the folder <b>is</b> not an id')).toBeVisible();
        expect(screen.getByText('kits/Мой набор')).toBeVisible();
        expect(screen.queryByRole('button', { name: 'Подтвердить и собрать' })).toBeNull();
        // The confirmations gradus cannot read are said over the card.
        expect(screen.getByText('kits.json')).toBeVisible();
        expect(screen.getByText('json: unknown field "kitz"')).toBeVisible();
    });

    it('says that there is no such kit, and that the kit could not be opened', async () => {
        open(serverOf({ readConfirmation: () => Promise.reject(new KitNotFound('no')) }).server);
        expect(await screen.findByText('Набор не найден.')).toBeVisible();
        cleanup();
        open(serverOf({ readConfirmation: () => Promise.reject(new TypeError('no server')) }).server);
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть набор. Обновите страницу.');
    });
});

describe('The menu of the page that deletes the kit', () => {
    const more = (name = 'Haskell') => screen.findByRole('button', { name: `Действия с набором «${name}»` });
    const item = () => screen.getByRole('menuitem', { name: 'Удалить' });
    const start = window.location.href;
    afterEach(() => window.history.replaceState(null, '', start));

    it.each([
        ['waits', waiting, 'Haskell'],
        ['is confirmed', ready, 'Haskell'],
        [
            'cannot be read',
            { id: card.id, standing: 'unreadable', why: 'kit.yaml: no name' } as KitConfirmation,
            'haskell',
        ],
    ])('is there for a kit that %s, and leaves for the kits once it is deleted', async (_, state, name) => {
        const leave = vi.fn<Open>();
        const { server } = serverOf({ readConfirmation: async () => state as typeof waiting });
        open(server, card.id, leave);
        await userEvent.click(await more(name));
        await userEvent.click(item());
        const dialog = await screen.findByRole('dialog', { name: 'Удалить набор?' });
        await vi.waitFor(() =>
            expect(dialog.textContent).toContain(`Набор «${name}» будет стёрт целиком: папка kits/haskell`),
        );
        await act(async () => within(dialog).getByRole('button', { name: 'Удалить' }).click());
        expect(server.deletion.remove).toHaveBeenCalledExactlyOnceWith('own-haskell');
        const back = document.querySelector('main a')?.getAttribute('href');
        expect(leave).toHaveBeenCalledExactlyOnceWith(back);
    });

    it('keeps the page when the learner changed their mind, the focus on its button, and asks what the kit is', async () => {
        const leave = vi.fn<Open>();
        const readConfirmation = vi.fn(async () => waiting);
        const { server } = serverOf({ readConfirmation });
        open(server, card.id, leave);
        const button = await more();
        await userEvent.click(button);
        await userEvent.click(item());
        await userEvent.click(screen.getByRole('button', { name: 'Отмена' }));
        await vi.waitFor(() => expect(document.activeElement).toBe(button));
        expect(screen.queryByRole('dialog')).toBeNull();
        await vi.waitFor(() => expect(readConfirmation).toHaveBeenCalledTimes(2));
        expect(leave).not.toHaveBeenCalled();
        expect(server.deletion.remove).not.toHaveBeenCalled();
    });

    it('does nothing while the earlier version is put back', async () => {
        let done: (state: IDEState) => void = () => {};
        const putBack = vi.fn(() => new Promise<IDEState>((resolve) => (done = resolve)));
        const { server, say } = serverOf({ readConfirmation: vi.fn(async () => ready as typeof waiting), putBack });
        open(server);
        await screen.findByText('Набор для курсов по Haskell.');
        say({ state: 'failed', version: card.hash, previous: { hash: 'e', standing: 'ready' } });
        act(() => screen.getByRole('button', { name: 'Вернуть прежнюю версию' }).click());
        await act(async () => screen.getByRole('button', { name: 'Вернуть' }).click());
        await userEvent.click(await more());
        expect(item().getAttribute('aria-disabled')).toBe('true');
        act(() => item().click());
        expect(screen.queryByRole('dialog')).toBeNull();
        await act(async () => done({ state: 'built', version: 'e' }));
        await vi.waitFor(() => expect(item().getAttribute('aria-disabled')).toBeNull());
    });
});

describe('OwnKitPage when the learner comes back to it', () => {
    it('asks anew, once for one return, and keeps what it shows until the answer and without one', async () => {
        const mended = { ...waiting, card: { ...card, hash: 'f'.repeat(64), name: 'Haskell 2' } };
        const readConfirmation = vi
            .fn(async (): Promise<KitConfirmation> => mended)
            .mockResolvedValueOnce(waiting)
            .mockRejectedValueOnce(new TypeError('no server'));
        const { server } = serverOf({ readConfirmation });
        open(server);
        const action = await confirmed();
        act(() => (document.querySelector('summary') as HTMLElement).click());
        action.scrollIntoView();
        await act(async () => {
            window.dispatchEvent(new Event('focus'));
            document.dispatchEvent(new Event('visibilitychange'));
        });
        await vi.waitFor(() => expect(readConfirmation).toHaveBeenCalledTimes(2));
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Haskell');
        expect(screen.queryByRole('alert')).toBeNull();

        await act(async () => void window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true })));
        await vi.waitFor(() => expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Haskell 2'));
        expect(readConfirmation).toHaveBeenCalledTimes(3);
        expect(document.querySelector('details')).toHaveAttribute('open');
        // The learner may have read the card of the files as they were.
        const told = screen.getByRole('alert');
        expect(told.textContent).toContain('Файлы набора изменились');
        // They are led to where it says so, and a press begun on the action of the card before is of no action.
        expect(document.activeElement).toBe(screen.getByRole('heading', { name: 'Проверьте набор' }));
        await expect.element(page.elementLocator(told)).toBeInViewport();
        expect(action.isConnected).toBe(false);
        await act(async () => void window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: false })));
        await new Promise((resolve) => setTimeout(resolve, 100));
        expect(readConfirmation).toHaveBeenCalledTimes(3);
    });

    it('says that the page of the kit could not be read, and asks for it again', async () => {
        const readKit = vi.fn(async () => kit).mockRejectedValueOnce(new TypeError('no server'));
        const { server } = serverOf({ readConfirmation: vi.fn(async () => ready), readKit });
        open(server);
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть набор. Обновите страницу.');
        await returns();
        expect(await screen.findByText('Набор для курсов по Haskell.')).toBeVisible();
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('asks for the state of the image anew too', async () => {
        const { server } = serverOf({ readConfirmation: vi.fn(async () => ready) });
        open(server);
        await vi.waitFor(() => expect(server.watch).toHaveBeenCalledTimes(1));
        await returns();
        await vi.waitFor(() => expect(server.watch).toHaveBeenCalledTimes(2));
    });
});
