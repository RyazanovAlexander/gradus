// The kits and the page of a kit in Chromium, in the frame of the screens: a tile for each kit,
// leading to its page; the kit's name, what it is for, its description, the state of the image,
// built or not, by the heading of its environment, and the kit's own description of the
// environment — Markdown drawn, HTML framed and dressed in the theme —, and what the tutor may run as
// a synopsis; and what each page says when the kit is not there or cannot be read. Among the kits, those
// of the learner's own, with their mark and what they wait for, asked anew when the learner comes back.
// The look is that of draft/mockup/Kits.dc.html, KitsOwn.dc.html and Kit.dc.html; the comparison by snapshots, tools/screens/, holds
// the rest of it. The server is the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type IDEState, type Kit, type KitList, KitNotFound, type KitTile } from './api';
import { Frame } from './Frame';
import { texts } from './i18n';
import { type EnvironmentAddress, KitPage, type ReadEnvironment, type ReadKit } from './Kit';
import type { KitDeletionServer } from './KitDeletion';
import { Kits, type ReadKits } from './Kits';
import css from './kits.css?raw';
import { inEnglish, noRussianWords } from './languages.setup';
import { requestAsked, screenOf } from './paths';
import { markTheme } from './theme';

const limitWords = texts.ru.kit.limit;
const englishLimit = texts.en.kit.limit;

beforeEach(async () => {
    await page.viewport(1440, 1240);
});

afterEach(() => {
    cleanup();
    markTheme('dark');
});

const textColour = 'rgb(236, 238, 241)';
const secondaryColour = 'rgb(163, 171, 182)';
const surfaceColour = 'rgb(24, 27, 32)';
const hoverColour = 'rgb(35, 39, 46)';
const accentColour = 'rgb(242, 184, 102)';

const tile: KitTile = {
    id: 'go',
    name: 'Go',
    purpose: 'Изучать Go: от синтаксиса до горутин, каналов и модели памяти — с тестами и детектором гонок.',
    categories: [{ id: 'languages', name: 'Языки программирования' }],
};

const kit: Kit = {
    ...tile,
    description: 'Набор для курсов по языку Go — от основ до конкурентности и модели памяти.',
    environment: { form: 'html' },
    examples: [
        {
            title: 'Конкурентность в Go',
            level: 'До продвинутого',
            request: 'Составь мне курс по конкурентности в Go от азов до продвинутого уровня.',
            topics: ['горутины', 'каналы', 'гонки', 'контекст'],
        },
        {
            title: 'Go с нуля: свой HTTP-сервис',
            level: 'С нуля',
            request: 'Хочу выучить Go с нуля и написать свой HTTP-сервис.',
            topics: ['синтаксис', 'net/http', 'тесты'],
        },
        {
            title: 'Быстрый код на Go',
            level: 'Средний',
            request: 'Научи меня измерять код на Go бенчмарками и ускорять его.',
            topics: ['бенчмарки', 'аллокации', 'срезы и карты'],
        },
    ],
    commands: [
        { run: ['go', 'test'], flags: ['-race', '-v', '-count='], paths: true },
        { run: ['go', 'vet'], flags: [], paths: true },
        { run: ['gofmt', '-l'], flags: [], paths: false },
    ],
    limitSeconds: 120,
    widen: [],
};

const renderKits = (readKits: ReadKits = async () => ({ kits: [tile] }), deletion?: KitDeletionServer) =>
    render(
        <Frame screen={{ kind: 'kits' }}>
            <Kits readKits={readKits} {...(deletion && { deletion })} />
        </Frame>,
    );

/**
 * A description of the environment in HTML, as a kit writes one: a document of its own, its colours
 * the interface's variables and its own, by the theme; served at an address of the page's origin, as
 * gradus serves it, so that the page reaches into it.
 */
const described = (body = '<div class="box">Среда счётов</div>') =>
    URL.createObjectURL(
        new Blob(
            [
                `<!doctype html><html lang="ru"><head><meta charset="utf-8"><style>
html, body { margin: 0; }
body { color: var(--text); }
.box { height: 240px; border: 1px solid var(--border); background: var(--own); outline: 1px solid var(--accent); }
:root { --own: rgb(1, 2, 3); --accent: rgb(7, 8, 9); }
:root[data-theme="light"] { --own: rgb(4, 5, 6); }
</style></head><body>${body}</body></html>`,
            ],
            { type: 'text/html' },
        ),
    );

const renderKit = ({
    readKit = async () => kit,
    readEnvironment = async () => ({ state: 'built' }),
    environmentAddress = () => described(),
}: {
    readKit?: ReadKit;
    readEnvironment?: ReadEnvironment;
    environmentAddress?: EnvironmentAddress;
} = {}) =>
    render(
        <Frame screen={{ kind: 'kit', id: 'go' }}>
            <KitPage
                id="go"
                readKit={readKit}
                readEnvironment={readEnvironment}
                environmentAddress={environmentAddress}
            />
        </Frame>,
    );

/** The frame of the description of the environment, once its document is loaded and dressed. */
const frameDrawn = async () => {
    const frame = (await screen.findByTitle('Описание среды набора')) as HTMLIFrameElement;
    await vi.waitFor(() => expect(frame.style.visibility).toBe(''));
    return frame;
};

