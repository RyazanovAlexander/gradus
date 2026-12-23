// The card of a draft of a kit in the course's chat in Chromium, as a learner meets it: what it says of a
// kit that waits, with every word of the kit's as text alone; the files out of sight under one line, but
// those that matter; the confirmation, sent once and only for the files read; the build of its image,
// followed over one stream closed at its end, and that of a page opened in the middle of it; a card
// replaced or out of date, which confirms nothing; the beginnings its actions open the field with; the
// skeleton while the tutor works on a kit; the kit's name on the card of the goal; and where the focus
// goes. The look is that of draft/mockup/ChatKit.dc.html, which the comparison by snapshots,
// tools/screens/, holds. The stream and the server are the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import {
    type Course,
    type DraftFiles,
    type Entry,
    type IDEState,
    type KitList,
    type OwnKitCard,
    ServerError,
    type StreamEvent,
    TutorBusy,
} from './api';
import { Chat, type Send } from './Chat';
import type { ChatKitServer } from './ChatKit';
import { Frame } from './Frame';
import type { GiveFailure } from './KitFailure';
import { inEnglish, noRussianWords } from './languages.setup';

beforeEach(async () => {
    await page.viewport(1440, 1400);
});

afterEach(cleanup);

const words = (ru: string, en = ru) => ({ ru, en });
const course: Course = { id: 'c', name: 'Haskell', created: '2026-12-22T12:00:00.000Z' };
const picture =
    '<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90"><rect width="150" height="90" fill="#0f0"/></svg>';

const file = (path: string, size: number, over = {}) => ({
    path,
    size,
    hash: path,
    text: true,
    unseen: false,
    ...over,
});
const card: OwnKitCard = {
    id: 'own-haskell',
    hash: 'a'.repeat(64),
    name: 'Haskell',
    purpose: words('Изучать Haskell.', 'Learn Haskell.'),
    picture,
    commands: Array.from({ length: 12 }, (_, i) => ({ run: ['cabal', `c${i}`], flags: ['--offline'], paths: false })),
    limitSeconds: 120,
    hosts: [{ what: words('Библиотеки', 'Libraries'), hosts: ['hackage.haskell.org'] }],
    build: { contents: words(''), time: words('6 минут', '6 minutes'), download: words(''), disk: words('') },
    widen: [],
    files: [
        file('image/Dockerfile', 13),
        file('example/a.hs', 1000),
        file('image/start.sh', 20, { unseen: true }),
        file('kit.yaml', 48),
        file('prompt.md', 6),
    ],
    replaces: null,
};
const files: DraftFiles = {
    hash: card.hash,
    texts: { 'image/Dockerfile': 'FROM scratch\n', 'image/start.sh': 'a\u202eb\n', 'kit.yaml': 'id: haskell\n' },
};

const entry = (seq: number, type: string, data: Record<string, unknown>, by: Entry['by'] = 'gradus'): Entry => ({
    seq,
    at: '2026-12-22T12:00:00.000Z',
    by,
    type,
    data,
});

/** A course whose tutor shows the card in its first call, its call of show_kit numbered 4. */
const shown = (of: OwnKitCard = card): Entry[] => [
    entry(1, 'course.created', { request: 'Haskell' }, 'learner'),
    entry(2, 'call.started', { cause: 1, provider: 'openai' }),
    entry(3, 'call.message', { call: 2, text: 'Вот набор.' }, 'model'),
    ...shows(4, 2, of),
    entry(6, 'call.ended', { call: 2, model: 'm', outcome: 'answered' }),
];

function shows(seq: number, call: number, of: OwnKitCard): Entry[] {
    return [
        entry(seq, 'call.tool', { call, name: 'show_kit', input: { kit: of.id } }, 'model'),
        entry(seq + 1, 'call.result', { call, tool: seq, text: 'shown', failed: false, card: of }),
    ];
}

const confirmation = entry(7, 'kit.confirmed', { tool: 4, kit: card.id, hash: card.hash }, 'learner');
const confirmed = [
    ...shown(),
    confirmation,
    entry(8, 'call.started', { cause: 7, provider: 'openai' }),
    entry(9, 'call.message', { call: 8, text: 'Собирается.' }, 'model'),
    entry(10, 'call.ended', { call: 8, model: 'm', outcome: 'answered' }),
];

const building: IDEState = {
    state: 'building',
    step: { n: 2, of: 3, name: 'GHC' },
    startedAt: new Date(Date.now() - 72_000).toISOString(),
    output: ['downloading ghc'],
};

const running: IDEState = { state: 'built', example: { state: 'running' } };
const failed: IDEState = { state: 'built', example: { state: 'failed', code: 1, output: ['wrong'] } };

/** The build of the card that failed by the fault of the kit, an earlier version of it kept. */
const broken: IDEState = {
    state: 'failed',
    version: card.hash,
    step: { n: 2, of: 3, name: 'GHC' },
    startedAt: '2026-12-22T12:01:00.123456789Z',
    output: ['no such file'],
    exitCode: 1,
    previous: { hash: 'e'.repeat(64), standing: 'ready' },
};
const failure = { kit: card.id, hash: card.hash, stage: 'build', at: broken.startedAt };
const given = entry(11, 'kit.failed', { ...failure, code: 1, output: 'no such file' }, 'learner');
const mending = entry(12, 'call.started', { cause: 11, provider: 'openai' });

/** The kits gradus lists: that of the learner's own, ready by the hash. */
const tiles = (hash = card.hash, standing = 'ready'): KitList =>
    ({
        kits: [
            {
                id: card.id,
                name: 'Haskell',
                purpose: 'x',
                categories: [],
                standing: standing as 'ready',
                hash,
            },
        ],
        categories: [],
    }) as unknown as KitList;

