// The comparison of gradus's screens with the interface mockup by snapshots: both are drawn in the
// same Chrome Headless Shell, state by state, at the size the mockup is drawn at, and must be the
// same to the pixel. The mockup is the reference as it is in draft/mockup/, served by
// tools/mockup/serve.mjs; gradus is the binary, served by its own server. No snapshot is kept.
//
// gradus departs from the mockup where the owner decided so. Those departures are written here, in
// DEPARTURES and in the step `mockup` of a state, and applied to the mockup before it is drawn; the
// rest of the screen is compared whole.
//
// The page asks the network for nothing: a request to another address than the server's own is
// aborted, so the mockup takes the system's font, as gradus does.

import { spawn } from 'node:child_process';
import { once } from 'node:events';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from 'playwright';

import { createServer } from '../mockup/serve.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));

/** Where a comparison that failed leaves its snapshots: ignored by git. */
export const OUT = path.resolve(HERE, '../../.screens');

/** The size the mockup is drawn at, its `$preview`. */
export const VIEWPORT = { width: 1440, height: 900 };

/** A point with nothing under it: the pointer waits there, so it lights nothing it should not. */
const AWAY = { x: VIEWPORT.width - 1, y: VIEWPORT.height - 1 };

/**
 * What gradus draws otherwise than the mockup by the owner's decision, each as a style laid over the
 * mockup, with the state it is seen in. «Мои курсы» and «Наборы», on the rail and in the panel, have
 * no screens yet: they are drawn in the secondary colour, with no highlight under the pointer.
 * «Начать курс» has nothing to send while the field is empty: it is drawn muted then, not amber. A
 * test fails where one no longer changes its state, so that none outlives its reason.
 */
export const DEPARTURES = [
    {
        name: '«Мои курсы» and «Наборы» on the rail in the secondary colour',
        seen: 'the start',
        css: 'nav a[aria-label="Мои курсы"], nav a[aria-label="Наборы"] { color: #a3abb6 !important; }',
    },
    {
        name: '«Мои курсы» and «Наборы» on the rail with no highlight under the pointer',
        seen: 'the tooltip of «Мои курсы»',
        css: 'nav a[aria-label="Мои курсы"], nav a[aria-label="Наборы"] { background: transparent !important; }',
    },
    {
        name: '«Мои курсы» and «Наборы» in the panel in the secondary colour',
        seen: 'the panel open',
        css: 'nav a[href="CourseList.dc.html"]:not([aria-label]), nav a[href="Kits.dc.html"]:not([aria-label]) { color: #a3abb6 !important; }',
    },
    {
        name: '«Начать курс» muted, not amber, while the field is empty',
        seen: 'the start',
        css: ':has(> input:placeholder-shown) > a[aria-label="Начать курс"] { background: #23272e !important; } :has(> input:placeholder-shown) > a[aria-label="Начать курс"] svg { stroke: #a3abb6 !important; }',
    },
];

/** The style that lays `departures` over the mockup. */
export function style(departures = DEPARTURES) {
    return departures.map((departure) => departure.css).join('\n');
}

const FIELD = 'Что и зачем вы хотите изучить';

function hover(label) {
    return async (page) => {
        await page.getByLabel(label, { exact: true }).hover();
        await page.getByRole('tooltip').waitFor();
    };
}

function example(label, request) {
    return {
        name: `the example «${label}» chosen`,
        act: async (page) => {
            await page.getByRole('button', { name: label, exact: true }).click();
            await page.mouse.move(AWAY.x, AWAY.y);
            const field = await page.getByLabel(FIELD, { exact: true }).elementHandle();
            await page.waitForFunction(([input, text]) => input.value === text, [field, request]);
        },
        // gradus moves the focus into the field when an example is chosen, by the owner's choice; the
        // mockup leaves it on the example. The field's ring is compared, so the mockup gets the
        // focus there too.
        mockup: async (page) => {
            await page.getByLabel(FIELD, { exact: true }).focus();
        },
    };
}

/**
 * The states of the start screen that are compared: what is done to the page before its snapshot.
 * `mockup`, where there is one, is a departure of the owner's, done to the mockup alone after `act`.
 */
