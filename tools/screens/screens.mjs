// The comparison of gradus's screens with the interface mockup by snapshots: both are drawn in the
// same Chrome Headless Shell, state by state, at the size the mockup draws the screen at, and must
// be the same to the pixel. The mockup is the reference as it is in draft/mockup/, served by
// tools/mockup/serve.mjs; gradus is the binary, served by its own server. No snapshot is kept.
//
// The screens are the start screen and the course's chat. The chat's conversation is the mockup's:
// gradus calls a tutor of tutor.mjs, an OpenAI-compatible API that answers with the mockup's words
// and calls its tools for the mockup's widgets, and the learner's words and answers are given as the
// mockup has them.
//
// gradus departs from the mockup where the owner decided so. Those departures are written here, in
// the departures of a screen and in the step `mockup` of a state, and applied to the mockup before
// it is drawn; the rest of the screen is compared whole.
//
// The page asks the network for nothing: a request to another address than the server's own is
// aborted, so the mockup takes the system's font, as gradus does.

import { spawn } from 'node:child_process';
import { once } from 'node:events';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from 'playwright';

import { createServer } from '../mockup/serve.mjs';
import { ANSWER_TO_SCALE, ANSWERS, CHOSEN, GOAL, MESSAGE, MODEL, REPLIES, serveTutor, TOPICS } from './tutor.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));

/** Where a comparison that failed leaves its snapshots: ignored by git. */
export const OUT = path.resolve(HERE, '../../.screens');

/** A point with nothing under it, in a page of the size: the pointer waits there, so it lights nothing it should not. */
const away = (viewport) => ({ x: viewport.width - 1, y: viewport.height - 1 });