/** The chat of a course with those entries, over a server of the test's own; `say` gives a state of the last stream of a build. */
async function opened(
    list: Entry[],
    over: Partial<ChatKitServer> & { readKits?: () => Promise<KitList>; tell?: GiveFailure } = {},
) {
    const { readKits = vi.fn(async () => tiles()), tell = vi.fn<GiveFailure>(async () => given), ...rest } = over;
    let on: (event: StreamEvent) => void = () => {};
    const streams: { say: (state: IDEState | null) => void; open: boolean }[] = [];
    const server = {
        files: vi.fn(async () => files),
        confirm: vi.fn(async () => confirmation),
        readEnvironment: vi.fn(async (): Promise<IDEState> => ({ state: 'not-built' })),
        build: vi.fn(async () => ({ status: 202, state: building })),
        putBack: vi.fn(async (): Promise<IDEState> => ({ state: 'built', version: 'e'.repeat(64) })),
        runExample: vi.fn(async () => ({ status: 202, state: running })),
        watch: vi.fn((_: string, told: (state: IDEState | null) => void) => {
            const stream = { say: told, open: true };
            streams.push(stream);
            return () => {
                stream.open = false;
            };
        }),
        ...rest,
    } satisfies ChatKitServer;
    const send = vi.fn<Send>(async (_, text) => entry(99, 'message.sent', { text }, 'learner'));
    render(
        <Frame>
            <Chat
                id={course.id}
                read={async () => course}
                watch={(_, listener) => {
                    on = listener;
                    return () => {};
                }}
                send={send}
                readRoute={async () => ({
                    goal: null,
                    nodes: [],
                    lesson: null,
                    begun: false,
                    finish: null,
                    proposals: [],
                })}
                open={vi.fn()}
                leave={vi.fn()}
                readKits={readKits}
                kitServer={server}
                give={tell}
            />
        </Frame>,
    );
    const give = (...events: StreamEvent[]) =>
        act(async () => {
            for (const event of events) {
                on(event);
            }
        });
    const entries = (...all: Entry[]) => give(...all.map((each): StreamEvent => ({ kind: 'entry', entry: each })));
    await vi.waitFor(() => expect(on).not.toBe(null));
    await act(async () => {});
    // The journal is told entry by entry, each perhaps drawn before the next.
    for (const each of list) {
        await entries(each);
    }
    await give({ kind: 'call', call: 0 });
    return {
        server,
        send,
        tell,
        readKits,
        streams,
        entries,
        give,
        say: (state: IDEState | null) => act(async () => streams.at(-1)?.say(state)),
    };
}

const cards = () => screen.getAllByRole('region', { name: 'Haskell' });
const theCard = () => within(cards().at(-1) as HTMLElement);
/** The state of the image in a word, and what is said of the example of the kit under it. */
const standing = () => theCard().getAllByRole('status')[0]?.textContent;
const checked = () => theCard().getAllByRole('status')[1]?.textContent;
const confirmButton = () => theCard().getByRole('button', { name: 'Подтвердить и собрать' });
const field = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: 'Сообщение тьютору' });
const returns = async () => {
    window.dispatchEvent(new Event('focus'));
    await act(() => new Promise((resolve) => setTimeout(resolve, 80)));
};

describe('ChatKit of a kit that waits', () => {
    it('says what the learner confirms: every command, and the files that matter in sight', async () => {
        await opened(shown());
        const text = cards()[0]?.textContent ?? '';
        expect(text).toContain('Наборждёт подтвержденияHaskellИзучать Haskell.');
        expect(text).toContain('Тьютор написал этот набор.');
        for (const { run } of card.commands) {
            expect(text).toContain(`$ ${run.join(' ')} [--offline]`);
        }
        const inSight = [...document.querySelectorAll('.kit-files > .kit-file > .kit-file-line')];
        expect(inSight.map((line) => line.textContent)).toEqual([
            'image/Dockerfile13 Б',
            'image/start.shневидимые знаки20 Б',
            'Ещё 3 файла1,0 КБ',
        ]);
        expect(screen.getByText('kit.yaml')).not.toBeVisible();
        // By the keyboard: the line of the others, then a file of them, its contents under it.
        (inSight[2] as HTMLElement).focus();
        await userEvent.keyboard('{Enter}');
        expect(screen.getByText('kit.yaml')).toBeVisible();
        await userEvent.keyboard('{Tab}{Enter}');
        await vi.waitFor(() =>
            expect(screen.getByRole('region', { name: 'kit.yaml' }).textContent).toBe('id: haskell\n'),
        );
        expect(document.querySelector('.kit-changes')).toBeNull();
    });

    it('draws every word of the kit as text alone, and its picture in an image', async () => {
        const hostile = '<img src=x onerror="window.hacked = true"> **b** <script>window.hacked = true</script>';
        await opened(
            shown({
                ...card,
                name: hostile,
                purpose: words(hostile),
                picture: `<svg xmlns="http://www.w3.org/2000/svg"><script>window.top.hacked = true</script></svg>`,
                commands: [{ run: [hostile], flags: [hostile], paths: false }],
                files: [file(hostile, 1)],
                replaces: { hash: 'e', confirmed: true, added: [hostile], changed: [], removed: [] },
            }),
            { files: async () => ({ hash: card.hash, texts: { [hostile]: hostile } }) },
        );
        const region = screen.getByRole('region', { name: hostile });
        await vi.waitFor(() => expect(region.querySelectorAll('summary')).toHaveLength(2));
        for (const summary of region.querySelectorAll('summary')) {
            await userEvent.click(summary);
        }
        await vi.waitFor(() => expect(region.querySelector('pre')?.textContent).toBe(hostile));
        expect(region.querySelectorAll('script, b')).toHaveLength(0);
        expect(region.querySelectorAll('img')).toHaveLength(1);
        expect(region.querySelector('img')?.getAttribute('src')).toMatch(/^data:image\/svg\+xml;/);
        expect(window).not.toHaveProperty('hacked');
    });

    it('says what it takes the place of: a version confirmed, or files the learner never confirmed', async () => {
        const replaces = { hash: '3f9a1c27be04ffff', added: [], changed: ['kit.yaml'], removed: ['old.txt'] };
        await opened(shown({ ...card, replaces: { ...replaces, confirmed: true } }));
        expect(document.querySelector('.kit-changes')?.textContent).toBe(
            'Новая версия набора, который вы подтверждалиИзмененыkit.yamlУдаленыold.txtЕё получат все курсы на этом наборе. Прежняя версия хранится, пока не соберётся образ новой.',
        );
        cleanup();
        await opened(shown({ ...card, replaces: { ...replaces, confirmed: false } }));
        const text = document.querySelector('.kit-changes')?.textContent;
        expect(text).toMatch(/^Заменит папку kits\/haskell, файлы которой вы не подтверждали/);
        expect(text).toMatch(/переложит их в kits\/\.kept\/haskell\/3f9a1c27be04\.$/);
    });

    it('confirms the files once, and closes the field until the entry comes, not until Docker answers', async () => {
        let answer: (entry: Entry) => void = () => {};
        const confirm = vi.fn(() => new Promise<Entry>((resolve) => (answer = resolve)));
        const { entries, server, say, streams } = await opened(shown(), { confirm });
        const button = confirmButton();
        button.focus();
        act(() => {
            button.click();
            button.click();
        });
        act(() => button.click());
        expect(confirm).toHaveBeenCalledTimes(1);
        expect(confirm).toHaveBeenCalledWith('c', 4, card.hash);
        expect(field()).toHaveAttribute('aria-disabled', 'true');
        expect(button).toHaveAttribute('aria-disabled', 'true');
        // The entry, the call it starts and the call's end come over the stream before Docker has answered.
        await entries(...confirmed.slice(6));
        expect(theCard().getByText('подтверждён')).toBeVisible();
        expect(field()).toHaveAttribute('aria-disabled', 'false');
        await vi.waitFor(() => expect(server.watch).toHaveBeenCalledTimes(1));
        // The focus the button held is at the name of the kit, not lost.
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
        // The build asked for is begun once the server has answered: it is looked at anew.
        await say({ state: 'failed', output: ['an earlier one'] });
        expect(streams[0]?.open).toBe(false);
        await act(async () => answer(confirmation));
        expect(server.watch).toHaveBeenCalledTimes(2);
        await say(building);
        expect(theCard().getByText('Шаг 2 из 3: GHC')).toBeVisible();
        expect(streams.filter((stream) => stream.open)).toHaveLength(1);
    });

    it('does not confirm files the learner cannot open, and says so', async () => {
        const read = vi.fn(async (): Promise<DraftFiles> => Promise.reject(new ServerError(500, 'the disk')));
        const { server } = await opened(shown(), { files: read });
        expect(theCard().getByRole('alert').textContent).toMatch(/^Не удалось прочитать файлы набора/);
        act(() => confirmButton().click());
        expect(server.confirm).not.toHaveBeenCalled();
        // Back at the page, the learner has them asked for again.
        read.mockImplementation(async () => files);
        await returns();
        expect(theCard().queryByRole('alert')).toBeNull();
        expect(confirmButton()).toHaveAttribute('aria-disabled', 'false');
    });

    it('says that the learner’s confirmations cannot be read', async () => {
        await opened(shown(), { files: async () => ({ ...files, marksFault: 'it is not a file' }) });
        expect(cards()[0]?.textContent).toContain('gradus не смог прочитать');
    });

    it.each([
        [new TutorBusy(409, 'busy'), 'Набор сейчас не подтвердить: тьютор ещё отвечает.'],
        [new ServerError(500, 'the disk'), 'Не удалось подтвердить набор. Попробуйте ещё раз.'],
        [new TypeError('network'), 'Не удалось подтвердить набор. Попробуйте ещё раз.'],
    ])('says that the confirmation failed, and may be sent again: %s', async (error, said) => {
        const confirm = vi.fn(async (): Promise<Entry> => Promise.reject(error));
        await opened(shown(), { confirm });
        await userEvent.click(confirmButton());
        expect(theCard().getByRole('alert').textContent).toBe(said);
        expect(field()).toHaveAttribute('aria-disabled', 'false');
        await userEvent.click(confirmButton());
        expect(confirm).toHaveBeenCalledTimes(2);
    });
});

