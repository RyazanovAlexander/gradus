// The tests of serve.mjs: what it serves, and that it serves nothing else.

import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import fs from 'node:fs/promises';
import http from 'node:http';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

import vm from 'node:vm';

import { MOCKUP, PORT, RUNTIME, createServer, isLoopbackHost, port, readKits, respond, screens } from '../serve.mjs';

const SERVE = fileURLToPath(new URL('../serve.mjs', import.meta.url));

// A folder shaped as draft/mockup/, with a secret beside it that no request may reach.
async function fixture(t) {
    const base = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-mockup-'));
    t.after(() => fs.rm(base, { recursive: true, force: true }));
    const dir = path.join(base, 'mockup');
    await fs.mkdir(dir);
    await fs.writeFile(path.join(base, 'secret.dc.html'), 'secret');
    await fs.writeFile(path.join(dir, 'README.md'), 'readme');
    await fs.writeFile(path.join(dir, 'One.dc.html'), '<p>one</p>');
    await fs.writeFile(path.join(dir, 'Two.dc.html'), '<p>two</p>');
    await fs.writeFile(
        path.join(dir, 'canvas.json'),
        JSON.stringify({
            boards: {
                'Two.dc.html': { title: 'Каталог <b>&"наборов"' },
                'Ten.dc.html': { title: '10 · Десятый' },
                'One.dc.html': { title: '2 · Второй' },
                'Bare.dc.html': {},
                'Null.dc.html': null,
                'Num.dc.html': { title: 2026 },
                '../secret.dc.html': { title: 'outside' },
                'notes.txt': { title: 'not a screen' },
            },
        }),
    );
    return { dir, runtime: RUNTIME, kits: async () => JSON.stringify(KITS) };
}

// The kits of a fixture: the board draws a tile for each.
const KITS = [
    { id: 'abacus', name: 'Abacus', purpose: { en: 'Beads.', ru: 'Счёты.' }, categories: [{ id: 'arithmetic', name: { en: 'Arithmetic', ru: 'Арифметика' } }], picture: 'data:image/svg+xml;base64,PHN2Zy8+' },
    { id: 'go', name: 'Go', purpose: { en: 'Go.', ru: 'Курсы по Go.' }, categories: [{ id: 'languages', name: { en: 'Programming languages', ru: 'Языки программирования' } }], picture: 'data:image/svg+xml;base64,PHN2Zy8+' },
];

// The value a script of kits gives DC_KITS, run as a browser runs it.
function kitsOf(script) {
    const context = { globalThis: {} };
    context.globalThis = context;
    vm.runInNewContext(String(script), context);
    // Made in another realm: its objects are compared by their JSON.
    return JSON.parse(JSON.stringify(context.DC_KITS));
}

test('screens lists the boards of the canvas, the numbered ones first', async (t) => {
    const options = await fixture(t);
    assert.deepEqual(await screens(options.dir), [
        { file: 'One.dc.html', title: '2 · Второй' },
        { file: 'Ten.dc.html', title: '10 · Десятый' },
        { file: 'Two.dc.html', title: 'Каталог <b>&"наборов"' },
        { file: 'Bare.dc.html', title: 'Bare.dc.html' },
        { file: 'Null.dc.html', title: 'Null.dc.html' },
        { file: 'Num.dc.html', title: 'Num.dc.html' },
    ]);
});

test('every board of the real canvas is a file of draft/mockup', async () => {
    const list = await screens();
    assert.ok(list.length > 0);
    for (const { file } of list) {
        await fs.access(path.join(MOCKUP, file));
    }
});

test('/ lists the screens with their titles escaped', async (t) => {
    const answer = await respond('/', await fixture(t));
    assert.equal(answer.status, 200);
    assert.equal(answer.type, 'text/html; charset=utf-8');
    assert.match(answer.body, /<a href="\/One\.dc\.html">2 · Второй<\/a>/);
    assert.match(answer.body, /Каталог &lt;b&gt;&amp;&quot;наборов&quot;/);
    assert.equal(answer.body.includes('secret'), false);
    assert.equal(answer.body.includes('notes.txt'), false);
});

