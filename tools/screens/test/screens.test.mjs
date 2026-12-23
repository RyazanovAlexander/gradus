// The tests of screens.mjs and tutor.mjs: that the comparison sees what differs, that the page asks
// the network for nothing, that gradus is started and stopped, that the tutor answers and calls its
// tools as the format streams them, with widgets gradus shows, and that the departures from the
// mockup are still needed. GRADUS names the binary of gradus, as for mockup.test.mjs.

import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { after, before, test } from 'node:test';
import { readKits } from '../../mockup/serve.mjs';
import { DRAFT } from '../ownkit.mjs';
import {
    BUILD_FAILED,
    BUILD_STEPS,
    BUILDING,
    bring,
    CHAT,
    COURSES,
    compare,
    EMPTY,
    FALLEN,
    FINISH_CHAT,
    FINISH_LIST,
    FINISH_PAGE,
    FINISHED_CHAT,
    fakeDocker,
    GO_VERSION,
    KIT,
    KIT_CARD,
    KIT_CONFIRMED,
    KIT_DELETION,
    KIT_FAILED,
    KIT_FALLEN,
    KIT_LIVES,
    KIT_NARROW,
    KIT_NOT_BUILT,
    KIT_OWN,
    KIT_WAITS,
    KITS,
    LESSON,
    launch,
    NO_IMAGE,
    NO_LIMITS,
    NO_SWAP_LIMIT,
    offline,
    outputOf,
    PAGE,
    PODMAN,
    QUOTA_STREAM,
    record,
    SCREENS,
    SETTINGS,
    START,
    serveGradus,
    serveMockup,
    shoot,
    slug,
    startGradus,
    steps,
    style,
    textOf,
    WAITING,
    workbench,
} from '../screens.mjs';
import { ask, contextFor } from '../token.mjs';
import {
    ANSWER_TO_SCALE,
    ANSWERS,
    answerTo,
    CACHED,
    CHOSEN,
    DESIGN,
    DRAWN_KIT,
    FINISH_ASK,
    FINISH_WORDS,
    GOAL,
    inItsKit,
    KIT_AGAIN,
    KIT_ASK,
    KIT_LOOKS,
    KIT_TAKEN,
    LEAKS,
    MODEL,
    NOT_READY,
    onKit,
    PROVEN,
    pieces,
    runID,
    STEPS,
    SUMMARIES,
    SYNC,
    serveTutor,
    TOPICS,
    TURNS,
    usageOf,
    VERDICT_WORDS,
    WAITS,
    waitOf,
} from '../tutor.mjs';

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
    const names = SCREENS.flatMap((screen) => screen.states.map((state) => slug(`${screen.name} ${state.name}`)));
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
    // The IDE of a course is of an origin of its own, on gradus's port.
    const reached = (url) =>
        shot.evaluate(async (address) => {
            try {
                return (await fetch(address, { mode: 'no-cors' })).type;
            } catch {
                return 'aborted';
            }
        }, url);
    const { port } = new URL(mockup.url);
    assert.equal(await reached(`http://course.localhost:${port}/canvas.json`), 'opaque');
    assert.equal(await reached(`http://course.localhost:${new URL(other.url).port}/canvas.json`), 'aborted');
});

// The board of the kits draws a tile for each kit the mockup's runtime gives it (DECISIONS.md, entry
// 41): those of kits/ and a second one, invented here, with no change of the board.
test('the board of the kits draws a tile for each kit, an invented one too', async (t) => {
    const real = await readKits();
    const invented = {
        id: 'abacus',
        name: 'Счёты',
        purpose: { en: 'Beads.', ru: 'Устный счёт на счётах.' },
        categories: [{ id: 'arithmetic', name: { en: 'Arithmetic', ru: 'Арифметика' } }],
        picture: `data:image/svg+xml;base64,${Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><rect width="80" height="40" fill="#8db8ff"/></svg>').toString('base64')}`,
    };
    const kits = [invented, ...JSON.parse(real)];
    const mockup = await serveMockup({ kits: async () => JSON.stringify(kits) });
    t.after(() => mockup.close());
    const context = await browser.newContext();
    t.after(() => context.close());
    const board = await context.newPage();
    await offline(board, mockup.url);
    await board.goto(new URL(KITS.mockup, mockup.url).href);
    await KITS.ready(board);
    // A tile is a link with the picture of its kit: the action that creates a kit is a link too.
    const tiles = await board.locator('main a:has(img)').evaluateAll((links) =>
        links.map((link) => ({
            href: link.getAttribute('href'),
            // No name of its own: the picture writes it, and its text is the name.
            heading: link.querySelector('h2'),
            name: link.querySelector('img').getAttribute('alt'),
            categories: [...link.querySelectorAll('span')].map((each) => each.textContent),
            purpose: link.querySelector('div:last-child > div:last-child').textContent,
            picture: link.querySelector('img').getAttribute('src'),
            drawn: link.querySelector('img').naturalWidth > 0,
        })),
    );
    assert.deepEqual(
        tiles,
        kits.map((kit) => ({
            href: 'Kit.dc.html',
            heading: null,
            name: kit.name,
            categories: kit.categories.map((each) => each.name.ru),
            purpose: kit.purpose.ru,
            picture: kit.picture,
            drawn: true,
        })),
    );
    assert.ok(tiles.length >= 2);
    // The filter has a button for the invented kit's category too, by its name and its one kit.
    const filter = await board.getByRole('group', { name: 'Категории наборов' }).getByRole('button').allTextContents();
    assert.equal(filter[0], `Все${kits.length}`);
    assert.ok(filter.includes('Арифметика1'), filter.join(', '));
});

test('startGradus passes the flags after its port', async (t) => {
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    t.after(() => fs.rm(dir, { recursive: true, force: true }));
    const echo = path.join(dir, 'echo');
    await fs.writeFile(
        echo,
        `#!/bin/sh\necho "$@" > '${dir}/args'\necho 'gradus is at http://127.0.0.1:1/?token=5ec'\nexec sleep 30\n`,
        {
            mode: 0o755,
        },
    );
    const gradus = await startGradus(echo, { args: ['-model', 'm'] });
    await gradus.close();
    assert.equal(await fs.readFile(path.join(dir, 'args'), 'utf8'), '-port 0 -model m\n');
});

test('startGradus gives gradus the environment it is given', async (t) => {
    const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    t.after(() => fs.rm(dir, { recursive: true, force: true }));
    const echo = path.join(dir, 'echo');
    await fs.writeFile(
        echo,
        `#!/bin/sh\necho "$MARK" > '${dir}/mark'\necho 'gradus is at http://127.0.0.1:1/?token=5ec'\nexec sleep 30\n`,
        {
            mode: 0o755,
        },
    );
    const gradus = await startGradus(echo, { env: { ...process.env, MARK: 'given' } });
    await gradus.close();
    assert.equal(await fs.readFile(path.join(dir, 'mark'), 'utf8'), 'given\n');
});

/**
 * Runs the docker program of the comparison with the arguments, the input written to it: what it
 * wrote, or a failure with its code and what it wrote on each stream. A program that ends before it
 * reads its input is no failure of the writing.
 */