describe('ChatKit of a card that no longer holds', () => {
    it('says that a later card of the kit took its place, and offers nothing', async () => {
        const { server } = await opened([
            ...shown().slice(0, -1),
            ...shows(6, 2, { ...card, hash: 'b' }),
            entry(8, 'call.ended', { call: 2, model: 'm', outcome: 'answered' }),
        ]);
        const old = within(cards()[0] as HTMLElement);
        expect(old.getByText('заменён')).toBeVisible();
        expect(old.queryByRole('button')).toBeNull();
        expect(confirmButton()).toHaveAttribute('aria-disabled', 'false');
        expect(server.files).toHaveBeenCalledTimes(1);
        expect(server.files).toHaveBeenCalledWith('c', 6);
    });

    it.each(['changed', 'unreadable', 'none'])('is out of date before the learner acts, refused as %s', async (why) => {
        await opened(shown(), { files: () => Promise.reject(new TutorBusy(409, 'x', why)) });
        expect(theCard().getByText('устарел')).toBeVisible();
        expect(theCard().getByRole('alert').textContent).toMatch(/^Эту карточку уже не подтвердить\. После неё/);
        expect(theCard().queryByRole('button', { name: 'Подтвердить и собрать' })).toBeNull();
        await userEvent.click(theCard().getByRole('button', { name: 'Попросить показать снова' }));
        expect(field().value).toBe('Покажи набор ещё раз. ');
        expect(document.activeElement).toBe(field());
    });

    it('turns out of date once the server refuses its confirmation, or the learner comes back', async () => {
        await opened(shown(), { confirm: () => Promise.reject(new TutorBusy(409, 'x', 'changed')) });
        await userEvent.click(confirmButton());
        expect(theCard().getByText('устарел')).toBeVisible();
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
        cleanup();
        const read = vi.fn(async () => files);
        await opened(shown(), { files: read });
        expect(theCard().getByText('ждёт подтверждения')).toBeVisible();
        read.mockImplementation(() => Promise.reject(new TutorBusy(409, 'x', 'changed')));
        await returns();
        expect(theCard().getByText('устарел')).toBeVisible();
    });

    it('asks for its files again when a call ends, which may have changed the draft', async () => {
        const { server, entries } = await opened(shown());
        expect(server.files).toHaveBeenCalledTimes(1);
        await entries(
            entry(7, 'message.sent', { text: 'Ещё' }, 'learner'),
            entry(8, 'call.started', { cause: 7, provider: 'openai' }),
        );
        expect(confirmButton()).toHaveAttribute('aria-disabled', 'true');
        expect(server.files).toHaveBeenCalledTimes(1);
        await entries(entry(9, 'call.ended', { call: 8, model: 'm', outcome: 'answered' }));
        expect(server.files).toHaveBeenCalledTimes(2);
        expect(confirmButton()).toHaveAttribute('aria-disabled', 'false');
    });
});