describe('Kits in the browser', () => {
    it('shows what a kit is and a tile for each kit, the whole tile a link to its page', async () => {
        const other: KitTile = {
            id: 'rust-1',
            name: 'Rust',
            purpose: 'Изучать Rust.',
            categories: [
                { id: 'languages', name: 'Языки программирования' },
                { id: 'systems', name: 'Системное программирование' },
            ],
        };
        renderKits(async () => ({ kits: [tile, other] }));
        expect(screen.getByRole('heading', { level: 1, name: 'Наборы' }).checkVisibility()).toBe(true);
        const line = screen.getByText(
            'Набор — готовая среда для предмета: инструменты, IDE и настройки тьютора. Курс под вашу цель тьютор строит поверх набора.',
        );
        // One line, the column's whole width: neither cut nor wrapped.
        expect(line.getBoundingClientRect().height).toBe(Number.parseFloat(getComputedStyle(line).lineHeight));
        expect(line.scrollWidth).toBe(line.clientWidth);
        const list = await screen.findByRole('list', { name: 'Наборы' });
        const tiles = within(list).getAllByRole('link');
        expect(tiles.map((each) => each.getAttribute('href'))).toEqual(['/kits/go', '/kits/rust-1']);
        // A tile says the kit's categories and what it is for, and no name over them: its picture
        // names the kit, and its text, the kit's name, is the name of the link with the rest.
        expect(tiles.map((each) => each.textContent)).toEqual([
            `Языки программирования${tile.purpose}`,
            'Языки программированияСистемное программированиеИзучать Rust.',
        ]);
        expect(tiles.map((each) => each.querySelector('h2'))).toEqual([null, null]);
        expect(screen.getByRole('link', { name: `Go Языки программирования ${tile.purpose}` })).toBe(tiles[0]);
        expect(
            screen.getByRole('link', { name: 'Rust Языки программирования Системное программирование Изучать Rust.' }),
        ).toBe(tiles[1]);
        // Over what it is for, the kit's picture from the server, each kit its own.
        const pictures = tiles.map((each) => each.querySelector('img'));
        expect(pictures.map((each) => each?.getAttribute('src'))).toEqual([
            '/api/kits/go/picture',
            '/api/kits/rust-1/picture',
        ]);
        expect(pictures.map((each) => each?.getAttribute('alt'))).toEqual(['Go', 'Rust']);
        // The page only shows the kits: no button but those of the filter, and no link but the tiles and that
        // to the start screen, with the beginning of a request for a new kit.
        const filter = screen.getByRole('group', { name: 'Категории наборов' });
        expect(within(screen.getByRole('main')).getAllByRole('button')).toEqual(within(filter).getAllByRole('button'));
        const [create, ...others] = within(screen.getByRole('main')).getAllByRole('link');
        expect(others).toEqual(tiles);
        expect(create?.textContent).toBe('Создать набор');
        expect(requestAsked(create?.getAttribute('href')?.slice(1) ?? '')).toBe(
            'Создай новый набор и курс на нём. Хочу изучить ',
        );
        // No mark and no button of the learner's own kits with none of them.
        expect(screen.queryByText('Пользовательский')).toBeNull();
        expect(screen.queryByRole('button', { name: /Пользовательские/ })).toBeNull();
    });

    it('draws a tile as the board does: the picture in the middle of its field over what the kit is for, secondary', async () => {
        renderKits();
        const link = await screen.findByRole('link', { name: /Изучать Go/ });
        const look = getComputedStyle(link);
        expect(look.backgroundColor).toBe(surfaceColour);
        expect(look.borderRadius).toBe('16px');
        expect(look.color).toBe(textColour);
        expect(look.textDecorationLine).toBe('none');
        const art = link.querySelector('.kits-tile-art') as HTMLElement;
        expect(getComputedStyle(art).backgroundColor).toBe(hoverColour);
        expect(art.getBoundingClientRect().height).toBe(150);
        expect(getComputedStyle(art).justifyContent).toBe('center');
        expect(getComputedStyle(art).alignItems).toBe('center');
        // A picture larger than its field is made smaller to fit it, not cut.
        const picture = art.querySelector('img') as HTMLImageElement;
        expect(getComputedStyle(picture).maxWidth).toBe('100%');
        expect(getComputedStyle(picture).maxHeight).toBe('100%');
        expect(getComputedStyle(within(link).getByText(tile.purpose)).color).toBe(secondaryColour);
        expect(link.getBoundingClientRect().width).toBeGreaterThanOrEqual(300);
    });

    describe('the filter by category', () => {
        const languages = { id: 'languages', name: 'Языки программирования' };
        const mathematics = { id: 'mathematics', name: 'Математика' };
        const databases = { id: 'databases', name: 'Базы данных' };
        const kitsOfFour: KitTile[] = [
            tile,
            { id: 'lean', name: 'Lean', purpose: 'Доказательства на Lean.', categories: [languages, mathematics] },
            { id: 'math', name: 'Math', purpose: 'Задачи по математике.', categories: [mathematics] },
            { id: 'sql', name: 'SQL', purpose: 'Запросы SQL.', categories: [databases] },
        ];
        const start = window.location.href;
        afterEach(() => window.history.replaceState(null, '', start));

        const filterButtons = async () =>
            within(await screen.findByRole('group', { name: 'Категории наборов' })).getAllByRole('button');
        const shown = () =>
            within(screen.getByRole('list', { name: 'Наборы' }))
                .getAllByRole('link')
                .map((each) => each.getAttribute('href'));
        const pressed = (buttons: HTMLElement[]) =>
            buttons.filter((each) => each.getAttribute('aria-pressed') === 'true');

        it('has «Все» and a button for each category, most kits first, then by name, each with its number of kits', async () => {
            renderKits(async () => ({ kits: kitsOfFour }));
            const buttons = await filterButtons();
            expect(buttons.map((each) => each.textContent)).toEqual([
                'Все4',
                'Математика2',
                'Языки программирования2',
                'Базы данных1',
            ]);
            expect(pressed(buttons)).toEqual([buttons[0]]);
            expect(shown()).toEqual(['/kits/go', '/kits/lean', '/kits/math', '/kits/sql']);
        });

        it('shows the kits of the category pressed, a kit of two in both, and names it in the address', async () => {
            renderKits(async () => ({ kits: kitsOfFour }));
            const [all, mathematicsButton, languagesButton] = await filterButtons();
            mathematicsButton?.click();
            await vi.waitFor(() => expect(shown()).toEqual(['/kits/lean', '/kits/math']));
            expect(pressed(await filterButtons())).toEqual([mathematicsButton]);
            expect(window.location.pathname + window.location.search).toBe('/kits?category=mathematics');
            const entries = window.history.length;
            languagesButton?.click();
            await vi.waitFor(() => expect(shown()).toEqual(['/kits/go', '/kits/lean']));
            expect(window.location.search).toBe('?category=languages');
            // The address is replaced, not added to: the browser's back leaves the page of kits.
            expect(window.history.length).toBe(entries);
            all?.click();
            await vi.waitFor(() => expect(shown()).toHaveLength(4));
            expect(window.location.pathname + window.location.search).toBe('/kits');
        });

        it('opens on the category its address names, and on all of them for one no kit names', async () => {
            window.history.replaceState(null, '', '/kits?category=databases');
            renderKits(async () => ({ kits: kitsOfFour }));
            let buttons = await filterButtons();
            expect(pressed(buttons).map((each) => each.textContent)).toEqual(['Базы данных1']);
            expect(shown()).toEqual(['/kits/sql']);
            cleanup();
            window.history.replaceState(null, '', '/kits?category=cooking');
            renderKits(async () => ({ kits: kitsOfFour }));
            buttons = await filterButtons();
            expect(pressed(buttons)).toEqual([buttons[0]]);
            expect(shown()).toHaveLength(4);
        });

        it('is drawn as the board draws it: a row of rounded buttons, the one shown filled with the colour of the text', async () => {
            renderKits(async () => ({ kits: kitsOfFour }));
            const [all, other] = await filterButtons();
            const on = getComputedStyle(all as HTMLElement);
            expect(on.backgroundColor).toBe(textColour);
            expect(on.color).toBe('rgb(15, 17, 20)');
            expect(on.borderRadius).toBe('18px');
            expect((all as HTMLElement).getBoundingClientRect().height).toBe(36);
            const off = getComputedStyle(other as HTMLElement);
            expect(off.backgroundColor).toBe('rgba(0, 0, 0, 0)');
            expect(off.color).toBe(textColour);
            expect(
                getComputedStyle((other as HTMLElement).querySelector('.kits-filter-count') as HTMLElement).color,
            ).toBe(secondaryColour);
            // A category on a tile is a mark of one colour, whatever the category.
            const marks = [...document.querySelectorAll<HTMLElement>('.kits-tile-category')];
            expect(marks.map((each) => each.textContent)).toEqual([
                'Языки программирования',
                'Языки программирования',
                'Математика',
                'Математика',
                'Базы данных',
            ]);
            expect(new Set(marks.map((each) => getComputedStyle(each).color))).toEqual(new Set([secondaryColour]));
            expect(new Set(marks.map((each) => getComputedStyle(each).borderColor))).toEqual(
                new Set(['rgb(74, 82, 94)']),
            );
        });
    });

    it('says so when the kits cannot be read', async () => {
        renderKits(async () => Promise.reject(new Error('down')));
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось загрузить наборы. Обновите страницу.');
        expect(screen.queryByRole('list', { name: 'Наборы' })).toBeNull();
    });

    describe('with kits of the learner’s own', () => {
        const languages = { id: 'languages', name: 'Языки программирования' };
        const ready: KitTile = {
            id: 'own-elixir',
            name: 'Elixir',
            purpose: 'Изучать Elixir.',
            categories: [languages],
            standing: 'ready',
            hash: 'e1',
        };
        // The words of a kit are text, whatever they look like; a key of a category may be that of the address.
        const waits: KitTile = {
            id: 'own-haskell',
            name: '<b>Haskell</b>',
            purpose: '<img src=x onerror=alert(1)> **Haskell**',
            categories: [{ id: 'own', name: '<i>Функции</i>' }],
            standing: 'unconfirmed',
            hash: 'h1',
        };
        const folder = 'Мой набор?#%2F';
        const unread: KitTile = {
            id: `own-${folder}`,
            name: folder,
            purpose: '',
            categories: [],
            standing: 'unreadable',
        };
        const list = { kits: [ready, tile, waits, unread] };
        const start = window.location.href;
        afterEach(() => window.history.replaceState(null, '', start));

        const tiles = async () => within(await screen.findByRole('list', { name: 'Наборы' })).getAllByRole('link');
        const choice = (name: RegExp) => screen.findByRole('button', { name });
        const returns = () => act(async () => void window.dispatchEvent(new Event('focus')));

        it('says on the tile that the example of a kit did not pass, and only once nothing else is asked for', async () => {
            const list = {
                kits: [
                    { ...ready, id: 'own-a', example: 'passed' as const },
                    { ...ready, id: 'own-b', example: 'failed' as const },
                    { ...ready, id: 'own-c', example: 'timeout' as const },
                    { ...ready, id: 'own-d', example: 'no-start' as const },
                    { ...ready, id: 'own-e' },
                    { ...waits, id: 'own-f', example: 'failed' as const },
                    { ...unread, id: 'own-g', example: 'failed' as const },
                ],
            };
            const said = async (name: string) => {
                render(
                    <Frame screen={{ kind: 'kits' }}>
                        <Kits readKits={async () => list} />
                    </Frame>,
                );
                const tiles = within(await screen.findByRole('list', { name })).getAllByRole('link');
                return tiles.map((tile) => tile.querySelector('.kits-tile-standing')?.textContent);
            };
            expect(await said('Наборы')).toEqual([
                undefined,
                'Пример не прошёл',
                'Пример не прошёл',
                'Контейнер не запустился',
                undefined,
                'Ждёт подтверждения',
                'Не читается',
            ]);
            // In red, as a kit that cannot be read is.
            const colour = (words: string) => getComputedStyle(screen.getAllByText(words)[0] as HTMLElement).color;
            expect(colour('Пример не прошёл')).toBe(colour('Не читается'));
            cleanup();
            inEnglish();
            expect((await said('Kits')).slice(1, 4)).toEqual([
                'Its example failed',
                'Its example failed',
                'Its container did not start',
            ]);
        });

        it('marks them among the others, and says of each what the learner has to know', async () => {
            renderKits(async () => list);
            const [first, second, third, fourth] = await tiles();
            expect(first).toHaveAccessibleName('Elixir Пользовательский Языки программирования Изучать Elixir.');
            expect(second?.textContent).toBe(`Языки программирования${tile.purpose}`);
            expect(third?.textContent).toBe(
                'Пользовательский<i>Функции</i><img src=x onerror=alert(1)> **Haskell**Ждёт подтверждения',
            );
            expect(third?.querySelectorAll('img, b, i')).toHaveLength(1);
            expect(third?.querySelector('img')?.alt).toBe('<b>Haskell</b>');
            expect(third?.querySelector('img')?.getAttribute('src')).toBe('/api/kits/own-haskell/picture?files=h1');
            // One that cannot be read has its folder in the place of a picture, and an address of one segment.
            expect(fourth?.textContent).toBe(
                `kits/${folder}Пользовательскийgradus не может прочитать этот набор. Причина — на его странице.Не читается`,
            );
            expect(fourth?.querySelector('img')).toBeNull();
            const address = new URL((fourth as HTMLAnchorElement).href);
            expect([screenOf(address.pathname), address.search, address.hash]).toEqual([
                { kind: 'kit', id: `own-${folder}` },
                '',
                '',
            ]);
            // The mark is on the page's ground, not outlined as a category is; the two states differ in colour.
            const mark = within(first as HTMLElement).getByText('Пользовательский');
            expect(getComputedStyle(mark).backgroundColor).toBe('rgb(15, 17, 20)');
            expect(getComputedStyle(mark).borderStyle).toBe('none');
            expect(getComputedStyle(screen.getByText('Ждёт подтверждения')).color).toBe(accentColour);
            expect(getComputedStyle(screen.getByText('Не читается')).color).toBe('rgb(255, 155, 143)');
        });

        it('has a button for them right after «Все», which its address names apart from a category of any key', async () => {
            renderKits(async () => list);
            const own = await choice(/^Пользовательские/);
            const filter = within(screen.getByRole('group', { name: 'Категории наборов' }));
            expect(filter.getAllByRole('button').map((each) => each.textContent)).toEqual([
                'Все4',
                'Пользовательские3',
                'Языки программирования2',
                '<i>Функции</i>1',
            ]);
            act(() => own.click());
            expect((await tiles()).map((each) => each.getAttribute('href'))).toEqual(
                [ready, waits, unread].map(({ id }) => `/kits/${encodeURIComponent(id)}`),
            );
            expect(window.location.search).toBe('?own');
            act(() => filter.getByRole('button', { name: /Функции/ }).click());
            expect(await tiles()).toHaveLength(1);
            expect(window.location.search).toBe('?category=own');
            expect(own.getAttribute('aria-pressed')).toBe('false');
            cleanup();
            window.history.replaceState(null, '', '/kits?own');
            renderKits(async () => list);
            expect((await choice(/^Пользовательские/)).getAttribute('aria-pressed')).toBe('true');
            expect(await tiles()).toHaveLength(3);
            cleanup();
            // With none of them left the address shows all the kits.
            renderKits();
            expect((await choice(/^Все/)).getAttribute('aria-pressed')).toBe('true');
            expect(await tiles()).toHaveLength(1);
        });

        it('asks anew when the learner comes back, with the focus and the page where they were', async () => {
            await page.viewport(700, 500);
            const many = Array.from({ length: 6 }, (_, n) => ({ ...tile, id: `go-${n}` }));
            const readKits = vi.fn<ReadKits>(async () => ({ kits: [...many, waits] }));
            renderKits(readKits);
            const link = (await tiles()).at(-1) as HTMLElement;
            link.focus();
            const at = document.scrollingElement?.scrollTop;
            expect(at).toBeGreaterThan(0);
            readKits.mockImplementation(async () => ({
                kits: [...many, { ...waits, standing: 'ready', hash: 'h2' }, unread],
            }));
            await returns();
            await vi.waitFor(() => expect(screen.queryByText('Ждёт подтверждения')).toBeNull());
            expect(readKits).toHaveBeenCalledTimes(2);
            expect((await tiles()).at(-2)).toBe(link);
            expect(document.activeElement).toBe(link);
            expect(document.scrollingElement?.scrollTop).toBe(at);
            expect(link.querySelector('img')?.getAttribute('src')).toBe('/api/kits/own-haskell/picture?files=h2');
            expect(screen.getByText('Не читается')).toBeVisible();
        });

        describe('the menu that deletes one', () => {
            const goes = { courses: [], docker: true, building: false, kept: false };
            const serverOf = (over: Partial<KitDeletionServer> = {}) => ({
                read: vi.fn<KitDeletionServer['read']>(async () => goes),
                remove: vi.fn<KitDeletionServer['remove']>(async () => null),
                ...over,
            });
            const menus = () => screen.getAllByRole('button', { name: /^Действия с набором/ });
            /** Opens the menu numbered so, asks to delete the kit, and waits for what goes with it. */
            const ask = async (n: number) => {
                await userEvent.click(menus()[n] as HTMLElement);
                await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
                await act(async () => {});
                return screen.getByRole('dialog');
            };
            const confirm = async (dialog: HTMLElement) =>
                act(async () => within(dialog).getByRole('button', { name: 'Удалить' }).click());

            it('is beside the tile of each of them, and of no kit of gradus', async () => {
                renderKits(async () => list, serverOf());
                const links = await tiles();
                expect(menus().map((each) => each.getAttribute('aria-label'))).toEqual(
                    [ready, waits, unread].map(({ name }) => `Действия с набором «${name}»`),
                );
                for (const [n, at] of [0, 2, 3].entries()) {
                    const link = links[at] as HTMLElement;
                    expect(link.contains(menus()[n] as HTMLElement)).toBe(false);
                    expect(link.parentElement).toBe(menus()[n]?.closest('li'));
                }
                expect(links[1]?.parentElement?.querySelector('button')).toBeNull();
            });

            it('stands under the picture, which may be as wide as the tile, and over no word of it', async () => {
                const long = 'Функциональное программирование и типы';
                const wide = { ...ready, categories: [languages, { id: 'functional', name: long }] };
                renderKits(async () => ({ kits: [wide, waits, { ...unread, name: 'x' }] }), serverOf());
                const links = await tiles();
                for (const [n, link] of links.entries()) {
                    const art = link.querySelector('.kits-tile-art')?.getBoundingClientRect() as DOMRect;
                    const box = menus()[n]?.getBoundingClientRect() as DOMRect;
                    expect([box.top - art.bottom, art.right - box.right]).toEqual([5, 8]);
                    // Each line of the words begins under the button, or ends before it.
                    const texts = document.createTreeWalker(
                        link.querySelector('.kits-tile-text') as HTMLElement,
                        NodeFilter.SHOW_TEXT,
                    );
                    const words = document.createRange();
                    while (texts.nextNode()) {
                        words.selectNodeContents(texts.currentNode);
                        for (const line of words.getClientRects()) {
                            expect(line.top >= box.bottom || line.right <= box.left).toBe(true);
                        }
                    }
                }
            });

            it('follows its tile by the keyboard, and Enter opens the tile or the menu, not both', async () => {
                renderKits(async () => list, serverOf());
                const link = (await tiles())[0] as HTMLElement;
                const followed = vi.fn((event: Event) => event.preventDefault());
                link.addEventListener('click', followed);
                link.focus();
                await userEvent.keyboard('{Enter}');
                expect(followed).toHaveBeenCalledOnce();
                await userEvent.keyboard('{Tab}');
                expect(document.activeElement).toBe(menus()[0]);
                await userEvent.keyboard('{Enter}');
                const item = screen.getByRole('menuitem', { name: 'Удалить' });
                expect(document.activeElement).toBe(item);
                // Over the tiles near it, none of which cuts it.
                const box = item.getBoundingClientRect();
                expect(item.contains(document.elementFromPoint(box.left + 4, box.bottom - 4))).toBe(true);
                await userEvent.keyboard('{Escape}');
                expect(screen.queryByRole('menu')).toBeNull();
                expect(document.activeElement).toBe(menus()[0]);
                await userEvent.keyboard('{Tab}');
                expect(document.activeElement).toBe((await tiles())[1]);
                expect(followed).toHaveBeenCalledOnce();
            });

            it('keeps the kit the learner did not delete, the focus on its button, and asks what the kits are', async () => {
                const readKits = vi.fn<ReadKits>(async () => list);
                const server = serverOf();
                renderKits(readKits, server);
                await tiles();
                await ask(1);
                expect(server.read).toHaveBeenCalledExactlyOnceWith('own-haskell');
                await userEvent.keyboard('{Escape}');
                await vi.waitFor(() => expect(document.activeElement).toBe(menus()[1]));
                expect(screen.queryByRole('dialog')).toBeNull();
                expect(server.remove).not.toHaveBeenCalled();
                await vi.waitFor(() => expect(readKits).toHaveBeenCalledTimes(2));
                expect(await tiles()).toHaveLength(4);
            });

            it('drops the tile of the kit deleted at once, the focus going to the one in its place', async () => {
                const readKits = vi.fn<ReadKits>(async () => list);
                const server = serverOf();
                renderKits(readKits, server);
                await tiles();
                // The answer to what the kits are now is on its way still.
                readKits.mockImplementation(() => new Promise(() => {}));
                await confirm(await ask(0));
                expect(server.remove).toHaveBeenCalledExactlyOnceWith('own-elixir');
                expect(screen.queryByRole('dialog')).toBeNull();
                expect(await tiles()).toHaveLength(3);
                expect(readKits).toHaveBeenCalledTimes(2);
                expect(document.activeElement).toBe((await tiles())[0]);
                // The last one: the focus goes to the last that is left. A kit not read is named by its folder.
                const dialog = await ask(1);
                expect(dialog.textContent).toContain(`Набор «${folder}» будет стёрт целиком: папка kits/${folder} со`);
                await confirm(dialog);
                expect(server.remove).toHaveBeenLastCalledWith(unread.id);
                expect(document.activeElement).toBe((await tiles())[1]);
            });

            it('says what is left in Docker though the kit has left the page by then', async () => {
                const readKits = vi.fn<ReadKits>(async () => list);
                renderKits(
                    readKits,
                    serverOf({ remove: async () => ({ images: ['gradus-course:x'], silent: false }) }),
                );
                await tiles();
                const dialog = await ask(0);
                readKits.mockImplementation(async () => ({ kits: [tile, waits, unread] }));
                await returns();
                await vi.waitFor(async () => expect(await tiles()).toHaveLength(3));
                await confirm(dialog);
                expect(screen.getByRole('dialog', { name: 'Набор удалён' }).textContent).toContain('gradus-course:x');
                await act(async () => within(dialog).getAllByRole('button', { name: 'Закрыть' })[1]?.click());
                const [first] = await tiles();
                await vi.waitFor(() => expect(document.activeElement).toBe(first));
                expect(screen.queryByRole('dialog')).toBeNull();
            });

            it('shows all the kits once the last one the filter showed is deleted', async () => {
                window.history.replaceState(null, '', '/kits?own');
                const readKits = vi.fn<ReadKits>(async () => ({ kits: [ready, tile] }));
                renderKits(readKits, serverOf());
                expect(await tiles()).toHaveLength(1);
                readKits.mockImplementation(async () => ({ kits: [tile] }));
                await confirm(await ask(0));
                expect((await choice(/^Все/)).getAttribute('aria-pressed')).toBe('true');
                expect(screen.queryByRole('button', { name: /^Пользовательские/ })).toBeNull();
                expect((await tiles()).map((each) => each.getAttribute('href'))).toEqual(['/kits/go']);
                expect(document.activeElement).toBe((await tiles())[0]);
            });
        });

        it('keeps the tiles when it could not ask anew, and takes the answers in their order', async () => {
            const readKits = vi.fn<ReadKits>(async () => list);
            renderKits(readKits);
            await tiles();
            readKits.mockRejectedValueOnce(new Error('down'));
            await returns();
            await vi.waitFor(() => expect(readKits).toHaveBeenCalledTimes(2));
            expect(await tiles()).toHaveLength(4);
            expect(screen.queryByRole('alert')).toBeNull();
            let late: (list: KitList) => void = () => {};
            readKits.mockImplementationOnce(() => new Promise((resolve) => (late = resolve)));
            await returns();
            await vi.waitFor(() => expect(readKits).toHaveBeenCalledTimes(3));
            readKits.mockImplementation(async () => ({ kits: [tile, ready] }));
            await returns();
            await vi.waitFor(async () => expect(await tiles()).toHaveLength(2));
            await act(async () => late(list));
            expect(await tiles()).toHaveLength(2);
        });

        it('shows the kits once they can be read, after they could not', async () => {
            const readKits = vi.fn<ReadKits>(async () => list);
            readKits.mockRejectedValueOnce(new Error('down'));
            renderKits(readKits);
            await screen.findByRole('alert');
            await returns();
            expect(await tiles()).toHaveLength(4);
            expect(screen.queryByRole('alert')).toBeNull();
        });

        it('says over the filter that the confirmations, or the folder of the kits, could not be read, and why', async () => {
            renderKits(async () => ({ kits: [tile, waits], marksFault: 'unknown field "x"' }));
            const said = await screen.findByText(/ни один ваш набор не подтверждён/);
            expect(said.textContent).toContain('kits.json');
            expect(said.textContent).toContain('Причина: unknown field "x"');
            const filter = screen.getByRole('group', { name: 'Категории наборов' });
            expect(said.compareDocumentPosition(filter)).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
            cleanup();
            renderKits(async () => ({ kits: [tile], fault: 'permission denied' }));
            const folderSaid = await screen.findByText(/не смог прочитать папку/);
            expect(folderSaid.textContent).toContain('Причина: permission denied');
            expect(await tiles()).toHaveLength(1);
        });

        it('fits a narrow page, with names of any length', async () => {
            await page.viewport(360, 800);
            const long = 'я'.repeat(200);
            renderKits(async () => ({
                kits: [
                    { ...waits, purpose: long, categories: [{ id: 'long', name: long }] },
                    { ...unread, id: `own-${long}` },
                ],
            }));
            const all = await tiles();
            expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(360);
            for (const each of all) {
                expect(each.scrollWidth).toBeLessThanOrEqual(each.clientWidth);
            }
            const art = all[1]?.querySelector('.kits-tile-art') as HTMLElement;
            expect(art.scrollHeight).toBeLessThanOrEqual(art.clientHeight);
        });

        it('is in English, in the light theme too', async () => {
            inEnglish();
            markTheme('light');
            const words = { purpose: 'Learn it.', categories: [{ id: 'languages', name: 'Programming languages' }] };
            const english = [
                { ...tile, ...words },
                { ...waits, ...words, name: 'Haskell' },
                { ...unread, id: 'own-x', name: 'x' },
            ];
            renderKits(async () => ({ kits: english, fault: 'a link', marksFault: 'no JSON' }));
            const list = await screen.findByRole('list', { name: 'Kits' });
            expect(
                within(list)
                    .getAllByRole('link')
                    .map((each) => each.textContent),
            ).toEqual([
                'Programming languagesLearn it.',
                'CustomProgramming languagesLearn it.Waits to be confirmed',
                'kits/xCustomgradus cannot read this kit. Its page says why.Cannot be read',
            ]);
            expect(screen.getByRole('button', { name: 'Custom 2' })).toBeVisible();
            const create = screen.getByRole('link', { name: 'Create a kit' });
            expect(requestAsked(create.getAttribute('href')?.slice(1) ?? '')).toBe(
                'Create a new kit and a course on it. I want to learn ',
            );
            expect(getComputedStyle(screen.getByText('Waits to be confirmed')).color).toBe('rgb(165, 98, 12)');
            expect(getComputedStyle(screen.getByText('Cannot be read')).color).toBe('rgb(200, 56, 42)');
            noRussianWords();
        });
    });

    it('lights «Наборы» on the rail as the current page', () => {
        renderKits();
        const item = screen.getByRole('link', { name: 'Наборы' });
        expect(item.getAttribute('aria-current')).toBe('page');
        expect(getComputedStyle(item).backgroundColor).toBe(hoverColour);
    });
});

