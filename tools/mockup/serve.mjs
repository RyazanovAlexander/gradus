#!/usr/bin/env node
// Serves the interface mockup of draft/mockup/ to a browser on this machine: `just mockup`.
//
//   /                 a list of the screens, by canvas.json
//   /<Name>.dc.html   a screen, as the file is
//   /canvas.json      the canvas's index
//   /support.js       gradus's own runtime, runtime.js, which every screen names in its head
//   /kits.js          the kits of the repository, kits/, as DC_KITS, which the board of the kits names
//                     in its head and draws a tile of each of (DECISIONS.md, entries 23 and 41)
//
// It listens on 127.0.0.1 alone, answers only a request addressed to this machine by its name,
// takes no package and serves these files and nothing else. The kits it reads by Go: the program
// tools/mockup/kits prints them as gradus reads them, so that the board and gradus share one reader.

import { execFile } from 'node:child_process';
import http from 'node:http';
import { realpathSync } from 'node:fs';
import fs from 'node:fs/promises';
import net from 'node:net';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));

export const MOCKUP = path.resolve(HERE, '../../draft/mockup');
export const RUNTIME = path.join(HERE, 'runtime.js');
const REPOSITORY = path.resolve(HERE, '../..');
export const PORT = 8157;

const HTML = 'text/html; charset=utf-8';
const JSON_TYPE = 'application/json; charset=utf-8';
const SCRIPT = 'text/javascript; charset=utf-8';
const TEXT = 'text/plain; charset=utf-8';

// The name of a screen's file: one segment, so no path leads out of the folder.
const SCREEN = /^[A-Za-z0-9_-]+\.dc\.html$/;

function escape(text) {
    return text
        .replaceAll('&', '&amp;')
        .replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;')
        .replaceAll('"', '&quot;');
}

// The screens of the canvas, { file, title }, in the order of their titles: the numbered ones
// first, by their number.
export async function screens(dir = MOCKUP) {
    const canvas = JSON.parse(await fs.readFile(path.join(dir, 'canvas.json'), 'utf8'));
    return Object.entries(canvas.boards ?? {})
        .filter(([file]) => SCREEN.test(file))
        .map(([file, board]) => ({ file, title: typeof board?.title === 'string' && board.title ? board.title : file }))
        .sort((a, b) => {
            const numbered = Number(/^\d/.test(b.title)) - Number(/^\d/.test(a.title));
            return numbered || a.title.localeCompare(b.title, 'ru', { numeric: true });
        });
}

async function index(dir) {
    const items = (await screens(dir))
        .map(({ file, title }) => `<li><a href="/${escape(file)}">${escape(title)}</a> <code>${escape(file)}</code></li>`)
        .join('\n');
    return `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>gradus — макет интерфейса</title>
<style>
body{margin:0;padding:40px 24px;background:#0F1114;color:#ECEEF1;font:16px/24px system-ui,sans-serif}
main{max-width:720px;margin:0 auto}
h1{margin:0 0 8px;font-size:28px;line-height:36px;font-weight:500}
p{margin:0 0 24px;color:#A3ABB6}
ul{margin:0;padding:0;list-style:none}
li{padding:12px 0;border-top:1px solid #2F353E}
a{color:#F2B866}
code{margin-left:8px;color:#A3ABB6;font-size:13px}
</style>
</head>
<body>
<main>
<h1>gradus — макет интерфейса</h1>
<p>Экраны из draft/mockup/. Ссылки и кнопки внутри экрана ведут дальше по макету.</p>
<ul>
${items}
</ul>
</main>
</body>
</html>
`;
}

// The kits of the repository as JSON, a list of { id, name, purpose: { en, ru }, categories: [{ id,
// name: { en, ru } }], picture }, by Go:
// read anew at each request, since the files change while the mockup is worked on; requests that
// come while it is read share the one reading.
let reading = null;
export function readKits() {
    reading ??= readKitsByGo().finally(() => {
        reading = null;
    });
    return reading;
}

function readKitsByGo() {
    return new Promise((resolve, reject) => {
        execFile('go', ['run', './tools/mockup/kits'], { cwd: REPOSITORY, maxBuffer: 16 << 20 }, (error, stdout, stderr) => {
            if (error) {
                reject(new Error(`the kits could not be read: ${stderr.trim() || error.message}`));
            } else {
                resolve(stdout);
            }
        });
    });
}

// The script that gives the board the kits: the list, checked to be one, as the value of DC_KITS.
async function kitsScript(kits) {
    const list = JSON.parse(await kits());
    if (!Array.isArray(list)) {
        throw new Error('the kits are not a list');
    }
    return `globalThis.DC_KITS = ${JSON.stringify(list)};\n`;
}