describe('ChatKit of a card confirmed', () => {
    it('shows the build of a page opened in the middle of it, its output folded, and its end', async () => {
        const { server, say, streams } = await opened(confirmed);
        await vi.waitFor(() => expect(server.watch).toHaveBeenCalledTimes(1));
        expect(server.watch).toHaveBeenCalledWith(card.id, expect.any(Function));
        expect(server.files).not.toHaveBeenCalled();
        await say(building);
        expect(standing()).toBe('Образ собирается');
        expect(theCard().getByText('Шаг 2 из 3: GHC')).toBeVisible();
        expect(theCard().getByText('downloading ghc')).not.toBeVisible();
        await userEvent.click(theCard().getByText('Вывод сборки'));
        expect(theCard().getByText('downloading ghc')).toBeVisible();
        expect(theCard().queryByRole('link')).toBeNull();
        await say({ state: 'built' });
        expect(standing()).toBe('Образ собран');
        const link = theCard().getByRole('link', { name: 'Открыть набор' });
        expect(link).toHaveAttribute('href', '/kits/own-haskell');
        expect(link).toHaveAttribute('target', '_blank');
        expect(streams.map((stream) => stream.open)).toEqual([false]);
    });

    it('shows the last lines of a build that failed, and builds again', async () => {
        const { server, say, streams } = await opened(confirmed);
        await say({ state: 'failed', step: { n: 2, of: 3, name: 'GHC' }, output: ['no such file'], error: 'x' });
        expect(standing()).toBe('Образ не собрался');
        expect(theCard().getByText('no such file')).toBeVisible();
        // Docker gave no code of a step, so nothing says that the kit is at fault: it is not given.
        expect(
            theCard()
                .getAllByRole('button')
                .map((button) => button.textContent),
        ).toEqual(['Собрать снова']);
        expect(streams.at(-1)?.open).toBe(false);
        const again = theCard().getByRole('button', { name: 'Собрать снова' });
        again.focus();
        act(() => {
            again.click();
            again.click();
        });
        await vi.waitFor(() => expect(standing()).toBe('Образ собирается'));
        expect(server.build).toHaveBeenCalledTimes(1);
        expect(streams.filter((stream) => stream.open)).toHaveLength(1);
        // The focus the action held is at the name of the kit.
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
    });

    it.each([
        [{ state: 'no-docker' }, 'Набор подтверждён, но собрать его пока нельзя'],
        [{ state: 'no-access' }, 'sudo usermod -aG docker $USER'],
        [{ state: 'unsupported', cause: 'podman' }, 'docker version'],
        [{ state: 'unsupported', cause: 'rootless' }, 'docker context use default'],
    ] as const)('says what to do with %o, and asks Docker anew', async (state, said) => {
        const { server, say } = await opened(confirmed);
        await say(state);
        expect(cards()[0]?.textContent).toContain(said);
        await userEvent.click(theCard().getByRole('button', { name: 'Проверить снова' }));
        expect(server.readEnvironment).toHaveBeenCalledWith(card.id);
        await userEvent.click(theCard().getByRole('button', { name: 'Собрать среду' }));
        expect(server.build).toHaveBeenCalledWith(card.id);
    });

    it.each([
        ['another version', tiles('b'.repeat(64))],
        ['files that wait for the learner', tiles(card.hash, 'unconfirmed')],
        ['nothing gradus can read', { ...tiles(), kits: [], fault: 'permission denied' }],
    ])('leaves the link alone where the learner’s folder holds %s', async (_, list) => {
        const { server } = await opened(confirmed, { readKits: async () => list });
        expect(theCard().getByText('подтверждён')).toBeVisible();
        expect(theCard().getByRole('link', { name: 'Открыть набор' })).toBeVisible();
        expect(server.watch).not.toHaveBeenCalled();
    });

    it('says that the kit is gone once the learner deleted it, and offers nothing of it', async () => {
        const readKits = vi.fn(async () => tiles());
        const { streams, entries } = await opened(confirmed, { readKits });
        await vi.waitFor(() => expect(streams.at(-1)?.open).toBe(true));
        const link = theCard().getByRole('link', { name: 'Открыть набор' });
        expect(link).toBeVisible();
        readKits.mockImplementation(async () => ({ ...tiles(), kits: [] }));
        await returns();
        expect(standing()).toBe('Набора больше нет');
        expect(streams.at(-1)?.open).toBe(false);
        expect(screen.queryByText('подтверждён')).toBeNull();
        expect(theCard().queryAllByRole('link')).toEqual([]);
        expect(theCard().queryAllByRole('button')).toEqual([]);
        // The kit written again and confirmed: its card is not gone while the list is that of before.
        let answer: (list: KitList) => void = () => {};
        readKits.mockImplementation(() => new Promise((resolve) => (answer = resolve)));
        const later = { ...card, hash: 'b'.repeat(64) };
        await entries(
            entry(11, 'message.sent', { text: 'Ещё' }, 'learner'),
            entry(12, 'call.started', { cause: 11, provider: 'openai' }),
            ...shows(13, 12, later),
            entry(15, 'call.ended', { call: 12, model: 'm', outcome: 'answered' }),
            entry(16, 'kit.confirmed', { tool: 13, kit: card.id, hash: later.hash }, 'learner'),
        );
        expect(theCard().getByText('подтверждён')).toBeVisible();
        expect(screen.queryByText('Набора больше нет')).toBeNull();
        await act(async () => answer(tiles(later.hash)));
        expect(theCard().getByRole('link', { name: 'Открыть набор' })).toBeVisible();
    });

    it('learns that the kit is gone when the IDE of the course says so, in English too', async () => {
        inEnglish();
        const readKits = vi.fn(async () => tiles());
        const { give } = await opened(confirmed, { readKits });
        const asked = readKits.mock.calls.length;
        readKits.mockImplementation(async () => ({ ...tiles(), kits: [] }));
        await give({ kind: 'ide', ide: { state: 'stopped', kit: card.id, why: 'gone' } });
        await vi.waitFor(() => expect(standing()).toBe('The kit is gone'));
        expect(readKits).toHaveBeenCalledTimes(asked + 1);
        noRussianWords(cards().at(-1) as HTMLElement);
    });

    it('shows the build on the card confirmed last alone, and stays confirmed under a later one', async () => {
        const later = { ...card, hash: 'b'.repeat(64) };
        const readKits = vi.fn(async () => tiles(later.hash));
        const { server, streams } = await opened(
            [
                ...confirmed,
                entry(11, 'message.sent', { text: 'Ещё' }, 'learner'),
                entry(12, 'call.started', { cause: 11, provider: 'openai' }),
                ...shows(13, 12, later),
                entry(15, 'call.ended', { call: 12, model: 'm', outcome: 'answered' }),
                entry(16, 'kit.confirmed', { tool: 13, kit: card.id, hash: later.hash }, 'learner'),
                entry(17, 'call.started', { cause: 16, provider: 'openai' }),
                entry(18, 'call.ended', { call: 17, model: 'm', outcome: 'answered' }),
            ],
            { readKits },
        );
        // Once for the journal, not for each confirmation it holds.
        expect(readKits).toHaveBeenCalledTimes(1);
        expect(screen.getAllByText('подтверждён')).toHaveLength(2);
        await vi.waitFor(() => expect(server.watch).toHaveBeenCalled());
        expect(streams.filter((stream) => stream.open)).toHaveLength(1);
        expect(within(cards()[0] as HTMLElement).getByRole('link')).toBeVisible();
    });

    it('looks at the kit again once its stream is refused', async () => {
        const readKits = vi.fn(async () => tiles());
        const { say } = await opened(confirmed, { readKits });
        const asked = readKits.mock.calls.length;
        readKits.mockImplementation(async () => tiles('b'.repeat(64)));
        await say(null);
        expect(readKits).toHaveBeenCalledTimes(asked + 1);
        expect(theCard().getByRole('link', { name: 'Открыть набор' })).toBeVisible();
    });
});