test('/support.js is the runtime', async (t) => {
    const answer = await respond('/support.js', await fixture(t));
    assert.equal(answer.status, 200);
    assert.equal(answer.type, 'text/javascript; charset=utf-8');
    assert.deepEqual(answer.body, await fs.readFile(RUNTIME));
});

test('/kits.js gives the board the kits as DC_KITS, in their order', async (t) => {
    const answer = await respond('/kits.js', await fixture(t));
    assert.equal(answer.status, 200);
    assert.equal(answer.type, 'text/javascript; charset=utf-8');
    assert.deepEqual(kitsOf(answer.body), KITS);
});

test('/kits.js fails on kits that cannot be read or are not a list, as an error of the server', async (t) => {
    const options = await fixture(t);
    await assert.rejects(respond('/kits.js', { ...options, kits: async () => Promise.reject(new Error('no go')) }), /no go/);
    await assert.rejects(respond('/kits.js', { ...options, kits: async () => '{"id": "go"}' }), /the kits are not a list/);
    await assert.rejects(respond('/kits.js', { ...options, kits: async () => 'globalThis.x = 1' }), SyntaxError);
});

// The kits of the repository, read by Go as gradus reads them: each with its words and its picture.
test('readKits reads the kits of the repository by Go', async () => {
    const kits = JSON.parse(await readKits());
    assert.ok(kits.length > 0);
    for (const kit of kits) {
        assert.match(kit.id, /^[a-z][a-z0-9-]*$/);
        assert.ok(kit.name && kit.purpose.en && kit.purpose.ru, kit.id);
        assert.ok(kit.categories.length > 0 && kit.categories.every((c) => c.id && c.name.en && c.name.ru), kit.id);
        assert.match(kit.picture, /^data:image\/svg\+xml;base64,/, kit.id);
    }
    assert.deepEqual(
        kits.map((kit) => kit.id),
        kits.map((kit) => kit.id).toSorted(),
    );
});

test('readKits shares one reading among the requests that come while it is read', async () => {
    const [one, two] = [readKits(), readKits()];
    assert.equal(one, two);
    assert.equal(await one, await two);
    const three = readKits();
    assert.notEqual(three, one);
    await three;
});

test('a screen and the canvas are served as the files are', async (t) => {
    const options = await fixture(t);

    const screen = await respond('/One.dc.html?x=1#y', options);
    assert.equal(screen.status, 200);
    assert.equal(screen.type, 'text/html; charset=utf-8');
    assert.equal(String(screen.body), '<p>one</p>');

    const canvas = await respond('/canvas.json', options);
    assert.equal(canvas.status, 200);
    assert.equal(canvas.type, 'application/json; charset=utf-8');
    assert.equal(JSON.parse(canvas.body).boards['One.dc.html'].title, '2 · Второй');
});

test('nothing else is served', async (t) => {
    const options = await fixture(t);
    const paths = [
        '/README.md',
        '/Missing.dc.html',
        '/../secret.dc.html',
        '/..%2Fsecret.dc.html',
        '/%2e%2e/secret.dc.html',
        '/%2e%2e%2fsecret.dc.html',
        '/..%5Csecret.dc.html',
        '/sub/One.dc.html',
        '//One.dc.html',
        '/One.dc.html/',
        '/One.dc.html%00.txt',
        '/.dc.html',
        '/support.js/',
        '/kits.js/',
        '/kits.json',
        '/runtime.js',
        '/serve.mjs',
    ];
    for (const one of paths) {
        const answer = await respond(one, options);
        assert.equal(answer.status, 404, one);
        assert.equal(String(answer.body).includes('secret'), false, one);
    }
});

