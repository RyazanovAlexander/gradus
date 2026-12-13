// The kits and the page of a kit in Chromium, in the frame of the screens: a tile for each kit,
// leading to its page; the kit's name, what it is for, its description, its environment with the
// state of the image, built or not, its IDE and what the tutor may run; and what each page says
// when the kit is not there or cannot be read. The look is that of draft/mockup/Kits.dc.html and
// Kit.dc.html; the comparison by snapshots, tools/screens/, holds the rest of it. The server is the
// test's own.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';

import { type IDEState, type Kit, KitNotFound, type KitTile } from './api';
import { Frame } from './Frame';
import { KitPage, limitWords, type ReadEnvironment, type ReadKit } from './Kit';
import { Kits, type ReadKits } from './Kits';
import css from './kits.css?raw';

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

const tile: KitTile = {
    id: 'go',
    name: 'Go',
    purpose: 'Курсы по Go: решения тьютор проверяет запуском, а не на глаз.',
};

const kit: Kit = {
    ...tile,
    description: 'Набор для курсов по языку Go — от основ до конкурентности и модели памяти.',
    steps: ['code-server 4.149.1', 'gcc 14.2.0 и libc6-dev 2.41', 'Go 1.27.5', 'Пользователь ученика'],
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
        expect(
            screen.getByText(
                'Набор — готовая среда для предмета: инструменты, IDE и настройки тьютора. Курс под вашу цель тьютор строит поверх набора.',
            ),
        ).toBeTruthy();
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
        expect(screen.getByText(kit.description).tagName).toBe('P');
    });

    it('shows the environment: the image built in a chip with a check, and the steps of the image numbered in order', async () => {
        renderKit();
        const environment = await screen.findByRole('region', { name: 'Среда набора' });
        expect(within(environment).getByRole('heading', { level: 2, name: 'Среда' })).toBeTruthy();
        const chip = await within(environment).findByText('Образ собран на этой машине');
        expect(chip.parentElement?.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
        expect(getComputedStyle(chip.parentElement as HTMLElement).backgroundColor).toBe(hoverColour);
        expect(environment.textContent).toContain('Собирается образ на странице урока, по вашему действию.');
        const steps = within(environment).getByRole('list');
        expect(steps.tagName).toBe('OL');
        expect(
            within(steps)
                .getAllByRole('listitem')
                .map((item) => item.textContent),
        ).toEqual(['1code-server 4.149.1', '2gcc 14.2.0 и libc6-dev 2.41', '3Go 1.27.5', '4Пользователь ученика']);
        // No action builds the image from here: it is built from a lesson's page alone.
        expect(within(screen.getByRole('main')).queryAllByRole('button')).toHaveLength(0);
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

    it('shows the IDE beside the environment', async () => {
        renderKit();
        const ide = await screen.findByRole('region', { name: 'IDE набора' });
        expect(within(ide).getByRole('heading', { level: 2, name: 'IDE' })).toBeTruthy();
        expect(ide.textContent).toContain('IDE каждого урока');
        expect(getComputedStyle(within(ide).getByText('Их версии — в шагах среды.')).color).toBe(secondaryColour);
        const environment = screen.getByRole('region', { name: 'Среда набора' });
        expect(ide.getBoundingClientRect().top).toBe(environment.getBoundingClientRect().top);
        expect(ide.getBoundingClientRect().left).toBeGreaterThan(environment.getBoundingClientRect().right);
    });

    it('shows what the tutor may run: the limit of a command, and each command with its flags and paths', async () => {
        renderKit();
        const run = await screen.findByRole('region', { name: 'Что запускает тьютор' });
        expect(within(run).getByRole('heading', { level: 2, name: 'Что запускает тьютор' })).toBeTruthy();
        expect(within(run).getByText('Время').tagName).toBe('DT');
        expect(within(run).getByText('не больше 2 минут на команду').tagName).toBe('DD');
        const table = within(run).getByRole('table');
        expect(
            within(table)
                .getAllByRole('columnheader')
                .map((cell) => cell.textContent),
        ).toEqual(['Команда', 'Флаги', 'Пути']);
        const rows = within(table)
            .getAllByRole('row')
            .slice(1)
            .map((row) =>
                within(row)
                    .getAllByRole('cell')
                    .map((cell) => cell.textContent),
            );
        expect(rows).toEqual([
            ['go test', '-race-v-count=', 'можно'],
            ['go vet', 'нет', 'можно'],
            ['gofmt -l', 'нет', 'нет'],
        ]);
        const flag = within(table).getByText('-race');
        expect(getComputedStyle(flag).backgroundColor).toBe(hoverColour);
        expect(getComputedStyle(flag).fontSize).toBe('12px');
        expect(getComputedStyle(within(table).getAllByText('нет')[0] as HTMLElement).color).toBe(secondaryColour);
        expect(run.textContent).toContain('Флаг, который кончается на «=», берёт значение: -count=1.');
    });

    it('says the limit in minutes when it is whole minutes, else in seconds, in the form that follows the count', () => {
        expect(limitWords(120)).toBe('не больше 2 минут на команду');
        expect(limitWords(60)).toBe('не больше 1 минуты на команду');
        expect(limitWords(21 * 60)).toBe('не больше 21 минуты на команду');
        expect(limitWords(11 * 60)).toBe('не больше 11 минут на команду');
        expect(limitWords(90)).toBe('не больше 90 секунд на команду');
        expect(limitWords(1)).toBe('не больше 1 секунды на команду');
        expect(limitWords(0)).toBe('не больше 0 секунд на команду');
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
});