describe('ChatKit, the example of the kit', () => {
    it('follows it over the stream of the build until it ends, and says in one line that it passed', async () => {
        const { say, streams } = await opened(confirmed);
        await say(building);
        await say(running);
        expect(standing()).toBe('Образ собран');
        expect(checked()).toBe('gradus проверяет набор: выполняет его пример.');
        expect(streams.map((stream) => stream.open)).toEqual([true]);
        await say({ state: 'built', example: { state: 'passed', output: ['ok'] } });
        expect(standing()).toBe('Образ собран, пример набора прошёл');
        expect(checked()).toBe('');
        expect(theCard().queryByRole('button')).toBeNull();
        expect(theCard().getByRole('link', { name: 'Открыть набор' })).toBeVisible();
        expect(streams.map((stream) => stream.open)).toEqual([false]);
    });

    it('checks again: one stream more, closed at the end, and the focus at the name of the kit', async () => {
        const { server, say, streams } = await opened(confirmed);
        await say(failed);
        expect(checked()).toBe('Пример набора не прошёл');
        expect(theCard().getByText('wrong')).toBeVisible();
        // Its state names no version, and no time: there is nothing the tutor could be given it by.
        expect(theCard().queryByRole('button', { name: 'Отдать тьютору' })).toBeNull();
        expect(streams.map((stream) => stream.open)).toEqual([false]);
        const again = theCard().getByRole('button', { name: 'Проверить снова' });
        again.focus();
        act(() => {
            again.click();
            again.click();
        });
        await vi.waitFor(() => expect(checked()).toBe('gradus проверяет набор: выполняет его пример.'));
        expect(server.runExample).toHaveBeenCalledExactlyOnceWith(card.id);
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
        expect(streams.map((stream) => stream.open)).toEqual([false, true]);
        await say(running);
        expect(streams.at(-1)?.open).toBe(true);
        await say(failed);
        expect(streams.some((stream) => stream.open)).toBe(false);
        // Nothing moves the focus when the state changes by itself.
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
    });

    it('says nothing of the example of another version, which is not the card’s', async () => {
        const readKits = vi.fn(async () => tiles());
        const { say, streams } = await opened(confirmed, { readKits });
        await say({ ...running, version: card.hash });
        readKits.mockImplementation(async () => tiles('b'.repeat(64)));
        await say({ ...failed, version: 'b'.repeat(64) });
        expect(checked()).toBe('');
        expect(theCard().queryByText('wrong')).toBeNull();
        expect(streams.some((stream) => stream.open)).toBe(false);
    });

    it('looks at the kit again where the check is refused', async () => {
        const readKits = vi.fn(async () => tiles());
        const { say } = await opened(confirmed, {
            readKits,
            runExample: vi.fn(() => Promise.reject(new ServerError(409, 'not confirmed', 'unconfirmed'))),
        });
        await say({ state: 'built' });
        const asked = readKits.mock.calls.length;
        await userEvent.click(theCard().getByRole('button', { name: 'Проверить' }));
        expect(readKits).toHaveBeenCalledTimes(asked + 1);
    });

    it('wraps the way to the kit under the line that the example passed, in the narrow chat', async () => {
        const { say } = await opened(confirmed);
        await say({ state: 'built', example: { state: 'passed' } });
        const line = theCard().getAllByRole('status')[0] as HTMLElement;
        const link = theCard().getByRole('link', { name: 'Открыть набор' });
        expect(link.getBoundingClientRect().top).toBeLessThan(line.getBoundingClientRect().bottom);
        (cards()[0] as HTMLElement).style.width = '388px';
        expect(link.getBoundingClientRect().top).toBeGreaterThan(line.getBoundingClientRect().bottom);
        expect(link.getBoundingClientRect().left).toBe(line.getBoundingClientRect().left);
    });
});