test('a path that cannot be decoded is a bad request', async (t) => {
    assert.equal((await respond('/%E0%A4%A', await fixture(t))).status, 400);
});

test('the server answers GET and HEAD, with nothing kept by the browser', async (t) => {
    const server = createServer(await fixture(t));
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    t.after(() => server.close());
    const base = `http://127.0.0.1:${server.address().port}`;

    const page = await fetch(`${base}/One.dc.html`);
    assert.equal(page.status, 200);
    assert.equal(page.headers.get('content-type'), 'text/html; charset=utf-8');
    assert.equal(page.headers.get('cache-control'), 'no-store');
    assert.equal(page.headers.get('x-content-type-options'), 'nosniff');
    assert.equal(await page.text(), '<p>one</p>');

    const head = await fetch(`${base}/One.dc.html`, { method: 'HEAD' });
    assert.equal(head.status, 200);
    assert.equal(await head.text(), '');

    const post = await fetch(`${base}/One.dc.html`, { method: 'POST', body: 'x' });
    assert.equal(post.status, 405);

    assert.equal((await fetch(`${base}/README.md`)).status, 404);
});

// A GET of a screen at the server's port with the Host header given: fetch would send its own.
function getAt(port, host) {
    return new Promise((resolve, reject) => {
        const request = http.get({ host: '127.0.0.1', port, path: '/One.dc.html', headers: { host } }, (response) => {
            response.resume();
            response.once('end', () => resolve(response.statusCode));
        });
        request.once('error', reject);
    });
}

test('only a request addressed to this machine by its name is answered', async (t) => {
    const server = createServer(await fixture(t));
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    t.after(() => server.close());
    const { port } = server.address();

    // A page of another site whose name an attacker points at 127.0.0.1 sends its own name. The
    // editor may forward the port to another one, so any port of a loopback name is answered.
    const cases = {
        [`127.0.0.1:${port}`]: 200,
        '127.0.0.1': 200,
        [`localhost:${port}`]: 200,
        'localhost:9000': 200,
        'LocalHost:8157': 200,
        'localhost.:8157': 200,
        '[::1]:8157': 200,
        '[::1]': 200,
        '127.1.2.3:8157': 200,
        'example.com:8157': 421,
        'example.com': 421,
        'localhost.evil': 421,
        '127.0.0.1.evil.com': 421,
        '192.168.1.10': 421,
        '[::2]': 421,
        '[::1%lo]:8157': 421,
        '127.0.0.1:x': 200,
        '[::ffff:127.0.0.1]:8157': 200,
        '[::ffff:10.0.0.1]': 421,
    };
    for (const [host, want] of Object.entries(cases)) {
        assert.equal(await getAt(port, host), want, `Host: ${host}`);
    }
});

test('isLoopbackHost reads every spelling of a loopback name, and nothing else', () => {
    for (const host of ['::1', '[0:0::1]:8157', '[::1]:', 'localhost:', '127.255.255.255', '127.0.0.1:x', '[::ffff:7f00:1]']) {
        assert.equal(isLoopbackHost(host), true, host);
    }
    // No header at all, an empty one, a name with more than one colon, an address with a zone.
    for (const host of [undefined, '', 'a:b:c', '[::1', '::2', '128.0.0.1', '[::1%lo]', '::1%25lo', '[::ffff:808:808]']) {
        assert.equal(isLoopbackHost(host), false, String(host));
    }
});

test('a folder that cannot be read is an error of the server, not a crash', async (t) => {
    const errors = t.mock.method(console, 'error', () => {});
    const server = createServer({ dir: path.join(os.tmpdir(), 'gradus-mockup-none'), runtime: RUNTIME });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    t.after(() => server.close());

    const answer = await fetch(`http://127.0.0.1:${server.address().port}/`);
    assert.equal(answer.status, 500);
    assert.equal(errors.mock.callCount(), 1);
});

