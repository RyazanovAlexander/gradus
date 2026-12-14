// The kits and the page of a kit in Chromium, in the frame of the screens: a tile for each kit,
// leading to its page; the kit's name, what it is for, its description, its environment drawn as
// frames and layers, with the state of the image, built or not, and what the tutor may run as a
// synopsis; and what each page says when the kit is not there or cannot be read. The look is that
// of draft/mockup/Kits.dc.html and Kit.dc.html; the comparison by snapshots, tools/screens/, holds
// the rest of it. The server is the test's own.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';

import { type IDEState, type Kit, KitNotFound, type KitTile } from './api';
import { Frame } from './Frame';
import { texts } from './i18n';
import { KitPage, type ReadEnvironment, type ReadKit } from './Kit';
import { Kits, type ReadKits } from './Kits';
import css from './kits.css?raw';
import { inEnglish, noRussianWords } from './languages.setup';

const limitWords = texts.ru.kit.limit;
const englishLimit = texts.en.kit.limit;

beforeEach(async () => {
    await page.viewport(1440, 1240);
});

afterEach(() => {
    cleanup();
});

const textColour = 'rgb(236, 238, 241)';
const secondaryColour = 'rgb(163, 171, 182)';
const surfaceColour = 'rgb(24, 27, 32)';
const hoverColour = 'rgb(35, 39, 46)';
const accentColour = 'rgb(242, 184, 102)';

const tile: KitTile = {
    id: 'go',
    name: 'Go',
    purpose: 'Курсы по Go: решения тьютор проверяет запуском, а не на глаз.',
};

const kit: Kit = {
    ...tile,
    description: 'Набор для курсов по языку Go — от основ до конкурентности и модели памяти.',
    steps: [
        { name: 'code-server 4.149.1', layer: 'ide' },
        { name: 'gcc 14.2.0 и libc6-dev 2.41', layer: 'toolchain' },
        { name: 'Go 1.27.5', layer: 'toolchain' },
        { name: 'Настройки code-server', layer: 'ide' },
        { name: 'Пользователь ученика', layer: 'system' },
    ],
    commands: [
        { run: ['go', 'test'], flags: ['-race', '-v', '-count='], paths: true },
        { run: ['go', 'vet'], flags: [], paths: true },
        { run: ['gofmt', '-l'], flags: [], paths: false },
    ],
    limitSeconds: 120,
};

const renderKits = (readKits: ReadKits = async () => [tile]) =>
    render(
        <Frame screen={{ kind: 'kits' }}>
            <Kits readKits={readKits} />
        </Frame>,
    );

const renderKit = ({
    readKit = async () => kit,
    readEnvironment = async () => ({ state: 'built' }),
}: {
    readKit?: ReadKit;
    readEnvironment?: ReadEnvironment;
} = {}) =>
    render(
        <Frame screen={{ kind: 'kit', id: 'go' }}>
            <KitPage id="go" readKit={readKit} readEnvironment={readEnvironment} />
        </Frame>,
    );