describe('ChatKit, a failure of the kit and what the learner does about it', () => {
    const buttons = () =>
        theCard()
            .getAllByRole('button')
            .map((button) => button.textContent);
    const press = (name: string) => userEvent.click(theCard().getByRole('button', { name }));

    it('offers to give it, to build again and to put the earlier version back, in both languages', async () => {
        const { say } = await opened(confirmed);
        await say(broken);
        expect(
            theCard().getByText(
                'Причина может быть в Dockerfile набора. Тьютор получит шаг, код выхода и конец вывода, поправит набор и покажет новую карточку. Если не ответил один из адресов, соберите снова: пройденные шаги Docker сохранил.',
            ),
        ).toBeVisible();
        expect(buttons()).toEqual(['Отдать тьютору', 'Собрать снова', 'Вернуть прежнюю версию']);
        const [give, build, back] = theCard().getAllByRole('button') as HTMLElement[];
        const top = (element?: HTMLElement) => element?.getBoundingClientRect().top;
        expect([top(build), top(back)]).toEqual([top(give), top(give)]);
        expect(back?.getBoundingClientRect().height).toBe(44);
        (cards()[0] as HTMLElement).style.width = '388px';
        expect(top(build)).toBe(top(give));
        expect(top(back)).toBeGreaterThan(top(give) as number);
        cleanup();

        inEnglish();
        const { say: tell } = await opened(confirmed);
        await tell(broken);
        expect(
            theCard().getByText(/^The cause may be in the kit’s Dockerfile\. The tutor will get the step/),
        ).toBeVisible();
        expect(buttons()).toEqual(['Give it to the tutor', 'Build again', 'Put the earlier version back']);
        await press('Put the earlier version back');
        expect(theCard().getByRole('group', { name: 'Put the earlier version back?' }).textContent).toBe(
            'Put the earlier version back?The earlier version of the kit comes back, and it need not be built. The one that did not build will be deleted.Put it backCancel',
        );
        // The course's request, what its tutor said and what the test's kit is for are the test's own.
        expect(theCard().getByRole('button', { name: 'Put it back' })).toBeVisible();
    });

    it('gives it once, the field closed until its entry comes, not until the server answers', async () => {
        let answer: (entry: Entry) => void = () => {};
        const tell = vi.fn<GiveFailure>(() => new Promise((resolve) => (answer = resolve)));
        const { say, entries, server, streams } = await opened(confirmed, { tell });
        await say(broken);
        const give = theCard().getByRole('button', { name: 'Отдать тьютору' });
        const build = theCard().getByRole('button', { name: 'Собрать снова' });
        const back = theCard().getByRole('button', { name: 'Вернуть прежнюю версию' });
        give.focus();
        act(() => {
            give.click();
            give.click();
            build.click();
        });
        act(() => {
            give.click();
            build.click();
            back.click();
        });
        expect(tell).toHaveBeenCalledTimes(1);
        expect(tell).toHaveBeenCalledWith('c', failure);
        expect(server.build).not.toHaveBeenCalled();
        expect(theCard().queryByRole('group')).toBeNull();
        expect(field()).toHaveAttribute('aria-disabled', 'true');
        await entries(given);
        expect(
            theCard().getByText(
                'Эта ошибка у тьютора. Поправленный набор придёт в чат новой карточкой, её нужно будет подтвердить.',
            ),
        ).toBeVisible();
        expect(buttons()).toEqual(['Собрать снова', 'Вернуть прежнюю версию']);
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
        await entries(mending, entry(13, 'call.ended', { call: 12, model: 'm', outcome: 'answered' }));
        expect(field()).toHaveAttribute('aria-disabled', 'false');
        await act(async () => answer(given));
        expect(field()).toHaveAttribute('aria-disabled', 'false');
        // Nothing was built, and nothing is followed: the learner's actions are their own.
        expect(streams.some((stream) => stream.open)).toBe(false);
        expect(server.build).not.toHaveBeenCalled();
    });

    it('knows a failure given by the page opened again, and offers the next one', async () => {
        const all = [
            ...confirmed,
            given,
            mending,
            entry(13, 'call.ended', { call: 12, model: 'm', outcome: 'failed' }),
        ];
        const { say, streams } = await opened(all);
        await say(broken);
        expect(buttons()).toEqual(['Собрать снова', 'Вернуть прежнюю версию']);
        await press('Собрать снова');
        await vi.waitFor(() => expect(streams).toHaveLength(2));
        await say({ ...broken, startedAt: '2026-12-22T12:09:00Z' });
        expect(buttons()).toEqual(['Отдать тьютору', 'Собрать снова', 'Вернуть прежнюю версию']);
    });

    it('draws as given one the server says the tutor has, and says of the others why they were not', async () => {
        const readKits = vi.fn(async () => tiles());
        const tell = vi
            .fn<GiveFailure>()
            .mockRejectedValueOnce(new TutorBusy(409, 'busy'))
            .mockRejectedValueOnce(new Error('lost'))
            .mockRejectedValueOnce(new TutorBusy(409, 'no such failure', 'none'))
            .mockRejectedValueOnce(new TutorBusy(409, 'the tutor has it', 'given'));
        const { say, entries, streams } = await opened(confirmed, { tell, readKits });
        await say(broken);
        await press('Отдать тьютору');
        expect(theCard().getByRole('alert').textContent).toBe('Сейчас не отдать: тьютор ещё отвечает.');
        expect(field()).toHaveAttribute('aria-disabled', 'false');
        await press('Отдать тьютору');
        expect(theCard().getByRole('alert').textContent).toBe('Не удалось отдать ошибку. Попробуйте ещё раз.');
        const asked = [readKits.mock.calls.length, streams.length];
        await press('Отдать тьютору');
        expect(theCard().queryByRole('alert')).toBeNull();
        expect([readKits.mock.calls.length, streams.length]).toEqual(asked.map((n) => n + 1));
        await say(broken);
        await press('Отдать тьютору');
        expect(theCard().getByText(/^Эта ошибка у тьютора\./)).toBeVisible();
        expect(theCard().queryByRole('alert')).toBeNull();
        // The journal says so itself, and is what the card goes by from then on.
        await entries(given);
        expect(theCard().getByText(/^Эта ошибка у тьютора\./)).toBeVisible();
    });

    it('gives nothing while the tutor answers', async () => {
        const { say, entries, tell } = await opened(confirmed);
        await say(broken);
        await entries(entry(11, 'message.sent', { text: 'Почему?' }, 'learner'));
        const give = theCard().getByRole('button', { name: 'Отдать тьютору' });
        expect(give).toHaveAttribute('aria-disabled', 'true');
        act(() => give.click());
        expect(tell).not.toHaveBeenCalled();
    });

    it('offers no tutor in a course on a kit of the binary, whose tutor writes none', async () => {
        const goal = { subject: 'Go', why: 'a', term: 'b', finish: ['c'], kit: 'go' };
        const { say } = await opened([
            ...confirmed,
            entry(11, 'message.sent', { text: 'Лучше Go' }, 'learner'),
            entry(12, 'call.started', { cause: 11, provider: 'openai' }),
            entry(13, 'call.tool', { call: 12, name: 'draft_goal', input: goal }, 'model'),
            entry(14, 'call.result', { call: 12, tool: 13, text: 'shown', failed: false }),
            entry(15, 'call.ended', { call: 12, model: 'm', outcome: 'answered' }),
            entry(16, 'goal.confirmed', { tool: 13 }, 'learner'),
        ]);
        await say(broken);
        expect(buttons()).toEqual(['Собрать снова', 'Вернуть прежнюю версию']);
        expect(theCard().queryByText(/тьютор/i)).toBeNull();
        const again = theCard().getByRole('button', { name: 'Собрать снова' });
        expect(getComputedStyle(again).backgroundColor).toBe('rgb(242, 184, 102)');
    });

    it('asks once more before the earlier version is back, and is left by the button and by Escape', async () => {
        const { say, server } = await opened(confirmed);
        await say(broken);
        const link = () => theCard().getByRole('button', { name: 'Вернуть прежнюю версию' });
        const step = () => theCard().queryByRole('group');
        // By the keyboard alone.
        link().focus();
        await userEvent.keyboard('{Enter}');
        expect(step()?.textContent).toBe(
            'Вернуть прежнюю версию?Вернётся прежняя версия набора, собирать её не нужно. Та, что не собралась, удалится.ВернутьОтмена',
        );
        expect(step()).toHaveAccessibleDescription(/удалится\.$/);
        expect(theCard().queryByRole('button', { name: 'Вернуть прежнюю версию' })).toBeNull();
        expect(document.activeElement).toBe(step());
        await userEvent.keyboard('{Tab}{Escape}');
        expect(step()).toBeNull();
        expect(document.activeElement).toBe(link());
        await userEvent.keyboard('{Enter}{Tab}{Tab}{Enter}');
        expect(step()).toBeNull();
        expect(document.activeElement).toBe(link());
        expect(server.putBack).not.toHaveBeenCalled();
        // A build that failed after this one asks anew.
        await userEvent.keyboard('{Enter}');
        await returns();
        await say({ ...broken, startedAt: '2026-12-22T12:09:00Z' });
        expect(step()).toBeNull();
    });

    it('puts the earlier version back once, and says so until the page is opened again', async () => {
        let answer: (state: IDEState) => void = () => {};
        const putBack = vi.fn(() => new Promise<IDEState>((resolve) => (answer = resolve)));
        const readKits = vi.fn(async () => tiles());
        const { say, server, tell, streams } = await opened(confirmed, { putBack, readKits });
        await say(broken);
        await press('Вернуть прежнюю версию');
        const back = theCard().getByRole('button', { name: 'Вернуть' });
        back.focus();
        act(() => {
            back.click();
            back.click();
        });
        act(() => {
            back.click();
            theCard().getByRole('button', { name: 'Отдать тьютору' }).click();
            theCard().getByRole('button', { name: 'Отмена' }).click();
        });
        expect(putBack).toHaveBeenCalledTimes(1);
        expect(putBack).toHaveBeenCalledWith(card.id, 'e'.repeat(64), card.hash);
        expect(tell).not.toHaveBeenCalled();
        expect(theCard().getByRole('group')).toBeVisible();
        readKits.mockImplementation(async () => tiles('e'.repeat(64)));
        await act(async () => answer({ state: 'built', version: 'e'.repeat(64) }));
        const text = cards()[0]?.textContent;
        expect(text).toMatch(/Открыть наборПрежняя версия снова на месте, неудачная удалена\.$/);
        expect(theCard().queryByRole('button')).toBeNull();
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
        expect(streams.some((stream) => stream.open)).toBe(false);
        expect(server.build).not.toHaveBeenCalled();
    });

    it('says that the earlier version could not be put back, and asks what the kit is where it is another', async () => {
        const readKits = vi.fn(async () => tiles());
        const putBack = vi
            .fn(async (): Promise<IDEState> => ({ state: 'built' }))
            .mockRejectedValueOnce(new Error('lost'))
            .mockRejectedValueOnce(new ServerError(409, 'no version is kept', 'none'));
        const { say } = await opened(confirmed, { putBack, readKits });
        await say(broken);
        await press('Вернуть прежнюю версию');
        await press('Вернуть');
        expect(theCard().getByRole('alert').textContent).toBe('Не удалось вернуть прежнюю версию. Попробуйте ещё раз.');
        const asked = readKits.mock.calls.length;
        await press('Вернуть');
        expect(theCard().queryByRole('alert')).toBeNull();
        expect(readKits).toHaveBeenCalledTimes(asked + 1);
        const { previous: _, ...alone } = broken;
        await say(alone);
        expect(buttons()).toEqual(['Отдать тьютору', 'Собрать снова']);
    });

    it('gives the failure of the example too', async () => {
        const at = '2026-12-22T12:02:00.5Z';
        const { say, tell, entries } = await opened(confirmed);
        await say({ ...failed, version: card.hash, example: { state: 'failed', code: 1, at, output: ['wrong'] } });
        expect(buttons()).toEqual(['Отдать тьютору', 'Проверить снова']);
        await press('Отдать тьютору');
        const example = { ...failure, stage: 'example', at };
        expect(tell).toHaveBeenCalledWith('c', example);
        await entries(entry(11, 'kit.failed', example, 'learner'));
        expect(buttons()).toEqual(['Проверить снова']);
        expect(document.activeElement).toBe(theCard().getByRole('heading', { name: 'Haskell' }));
    });

    it('looks at the image again once the course’s IDE says that it is another', async () => {
        const { say, give, streams } = await opened(confirmed);
        const ide = (over: Partial<IDEState>): StreamEvent => ({
            kind: 'ide',
            ide: { ...broken, kit: card.id, ...over },
        });
        await give(ide({}));
        await say(broken);
        expect(streams).toHaveLength(1);
        // Built again in the IDE's place, or on the page of the kit; its output is the stream's of the card.
        await give(ide({ state: 'building', startedAt: 'later' }));
        expect(streams).toHaveLength(2);
        await give(ide({ state: 'building', startedAt: 'later', output: ['more'] }));
        expect(streams).toHaveLength(2);
        await say(building);
        expect(standing()).toBe('Образ собирается');
        await give(ide({ state: 'built' }));
        await give(ide({ state: 'starting' }), ide({ state: 'running' }));
        expect(streams).toHaveLength(3);
        await give(ide({ state: 'failed', kit: 'own-elixir' }));
        expect(streams).toHaveLength(3);
    });
});