test('a name that is a folder, or too long to be a file, is not found', async (t) => {
    const options = await fixture(t);
    await fs.mkdir(path.join(options.dir, 'Folder.dc.html'));
    assert.equal((await respond('/Folder.dc.html', options)).status, 404);
    assert.equal((await respond(`/${'a'.repeat(300)}.dc.html`, options)).status, 404);
});

test('a file that cannot be read for another reason is an error', { skip: process.getuid?.() === 0 && 'root reads every file' }, async (t) => {
    const options = await fixture(t);
    await fs.chmod(path.join(options.dir, 'One.dc.html'), 0o000);
    await assert.rejects(respond('/One.dc.html', options), { code: 'EACCES' });
});

// Runs serve.mjs as a program and gives how it left, with what it wrote to stderr.
function run(program, args) {
    return new Promise((resolve) => {
        const child = spawn(process.execPath, [program, ...args], { stdio: ['ignore', 'ignore', 'pipe'] });
        let stderr = '';
        child.stderr.on('data', (data) => {
            stderr += data;
        });
        child.once('exit', (code) => resolve({ code, stderr }));
    });
}

test('run as a program, it serves the mockup, says where, and Ctrl+C stops it without an error', async (t) => {
    // Port 0: the system chooses a free one, and the program names it.
    const child = spawn(process.execPath, [SERVE, '--port', '0'], { stdio: ['ignore', 'pipe', 'inherit'] });
    t.after(() => child.kill());

    const line = await new Promise((resolve, reject) => {
        child.stdout.once('data', (data) => resolve(String(data)));
        child.once('exit', (code) => reject(new Error(`the server left with ${code}`)));
    });
    const [, base] = /(http:\/\/127\.0\.0\.1:\d+)\//.exec(line);
    assert.notEqual(base, 'http://127.0.0.1:0');

    const index = await fetch(`${base}/`);
    assert.equal(index.status, 200);
    assert.match(await index.text(), /\.dc\.html/);
    assert.equal((await fetch(`${base}/support.js`)).status, 200);

    const left = new Promise((resolve) => child.once('exit', (code, signal) => resolve({ code, signal })));
    child.kill('SIGINT');
    assert.deepEqual(await left, { code: 0, signal: null });
});

test('run as a program with a wrong argument or a taken port, it says why and leaves', async (t) => {
    const wrong = await run(SERVE, ['--port', 'abc']);
    assert.equal(wrong.code, 2);
    assert.match(wrong.stderr, /--port takes a number/);

    const taken = net.createServer();
    await new Promise((resolve) => taken.listen(0, '127.0.0.1', resolve));
    t.after(() => taken.close());
    const busy = await run(SERVE, ['--port', String(taken.address().port)]);
    assert.equal(busy.code, 1);
    assert.match(busy.stderr, /is taken/);
});

test('started through a symbolic link, it is still the program', async (t) => {
    const base = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-mockup-link-'));
    t.after(() => fs.rm(base, { recursive: true, force: true }));
    const link = path.join(base, 'tools');
    await fs.symlink(path.dirname(SERVE), link);

    const wrong = await run(path.join(link, 'serve.mjs'), ['--port', 'abc']);
    assert.equal(wrong.code, 2);
    assert.match(wrong.stderr, /--port takes a number/);
});

test('port reads --port and refuses anything else', () => {
    assert.equal(port([]), PORT);
    assert.equal(port(['--port', '9000']), 9000);
    assert.equal(port(['--port=9001']), 9001);
    assert.equal(port(['--port', '1', '--port=65535']), 65535);
    assert.equal(port(['--port=0']), 0);
    for (const args of [['--port'], ['--port', 'abc'], ['--port', '65536'], ['--port', '-1'], ['--port=8.5'], ['--host', 'x'], ['8157']]) {
        assert.throws(() => port(args), /--port/, args.join(' '));
    }
});