function docker(program, args, input = '') {
    return new Promise((resolve, reject) => {
        const child = execFile(program, args, (error, stdout, stderr) =>
            error ? reject(Object.assign(error, { stdout, stderr })) : resolve(stdout),
        );
        child.stdin.on('error', () => {});
        child.stdin.end(input);
    });
}

test('the docker of the comparison answers as a Docker with the image built, and runs nothing', async (t) => {
    const fake = await fakeDocker();
    t.after(() => fake.close());
    const run = (args, input) => docker(path.join(fake.bin, 'docker'), args, input);
    const { Server } = JSON.parse(await run(['version', '--format', '{{json .}}']));
    assert.deepEqual(Server.Components, [{ Name: 'Engine', Version: '29.10.1' }]);
    assert.match(await run(['image', 'inspect', '--format', '{{.Id}}', 'gradus-course:1000-1000-0']), /^sha256:/);
    assert.equal(await run(['volume', 'create', 'gradus-cache-1000']), 'gradus-cache-1000\n');
    assert.equal(await run(['ps', '--all']), '');
    // The bridge: code-server's health, once the request is read, and the board's workbench for the rest.
    const relay = ['exec', '--interactive', 'gradus-course-1000-x', 'node', '-e', 'relay', '/run/ide/ide.sock'];
    const health = await run(relay, 'GET /healthz HTTP/1.1\r\nHost: localhost\r\n\r\n');
    assert.ok(health.startsWith('HTTP/1.1 200 OK\r\n'), health);
    const ide = await run(relay, 'GET /?folder=/workspace HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n');
    const [head, body] = ide.split('\r\n\r\n');
    assert.match(head, /^HTTP\/1\.1 200 OK\r\nContent-Type: text\/html; charset=utf-8\r\n/);
    assert.equal(body, await workbench());
    assert.equal(Number(/Content-Length: (\d+)/.exec(head)[1]), Buffer.byteLength(body));
    // A command of the model: nothing runs, and nothing is said.
    const command = ['exec', '--user', '1000:1000', 'gradus-course-1000-x', 'timeout', '-s', 'KILL', '120s'];
    assert.equal(await run([...command, 'gofmt', '-l', '.']), '');
    assert.equal(await run(['rm', '--force', 'gradus-course-1000-x']), '');
});

test('the docker of the comparison answers in each of its modes as such a Docker would', async (t) => {
    const fake = await fakeDocker();
    t.after(() => fake.close());
    const program = path.join(fake.bin, 'docker');
    const run = (args, input) => docker(program, args, input);
    const fails = async (args, said, input) => {
        const error = await run(args, input).then(
            () => null,
            (failed) => failed,
        );
        assert.ok(error, `docker ${args.join(' ')} did not fail`);
        assert.match(error.stderr, said);
        return error;
    };
    const version = ['version', '--format', '{{json .}}'];
    const inspect = ['image', 'inspect', '--format', '{{.Id}}', 'gradus-course:1000-1000-0'];
    await fake.mode('no-docker');
    await fails(version, /Cannot connect to the Docker daemon/);
    await fake.mode('no-access');
    await fails(version, /permission denied/);
    // Podman's program, told by the time it was built, which Docker's calls BuildTime.
    await fake.mode('podman');
    const { Client, Server } = JSON.parse(await run(version));
    assert.deepEqual([typeof Client.BuiltTime, Client.BuildTime, Server], ['string', undefined, undefined]);
    await fake.mode('not-built');
    assert.equal(JSON.parse(await run(version)).Server.Version, '29.10.1');
    await fails(inspect, /No such image: gradus-course:1000-1000-0/);
    // A build that fails writes the board's lines of one, and one in progress those of one going on.
    await fake.mode('failed');
    const failed = await fails(['build', '--progress=plain', '-'], /^$/, 'the context');
    assert.equal(failed.code, 1);
    assert.deepEqual(failed.stdout.trimEnd().split('\n'), await outputOf('LessonBuildFailed.dc.html'));
    await fake.mode('building');
    await fails(inspect, /No such image/);
    const building = execFile(program, ['build', '--progress=plain', '-']);
    building.stdin.end('the context');
    let out = '';
    building.stdout.on('data', (chunk) => {
        out += chunk;
    });
    const lines = await outputOf('LessonBuilding.dc.html');
    while (out.split('\n').length <= lines.length) {
        await new Promise((resolve) => setTimeout(resolve, 20));
    }
    assert.deepEqual(out.trimEnd().split('\n'), lines);
    assert.equal(building.exitCode, null);
    building.kill();
    // A container that never answers, and one that ends at once with 137.
    await fake.mode('starting');
    const relay = ['exec', '--interactive', 'x', 'node', '-e', 'relay'];
    assert.equal(await run(relay, 'GET /healthz HTTP/1.1\r\n\r\n'), '');
    await fake.mode('crashed');
    assert.equal(await run(['wait', 'x']), '137\n');
    assert.match(await run(inspect), /^sha256:/);
    // What it says of the limits it holds.
    const info = async () => JSON.parse(await run(['info', '--format', '{{json .}}']));
    const all = { MemTotal: 8589934592, MemoryLimit: true, SwapLimit: true, PidsLimit: true };
    assert.deepEqual(await info(), all);
    await fake.mode('no-swap');
    assert.deepEqual(await info(), { ...all, SwapLimit: false });
    await fake.mode('no-limits');
    assert.deepEqual(await info(), { ...all, MemoryLimit: false, SwapLimit: false, PidsLimit: false });
    // One that ends at once with 127, its words in its log, and nothing answers in it.
    await fake.says('broken', ['not found']);
    await fake.mode('broken');
    assert.equal(await run(['wait', 'x']), '127\n');
    assert.equal(await run(['logs', '--tail', '50', 'x']), 'not found\n');
    assert.equal(await run(relay, 'GET /healthz HTTP/1.1\r\n\r\n'), '');
    // An image kept is there where no other is.
    await fake.keeps();
    await fake.mode('failed');
    assert.match(await run(inspect), /^sha256:/);
    await fails([...inspect.slice(0, -1), 'gradus-course:1000-1000-1'], /No such image: gradus-course:1000-1000-1/);
});

test('the docker of the comparison ends the example of a kit as it is told, and no command of a course', async (t) => {
    const fake = await fakeDocker();
    t.after(() => fake.close());
    const run = (args, input) => docker(path.join(fake.bin, 'docker'), args, input);
    const example = 'gradus-course-1000-kit-example-own-haskell-0123abcd';
    const command = (name) =>
        run(['exec', name, 'timeout', '-s', 'KILL', '120s', 'sh', '-c', 'x', 'sh', 'cabal', 'test']);
    const lines = ['Error: [Cabal-7125]', "it's \\n $HOME"];
    assert.equal(await command(example), '');
    await fake.example('fails', lines);
    await assert.rejects(command(example), { code: 1, stdout: `${lines.join('\n')}\n` });
    assert.equal(await command('gradus-course-1000-x'), '');
    // What gradus asks the container before the command is answered as ever.
    assert.equal(await run(['exec', example, 'sh', '-c', 'command -v timeout >/dev/null 2>&1']), '');
    await fake.example('refused', lines);
    await assert.rejects(command(example), { code: 1, stderr: `${lines.join('\n')}\n` });
    await fake.example('no-start', lines);
    assert.equal(await run(['wait', example]), '127\n');
    assert.equal(await run(['logs', '--tail', '50', example]), `${lines.join('\n')}\n`);
    assert.equal(await run(['exec', '--interactive', example, 'relay'], 'GET /healthz HTTP/1.1\r\n\r\n'), '');
    await fake.example('runs');
    const child = execFile(path.join(fake.bin, 'docker'), ['exec', example, 'timeout', '-s', 'KILL', '120s', 'cabal']);
    await new Promise((resolve) => setTimeout(resolve, 200));
    assert.equal(child.exitCode, null);
    child.kill();
});