describe('ChatKit, what is on its way', () => {
    it('shows no build of another version of the kit, and looks at the kit again', async () => {
        const readKits = vi.fn(async () => tiles());
        const { say, streams } = await opened(confirmed, { readKits });
        await say({ ...building, version: card.hash });
        expect(standing()).toBe('Образ собирается');
        const asked = readKits.mock.calls.length;
        readKits.mockImplementation(async () => tiles('b'.repeat(64)));
        await say({ ...building, version: 'b'.repeat(64) });
        expect(standing()).toBe('');
        expect(theCard().getByRole('link', { name: 'Открыть набор' })).toBeVisible();
        expect(readKits).toHaveBeenCalledTimes(asked + 1);
        expect(streams.some((stream) => stream.open)).toBe(false);
    });

    it('forgets that a build could not be started once it runs all the same', async () => {
        const { say } = await opened(confirmed, {
            build: vi.fn(async () => {
                throw new Error('lost');
            }),
        });
        await say({ state: 'failed', output: ['x'], error: 'x' });
        await userEvent.click(theCard().getByRole('button', { name: 'Собрать снова' }));
        expect(theCard().getByRole('alert')).toBeVisible();
        await returns();
        await say(building);
        expect(theCard().queryByRole('alert')).toBeNull();
    });

    it('holds no stream of an image nobody builds, but while its confirmation waits for Docker', async () => {
        const { say, streams } = await opened(confirmed);
        await say({ state: 'not-built' });
        expect(theCard().getByRole('button', { name: 'Собрать среду' })).toBeVisible();
        expect(streams.map((stream) => stream.open)).toEqual([false]);
        cleanup();

        let answer: (entry: Entry) => void = () => {};
        const waiting = await opened(shown(), {
            confirm: vi.fn(() => new Promise<Entry>((resolve) => (answer = resolve))),
        });
        act(() => confirmButton().click());
        await waiting.entries(confirmation);
        await vi.waitFor(() => expect(waiting.streams).toHaveLength(1));
        await waiting.say({ state: 'not-built' });
        expect(waiting.streams[0]?.open).toBe(true);
        await act(async () => answer(confirmation));
        expect(waiting.streams.map((stream) => stream.open)).toEqual([false, true]);
    });

    it('keeps the field closed for a message though the confirmation before it is answered later', async () => {
        let answer: (entry: Entry) => void = () => {};
        const { entries, send } = await opened(shown(), {
            confirm: vi.fn(() => new Promise<Entry>((resolve) => (answer = resolve))),
        });
        act(() => confirmButton().click());
        await entries(...confirmed.slice(-4));
        expect(field()).toHaveAttribute('aria-disabled', 'false');
        send.mockImplementation(() => new Promise(() => {}));
        await userEvent.type(field(), 'Дальше{Enter}');
        expect(field()).toHaveAttribute('aria-disabled', 'true');
        await act(async () => answer(confirmation));
        expect(field()).toHaveAttribute('aria-disabled', 'true');
    });

    it('forgets that the tutor was answering once its call ends', async () => {
        const { entries } = await opened(shown(), {
            confirm: vi.fn(async () => {
                throw new TutorBusy(409, 'busy');
            }),
        });
        await userEvent.click(confirmButton());
        expect(theCard().getByRole('alert').textContent).toContain('тьютор ещё отвечает');
        await entries(
            entry(7, 'message.sent', { text: 'Из другой вкладки' }, 'learner'),
            entry(8, 'call.started', { cause: 7, provider: 'openai' }),
            entry(9, 'call.ended', { call: 8, model: 'm', outcome: 'answered' }),
        );
        expect(theCard().queryByRole('alert')).toBeNull();
        expect(confirmButton()).toHaveAttribute('aria-disabled', 'false');
    });

    it('says that the state of the image could not be learnt, and asks again', async () => {
        const readKits = vi.fn(async (): Promise<KitList> => {
            throw new Error('lost');
        });
        const { server } = await opened(confirmed, { readKits });
        expect(theCard().getByRole('alert').textContent).toBe('Не удалось узнать, собран ли образ.');
        expect(server.watch).not.toHaveBeenCalled();
        readKits.mockImplementation(async () => tiles());
        await userEvent.click(theCard().getByRole('button', { name: 'Проверить снова' }));
        expect(theCard().queryByRole('alert')).toBeNull();
        expect(server.watch).toHaveBeenCalledTimes(1);
    });

    it('asks for nothing of the cards of the journal until it is told to its end', async () => {
        const { server, readKits } = await opened(confirmed);
        expect(server.files).not.toHaveBeenCalled();
        expect(readKits).toHaveBeenCalledTimes(1);
    });
});