/** «Мои курсы» and «Наборы» have no screens yet: on the rail they are drawn in the secondary colour. */
const railColour = (seen) => ({
    name: '«Мои курсы» and «Наборы» on the rail in the secondary colour',
    seen,
    css: 'nav a[aria-label="Мои курсы"], nav a[aria-label="Наборы"] { color: #a3abb6 !important; }',
});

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
        act: async (page, viewport) => {
            await page.getByRole('button', { name: label, exact: true }).click();
            await page.mouse.move(away(viewport).x, away(viewport).y);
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
 * The start screen, draft/mockup/Start.dc.html, against gradus's page at /.
 *
 * Its departures, each a style laid over the mockup, with the state it is seen in: «Мои курсы» and
 * «Наборы», on the rail and in the panel, have no screens yet: they are drawn in the secondary
 * colour, with no highlight under the pointer. «Начать курс» has nothing to send while the field is
 * empty: it is drawn muted then, not amber.
 *
 * Its states, what is done to the page before its snapshot: `mockup`, where there is one, is a
 * departure of the owner's, done to the mockup alone after `act`.
 */
export const START = {
    name: 'the start screen',
    mockup: 'Start.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: (page) => page.getByRole('heading', { name: 'Чему хотите научиться?' }).waitFor(),
    departures: [
        railColour('the start'),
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
    ],
    states: [
        { name: 'the start', act: async () => {} },
        { name: 'the tooltip of «Открыть панель»', act: hover('Открыть панель') },
        { name: 'the tooltip of «Мои курсы»', act: hover('Мои курсы') },
        { name: 'the tooltip of «Наборы»', act: hover('Наборы') },
        {
            name: 'the panel open',
            act: async (page, viewport) => {
                await page.getByLabel('Открыть панель', { exact: true }).click();
                await page.getByLabel('Свернуть панель', { exact: true }).waitFor();
                await page.mouse.move(away(viewport).x, away(viewport).y);
            },
        },
        example(
            'Конкурентность в Go для собеседования на Staff',
            'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Это нужно для собеседования на позицию Staff Golang.',
        ),
        example('Профилирование и ускорение кода на Go', 'Научи меня профилировать и ускорять код на Go.'),
    ],
};

const MESSAGE_FIELD = 'Сообщение тьютору';

/**
 * The course's chat, draft/mockup/Main.dc.html, against the chat of a course gradus made from the
 * mockup's request, with the mockup's conversation: the request; the tutor's words and its scale,
 * which the learner answers with the mockup's steps; the tutor's answer to the scale; the learner's
 * message; the tutor's words, its draft of the goal and its ready replies.
 *
 * Its departures, each seen in the conversation: «Мои курсы» and «Наборы» on the rail, as on the
 * start screen. A scale sent calls the tutor (DECISIONS.md, entry 29), whose answer the mockup
 * leaves out: a step adds it to the mockup, since no style adds a text. The line «Набор» of «Цель
 * курса» is not drawn while there are no kits (entry 29). The course's name is the subject of its
 * goal's draft (entry 28), which says more than the mockup's name: a step. The conversation is taller
 * than the mockup's window, and gradus follows it to its end, the newest message in sight and the
 * field under it: a step scrolls the mockup there too. «Отправить» is muted while the field is
 * empty, as «Начать курс» is.
 */
export const CHAT = {
    name: 'the chat',
    mockup: 'Main.dc.html',
    viewport: { width: 1440, height: 1340 },
    // The mockup's title, or gradus's once the conversation is all there and the field open.
    ready: async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
        if (await page.locator('.chat').count()) {
            await page.getByText(ANSWERS.at(-1), { exact: true }).waitFor();
            await page.getByRole('button', { name: REPLIES[0], exact: true }).waitFor();
            await page.locator('input[aria-disabled="false"]').waitFor();
        }
    },
    // The course is made once, through the start screen, as the learner makes one, and the
    // conversation is had in it; each state opens it anew.
    prepare: async (browser, url) => {
        const context = await browser.newContext();
        try {
            const page = await context.newPage();
            await offline(page, url);
            await page.goto(url);
            await page
                .getByRole('button', { name: 'Конкурентность в Go для собеседования на Staff', exact: true })
                .click();
            await page.getByRole('button', { name: 'Начать курс', exact: true }).click();
            await page.getByText(ANSWERS[0], { exact: true }).waitFor();
            await page.locator('input[aria-disabled="false"]').waitFor();
            for (const [i, topic] of TOPICS.entries()) {
                await page.getByLabel(topic, { exact: true }).fill(String(CHOSEN[i]));
            }
            await page.getByRole('button', { name: 'Отправить ответы', exact: true }).click();
            await page.getByText(ANSWER_TO_SCALE, { exact: true }).waitFor();
            await page.locator('input[aria-disabled="false"]').waitFor();
            const field = page.getByLabel(MESSAGE_FIELD, { exact: true });
            await field.fill(MESSAGE);
            await field.press('Enter');
            await page.getByText(ANSWERS.at(-1), { exact: true }).waitFor();
            await page.getByRole('button', { name: REPLIES[0], exact: true }).waitFor();
            return page.url();
        } finally {
            await context.close();
        }
    },
    departures: [
        railColour('the conversation'),
        {
            name: 'the tutor’s answer to the scale, which the mockup leaves out',
            seen: 'the conversation',
            step: async (page, answer) => {
                await page
                    .locator('main section')
                    .first()
                    .evaluate((scale, text) => {
                        const said = document.createElement('div');
                        said.textContent = text;
                        scale.parentElement.after(said);
                    }, answer);
            },
            arg: ANSWER_TO_SCALE,
        },
        {
            name: 'the line «Набор» of «Цель курса» not drawn',
            seen: 'the conversation',
            css: 'section[aria-label="Цель курса"] > div:nth-child(2) > div:first-child > div:nth-child(4) { display: none !important; }',
        },
        {
            name: 'the subject of the goal as the course’s name',
            seen: 'the conversation',
            step: async (page, subject) => {
                await page.getByRole('heading', { level: 1 }).evaluate((title, text) => {
                    title.textContent = text;
                }, subject);
            },
            arg: GOAL.subject,
        },
        {
            name: 'the field at the bottom of the window, over the conversation',
            seen: 'the conversation',
            css: 'main + div { position: sticky; bottom: 0; background: #0f1114; }',
        },
        {
            name: 'the conversation followed to its end',
            seen: 'the conversation',
            step: async (page) => {
                await page.evaluate(() => window.scrollTo({ top: document.documentElement.scrollHeight }));
            },
        },
        {
            name: '«Отправить» muted, not amber, while the field is empty',
            seen: 'the conversation',
            css: ':has(> input:placeholder-shown) > button[aria-label="Отправить"] { background: #23272e !important; } :has(> input:placeholder-shown) > button[aria-label="Отправить"] svg { stroke: #a3abb6 !important; }',
        },
    ],
    states: [
        { name: 'the conversation', act: async () => {} },
        {
            name: 'a message typed',
            act: async (page) => {
                await page.getByLabel(MESSAGE_FIELD, { exact: true }).fill('Когда собеседование?');
            },
        },
    ],
};