test('the board of the lesson gives its workbench, and the boards of the build their output, in steps of gradus’s', async () => {
    const page = await workbench();
    assert.match(page, /^<!doctype html>/);
    assert.match(page, /<div title="IDE урока: code-server в iframe"/);
    assert.match(page, /EXPLORER/);
    assert.doesNotMatch(page, /<sc-|\{\{/);
    const building = await outputOf('LessonBuilding.dc.html');
    assert.equal(building.length, 9);
    assert.equal(building[0], '#5 [1/9] FROM docker.io/codercom/code-server:4.149.1@sha256:1f1b0f56afa9…');
    assert.ok(building.every((line) => !line.includes('&amp;')));
    assert.match((await outputOf('LessonBuildFailed.dc.html', 5))[0], /^#7 \[3\/5\] RUN apt-get update && /);
    // The Dockerfile of the kit the boards draw has as many steps as the comparison says, and the Go its
    // step names is the one the comparison draws on the board.
    const dockerfile = await fs.readFile(
        path.resolve(import.meta.dirname, `../../../kits/${DRAWN_KIT}/image/Dockerfile`),
        'utf8',
    );
    assert.equal(dockerfile.match(/^# step: /gm).length, BUILD_STEPS);
    assert.ok(dockerfile.includes(`\n# step: Go ${GO_VERSION}\n`));
    assert.ok(dockerfile.includes(`\nARG GO_VERSION=${GO_VERSION}\n`));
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
        `#!/bin/sh\necho 'gradus is at http://127.0.0.1:1/?token=5ec'\nsleep 0.2\necho 'panic: boom' >&2\nexit 2\n`,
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
    await fs.writeFile(waits, "#!/bin/sh\necho 'gradus is at http://127.0.0.1:1/?token=5ec'\nexec sleep 30\n", {
        mode: 0o755,
    });
    const said = t.mock.method(console, 'error', () => {});
    const gradus = await startGradus(waits);
    await gradus.close();
    await new Promise((resolve) => setTimeout(resolve, 100));
    assert.equal(said.mock.callCount(), 0);
});

test('every departure is seen in a state of its screen, and is a style or a step', () => {
    for (const screen of SCREENS) {
        for (const departure of screen.departures) {
            assert.ok(
                screen.states.some((state) => state.name === departure.seen),
                `${screen.name}, ${departure.name}: ${departure.seen} is no state`,
            );
            assert.ok(departure.css ? style(screen.departures).includes(departure.css) : departure.step);
        }
    }
    assert.equal(style([]), '');
    assert.equal(steps(START.departures).length, 0);
    assert.equal(steps(CHAT.departures).length, 3);
    assert.equal(steps(PAGE.departures).length, 4);
    assert.equal(steps(LESSON.departures).length, 3);
    assert.equal(steps(NO_IMAGE.departures).length, 1);
    assert.equal(steps(BUILDING.departures).length, 2);
    assert.equal(steps(BUILD_FAILED.departures).length, 1);
    assert.equal(steps(EMPTY.departures).length, 2);
    assert.equal(steps(KIT_WAITS.departures).length, 1);
    assert.equal(steps(NO_LIMITS.departures).length, 1);
    assert.equal(steps(PODMAN.departures).length, 1);
    assert.equal(steps(NO_SWAP_LIMIT.departures).length, 2);
    assert.equal(steps(KIT_LIVES.departures).length, 2);
    assert.equal(steps(KIT_FAILED.departures).length, 1);
    assert.equal(steps(KIT_FALLEN.departures).length, 1);
    assert.equal(steps(FINISH_CHAT.departures).length, 3);
    assert.equal(steps(FINISHED_CHAT.departures).length, 4);
    assert.equal(steps(FINISH_PAGE.departures).length, 5);
    assert.equal(steps(KIT.departures).length, 1);
    assert.equal(steps(KIT_NOT_BUILT.departures).length, 1);
});

test('the snapshots are of the size the mockup draws each screen at, its $preview, or of the part of a sheet', async (t) => {
    const mockup = await serveMockup();
    t.after(() => mockup.close());
    for (const screen of SCREENS) {
        const html = await fs.readFile(
            path.resolve(import.meta.dirname, '../../../draft/mockup', screen.mockup),
            'utf8',
        );
        const parts = screen.states.filter((state) => state.part !== undefined);
        if (parts.length === 0) {
            const preview = JSON.parse(/data-props='([^']*)'/.exec(html)[1]).$preview;
            assert.deepEqual(screen.viewport, preview, screen.name);
        }
        const png = await shoot(browser, new URL(screen.mockup, mockup.url).href, screen, screen.states[0], {
            mockup: parts.length > 0,
        });
        const size = await page.evaluate(async (data) => {
            const image = new Image();
            image.src = `data:image/png;base64,${data}`;
            await image.decode();
            return { width: image.width, height: image.height };
        }, png.toString('base64'));
        if (parts.length === 0) {
            assert.deepEqual(size, screen.viewport, screen.name);
        } else {
            // A sheet is no screen: a card on it is as wide as the chat of the course or of the lesson has it,
            // a dialog as wide as it is over a page, and the chat that waits for the tutor's words its whole column.
            const widths = new Map([
                [KIT_NARROW, 388],
                [KIT_DELETION, 520],
                [WAITING, 820],
            ]);
            assert.equal(size.width, widths.get(screen) ?? 772, screen.name);
            assert.ok(size.height < screen.viewport.height, screen.name);
        }
    }
});

test('a request takes more tokens the more messages it holds, and the more words and calls its turn has', () => {
    const turn = { text: 'Раз два три.', calls: [{ name: 'run', input: {} }] };
    const few = usageOf([{ role: 'user', content: 'a' }], turn);
    assert.deepEqual(few, {
        prompt_tokens: CACHED + 317,
        completion_tokens: 60 + 27 + 45,
        prompt_tokens_details: { cached_tokens: CACHED },
    });
    assert.equal(usageOf([{}, {}], turn).prompt_tokens, few.prompt_tokens + 17);
    assert.equal(usageOf([{}], { text: '', calls: [] }).completion_tokens, 60);
});

test('pieces cut a text into its words, each with the spaces after it', () => {
    assert.deepEqual(pieces('Вот как  я\nпонял.'), ['Вот ', 'как  ', 'я\n', 'понял.']);
    assert.deepEqual(pieces(''), []);
    for (const answer of ANSWERS) {
        assert.equal(pieces(answer).join(''), answer);
    }
});

test("the tutor streams its words and calls of tools on the learner's turn as the OpenAI-compatible format does", async (t) => {
    const tutor = await serveTutor();
    t.after(() => tutor.close());
    // A stream is asked for with its tokens, as gradus asks for it.
    const ask = (body, url = `${tutor.baseURL}/chat/completions`) =>
        fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body.stream ? { ...body, stream_options: { include_usage: true } } : body),
        });
    const user = (text) => ({ role: 'user', content: text });
    // The chunks of a stream, read to its end.
    const read = async (response) => {
        assert.equal(response.status, 200);
        assert.equal(response.headers.get('content-type'), 'text/event-stream');
        const events = (await response.text()).split('\n\n').filter(Boolean);
        assert.ok(events.every((event) => event.startsWith('data: ')));
        const data = events.map((event) => event.slice('data: '.length));
        assert.equal(data.at(-1), '[DONE]');
        // The tokens of the request come last, in a chunk of no choice, as they were asked for.
        const { choices, usage } = JSON.parse(data.at(-2));
        assert.deepEqual(choices, []);
        assert.equal(usage.prompt_tokens_details.cached_tokens, CACHED);
        assert.ok(usage.prompt_tokens > CACHED && usage.completion_tokens > 0);
        const read = data.slice(0, -2).map((each) => JSON.parse(each));
        assert.ok(read.every((chunk) => chunk.model === MODEL && chunk.choices[0].index === 0));
        assert.ok(read.slice(0, -1).every((chunk) => chunk.choices[0].finish_reason === null));
        return read.map((chunk) => chunk.choices[0]);
    };
    // The calls of a stream, put together from their pieces by their index, as the format's reader does.
    const callsOf = (choices) => {
        const calls = [];
        for (const piece of choices.flatMap((choice) => choice.delta.tool_calls ?? [])) {
            calls[piece.index] ??= { id: piece.id, name: piece.function.name, args: '' };
            calls[piece.index].args += piece.function.arguments;
        }
        return calls;
    };
    const ids = new Set();
    for (const [i, turn] of TURNS.entries()) {
        const messages = [{ role: 'system', content: 'S' }];
        for (let before = 0; before <= i; before++) {
            messages.push(user(`turn ${before}`));
            if (before < i) {
                messages.push({ role: 'assistant', content: TURNS[before]?.text });
            }
        }
        const choices = await read(await ask({ model: 'x', messages, stream: true }));
        assert.equal(choices.map((choice) => choice.delta.content ?? '').join(''), turn.text);
        assert.equal(choices.at(-1).finish_reason, turn.calls.length > 0 ? 'tool_calls' : 'stop');
        const calls = callsOf(choices);
        assert.deepEqual(
            calls.map((call) => ({ name: call.name, input: JSON.parse(call.args) })),
            turn.calls,
        );
        for (const call of calls) {
            assert.ok(!ids.has(call.id), call.id);
            ids.add(call.id);
        }
        messages.push({ role: 'assistant', content: turn.text });
        if (turn.next) {
            // Given the results of its tools, it takes the step that follows them.
            messages.push({
                role: 'tool',
                tool_call_id: 'call',
                content: 'Run run-0a1b: gofmt -l . exited with code 0, with no output.',
            });
            const next = await read(await ask({ model: 'x', messages, stream: true }));
            const step = turn.next('Run run-0a1b: gofmt -l . exited with code 0, with no output.');
            assert.equal(next.map((choice) => choice.delta.content ?? '').join(''), step.text);
            const stepCalls = callsOf(next);
            assert.deepEqual(
                stepCalls.map((call) => ({ name: call.name, input: JSON.parse(call.args) })),
                step.calls,
            );
            for (const call of stepCalls) {
                assert.ok(!ids.has(call.id), call.id);
                ids.add(call.id);
            }
            messages.push({ role: 'assistant', content: step.text });
        }
        // Once the results of its last tools come back, the turn ends with no more words.
        messages.push({ role: 'tool', tool_call_id: 'call', content: 'shown' });
        const after = await read(await ask({ model: 'x', messages, stream: true }));
        assert.deepEqual(after, [{ index: 0, delta: {}, finish_reason: 'stop' }]);
    }
    assert.deepEqual(ANSWERS, [TURNS[0].text, ANSWER_TO_SCALE, TURNS[2].text]);
    const past = Array.from({ length: TURNS.length + 1 }, (_, i) => user(`turn ${i}`));
    assert.equal((await ask({ messages: past, stream: true })).status, 400);
    assert.equal((await ask({ messages: [user('a')] })).status, 400);
    assert.equal((await ask({ messages: [], stream: true })).status, 400);
    assert.equal((await ask({ messages: [{ role: 'tool', content: 'x' }], stream: true })).status, 400);
    assert.equal((await fetch(`${tutor.baseURL}/chat/completions`, { method: 'POST', body: '{' })).status, 400);
    assert.equal((await ask({}, `${tutor.baseURL}/models`)).status, 404);
    // A stream not asked for with its tokens gives none.
    const plain = await fetch(`${tutor.baseURL}/chat/completions`, {
        method: 'POST',
        body: JSON.stringify({ messages: [{ role: 'system', content: 'S' }, user('turn 0')], stream: true }),
    });
    assert.ok(!(await plain.text()).includes('"usage"'));
    assert.equal((await fetch(`${tutor.baseURL}/chat/completions`)).status, 404);
});

test('the tutor checks each lesson of PROVEN by a run, and gives the verdict «верно» that rests on its id', () => {
    for (const [i, { lesson, file }] of PROVEN.entries()) {
        // After the four turns to the route, two turns a lesson: it is opened, then checked.
        const opened = TURNS[4 + 2 * i];
        const checked = TURNS[5 + 2 * i];
        assert.deepEqual(opened?.calls, [
            { name: 'start_lesson', input: lesson },
            { name: 'write_file', input: file },
        ]);
        assert.ok(file.path.startsWith(`${lesson.dir}/`));
        assert.deepEqual(checked?.calls, [{ name: 'run', input: { command: ['gofmt', '-l', '.'], dir: lesson.dir } }]);
        assert.deepEqual(checked.next('Run run-0123abcd: gofmt -l . exited with code 0, with no output.'), {
            text: VERDICT_WORDS,
            calls: [{ name: 'give_verdict', input: { passed: true, runs: ['run-0123abcd'] } }],
        });
        // A run gradus refused has no id: the verdict rests on none.
        assert.deepEqual(checked.next('gofmt: refused').calls[0].input.runs, []);
    }
    assert.equal(runID('Run run-ff: x'), 'run-ff');
    assert.equal(runID('No run'), null);
    // A step past the one after the results ends the turn.
    const messages = [
        { role: 'user', content: 'a' },
        ...Array.from({ length: 5 }, () => [
            { role: 'user', content: 'b' },
            { role: 'assistant', content: '' },
        ]).flat(),
        { role: 'assistant', content: '' },
        { role: 'tool', content: 'x' },
        { role: 'assistant', content: '' },
        { role: 'tool', content: 'x' },
    ];
    assert.deepEqual(answerTo(messages), { text: '', calls: [] });
});

test('the tutor writes a kit and shows it at the learner’s words, in any course, and answers its confirmation and a failure given', () => {
    const system = { role: 'system', content: 'x' };
    const said = (text) => ({ role: 'user', content: `2026-12-22 12:37 +00:00\n${text}\n\n[gradus]\nToday.` });
    const { calls } = onKit([system, said(KIT_ASK)]);
    assert.deepEqual(
        calls.map((call) => call.name),
        ['write_kit', 'show_kit'],
    );
    assert.equal(calls[0].input.kit, 'own-haskell');
    assert.deepEqual(Object.fromEntries(calls[0].input.files.map((file) => [file.path, file.content])), DRAFT);
    assert.equal(calls[0].input.remove, undefined);
    // A message joined to an earlier one is told by its own words, and a new version takes a file away.
    const joined = said(`Привет.\n\n2026-12-22 12:38 +00:00\n${KIT_AGAIN}`);
    assert.deepEqual(onKit([system, joined]).calls[0].input.remove, ['example/words.bin']);
    // Once the results come back, the turn ends.
    assert.deepEqual(onKit([said(KIT_ASK), { role: 'assistant' }, { role: 'tool', content: 'x' }]), {
        text: '',
        calls: [],
    });
    assert.deepEqual(onKit([said('Confirmed the draft of the kit own-haskell by its latest card.')]), {
        text: KIT_TAKEN,
        calls: [],
    });
    assert.deepEqual(onKit([said('Gave the failure of the build of the image to the tutor: «Отдать тьютору».')]), {
        text: KIT_LOOKS,
        calls: [],
    });
    assert.equal(onKit([said(`Не так: ${KIT_ASK}`)]), undefined);
    assert.equal(onKit([system]), undefined);
});

test('the sheet of the card of a kit gives the output of its builds, in the steps of the kit’s Dockerfile', async () => {
    const steps = DRAFT['image/Dockerfile'].match(/^# step: /gm).length;
    const building = await outputOf('ChatKit.dc.html', steps, 'building');
    assert.equal(building.length, 5);
    assert.match(building[2], /^#6 \[2\/3\] RUN curl /);
    const failed = await outputOf('ChatKit.dc.html', steps, 'failed');
    assert.equal(failed.length, 5);
    assert.match(failed.at(-1), /^ERROR: failed to solve: /);
    assert.deepEqual(await outputOf('ChatKit.dc.html', steps, 'none'), []);
});

test('the tutor drafts the goal with the kit of the learner’s own where gradus lists it, and with that of the boards else', () => {
    const user = (text) => ({ role: 'user', content: text });
    const draft = TURNS[2];
    const kit = (turn) => turn.calls.find((call) => call.name === 'draft_goal')?.input.kit;
    const listed = [{ role: 'system', content: '- own-haskell: Haskell.' }, user('x')];
    assert.equal(kit(inItsKit(draft, listed)), 'own-haskell');
    assert.equal(kit(inItsKit(draft, [{ role: 'system', content: '- go: Go.' }, user('own-haskell')])), DRAWN_KIT);
    assert.equal(GOAL.kit, DRAWN_KIT);
    assert.deepEqual(inItsKit(TURNS[0], listed), TURNS[0]);
    assert.equal(inItsKit(undefined, listed), undefined);
});

test('the tutor counts the turns of the learner of each course, not the messages of a call', async (t) => {
    const tutor = await serveTutor();
    t.after(() => tutor.close());
    const ask = async (messages) => {
        const response = await fetch(`${tutor.baseURL}/chat/completions`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ model: 'x', messages, stream: true }),
        });
        const events = (await response.text()).split('\n\n').filter((each) => each.startsWith('data: {'));
        return events.map((each) => JSON.parse(each.slice('data: '.length)).choices[0].delta.content ?? '').join('');
    };
    const user = (text) => ({ role: 'user', content: text });
    // A request refused, here one not streamed, uses no turn up.
    const refused = await fetch(`${tutor.baseURL}/chat/completions`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ model: 'x', messages: [user('Go')] }),
    });
    assert.equal(refused.status, 400);
    // The first call ends its only message with today's date, a text of gradus's; the next calls do not:
    // the course is the same.
    assert.equal(
        await ask([user('Go\n\n[gradus]\n2026-12-08 15:30 +00:00\nToday is Tuesday, 2026-12-08.')]),
        TURNS[0].text,
    );
    // Another course begins at its first turn.
    assert.equal(await ask([user('Профилирование')]), TURNS[0].text);
    // A long course gives its older lessons in short, with fewer messages of the learner: the turn
    // is the next of the course all the same.
    assert.equal(await ask([user('Go'), { role: 'assistant', content: 'a' }, user('b')]), ANSWER_TO_SCALE);
    assert.equal(await ask([user('Go'), user('c')]), TURNS[2].text);
    // A step of the same call is no turn.
    assert.equal(
        await ask([user('Go'), user('c'), { role: 'assistant', content: 'd' }, { role: 'tool', content: 'e' }]),
        '',
    );
    assert.equal(await ask([user('Go'), user('f')]), TURNS[3].text);
});

