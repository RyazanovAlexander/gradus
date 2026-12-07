// The tests of screens.mjs: that the comparison sees what differs, that the page asks the network
// for nothing, that gradus is started and stopped, and that the departures from the mockup are
// still needed. GRADUS names the binary of gradus, as for start.test.mjs.

import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { after, before, test } from 'node:test';

import {
    compare,
    DEPARTURES,
    launch,
    offline,
    record,
    STATES,
    serveMockup,
    shoot,
    slug,
    startGradus,
    style,
    VIEWPORT,
} from '../screens.mjs';

let browser;
let page;

before(async () => {
    browser = await launch();
    page = await browser.newPage();
});

after(async () => {
    await browser?.close();
});

// A PNG of a page of `width` × `height` on white, with a red square of `side` at `left`, `top`.
async function picture({ width = 40, height = 30, left = 0, top = 0, side = 0 } = {}) {
    const context = await browser.newContext({ viewport: { width, height }, deviceScaleFactor: 1 });
    try {
        const shot = await context.newPage();
        await shot.setContent(
            `<body style="margin: 0; background: #fff"><div style="position: absolute; left: ${left}px; top: ${top}px; width: ${side}px; height: ${side}px; background: #f00"></div></body>`,
        );
        return await shot.screenshot();
    } finally {
        await context.close();
    }
}

// The colour of the pixel at x, y of a PNG, [r, g, b, a].
async function pixel(png, x, y) {
    return page.evaluate(
        async ([data, px, py]) => {
            const image = new Image();
            image.src = `data:image/png;base64,${data}`;
            await image.decode();
            const canvas = new OffscreenCanvas(image.width, image.height);
            const context = canvas.getContext('2d');
            context.drawImage(image, 0, 0);
            return [...context.getImageData(px, py, 1, 1).data];
        },
        [png.toString('base64'), x, y],
    );
}

test('compare finds no difference between two same snapshots', async () => {
    const one = await picture({ left: 5, top: 5, side: 4 });
    const two = await picture({ left: 5, top: 5, side: 4 });
    const { pixels, box } = await compare(page, one, two);
    assert.equal(pixels, 0);
    assert.equal(box, null);
});

test('compare counts the pixels that differ, gives their box and shows them red', async () => {
    const plain = await picture();
    const marked = await picture({ left: 10, top: 20, side: 5 });
    const { pixels, box, diff } = await compare(page, plain, marked);
    assert.equal(pixels, 25);
    assert.deepEqual(box, [10, 20, 14, 24]);
    assert.deepEqual(await pixel(diff, 12, 22), [255, 0, 0, 255]);
    // What does not differ is the actual snapshot, dimmed: no longer white, and not red.
    const [r, g, b] = await pixel(diff, 0, 0);
    assert.ok(r === g && g === b && r < 255, `a pixel that does not differ is ${[r, g, b]}`);
});

test('compare takes snapshots of different sizes to differ in every pixel of the larger', async () => {
    const { pixels, box } = await compare(page, await picture({ width: 40 }), await picture({ width: 30 }));
    assert.equal(pixels, 40 * 30);
    assert.deepEqual(box, [0, 0, 39, 29]);
});

test('record leaves the three snapshots of a state, named by it', async (t) => {
    const out = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    t.after(() => fs.rm(out, { recursive: true, force: true }));
    const base = await record(path.join(out, 'new'), 'The tooltip of «Мои курсы»', {
        expected: Buffer.from('m'),
        actual: Buffer.from('g'),
        diff: Buffer.from('d'),
    });
    assert.equal(base, path.join(out, 'new', 'the-tooltip-of-мои-курсы'));
    assert.equal(await fs.readFile(`${base}.mockup.png`, 'utf8'), 'm');
    assert.equal(await fs.readFile(`${base}.gradus.png`, 'utf8'), 'g');
    assert.equal(await fs.readFile(`${base}.diff.png`, 'utf8'), 'd');
});

test('slug keeps letters and digits and puts one dash for the rest', () => {
    assert.equal(slug('the example «Go с нуля: HTTP-сервис» chosen'), 'the-example-go-с-нуля-http-сервис-chosen');
});

test('the states have names of their own, so their snapshots do not overwrite each other', () => {
    const names = STATES.map((state) => slug(state.name));
    assert.equal(new Set(names).size, names.length);
});

test('offline aborts a request to another origin, another port of 127.0.0.1 too', async (t) => {
    const mockup = await serveMockup();
    t.after(() => mockup.close());
    const other = await serveMockup();
    t.after(() => other.close());
    const context = await browser.newContext();
    t.after(() => context.close());
    const shot = await context.newPage();
    await offline(shot, mockup.url);
    await shot.goto(mockup.url);
    const fetched = (url) =>
        shot.evaluate(async (address) => {
            try {
                return (await fetch(address)).status;
            } catch {
                return 'aborted';
            }
        }, url);
    assert.equal(await fetched(new URL('canvas.json', mockup.url).href), 200);
    assert.equal(await fetched(new URL('canvas.json', other.url).href), 'aborted');
    assert.equal(await fetched('https://fonts.googleapis.com/css2?family=Inter'), 'aborted');
});

test('startGradus fails on a program that does not start', async () => {
    await assert.rejects(startGradus(path.join(os.tmpdir(), 'gradus-no-such-binary')), /did not start/);
});