describe('Kits in the browser', () => {
    it('shows what a kit is and a tile for each kit, the whole tile a link to its page', async () => {
        const other: KitTile = { id: 'rust-1', name: 'Rust', purpose: 'Курсы по Rust.' };
        renderKits(async () => [tile, other]);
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
        expect(tiles.map((each) => each.textContent)).toEqual([`Go${tile.purpose}`, 'RustКурсы по Rust.']);
        expect(within(tiles[0] as HTMLElement).getByRole('heading', { level: 2, name: 'Go' })).toBeTruthy();
        // Over the name, the kit's picture from the server, each kit its own; drawn, not read: the
        // name says it.
        const pictures = tiles.map((each) => each.querySelector('img'));
        expect(pictures.map((each) => each?.getAttribute('src'))).toEqual([
            '/api/kits/go/picture',
            '/api/kits/rust-1/picture',
        ]);
        expect(pictures.map((each) => each?.getAttribute('alt'))).toEqual(['', '']);
        expect(pictures[0]?.parentElement?.getAttribute('aria-hidden')).toBe('true');
        // The page only shows the kits: no button, and no link but the tiles in it.
        expect(within(screen.getByRole('main')).queryAllByRole('button')).toHaveLength(0);
        expect(within(screen.getByRole('main')).getAllByRole('link')).toHaveLength(2);
    });

    it('draws a tile as the board does: the picture in the middle of its field over the name, the purpose secondary', async () => {
        renderKits();
        const link = await screen.findByRole('link', { name: /Курсы по Go/ });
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

    it('says so when the kits cannot be read', async () => {
        renderKits(async () => Promise.reject(new Error('down')));
        expect((await screen.findByRole('alert')).textContent).toBe('Не удалось загрузить наборы. Обновите страницу.');
        expect(screen.queryByRole('list', { name: 'Наборы' })).toBeNull();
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

    it('draws the environment as frames: the browser over this machine, Docker with the image built in a chip, the course’s container', async () => {
        renderKit();
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        expect(within(environment).getByRole('heading', { level: 2, name: 'Среда' })).toBeTruthy();
        expect(environment.textContent).toContain(
            'Образ контейнера курса gradus собирает на этой машине — один раз для всех курсов набора, на странице урока, по вашему действию.',
        );
        const browser = within(environment).getByText('Браузер, страница урока');
        const machine = within(environment).getByText('Эта машина').closest('.kit-frame') as HTMLElement;
        const docker = within(machine).getByText('Docker').closest('.kit-frame') as HTMLElement;
        const container = within(docker).getByText('Контейнер курса').closest('.kit-frame') as HTMLElement;
        expect(browser.getBoundingClientRect().bottom).toBeLessThan(machine.getBoundingClientRect().top);
        expect(getComputedStyle(machine).borderTopStyle).toBe('dashed');
        expect(getComputedStyle(container).borderTopColor).toBe(accentColour);
        expect(within(container).getByText('без сети')).toBeTruthy();
        expect(within(container).getByText('только чтение')).toBeTruthy();
        expect(within(container).getByText('без прав root')).toBeTruthy();
        // The chip of the image is Docker's, not the container's.
        const chip = await within(docker).findByText('Образ собран на этой машине');
        expect(container.contains(chip)).toBe(false);
        expect(chip.parentElement?.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
        expect(getComputedStyle(chip.parentElement as HTMLElement).backgroundColor).toBe(hoverColour);
        expect(container.textContent).toContain('/workspace ← workspace/ курса');
        expect(container.textContent).toContain('/cache ← кэш Go');
        expect(container.contains(within(machine).getByText('gradus'))).toBe(false);
        expect(docker.contains(within(machine).getByText('workspace/ курса'))).toBe(false);
        // No action builds the image from here: it is built from a lesson's page alone.
        expect(within(screen.getByRole('main')).queryAllByRole('button')).toHaveLength(0);
    });

    it('puts each step of the image on its layer, the layers from the IDE down, the toolchain by the kit’s name, none with no step', async () => {
        renderKit();
        const layers = await screen.findByRole('list', { name: 'Слои образа' });
        const items = [...layers.children] as HTMLElement[];
        expect(
            items.map((item) => [
                item.querySelector('.kit-layer-name')?.textContent,
                within(item)
                    .getAllByRole('listitem')
                    .map((block) => block.textContent),
            ]),
        ).toEqual([
            ['IDE', ['code-server 4.149.1', 'Настройки code-server']],
            ['Go', ['gcc 14.2.0 и libc6-dev 2.41', 'Go 1.27.5']],
            ['Система', ['Пользователь ученика']],
        ]);
        // Each layer in a colour of its own, the system's too.
        const colours = items.map((item) => getComputedStyle(item).backgroundColor);
        expect(new Set(colours).size).toBe(3);
        expect(colours).not.toContain(surfaceColour);
        expect(colours).not.toContain('rgba(0, 0, 0, 0)');
        // The steps go under their layer's name on a narrow screen.
        await page.viewport(400, 1240);
        const name = items[0]?.querySelector('.kit-layer-name') as HTMLElement;
        const block = within(items[0] as HTMLElement).getByText('code-server 4.149.1');
        expect(block.getBoundingClientRect().top).toBeGreaterThanOrEqual(name.getBoundingClientRect().bottom);
        expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(400);
    });

    it('says the image is not built in any other state than built, with no check', async () => {
        for (const state of ['not-built', 'building', 'failed', 'no-docker', 'no-access']) {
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
        renderKits(async () => [{ ...tile, purpose: 'Go courses: the tutor checks your solutions by running them.' }]);
        await screen.findByRole('list', { name: 'Kits' });
        expect(screen.getByRole('heading', { level: 1, name: 'Kits' })).not.toBeNull();
        expect(document.querySelector('.kits-line')?.textContent).toBe(
            'A kit is a ready environment for a subject: its tools, its IDE and the tutor’s settings. The tutor builds a course for your goal on top of a kit.',
        );
        noRussianWords();
        cleanup();

        renderKit({ readEnvironment: async () => ({ state: 'not-built' }) });
        const run = await screen.findByRole('region', { name: 'What the tutor runs' });
        expect(run.querySelector('.kit-terminal-comment')?.textContent).toBe(
            '# each in the course’s container, with no network, at most 2 minutes',
        );
        expect(within(run).getAllByText('[paths…]')).toHaveLength(2);
        const environment = screen.getByRole('region', { name: 'The kit’s environment' });
        expect(environment.textContent).toContain('The image is not built yet');
        expect(within(environment).getByRole('list', { name: 'The layers of the image' }).textContent).toContain(
            'System',
        );
        noRussianWords();
    });
});