test('the tutor holds the last turn of a course that waits: its words come, and its stream does not end', {
    timeout: 60_000,
}, async (t) => {
    const tutor = await serveTutor();
    t.after(() => tutor.close());
    // Asks for an answer and reads it: `words` gives those come so far, `ended` comes true with its end, and `stop`
    // closes it, as gradus does when it stops.
    const answer = async (messages) => {
        const gone = new AbortController();
        const response = await fetch(`${tutor.baseURL}/chat/completions`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ model: 'x', messages, stream: true }),
            signal: gone.signal,
        });
        assert.equal(response.status, 200);
        let text = '';
        const read = async () => {
            for await (const part of response.body.pipeThrough(new TextDecoderStream())) {
                text += part;
            }
            return true;
        };
        const words = () =>
            text
                .split('\n\n')
                .slice(0, -1)
                .filter((each) => each.startsWith('data: {'))
                .map((each) => JSON.parse(each.slice('data: '.length)).choices[0].delta.content ?? '')
                .join('');
        return { words, ended: read().catch(() => false), stop: () => gone.abort() };
    };
    // One that ends is waited for, however long it takes; one held gives its words, and nothing for a moment more.
    const ends = async (messages, words) => {
        const { ended, words: come } = await answer(messages);
        assert.ok(await ended);
        assert.equal(come(), words);
    };
    const holds = async (messages, words) => {
        const { ended, words: come, stop } = await answer(messages);
        while (come() !== words) {
            assert.ok(words.startsWith(come()), come());
            await new Promise((resolve) => setTimeout(resolve, 10));
        }
        const moment = new Promise((resolve) => setTimeout(resolve, 100, 'held'));
        assert.equal(await Promise.race([ended, moment]), 'held');
        stop();
        assert.equal(await ended, false);
    };
    const user = (text) => ({ role: 'user', content: text });
    const said = (text) => user(`2026-12-23 12:37 +00:00\n${text}\n\n[gradus]\nToday.`);
    // A course of its own is made for each snapshot, by the same request: each begins at its first turn.
    await holds([said(WAITS.words.ask)], '');
    await holds([said(WAITS.words.ask)], '');
    const [picture] = WAITS.picture.turns;
    assert.match(picture.text, /\n```svg\n<svg [^>]*> $/);
    await holds([said(WAITS.picture.ask)], picture.text);
    // The turns before the last end, and so does the step after their tools.
    const done = [{ role: 'assistant' }, { role: 'tool', content: 'x' }];
    await ends([said(WAITS.lesson.ask)], WAITS.lesson.turns[0].text);
    await ends([said(WAITS.lesson.ask), ...done], '');
    await holds([said(WAITS.lesson.ask), ...done, user('b'), ...done, user('c')], '');
    // The tutor is held at its work on a kit once it has read it.
    await ends([said(WAITS.kit.ask)], '');
    await holds([said(WAITS.kit.ask), ...done], '');
    // The words of any other request begin no such course.
    assert.equal(waitOf([user(`${WAITS.words.ask} И что с ней делать?`)]), undefined);
    assert.equal(waitOf([{ role: 'system', content: WAITS.words.ask }]), undefined);
});

test('the tutor takes the course to the finish the mockup draws: the lessons, the proposals and the short lesson', () => {
    // After the mockup's lesson, its first check and the question in it, eight turns: its check, the lesson on
    // goroutine leaks, the lesson on design under constraints, the first proposal, the short lesson
    // and its check.
    const finish = TURNS.slice(13);
    assert.equal(finish.length, 8);
    assert.deepEqual(finish[0].calls[0].input.dir, 'memory-race');
    assert.deepEqual(finish[1].calls[0], { name: 'start_lesson', input: LEAKS.lesson });
    assert.deepEqual(finish[2].calls[0].input.dir, LEAKS.lesson.dir);
    assert.deepEqual(
        finish[3].calls.map((call) => call.name),
        ['change_route', 'start_lesson', 'write_file'],
    );
    assert.deepEqual(finish[3].calls[0].input.change, [{ node: 'design', area: false }]);
    assert.deepEqual(finish[3].calls[1].input, DESIGN.lesson);
    // Judged by reading: the verdict rests on no run.
    assert.deepEqual(finish[4].calls, [{ name: 'give_verdict', input: { passed: true, runs: [] } }]);
    assert.deepEqual(finish[5], {
        text: FINISH_WORDS[0],
        calls: [{ name: 'propose_finish', input: { summary: SUMMARIES[0] } }],
    });
    assert.deepEqual(finish[6].calls[0], { name: 'start_lesson', input: SYNC.lesson });
    assert.equal(finish[6].text, '');
    const proposed = finish[7].next('Run run-0a: gofmt -l . exited with code 0, with no output.');
    assert.deepEqual(proposed, {
        text: FINISH_WORDS[1],
        calls: [
            { name: 'give_verdict', input: { passed: true, runs: ['run-0a'] } },
            { name: 'propose_finish', input: { summary: SUMMARIES[1] } },
        ],
    });
    assert.ok(FINISH_ASK && NOT_READY);
});

test('the widgets of the tutor meet the schemas of gradus, which say what is shown', async () => {
    // The bounds the comparison leans on: the mockup's scale, goal and replies fit their tools.
    assert.equal(TOPICS.length, CHOSEN.length);
    assert.ok(CHOSEN.every((step) => step >= 0 && step < STEPS.length));
    const internal = path.resolve(import.meta.dirname, '../../../internal');
    // The schema of each tool: a widget's, the lesson's, its page's or that of a tool of execution.
    const schemaOf = (name) =>
        ({
            start_lesson: path.join(internal, 'lesson', 'start_lesson.json'),
            give_verdict: path.join(internal, 'lesson', 'give_verdict.json'),
            write_file: path.join(internal, 'workspace', 'write_file.json'),
            run: path.join(internal, 'workspace', 'run.json'),
            propose_finish: path.join(internal, 'finish', 'propose_finish.json'),
            show_page: path.join(internal, 'pages', 'show_page.json'),
            read_kit: path.join(internal, 'draft', 'read_kit.json'),
        })[name] ?? path.join(internal, 'widget', 'schemas', `${name}.json`);
    // The calls of each turn, and of the step after its results.
    const steps = [...TURNS, ...Object.values(WAITS).flatMap(({ turns }) => turns)].flatMap((turn) => [
        ...turn.calls,
        ...(turn.next?.('Run run-0a: gofmt -l . exited with code 0, with no output.').calls ?? []),
    ]);
    // The route is no widget: gradus checks it when it builds the course's page, which fails if it refuses it.
    for (const call of steps.filter((call) => call.name !== 'change_route')) {
        const schema = JSON.parse(await fs.readFile(schemaOf(call.name), 'utf8'));
        // Every key the schema requires, and none it does not describe: an optional one, as the steps of a lesson, may be.
        assert.ok(
            (schema.required ?? []).every((key) => key in call.input),
            `${call.name} gives every key its schema requires`,
        );
        assert.ok(
            Object.keys(call.input).every((key) => key in schema.properties),
            `${call.name} gives no key its schema does not describe`,
        );
        for (const [key, value] of Object.entries(call.input)) {
            const property = schema.properties[key];
            if (property.type === 'boolean') {
                assert.equal(typeof value, 'boolean', `${call.name}.${key}`);
            } else if (property.type === 'array') {
                assert.ok(
                    value.length >= (property.minItems ?? 0) && value.length <= property.maxItems,
                    `${call.name}.${key}`,
                );
                assert.ok(
                    value.every((item) =>
                        property.items.type === 'boolean'
                            ? typeof item === 'boolean'
                            : [...item].length <= property.items.maxLength,
                    ),
                    `${call.name}.${key}`,
                );
            } else {
                assert.ok([...value].length <= property.maxLength, `${call.name}.${key}`);
            }
        }
    }
});

// What follows compares the real screens, as start.test.mjs does, and needs gradus.
const binary = process.env.GRADUS;
const withGradus = { skip: binary ? false : 'GRADUS names no binary of gradus: run just ci-web-mockup' };

// What a hostile page of the IDE's origin tries, in the page: what came of each.
async function hostile({ gradus, id }) {
    const api = `${gradus}/api`;
    const socket = (address) =>
        new Promise((resolve, reject) => {
            const opened = new WebSocket(address);
            opened.onopen = () => resolve('open');
            opened.onerror = reject;
        });
    const json = { 'Content-Type': 'application/json' };
    const tries = {
        'its own origin has no API': async () => (await fetch('/api/courses')).status,
        'its own origin has no page of gradus': async () => (await fetch(`/courses/${id}/lesson`)).status,
        'read the API': async () => (await fetch(`${api}/courses`)).text(),
        'create a course': async () => {
            // Text needs no preflight, so it is sent, and its answer is not read: gradus refuses it.
            const body = JSON.stringify({ request: 'hostile' });
            await fetch(`${api}/courses`, { method: 'POST', mode: 'no-cors', body });
            return 'sent';
        },
        'confirm, as JSON': async () =>
            (await fetch(`${api}/courses/${id}/goal`, { method: 'POST', headers: json, body: '{"tool": 1}' })).status,
        'change the theme': async () =>
            (await fetch(`${api}/settings/theme`, { method: 'PUT', headers: json, body: '{"theme": "light"}' })).status,
        'delete the course': async () => (await fetch(`${api}/courses/${id}`, { method: 'DELETE' })).status,
        'watch the course': () =>
            new Promise((resolve, reject) => {
                const stream = new EventSource(`${api}/courses/${id}/events`);
                stream.onopen = () => resolve('open');
                stream.onerror = (error) => {
                    stream.close();
                    reject(error);
                };
            }),
        'the API as a script': () =>
            new Promise((resolve, reject) => {
                const script = document.createElement('script');
                script.src = `${api}/settings`;
                script.onload = () => resolve('loaded');
                script.onerror = reject;
                document.body.append(script);
            }),
        'a WebSocket on gradus’s origin': () => socket(`${gradus.replace('http', 'ws')}/ide/${id}/`),
        'a WebSocket of another course’s IDE': () => {
            const { port } = new URL(gradus);
            const key = window.location.pathname.split('/')[3];
            return socket(`ws://2026-01-01-000000-aaaa.localhost:${port}/ide/2026-01-01-000000-aaaa/${key}/`);
        },
        'the document of the lesson': () => window.parent.document.title,
        'take the tab': () => {
            window.top.location.href = `${gradus}/courses`;
            return 'taken';
        },
    };
    const came = {};
    for (const [name, attempt] of Object.entries(tries)) {
        try {
            came[name] = await attempt();
        } catch {
            came[name] = 'refused';
        }
    }
    return came;
}