test('startGradus fails on a program that ends before its address, with what it said', async () => {
    // Node takes no flag -port: it says so and ends.
    await assert.rejects(startGradus(process.execPath), (error) => {
        assert.match(error.message, /ended before it printed its address, code \d+: .*-port/s);
        return true;
    });
});

test('startGradus fails on a program that prints no address in time, and stops it', async (t) => {
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    t.after(() => fs.rm(dir, { recursive: true, force: true }));
    const silent = path.join(dir, 'silent');
    const pid = path.join(dir, 'pid');
    await fs.writeFile(silent, `#!/bin/sh\necho $$ > '${pid}'\nexec sleep 30\n`, { mode: 0o755 });
    await assert.rejects(startGradus(silent, { timeout: 500 }), /printed no address within 500 ms/);
    const started = Number(await fs.readFile(pid, 'utf8'));
    const running = () => {
        try {
            process.kill(started, 0);
            return true;
        } catch {
            return false;
        }
    };
    for (let i = 0; i < 50 && running(); i++) {
        await new Promise((resolve) => setTimeout(resolve, 20));
    }
    assert.equal(running(), false);
});

test('startGradus says what gradus said when it ends before it is stopped', async (t) => {
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    t.after(() => fs.rm(dir, { recursive: true, force: true }));
    const brief = path.join(dir, 'brief');
    await fs.writeFile(
        brief,
        `#!/bin/sh\necho 'gradus is at http://127.0.0.1:1/'\nsleep 0.2\necho 'panic: boom' >&2\nexit 2\n`,
        {
            mode: 0o755,
        },
    );
    const said = t.mock.method(console, 'error', () => {});
    const gradus = await startGradus(brief);
    assert.equal(gradus.url, 'http://127.0.0.1:1/');
    for (let i = 0; i < 100 && said.mock.callCount() === 0; i++) {
        await new Promise((resolve) => setTimeout(resolve, 20));
    }
    assert.equal(said.mock.callCount(), 1);
    assert.match(said.mock.calls[0].arguments[0], /ended before it was stopped, code 2: panic: boom/);
    await gradus.close();
    assert.equal(said.mock.callCount(), 1);
});

test('startGradus says nothing of a gradus it stopped itself', async (t) => {
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    t.after(() => fs.rm(dir, { recursive: true, force: true }));
    const waits = path.join(dir, 'waits');
    await fs.writeFile(waits, "#!/bin/sh\necho 'gradus is at http://127.0.0.1:1/'\nexec sleep 30\n", { mode: 0o755 });
    const said = t.mock.method(console, 'error', () => {});
    const gradus = await startGradus(waits);
    await gradus.close();
    await new Promise((resolve) => setTimeout(resolve, 100));
    assert.equal(said.mock.callCount(), 0);
});

test('every departure is seen in a state, and the style lays them all', () => {
    for (const departure of DEPARTURES) {
        assert.ok(
            STATES.some((state) => state.name === departure.seen),
            `${departure.name}: ${departure.seen} is no state`,
        );
        assert.ok(style().includes(departure.css));
    }
    assert.equal(style([]), '');
});

test('the snapshots are of the size the mockup is drawn at', async (t) => {
    const mockup = await serveMockup();
    t.after(() => mockup.close());
    const png = await shoot(browser, new URL('Start.dc.html', mockup.url).href, STATES[0]);
    const size = await page.evaluate(async (data) => {
        const image = new Image();
        image.src = `data:image/png;base64,${data}`;
        await image.decode();
        return { width: image.width, height: image.height };
    }, png.toString('base64'));
    assert.deepEqual(size, VIEWPORT);
});

// What follows compares the real screens, as start.test.mjs does, and needs gradus.
const binary = process.env.GRADUS;
const withGradus = { skip: binary ? false : 'GRADUS names no binary of gradus: run just ci-web-mockup' };

test('with gradus', withGradus, async (t) => {
    const mockup = await serveMockup();
    t.after(() => mockup.close());
    const gradus = await startGradus(binary);
    t.after(() => gradus.close());
    const start = new URL('Start.dc.html', mockup.url).href;
    const [first] = STATES;
    const differs = async (state, { departures = DEPARTURES, mockupStep = true, look } = {}) => {
        const expected = await shoot(browser, start, state, { style: style(departures), mockup: mockupStep });
        const actual = await shoot(browser, gradus.url, state, look ? { style: look } : {});
        return (await compare(page, expected, actual)).pixels > 0;
    };

    await t.test('gradus answers at the address it printed, and stops', async () => {
        const own = await startGradus(binary);
        assert.equal((await fetch(own.url)).status, 200);
        await own.close();
        await assert.rejects(fetch(own.url));
        await own.close();
    });

    await t.test('a changed look of gradus fails the comparison', async () => {
        assert.ok(await differs(first, { look: '.start-title { letter-spacing: 1px; }' }));
    });

    // A departure that gradus no longer takes would hide a difference: once gradus is drawn as the
    // mockup there, the departure goes. Each is left out in turn, in the state it is seen in.
    for (const departure of DEPARTURES) {
        await t.test(`without the departure ${departure.name}, the mockup differs from gradus`, async () => {
            const state = STATES.find((each) => each.name === departure.seen);
            assert.ok(state, `${departure.seen} is no state`);
            assert.ok(await differs(state, { departures: DEPARTURES.filter((each) => each !== departure) }));
        });
    }

    for (const state of STATES.filter((each) => each.mockup)) {
        await t.test(`without its step of the mockup, ${state.name} differs from gradus`, async () => {
            assert.ok(await differs(state, { mockupStep: false }));
        });
    }
});