export const STATES = [
    { name: 'the start', act: async () => {} },
    { name: 'the tooltip of «Открыть панель»', act: hover('Открыть панель') },
    { name: 'the tooltip of «Мои курсы»', act: hover('Мои курсы') },
    { name: 'the tooltip of «Наборы»', act: hover('Наборы') },
    {
        name: 'the panel open',
        act: async (page) => {
            await page.getByLabel('Открыть панель', { exact: true }).click();
            await page.getByLabel('Свернуть панель', { exact: true }).waitFor();
            await page.mouse.move(AWAY.x, AWAY.y);
        },
    },
    example(
        'Конкурентность в Go для собеседования на Staff',
        'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Это нужно для собеседования на позицию Staff Golang.',
    ),
    example('Профилирование и ускорение кода на Go', 'Научи меня профилировать и ускорять код на Go.'),
];

/** The mockup's server on a free port of 127.0.0.1: its address and how to stop it. */
export async function serveMockup(options) {
    const server = createServer(options);
    server.listen(0, '127.0.0.1');
    await once(server, 'listening');
    return {
        url: `http://127.0.0.1:${server.address().port}/`,
        close: () => {
            server.closeAllConnections();
            return new Promise((resolve) => server.close(() => resolve()));
        },
    };
}

/**
 * gradus, the binary at `binary`, on a free port of 127.0.0.1: the address it prints, and how to
 * stop it. Fails if it ends, or says nothing of its address within `timeout` ms. If it ends later,
 * before it is stopped, what it said goes to the console: the pages that then fail to load would
 * not say why.
 */
export function startGradus(binary, { timeout = 10_000 } = {}) {
    return new Promise((resolve, reject) => {
        const child = spawn(binary, ['-port', '0'], { stdio: ['ignore', 'pipe', 'pipe'] });
        let stdout = '';
        let stderr = '';
        let settled = false;
        let stopping = false;
        const fail = (message) => {
            if (settled) {
                return;
            }
            settled = true;
            clearTimeout(timer);
            child.kill();
            reject(new Error(`${message}${stderr ? `: ${stderr.trim()}` : ''}`));
        };
        const timer = setTimeout(() => fail(`${binary} printed no address within ${timeout} ms`), timeout);
        child.stderr.setEncoding('utf8').on('data', (chunk) => {
            stderr += chunk;
        });
        child.stdout.setEncoding('utf8').on('data', (chunk) => {
            if (settled) {
                return;
            }
            stdout += chunk;
            const address = /gradus is at (http:\/\/127\.0\.0\.1:\d+\/)/.exec(stdout);
            if (address) {
                settled = true;
                clearTimeout(timer);
                resolve({
                    url: address[1],
                    close: async () => {
                        stopping = true;
                        if (child.exitCode === null && child.signalCode === null) {
                            child.kill('SIGTERM');
                            await once(child, 'exit');
                        }
                    },
                });
            }
        });
        child.on('error', (error) => fail(`${binary} did not start: ${error.message}`));
        child.on('close', (code, signal) => {
            const how = signal ?? `code ${code}`;
            if (!settled) {
                fail(`${binary} ended before it printed its address, ${how}`);
            } else if (!stopping) {
                console.error(`${binary} ended before it was stopped, ${how}${stderr ? `: ${stderr.trim()}` : ''}`);
            }
        });
    });
}

/** Chrome Headless Shell, the browser of the image, which playwright finds by PLAYWRIGHT_BROWSERS_PATH. */
export function launch() {
    return chromium.launch();
}

/** Aborts every request of `page` to another origin than `origin`'s. */
export async function offline(page, origin) {
    const own = new URL(origin).origin;
    await page.route('**/*', (route) =>
        new URL(route.request().url()).origin === own ? route.continue() : route.abort(),
    );
}

/**
 * The snapshot of the screen at `url` in `state`, a PNG. `style` is laid over the page once it is
 * drawn; `mockup` says whether the page is the mockup, which takes the state's step of its own.
 */