// The answer to a request for a path: { status, type, body }.
export async function respond(url, { dir = MOCKUP, runtime = RUNTIME, kits = readKits } = {}) {
    let pathname;
    try {
        // The path is put after an origin, not resolved against one: "//name" stays a path and
        // does not become a host.
        pathname = decodeURIComponent(new URL('http://127.0.0.1' + url).pathname);
    } catch {
        return { status: 400, type: TEXT, body: 'bad request\n' };
    }
    if (pathname === '/') {
        return { status: 200, type: HTML, body: await index(dir) };
    }
    if (pathname === '/support.js') {
        return { status: 200, type: SCRIPT, body: await fs.readFile(runtime) };
    }
    if (pathname === '/kits.js') {
        return { status: 200, type: SCRIPT, body: await kitsScript(kits) };
    }
    const name = pathname.slice(1);
    if (name !== 'canvas.json' && !SCREEN.test(name)) {
        return { status: 404, type: TEXT, body: 'not found\n' };
    }
    try {
        const body = await fs.readFile(path.join(dir, name));
        return { status: 200, type: name === 'canvas.json' ? JSON_TYPE : HTML, body };
    } catch (error) {
        // No such file, a folder of that name, or a name too long to be one: nothing to serve.
        if (error.code === 'ENOENT' || error.code === 'EISDIR' || error.code === 'ENAMETOOLONG') {
            return { status: 404, type: TEXT, body: 'not found\n' };
        }
        throw error;
    }
}

// Whether the Host header names this machine: localhost, in any case and with the dot of the root
// at its end, or a loopback address, with any port, since the editor may forward the port to
// another one. A page of another site whose name an attacker points at 127.0.0.1 sends its own
// name. The rule is that of the server of gradus, internal/server, and their tests share cases.
// Like net.SplitHostPort and net.ParseIP of Go, the port is not read, and an address with a zone,
// ::1%lo, is no address.
export function isLoopbackHost(host = '') {
    let name = host;
    const bracketed = /^\[([^\]]*)\](?::[^:]*)?$/.exec(name);
    if (bracketed) {
        name = bracketed[1];
    } else if (/^[^:]*:[^:]*$/.test(name)) {
        name = name.slice(0, name.indexOf(':'));
    }
    if (name.replace(/\.$/, '').toLowerCase() === 'localhost') {
        return true;
    }
    if (net.isIPv4(name)) {
        return name.startsWith('127.');
    }
    if (!net.isIPv6(name) || name.includes('%')) {
        return false;
    }
    // An IPv6 address has more than one spelling: the URL parser writes it in its shortest. ::1 is
    // loopback, and so is 127.0.0.0/8 written as IPv6, ::ffff:7fxx:xxxx.
    let shortest;
    try {
        shortest = new URL(`http://[${name}]/`).hostname;
    } catch {
        return false;
    }
    return shortest === '[::1]' || /^\[::ffff:7f[0-9a-f]{2}:[0-9a-f]{1,4}\]$/.test(shortest);
}

export function createServer(options) {
    return http.createServer(async (request, response) => {
        let answer;
        if (!isLoopbackHost(request.headers.host)) {
            answer = { status: 421, type: TEXT, body: 'this server answers only at 127.0.0.1 or localhost\n' };
        } else if (request.method !== 'GET' && request.method !== 'HEAD') {
            answer = { status: 405, type: TEXT, body: 'method not allowed\n' };
        } else {
            try {
                answer = await respond(request.url, options);
            } catch (error) {
                console.error(error);
                answer = { status: 500, type: TEXT, body: 'the mockup could not be read\n' };
            }
        }
        response.writeHead(answer.status, {
            'content-type': answer.type,
            // The files change while a mockup is worked on: a reload shows them as they are now.
            'cache-control': 'no-store',
            'x-content-type-options': 'nosniff',
        });
        response.end(request.method === 'HEAD' ? undefined : answer.body);
    });
}

// The port of the arguments: `--port N` or `--port=N`, PORT without it. 0 leaves the choice of a
// free port to the system; the program says which it got.
export function port(args) {
    let value = String(PORT);
    for (let i = 0; i < args.length; i++) {
        if (args[i] === '--port') {
            value = args[i + 1] ?? '';
            i++;
        } else if (args[i].startsWith('--port=')) {
            value = args[i].slice('--port='.length);
        } else {
            throw new Error(`unknown argument ${args[i]}: the one argument is --port N`);
        }
    }
    const number = Number(value);
    if (!/^\d+$/.test(value) || number > 65535) {
        throw new Error(`--port takes a number from 0 to 65535, not "${value}"`);
    }
    return number;
}

// Whether this file is the program being run, not a module another one imports. Node gives a
// module its real path, so the path it was started by is made real too: a symbolic link on the
// way to the repository does not hide that it is the program.
function isProgram() {
    try {
        return realpathSync(process.argv[1]) === fileURLToPath(import.meta.url);
    } catch {
        return false;
    }
}

if (isProgram()) {
    let listenOn;
    try {
        listenOn = port(process.argv.slice(2));
    } catch (error) {
        console.error(error.message);
        process.exit(2);
    }
    const server = createServer();
    server.on('error', (error) => {
        console.error(error.code === 'EADDRINUSE' ? `port ${listenOn} is taken: choose another with --port N` : error.message);
        process.exit(1);
    });
    server.listen(listenOn, '127.0.0.1', () => {
        console.log(`The mockup is at http://127.0.0.1:${server.address().port}/ — Ctrl+C stops it.`);
    });
    // Ctrl+C is how it is stopped, so it is no failure: it leaves with 0.
    for (const signal of ['SIGINT', 'SIGTERM']) {
        process.on(signal, () => {
            server.closeAllConnections();
            server.close(() => process.exit(0));
        });
    }
}