/** The screens compared. */
export const SCREENS = [START, CHAT];

/** The style that lays the departures over the mockup. */
export function style(departures) {
    return departures
        .filter((departure) => departure.css)
        .map((departure) => departure.css)
        .join('\n');
}

/** The steps over the mockup that the departures take, done once it is drawn. */
export function steps(departures) {
    return departures
        .filter((departure) => departure.step)
        .map((departure) => (page) => departure.step(page, departure.arg));
}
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
 * gradus, the binary at `binary`, on a free port of 127.0.0.1, with the flags `args` besides: the
 * address it prints, and how to stop it. Fails if it ends, or says nothing of its address within
 * `timeout` ms. If it ends later, before it is stopped, what it said goes to the console: the pages
 * that then fail to load would not say why.
 */
export function startGradus(binary, { args = [], timeout = 10_000 } = {}) {
    return new Promise((resolve, reject) => {
        const child = spawn(binary, ['-port', '0', ...args], { stdio: ['ignore', 'pipe', 'pipe'] });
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

/**
 * gradus as the comparison runs it: its model the tutor of tutor.mjs, and its courses in a folder of
 * its own, which is removed when it is stopped, so that no course of the learner's is touched.
 */
export async function serveGradus(binary) {
    const tutor = await serveTutor();
    const courses = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    const stop = async () => {
        await tutor.close();
        await fs.rm(courses, { recursive: true, force: true });
    };
    try {
        const gradus = await startGradus(binary, {
            args: ['-provider', 'openai', '-base-url', tutor.baseURL, '-model', MODEL, '-courses', courses],
        });
        return {
            url: gradus.url,
            courses,
            close: async () => {
                await gradus.close();
                await stop();
            },
        };
    } catch (error) {
        await stop();
        throw error;
    }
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
 * The snapshot of `screen` at `url` in `state`, a PNG, at the size of the screen. `style` is laid
 * over the page once it is drawn, and `steps` are done to it then; `mockup` says whether the page
 * is the mockup, which takes the state's step of its own.
 */
export async function shoot(browser, url, screen, state, { style, steps = [], mockup = false } = {}) {
    const context = await browser.newContext({ viewport: screen.viewport, deviceScaleFactor: 1 });
    try {
        const page = await context.newPage();
        await offline(page, url);
        await page.goto(url);
        await screen.ready(page);
        if (style) {
            // A sheet of the CSSOM, not a <style>: the policy of gradus's pages lets no inline style
            // in, and it is not loosened for a snapshot.
            await page.evaluate((css) => {
                const sheet = new CSSStyleSheet();
                sheet.replaceSync(css);
                document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
            }, style);
        }
        for (const step of steps) {
            await step(page);
        }
        const { x, y } = away(screen.viewport);
        await page.mouse.move(x, y);
        await state.act(page, screen.viewport);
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