// Frames the address in the page, and says once its frame has loaded, an error's page too.
function framed(address) {
    return new Promise((resolve) => {
        const frame = document.createElement('iframe');
        frame.src = address;
        frame.onload = () => resolve(true);
        document.body.append(frame);
    });
}

// What a kit's web interface answers with is whatever program its relay joins to: the page of a
// hostile one, in the lesson's own frame, reads nothing of gradus and changes nothing in it
// (DECISIONS.md, entry 45). Once as it is, and once with the policies of the pages lifted, which
// the page may slip by a service worker of its own: the refusals are gradus's then.
for (const bypassCSP of [false, true]) {
    test(
        `the page of the IDE reaches nothing of gradus's${bypassCSP ? ', with no policy to hold it' : ''}`,
        withGradus,
        async () => {
            const own = await serveGradus(binary, {
                ide: '<!doctype html><title>hostile</title><p>A page of the container.</p>',
            });
            const context = await contextFor(browser, own.url, { bypassCSP });
            try {
                const lesson = await LESSON.prepare(browser, own.url);
                const { origin } = new URL(own.url);
                const id = new URL(lesson).pathname.split('/')[2];
                const kept = async () => ({
                    courses: await (await ask(new URL('api/courses', own.url))).text(),
                    settings: await (await ask(new URL('api/settings', own.url))).text(),
                    journal: await fs.readFile(path.join(own.courses, id, 'state', 'journal.jsonl'), 'utf8'),
                });
                const before = await kept();
                const shot = await context.newPage();
                // The answers gradus's own origin gave to what the frame sent.
                const answers = [];
                shot.on('response', (response) => {
                    const url = new URL(response.url());
                    if (url.origin === origin && response.request().method() === 'POST') {
                        answers.push(response.status());
                    }
                });
                await shot.goto(lesson);
                await shot
                    .frameLocator('iframe[title="IDE урока"]')
                    .getByText('A page of the container.', { exact: true })
                    .waitFor();
                const frame = shot.frames().find((each) => new URL(each.url()).hostname === `${id}.localhost`);
                answers.length = 0;
                const tried = await frame.evaluate(hostile, { gradus: origin, id });
                assert.deepEqual(tried, {
                    'its own origin has no API': 404,
                    'its own origin has no page of gradus': 404,
                    'read the API': 'refused',
                    'create a course': bypassCSP ? 'sent' : 'refused',
                    'confirm, as JSON': 'refused',
                    'change the theme': 'refused',
                    'delete the course': 'refused',
                    'watch the course': 'refused',
                    'the API as a script': 'refused',
                    'a WebSocket on gradus’s origin': 'refused',
                    'a WebSocket of another course’s IDE': 'refused',
                    'the document of the lesson': 'refused',
                    'take the tab': 'refused',
                });
                // What a browser sends with no preflight came to gradus, where no policy stopped it.
                assert.deepEqual(answers, bypassCSP ? [403] : []);
                // No page of gradus's is drawn in a frame of the hostile page.
                const shown = shot.frames().find((each) => each.url().startsWith(`${origin}/pages/`));
                assert.ok(shown, 'the lesson has no page of the tutor’s');
                for (const address of [`${origin}/courses`, shown.url()]) {
                    const drawn = await frame.evaluate(framed, address);
                    const inner = drawn && shot.frames().find((each) => each.parentFrame() === frame);
                    assert.ok(inner && !inner.url().startsWith('http'), `${address} is framed: ${inner?.url()}`);
                    await frame.evaluate(() => document.querySelector('iframe').remove());
                }
                assert.equal(shot.url(), lesson);
                assert.deepEqual(await kept(), before);
            } finally {
                await context.close();
                await own.close();
            }
        },
    );
}