export async function shoot(browser, url, state, { style, mockup = false } = {}) {
    const context = await browser.newContext({ viewport: VIEWPORT, deviceScaleFactor: 1 });
    try {
        const page = await context.newPage();
        await offline(page, url);
        await page.goto(url);
        await page.getByRole('heading', { name: 'Чему хотите научиться?' }).waitFor();
        if (style) {
            // A sheet of the CSSOM, not a <style>: the policy of gradus's pages lets no inline style
            // in, and it is not loosened for a snapshot.
            await page.evaluate((css) => {
                const sheet = new CSSStyleSheet();
                sheet.replaceSync(css);
                document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
            }, style);
        }
        await page.mouse.move(AWAY.x, AWAY.y);
        await state.act(page);
        if (mockup && state.mockup) {
            await state.mockup(page);
        }
        await page.evaluate(() => document.fonts.ready);
        return await page.screenshot({ caret: 'hide', animations: 'disabled' });
    } finally {
        await context.close();
    }
}

/**
 * How two PNGs differ, as the browser decodes them: the number of pixels whose colour differs in
 * any channel, the box they lie in, [left, top, right, bottom], and a PNG that shows them red over
 * a dimmed `actual`. Snapshots of different sizes differ in every pixel of the larger.
 */
export async function compare(page, expected, actual) {
    const result = await page.evaluate(
        async ([a, b]) => {
            const decode = async (data) => {
                const image = new Image();
                image.src = `data:image/png;base64,${data}`;
                await image.decode();
                const canvas = new OffscreenCanvas(image.width, image.height);
                const context = canvas.getContext('2d');
                context.drawImage(image, 0, 0);
                return context.getImageData(0, 0, image.width, image.height);
            };
            const [one, two] = [await decode(a), await decode(b)];
            const width = Math.max(one.width, two.width);
            const height = Math.max(one.height, two.height);
            const canvas = new OffscreenCanvas(width, height);
            const context = canvas.getContext('2d');
            context.putImageData(two, 0, 0);
            context.fillStyle = 'rgba(0, 0, 0, 0.75)';
            context.fillRect(0, 0, width, height);
            const shown = context.getImageData(0, 0, width, height);
            const same = one.width === two.width && one.height === two.height;
            let pixels = 0;
            const box = [width, height, -1, -1];
            for (let y = 0; y < height; y++) {
                for (let x = 0; x < width; x++) {
                    const i = (y * width + x) * 4;
                    if (
                        same &&
                        one.data[i] === two.data[i] &&
                        one.data[i + 1] === two.data[i + 1] &&
                        one.data[i + 2] === two.data[i + 2] &&
                        one.data[i + 3] === two.data[i + 3]
                    ) {
                        continue;
                    }
                    pixels++;
                    box[0] = Math.min(box[0], x);
                    box[1] = Math.min(box[1], y);
                    box[2] = Math.max(box[2], x);
                    box[3] = Math.max(box[3], y);
                    shown.data.set([255, 0, 0, 255], i);
                }
            }
            context.putImageData(shown, 0, 0);
            const bytes = new Uint8Array(await (await canvas.convertToBlob({ type: 'image/png' })).arrayBuffer());
            let binary = '';
            for (let i = 0; i < bytes.length; i += 0x8000) {
                binary += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
            }
            return { pixels, box: pixels ? box : null, diff: btoa(binary) };
        },
        [expected.toString('base64'), actual.toString('base64')],
    );
    return { pixels: result.pixels, box: result.box, diff: Buffer.from(result.diff, 'base64') };
}

/** The name of a state as a file's: its letters and digits, the rest dashes. */
export function slug(name) {
    return name
        .toLowerCase()
        .replace(/[^\p{L}\p{N}]+/gu, '-')
        .replace(/^-|-$/g, '');
}

/**
 * Leaves in `out` the snapshots of a state that differs, named by its slug: `.mockup.png`,
 * `.gradus.png` and `.diff.png`. Returns the path they share, without the endings.
 */
export async function record(out, name, { expected, actual, diff }) {
    await fs.mkdir(out, { recursive: true });
    const base = path.join(out, slug(name));
    await fs.writeFile(`${base}.mockup.png`, expected);
    await fs.writeFile(`${base}.gradus.png`, actual);
    await fs.writeFile(`${base}.diff.png`, diff);
    return base;
}