describe('KitPage in the browser', () => {
    it('shows the way back, the kit’s name, what it is for and its description', async () => {
        renderKit();
        const heading = await screen.findByRole('heading', { level: 1, name: 'Go' });
        expect(heading.checkVisibility()).toBe(true);
        const back = within(screen.getByRole('main')).getByRole('link', { name: 'Наборы' });
        expect(back.getAttribute('href')).toBe('/kits');
        expect(getComputedStyle(back).color).toBe(secondaryColour);
        expect(back.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
        expect(getComputedStyle(screen.getByText(tile.purpose)).color).toBe(secondaryColour);
        const description = screen.getByText(kit.description);
        expect(description.tagName).toBe('P');
        // The description runs the width of the column, as the cards under it do; and so do their lines.
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        expect(description.getBoundingClientRect().width).toBe(environment.getBoundingClientRect().width);
        for (const card of screen.getAllByRole('region')) {
            const line = card.querySelector('p') as HTMLElement;
            const padding = Number.parseFloat(getComputedStyle(card).paddingLeft) * 2 + 2;
            expect(line.getBoundingClientRect().width).toBe(card.getBoundingClientRect().width - padding);
        }
    });

    describe('the examples of courses', () => {
        const examples = () => screen.getByRole('region', { name: 'Курсы с этим набором' });
        const cards = () =>
            within(within(examples()).getByRole('list', { name: 'Примеры курсов' }))
                .getAllByRole('listitem')
                .filter((item) => item.parentElement?.classList.contains('kit-examples'));

        it('stand after the description and before the environment, under their heading and line', async () => {
            renderKit();
            await screen.findByRole('heading', { level: 1, name: 'Go' });
            const regions = screen.getAllByRole('region').map((region) => region.getAttribute('aria-label'));
            expect(regions).toEqual(['Курсы с этим набором', 'Среда набора', 'Что запускает тьютор']);
            expect(within(examples()).getByRole('heading', { level: 2, name: 'Курсы с этим набором' })).toBeTruthy();
            expect(
                within(examples()).getByText('Примеры запросов. Тьютор уточнит цель в чате и составит маршрут под вас.')
                    .tagName,
            ).toBe('P');
            expect(screen.getByText(kit.description).getBoundingClientRect().bottom).toBeLessThanOrEqual(
                examples().getBoundingClientRect().top,
            );
        });

        it('give each example a card: its level, its title, its request in quotes, its topics and «Начать курс»', async () => {
            renderKit();
            await screen.findByRole('heading', { level: 1, name: 'Go' });
            expect(cards()).toHaveLength(3);
            for (const [i, card] of cards().entries()) {
                const example = kit.examples[i];
                if (!example) {
                    throw new Error(`no example ${i}`);
                }
                expect(within(card).getByText(example.level).className).toBe('kit-example-level');
                const title = within(card).getByRole('heading', { level: 3, name: example.title });
                expect(within(card).getByText(`«${example.request}»`).tagName).toBe('P');
                const topics = within(card).getByRole('list', { name: 'Темы' });
                expect(
                    within(topics)
                        .getAllByRole('listitem')
                        .map((topic) => topic.textContent),
                ).toEqual(example.topics);
                const start = within(card).getByRole('link', { name: 'Начать курс' });
                // The link is heard with the title of its course.
                expect(start.getAttribute('aria-describedby')).toBe(title.id);
                expect(document.getElementById(title.id)).toBe(title);
            }
        });

        it('open the start screen with the request in its field, and create no course', async () => {
            const fetch = vi.fn();
            vi.stubGlobal('fetch', fetch);
            try {
                renderKit();
                await screen.findByRole('heading', { level: 1, name: 'Go' });
                for (const [i, card] of cards().entries()) {
                    const href = within(card).getByRole('link', { name: 'Начать курс' }).getAttribute('href') ?? '';
                    const address = new URL(href, window.location.origin);
                    expect(address.pathname).toBe('/');
                    expect(requestAsked(address.search)).toBe(kit.examples[i]?.request);
                }
                expect(within(examples()).queryAllByRole('button')).toHaveLength(0);
                expect(fetch).not.toHaveBeenCalled();
            } finally {
                vi.unstubAllGlobals();
            }
        });

        it('are drawn as the board draws them: three in a row on a wide page, one on a narrow one', async () => {
            renderKit();
            await screen.findByRole('heading', { level: 1, name: 'Go' });
            const tops = cards().map((card) => card.getBoundingClientRect().top);
            expect(new Set(tops).size).toBe(1);
            const [first] = cards();
            if (!first) {
                throw new Error('no card');
            }
            expect(getComputedStyle(first).backgroundColor).toBe('rgb(15, 17, 20)');
            expect(getComputedStyle(first).borderTopColor).toBe('rgb(47, 53, 62)');
            const level = first.querySelector('.kit-example-level') as HTMLElement;
            expect([
                getComputedStyle(level).color,
                getComputedStyle(level).backgroundColor,
                getComputedStyle(level).textTransform,
            ]).toEqual(['rgb(141, 184, 255)', 'rgb(23, 32, 46)', 'uppercase']);
            expect(getComputedStyle(within(first).getByText(`«${kit.examples[0]?.request}»`)).color).toBe(
                secondaryColour,
            );
            const start = within(first).getByRole('link', { name: 'Начать курс' });
            expect(getComputedStyle(start).backgroundColor).toBe(accentColour);
            expect(start.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
            // The actions of a row stand on one line, whatever the length of their requests.
            const starts = cards().map(
                (card) => within(card).getByRole('link', { name: 'Начать курс' }).getBoundingClientRect().top,
            );
            expect(new Set(starts).size).toBe(1);
            await page.viewport(400, 1240);
            const lefts = cards().map((card) => card.getBoundingClientRect().left);
            expect(new Set(lefts).size).toBe(1);
            expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(400);
        });

        it('are not there for a kit with none', async () => {
            renderKit({ readKit: async () => ({ ...kit, examples: [] }) });
            await screen.findByRole('heading', { level: 1, name: 'Go' });
            expect(screen.queryByRole('region', { name: 'Курсы с этим набором' })).toBeNull();
        });
    });

    it('shows the state of the image to the right of the heading of the environment, the sentence on the image under them', async () => {
        renderKit();
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        const heading = within(environment).getByRole('heading', { level: 2, name: 'Среда' });
        const chip = (await within(environment).findByText('Образ собран на этой машине')).parentElement as HTMLElement;
        expect(chip.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
        expect(getComputedStyle(chip).backgroundColor).toBe(hoverColour);
        const named = heading.getBoundingClientRect();
        const stated = chip.getBoundingClientRect();
        expect(stated.left).toBeGreaterThan(named.right);
        expect(Math.abs((stated.top + stated.bottom) / 2 - (named.top + named.bottom) / 2)).toBeLessThan(1);
        const line = within(environment).getByText(
            'Образ контейнера курса gradus собирает на этой машине — один раз для всех курсов набора, на странице урока, по вашему действию.',
        );
        expect(line.getBoundingClientRect().top).toBeGreaterThanOrEqual(stated.bottom);
        // No action builds the image from here: it is built from a lesson's page alone.
        expect(within(screen.getByRole('main')).queryAllByRole('button')).toHaveLength(0);
    });

    it('says what a wider boundary opens in gradus’s words, under the sentence on the image, and nothing for a kit of none', async () => {
        renderKit({ readKit: async () => ({ ...kit, widen: ['namespaces', 'tun', 'aslr', 'perf'] }) });
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        const line = within(environment).getByText(/^Образ контейнера курса gradus собирает/);
        const namespaces = within(environment).getByText(
            'Внутри контейнера можно создавать свои сети: интерфейсы, мосты, задержки и потери, захват трафика, правила фильтра. Сети наружу у контейнера по-прежнему нет.',
        );
        const tun = within(environment).getByText('Внутри своих сетей можно создавать устройства TUN и TAP.');
        const aslr = within(environment).getByText(
            'Программа внутри контейнера может отключить у себя случайное размещение адресов в памяти, ASLR, — так работают ThreadSanitizer, MemorySanitizer и отладчик gdb.',
        );
        const perf = within(environment).getByText(
            'Программа внутри контейнера может считать аппаратные события процессов контейнера — такты, инструкции, промахи кэша, — как это делает perf. Счётчики всей машины и программ вне контейнера ей по-прежнему недоступны.',
        );
        expect(namespaces.getBoundingClientRect().top).toBeGreaterThanOrEqual(line.getBoundingClientRect().bottom);
        expect(tun.getBoundingClientRect().top).toBeGreaterThanOrEqual(namespaces.getBoundingClientRect().bottom);
        expect(aslr.getBoundingClientRect().top).toBeGreaterThanOrEqual(tun.getBoundingClientRect().bottom);
        expect(perf.getBoundingClientRect().top).toBeGreaterThanOrEqual(aslr.getBoundingClientRect().bottom);
        cleanup();
        renderKit();
        const plain = await screen.findByRole('region', { name: 'Среда набора' });
        await within(plain).findByText(/^Образ контейнера курса gradus собирает/);
        expect(within(plain).queryByText(/Внутри/)).toBeNull();
        expect(within(plain).queryByText(/ASLR/)).toBeNull();
        expect(within(plain).queryByText(/аппаратные события/)).toBeNull();
    });

    it('frames a description in HTML under the sentence, as wide as the card, as tall as its document, with no edge', async () => {
        renderKit();
        const frame = await frameDrawn();
        const environment = screen.getByRole('region', { name: 'Среда набора' });
        expect(environment.contains(frame)).toBe(true);
        expect(frame.getAttribute('sandbox')).toBe('allow-same-origin');
        expect(frame.getAttribute('referrerpolicy')).toBe('no-referrer');
        expect(frame.getAttribute('src')).toMatch(/^blob:/);
        const line = environment.querySelector('p') as HTMLElement;
        expect(frame.getBoundingClientRect().top).toBeGreaterThan(line.getBoundingClientRect().bottom);
        expect(frame.getBoundingClientRect().width).toBe(line.getBoundingClientRect().width);
        // The box of the document, 240 pixels and its edges.
        expect(frame.getBoundingClientRect().height).toBe(242);
        expect(getComputedStyle(frame).borderTopWidth).toBe('0px');
        // The document grows, and the frame with it.
        const box = frame.contentDocument?.querySelector('.box') as HTMLElement;
        box.style.height = '400px';
        await vi.waitFor(() => expect(frame.getBoundingClientRect().height).toBe(402));
    });

    it('dresses the document in the theme of the interface and its colours, again when the theme changes', async () => {
        renderKit();
        const frame = await frameDrawn();
        const document = frame.contentDocument as Document;
        const box = document.querySelector('.box') as HTMLElement;
        expect(document.documentElement.dataset.theme).toBe('dark');
        expect(getComputedStyle(document.body).color).toBe(textColour);
        expect(getComputedStyle(box).borderTopColor).toBe('rgb(47, 53, 62)');
        expect(getComputedStyle(box).backgroundColor).toBe('rgb(1, 2, 3)');
        // A variable the kit names as the interface does is the kit's.
        expect(getComputedStyle(box).outlineColor).toBe('rgb(7, 8, 9)');
        // Every colour of the interface is given, with the scheme of its colours: the frame is clear.
        const given = document.getElementById('gradus-theme')?.textContent ?? '';
        for (const name of ['--page', '--surface', '--text-secondary', '--accent-text', '--outline', '--field']) {
            expect(given).toContain(`${name}: `);
        }
        expect(getComputedStyle(document.documentElement).colorScheme).toBe('normal');
        markTheme('light');
        await vi.waitFor(() => expect(document.documentElement.dataset.theme).toBe('light'));
        expect(getComputedStyle(document.body).color).toBe('rgb(28, 32, 36)');
        expect(getComputedStyle(box).backgroundColor).toBe('rgb(4, 5, 6)');
        expect(getComputedStyle(document.documentElement).colorScheme).toBe('light');
        expect(document.querySelectorAll('#gradus-theme')).toHaveLength(1);
    });

    it('shows nothing, and takes no room, when the frame holds no document of the page’s origin', async () => {
        // A document of data: is of an origin of its own, as a page of the browser's is.
        renderKit({ environmentAddress: () => 'data:text/html,<p>not the kit</p>' });
        const frame = (await screen.findByTitle('Описание среды набора')) as HTMLIFrameElement;
        await vi.waitFor(() => expect(frame.style.visibility).toBe(''));
        expect(frame.getBoundingClientRect().height).toBe(0);
    });

    it('draws a description in Markdown as the chat draws the tutor’s words, and none for a kit with none', async () => {
        renderKit({
            readKit: async () => ({ ...kit, environment: { form: 'markdown', text: 'Счёты: **десять рядов**.' } }),
        });
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        const strong = await within(environment).findByText('десять рядов');
        expect(strong.tagName).toBe('STRONG');
        expect(strong.closest('.md')).not.toBeNull();
        expect(within(environment).queryByTitle('Описание среды набора')).toBeNull();
        cleanup();
        renderKit({ readKit: async () => ({ ...kit, environment: null }) });
        const none = await screen.findByRole('region', { name: 'Среда набора' });
        expect(none.querySelector('iframe, .md')).toBeNull();
        expect(within(none).getByRole('heading', { level: 2, name: 'Среда' })).toBeTruthy();
    });

    it('reads the state of the image of the kit of the page', async () => {
        const readEnvironment = vi.fn<ReadEnvironment>(async () => ({ state: 'built' }));
        renderKit({ readEnvironment });
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        await within(environment).findByText('Образ собран на этой машине');
        expect(readEnvironment).toHaveBeenCalledExactlyOnceWith('go');
    });

    it('says the image is not built in any other state than built, with no check', async () => {
        for (const state of ['not-built', 'building', 'failed', 'no-docker', 'no-access', 'unsupported']) {
            renderKit({ readEnvironment: async (): Promise<IDEState> => ({ state }) });
            const environment = await screen.findByRole('region', { name: 'Среда набора' });
            const chip = await within(environment).findByText('Образ ещё не собран');
            expect(chip.parentElement?.querySelector('svg'), state).toBeNull();
            expect(within(environment).queryByText('Образ собран на этой машине')).toBeNull();
            expect(within(screen.getByRole('main')).queryAllByRole('button')).toHaveLength(0);
            cleanup();
        }
    });

    it('shows no state of the image while it is read, nor when it cannot be read', async () => {
        renderKit({ readEnvironment: () => new Promise(() => {}) });
        let environment = await screen.findByRole('region', { name: 'Среда набора' });
        expect(within(environment).queryByText(/^Образ (собран|ещё не собран)/)).toBeNull();
        cleanup();
        renderKit({ readEnvironment: async () => Promise.reject(new Error('down')) });
        environment = await screen.findByRole('region', { name: 'Среда набора' });
        await new Promise((resolve) => setTimeout(resolve, 0));
        expect(within(environment).queryByText(/^Образ (собран|ещё не собран)/)).toBeNull();
        expect(screen.getByRole('heading', { level: 1, name: 'Go' })).toBeTruthy();
    });

    it('shows what the tutor may run as a synopsis: each command with its flags in brackets and its paths, and its limit', async () => {
        renderKit();
        const run = await screen.findByRole('region', { name: 'Что запускает тьютор' });
        expect(within(run).getByRole('heading', { level: 2, name: 'Что запускает тьютор' })).toBeTruthy();
        expect(within(run).queryByRole('table')).toBeNull();
        const lines = [...run.querySelectorAll('.kit-terminal-line')].map((line) =>
            [...line.children].map((part) => part.textContent),
        );
        expect(lines).toEqual([
            ['$', 'go test', '[-race] [-v] [-count=…] [пути…]'],
            ['$', 'go vet', '[пути…]'],
            ['$', 'gofmt -l', ''],
        ]);
        expect(run.querySelector('.kit-terminal-comment')?.textContent).toBe(
            '# каждая — в контейнере курса, без сети, не больше 2 минут',
        );
        // The flags in the accent; a value and the paths secondary.
        const args = run.querySelector('.kit-terminal-args') as HTMLElement;
        expect(getComputedStyle(args).color).toBe(accentColour);
        expect(getComputedStyle(within(args).getByText('…')).color).toBe(secondaryColour);
        expect(getComputedStyle(within(args).getByText('[пути…]')).color).toBe(secondaryColour);
        expect(run.textContent).toContain('[ ] — можно не писать');
        expect(run.textContent).toContain('=… — со значением: -count=1');
        expect(run.textContent).toContain('пути — папки, файлы и пакеты внутри папки, где запущена команда');
        // A narrow screen scrolls the block, not the page.
        await page.viewport(400, 1240);
        const terminal = run.querySelector('.kit-terminal') as HTMLElement;
        expect(terminal.scrollWidth).toBeGreaterThan(terminal.clientWidth);
        expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(400);
    });

    it('says in the synopsis which command only reads', async () => {
        const commands = [
            { run: ['excalidraw-outline'], flags: [], paths: true, reads: true },
            { run: ['check'], flags: [], paths: false },
        ];
        renderKit({ readKit: async () => ({ ...kit, commands }) });
        const run = await screen.findByRole('region', { name: 'Что запускает тьютор' });
        expect([...run.querySelectorAll('.kit-terminal-args')].map((args) => args.textContent)).toEqual([
            '[пути…] # только читает',
            '',
        ]);
        expect(getComputedStyle(within(run).getByText('# только читает')).color).toBe(secondaryColour);
    });

    it('has no card of what the tutor may run for a kit of no command', async () => {
        renderKit({ readKit: async () => ({ ...kit, commands: [], limitSeconds: 0 }) });
        await screen.findByRole('heading', { level: 1, name: kit.name });
        expect(screen.getByRole('region', { name: 'Среда набора' })).toBeTruthy();
        expect(screen.queryByRole('region', { name: 'Что запускает тьютор' })).toBeNull();
    });

    it('says the limit in minutes when it is whole minutes, else in seconds, in the form that follows the count', () => {
        expect(limitWords(120)).toBe('не больше 2 минут');
        expect(limitWords(60)).toBe('не больше 1 минуты');
        expect(limitWords(21 * 60)).toBe('не больше 21 минуты');
        expect(limitWords(11 * 60)).toBe('не больше 11 минут');
        expect(limitWords(90)).toBe('не больше 90 секунд');
        expect(limitWords(1)).toBe('не больше 1 секунды');
        expect(limitWords(0)).toBe('не больше 0 секунд');
        expect([englishLimit(120), englishLimit(60), englishLimit(90), englishLimit(1)]).toEqual([
            'at most 2 minutes',
            'at most 1 minute',
            'at most 90 seconds',
            'at most 1 second',
        ]);
    });

    it('says when the kit is not there, and when it cannot be read', async () => {
        renderKit({ readKit: async () => Promise.reject(new KitNotFound('there is no kit go')) });
        expect(await screen.findByText('Набор не найден.')).toBeTruthy();
        expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
        expect(screen.queryByRole('region', { name: 'Среда набора' })).toBeNull();
        expect(within(screen.getByRole('main')).getByRole('link', { name: 'Наборы' }).getAttribute('href')).toBe(
            '/kits',
        );
        cleanup();
        renderKit({ readKit: async () => Promise.reject(new Error('down')) });
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось открыть набор. Обновите страницу.');
        expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
    });

    it('lights «Наборы» on the rail, but not as the current page', async () => {
        renderKit();
        await screen.findByRole('heading', { level: 1, name: 'Go' });
        const item = within(screen.getByRole('navigation', { name: 'Разделы' })).getByRole('link', { name: 'Наборы' });
        expect(item.getAttribute('aria-current')).toBeNull();
        expect(getComputedStyle(item).backgroundColor).toBe(hoverColour);
    });

    // The stylesheet as text is checked here: the project in Node reads a stylesheet as empty.
    it('takes nothing from another address in its styles, and loads no font', () => {
        expect(css).not.toMatch(/(?:https?:)?\/\/|url\(|@import|@font-face/);
    });

    it('is drawn in English on a page given in English, the kits and a kit', async () => {
        inEnglish();
        const english = {
            ...tile,
            purpose: 'Go courses: the tutor checks your solutions by running them.',
            categories: [{ id: 'languages', name: 'Programming languages' }],
        };
        renderKits(async () => ({ kits: [english] }));
        await screen.findByRole('list', { name: 'Kits' });
        expect(
            within(screen.getByRole('group', { name: 'Categories of the kits' }))
                .getAllByRole('button')
                .map((each) => each.textContent),
        ).toEqual(['All1', 'Programming languages1']);
        expect(screen.getByRole('heading', { level: 1, name: 'Kits' })).not.toBeNull();
        expect(document.querySelector('.kits-line')?.textContent).toBe(
            'A kit is a ready environment for a subject: its tools, its IDE and the tutor’s settings. The tutor builds a course for your goal on top of a kit.',
        );
        noRussianWords();
        cleanup();

        renderKit({
            readKit: async () => ({
                ...kit,
                examples: [
                    {
                        title: 'Concurrency in Go',
                        level: 'To advanced',
                        request: 'Make me a course on concurrency in Go.',
                        topics: ['goroutines', 'channels'],
                    },
                ],
            }),
            readEnvironment: async () => ({ state: 'not-built' }),
        });
        const run = await screen.findByRole('region', { name: 'What the tutor runs' });
        const courses = screen.getByRole('region', { name: 'Courses with this kit' });
        expect(within(courses).getByText('“Make me a course on concurrency in Go.”')).toBeTruthy();
        expect(within(courses).getByRole('list', { name: 'Topics' })).toBeTruthy();
        expect(within(courses).getByRole('link', { name: 'Start the course' })).toBeTruthy();
        expect(run.querySelector('.kit-terminal-comment')?.textContent).toBe(
            '# each in the course’s container, with no network, at most 2 minutes',
        );
        expect(within(run).getAllByText('[paths…]')).toHaveLength(2);
        const environment = screen.getByRole('region', { name: 'The kit’s environment' });
        expect(environment.textContent).toContain('The image is not built yet');
        expect(within(environment).getByTitle('The description of the kit’s environment')).toBeTruthy();
        noRussianWords();
    });
});