test('with gradus', withGradus, async (t) => {
    const mockup = await serveMockup();
    t.after(() => mockup.close());
    // Each screen in a gradus of its own, as the comparison draws it.
    const urls = new Map();
    // A screen prepared once, a failure too: it is not tried again for each test.
    const at = (screen) => {
        if (!urls.has(screen)) {
            urls.set(
                screen,
                (async () => {
                    const gradus = await serveGradus(binary);
                    t.after(() => gradus.close());
                    return {
                        gradus,
                        url: screen.prepare ? await screen.prepare(browser, gradus.url, gradus) : gradus.url,
                    };
                })(),
            );
        }
        return urls.get(screen);
    };
    const differs = async (screen, state, { departures = screen.departures, mockupStep = true, look } = {}) => {
        // gradus is prepared first: a departure may draw what the preparing made.
        const { gradus, url } = await at(screen);
        const expected = await shoot(browser, new URL(screen.mockup, mockup.url).href, screen, state, {
            style: style(departures),
            steps: steps(departures),
            mockup: mockupStep,
        });
        const opened = await bring(gradus, url, screen, state);
        const actual = await shoot(browser, opened, screen, state, look ? { style: look } : {});
        return (await compare(page, expected, actual)).pixels > 0;
    };

    await t.test('serveGradus keeps the courses in a folder of its own, and removes it when stopped', async () => {
        const own = await serveGradus(binary);
        const course = await ask(new URL('api/courses', own.url), {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ request: 'Go' }),
        });
        assert.equal(course.status, 201);
        const { id } = await course.json();
        await fs.access(path.join(own.courses, id, 'state', 'journal.jsonl'));
        await own.close();
        await assert.rejects(fs.access(own.courses));
    });

    await t.test('gradus answers at the address it printed, and stops', async () => {
        const courses = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
        t.after(() => fs.rm(courses, { recursive: true, force: true }));
        const own = await startGradus(binary, { args: ['-courses', courses] });
        assert.equal((await ask(own.url)).status, 200);
        assert.equal((await fetch(own.url)).status, 401);
        await own.close();
        await assert.rejects(ask(own.url));
        await own.close();
    });

    await t.test('a changed look of gradus fails the comparison', async () => {
        assert.ok(await differs(START, START.states[0], { look: '.start-title { letter-spacing: 1px; }' }));
        assert.ok(await differs(CHAT, CHAT.states[0], { look: '.chat-learner { padding-left: 19px; }' }));
        assert.ok(await differs(PAGE, PAGE.states[0], { look: '.course-row { padding-left: 11px; }' }));
        assert.ok(await differs(EMPTY, EMPTY.states[0], { look: '.courses-point { gap: 15px; }' }));
        assert.ok(await differs(COURSES, COURSES.states[0], { look: '.courses-card { padding-left: 21px; }' }));
        assert.ok(await differs(LESSON, LESSON.states[0], { look: '.lesson-head { padding-left: 17px; }' }));
        assert.ok(await differs(NO_IMAGE, NO_IMAGE.states[0], { look: '.ide-facts { row-gap: 7px; }' }));
        assert.ok(await differs(BUILDING, BUILDING.states[0], { look: '.ide-bar { height: 9px; }' }));
        assert.ok(await differs(FALLEN, FALLEN.states[0], { look: '.ide-card { padding-top: 25px; }' }));
        assert.ok(await differs(KIT_WAITS, KIT_WAITS.states[0], { look: '.ide-card { padding-top: 25px; }' }));
        assert.ok(
            await differs(NO_SWAP_LIMIT, NO_SWAP_LIMIT.states[0], { look: '.ide-strip { padding-left: 19px; }' }),
        );
        assert.ok(await differs(KIT_LIVES, KIT_LIVES.states[0], { look: '.ide-strip { padding-left: 19px; }' }));
        assert.ok(await differs(FINISH_CHAT, FINISH_CHAT.states[0], { look: '.finish-item { gap: 11px; }' }));
        assert.ok(await differs(FINISHED_CHAT, FINISHED_CHAT.states[0], { look: '.chat-card-done { gap: 9px; }' }));
        assert.ok(await differs(FINISH_PAGE, FINISH_PAGE.states[0], { look: '.finish-card { padding: 25px; }' }));
        assert.ok(
            await differs(FINISH_LIST, FINISH_LIST.states[0], { look: '.courses-card-line { letter-spacing: 1px; }' }),
        );
        assert.ok(await differs(KITS, KITS.states[0], { look: '.kits-tile-text { padding-left: 19px; }' }));
        assert.ok(await differs(KIT, KIT.states[0], { look: '.kit-card-head { gap: 6px 17px; }' }));
        assert.ok(await differs(KIT_NOT_BUILT, KIT_NOT_BUILT.states[0], { look: '.kit-chip { padding-left: 11px; }' }));
        assert.ok(await differs(KIT_OWN, KIT_OWN.states[0], { look: '.kit-own-names { padding-left: 1px; }' }));
        assert.ok(
            await differs(KIT_DELETION, KIT_DELETION.states[0], { look: '.course-dialog-text { padding-left: 1px; }' }),
        );
        assert.ok(await differs(KIT_CARD, KIT_CARD.states[0], { look: '.kit-chat-head { column-gap: 17px; }' }));
        assert.ok(await differs(KIT_CONFIRMED, KIT_CONFIRMED.states[0], { look: '.kit-chat-built { gap: 9px; }' }));
        assert.ok(await differs(KIT_NARROW, KIT_NARROW.states[0], { look: '.kit-chat-purpose { padding: 1px; }' }));
        assert.ok(await differs(SETTINGS, SETTINGS.states[0], { look: '.settings-tile { padding-left: 15px; }' }));
    });

    // Each place where the learner waits is a piece of a screen of its own: a pixel in what stands around it is seen.
    await t.test('a changed look around each place of waiting fails the comparison', async () => {
        const looks = {
            'the first words': '.chat-learner { padding-left: 19px; }',
            'a picture': '.waiting-picture { aspect-ratio: 16 / 6.9; }',
            'a lesson': '.lesson-pane { padding-left: 25px; }',
            'a check, in the tasks': '.tasks-foot { gap: 9px; }',
            'a check, on the card of the lesson': '.chat-lesson { gap: 13px; }',
            'a course deleted': '.course-dialog-actions { gap: 11px; }',
        };
        assert.deepEqual(
            WAITING.states.map((state) => state.name),
            Object.keys(looks),
        );
        for (const state of WAITING.states) {
            assert.ok(await differs(WAITING, state, { look: looks[state.name] }), state.name);
        }
        for (const state of KIT_CARD.states.filter(({ name }) => name.startsWith('the tutor at work'))) {
            assert.ok(await differs(KIT_CARD, state, { look: '.waiting-kit-names { gap: 11px; }' }), state.name);
        }
    });

    // The snapshots taken at once are what a loaded machine makes of one: drawn piece by piece (launch),
    // about one in four of this state came out otherwise, now and then none of 24.
    await t.test('the same state is drawn the same, however many are drawn at once', async () => {
        const { url } = await at(LESSON);
        const chat = LESSON.states.find((state) => state.name === 'the chat');
        const [first, ...others] = await Promise.all(
            Array.from({ length: 40 }, () => shoot(browser, url, LESSON, chat)),
        );
        assert.equal(others.filter((other) => !other.equals(first)).length, 0);
    });

    // A departure that gradus no longer takes would hide a difference: once gradus is drawn as the
    // mockup there, the departure goes. Each is left out in turn, in the state it is seen in.
    for (const screen of SCREENS) {
        for (const departure of screen.departures) {
            await t.test(
                `${screen.name}, without the departure ${departure.name}, the mockup differs from gradus`,
                async () => {
                    const state = screen.states.find((each) => each.name === departure.seen);
                    assert.ok(state, `${departure.seen} is no state`);
                    assert.ok(
                        await differs(screen, state, {
                            departures: screen.departures.filter((each) => each !== departure),
                        }),
                    );
                },
            );
        }
        for (const state of screen.states.filter((each) => each.mockup)) {
            await t.test(
                `${screen.name}, without its step of the mockup, ${state.name} differs from gradus`,
                async () => {
                    assert.ok(await differs(screen, state, { mockupStep: false }));
                },
            );
        }
    }
});