describe('Chat, a kit the tutor writes', () => {
    it('stands the skeleton of the card from the first read or write until the card, or the call’s end', async () => {
        const { entries } = await opened(shown().slice(0, 1));
        await entries(entry(2, 'call.started', { cause: 1, provider: 'openai' }));
        expect(screen.getByText('Тьютор пишет…')).toBeInTheDocument();
        await entries(entry(3, 'call.tool', { call: 2, name: 'read_kit', input: { kit: 'go' } }, 'model'));
        expect(screen.getByText('Тьютор работает с набором…')).toBeInTheDocument();
        expect(screen.queryByText('Тьютор пишет…')).toBeNull();
        await entries(
            entry(4, 'call.result', { call: 2, tool: 3, text: 'x', failed: false }),
            entry(5, 'call.message', { call: 2, text: 'Пишу набор.' }, 'model'),
            entry(6, 'call.tool', { call: 2, name: 'write_kit', input: { kit: card.id } }, 'model'),
            entry(7, 'call.result', { call: 2, tool: 6, text: 'x', failed: false }),
        );
        const skeleton = document.querySelector('.waiting-kit');
        expect(skeleton?.previousElementSibling?.textContent).toBe('Пишу набор.');
        await entries(...shows(8, 2, card));
        expect(document.querySelector('.waiting-kit')).toBeNull();
        expect(cards()).toHaveLength(1);
        // The call goes on, for more words.
        expect(screen.getByText('Тьютор пишет…')).toBeInTheDocument();
        cleanup();
        const cut = await opened(shown().slice(0, 1));
        await cut.entries(
            entry(2, 'call.started', { cause: 1, provider: 'openai' }),
            entry(3, 'call.tool', { call: 2, name: 'write_kit', input: { kit: card.id } }, 'model'),
        );
        expect(document.querySelector('.waiting-kit')).not.toBeNull();
        await cut.entries(entry(4, 'call.ended', { call: 2, model: 'm', outcome: 'interrupted' }));
        expect(document.querySelector('.waiting-kit')).toBeNull();
    });

    it('opens the field with the beginning of a change, which alone is not sent, and gives way to another', async () => {
        const { send } = await opened(shown());
        await userEvent.click(theCard().getByRole('button', { name: 'Попросить изменить' }));
        expect(field().value).toBe('Изменить в наборе: ');
        expect(document.activeElement).toBe(field());
        await userEvent.keyboard('{Enter}');
        expect(send).not.toHaveBeenCalled();
        await userEvent.keyboard('GHC 9.12');
        await userEvent.click(theCard().getByRole('button', { name: 'Попросить изменить' }));
        expect(field().value).toBe('Изменить в наборе: GHC 9.12');
        await userEvent.keyboard('{Enter}');
        expect(send).toHaveBeenCalledWith('c', 'Изменить в наборе: GHC 9.12');
    });

    it('names the kit confirmed on the card of the goal by its name', async () => {
        const goal = { subject: 'Haskell', why: 'x', term: 'x', finish: ['x'], kit: card.id };
        const readKits = vi.fn(async (): Promise<KitList> => ({ ...tiles(), kits: [] }));
        const before = shown().slice(0, -1);
        const { entries } = await opened(before, { readKits });
        readKits.mockImplementation(async () => ({
            ...tiles(),
            kits: tiles().kits.map((kit) => ({ ...kit, name: 'Haskell с GHC' })),
        }));
        await entries(
            ...confirmed.slice(5, 8),
            entry(9, 'call.tool', { call: 8, name: 'draft_goal', input: goal }, 'model'),
            entry(10, 'call.result', { call: 8, tool: 9, text: 'x', failed: false }),
        );
        await vi.waitFor(() => expect(screen.getByText('Haskell с GHC')).toBeVisible());
    });

    it('speaks English where the interface does', async () => {
        inEnglish();
        const replaces = { hash: 'e'.repeat(64), confirmed: false, added: ['a'], changed: [], removed: [] };
        const own = { ...card, name: 'Haskell', replaces };
        const { say, entries } = await opened(shown(own));
        noRussianWords(cards()[0] as HTMLElement);
        await entries(...confirmed.slice(6));
        await say(building);
        noRussianWords(cards()[0] as HTMLElement);
    });
});