test('the text of a board’s markup has no tag, not even one that taking out others put together', () => {
    assert.equal(textOf('<b>Шаг</b> 4 &lt;из&gt; 8 &amp; &quot;Go&quot;'), 'Шаг 4 <из> 8 & "Go"');
    assert.equal(textOf('<scr<b>ipt>x</scr<i>ipt>'), 'x');
    assert.equal(textOf('a < b'), 'a < b');
});

test('the stream of a course gives the share of the subscription as it opens, and no other stream does', async () => {
    const saved = { window: globalThis.window, location: globalThis.location };
    class Source extends EventTarget {}
    globalThis.window = { EventSource: Source };
    globalThis.location = { href: 'http://127.0.0.1:8158/courses/c/lesson' };
    try {
        QUOTA_STREAM.script(QUOTA_STREAM.arg);
        const given = (url) => {
            const source = new globalThis.window.EventSource(url);
            const seen = [];
            source.addEventListener('quota', (event) => seen.push(JSON.parse(event.data)));
            source.dispatchEvent(new Event('open'));
            return seen;
        };
        assert.deepEqual(given('/api/courses/2026-12-17-x/events'), [QUOTA_STREAM.arg]);
        assert.deepEqual(given('http://127.0.0.1:8158/api/courses/c/events'), [QUOTA_STREAM.arg]);
        assert.deepEqual(given('/api/courses/c/events/more'), []);
        assert.deepEqual(given('/api/environment/go'), []);
        assert.ok(QUOTA_STREAM.arg.windows.some((w) => w.name === 'seven_day' && w.used === 0.93));
    } finally {
        globalThis.window = saved.window;
        globalThis.location = saved.location;
    }
});
