// The commands, run against a repository of their own in a temporary folder: a lock, licenses.json,
// the installed packages' license files and NOTICE.
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { run } from './main.ts';

const ALLOWED = '--allowed=MIT, ISC,Apache-2.0';

let root: string;

/** The option of the report of the Go libraries, go-report.tsv of the root. */
const go = () => `--go=${join(root, 'go-report.tsv')}`;

const write = (file: string, text: string) => {
    mkdirSync(join(root, file, '..'), { recursive: true });
    writeFileSync(join(root, file), text);
};

const writeLock = (packages: Record<string, object>) =>
    write(
        'package-lock.json',
        JSON.stringify({ lockfileVersion: 3, packages: { '': { name: 'gradus' }, ...packages } }),
    );

const writeExceptions = (exceptions: object[]) => write('licenses.json', JSON.stringify({ exceptions }));

beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), 'gradus-licenses-'));
    writeLock({
        'node_modules/react': { version: '19.0.0', license: 'MIT' },
        'node_modules/vite': { version: '8.0.0', license: 'MIT', dev: true },
        'node_modules/tool': { version: '1.0.0', license: 'MPL-2.0', dev: true },
    });
    writeExceptions([{ name: 'tool', license: 'MPL-2.0', reason: 'a tool of development' }]);
    write('node_modules/react/LICENSE', 'MIT License\n\nCopyright React\n');
    write('node_modules/react/README.md', 'not a license\n');
    write('gomod/LICENSE', 'BSD License\n\nCopyright The Go Authors\n');
    write('go-report.tsv', `golang.org/x/sync/errgroup\tv0.20.0\tBSD-3-Clause\t${join(root, 'gomod/LICENSE')}\n`);
});

afterEach(() => {
    rmSync(root, { recursive: true, force: true });
});

describe('notice', () => {
    it('writes NOTICE of the packages that ship, with their license texts', () => {
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const notice = readFileSync(join(root, 'NOTICE'), 'utf8');
        expect(notice).toContain('react 19.0.0 — MIT');
        expect(notice).toContain('Copyright React');
        expect(notice).not.toContain('vite');
        expect(notice).not.toContain('not a license');
    });

    it('gives the notices a package ships after its license, its kept text too', () => {
        write('node_modules/react/NOTICE.md', '# Third-party notices\n\nBSD 3-Clause, Copyright Others\n');
        write('node_modules/react/notice', 'More notices\n');
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const notice = readFileSync(join(root, 'NOTICE'), 'utf8');
        const at = (text: string) => notice.indexOf(text);
        expect(at('Copyright React')).toBeGreaterThan(-1);
        expect(at('BSD 3-Clause, Copyright Others')).toBeGreaterThan(at('Copyright React'));
        expect(at('More notices')).toBeGreaterThan(at('BSD 3-Clause, Copyright Others'));

        // A package that ships no license file has its notices after the text licenses.json keeps.
        rmSync(join(root, 'node_modules/react/LICENSE'));
        write('texts/react.txt', 'MIT License, kept\n');
        write(
            'licenses.json',
            JSON.stringify({
                exceptions: [{ name: 'tool', license: 'MPL-2.0', reason: 'a tool of development' }],
                texts: [
                    {
                        name: 'react',
                        version: '19.0.0',
                        license: 'MIT',
                        file: 'texts/react.txt',
                        reason: 'none shipped',
                    },
                ],
            }),
        );
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const kept = readFileSync(join(root, 'NOTICE'), 'utf8');
        expect(kept.indexOf('BSD 3-Clause, Copyright Others')).toBeGreaterThan(kept.indexOf('MIT License, kept'));
    });

    it('gives the notices a Go library ships beside its license after it', () => {
        write('gomod/NOTICE', 'Copyright Canonical\n');
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const notice = readFileSync(join(root, 'NOTICE'), 'utf8');
        expect(notice.indexOf('Copyright Canonical')).toBeGreaterThan(notice.indexOf('Copyright The Go Authors'));
        expect(notice.indexOf('Copyright Canonical')).toBeLessThan(notice.indexOf('react 19.0.0'));
    });

    it('names the Go libraries of the report first, with their license texts', () => {
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const notice = readFileSync(join(root, 'NOTICE'), 'utf8');
        const library = notice.indexOf('golang.org/x/sync/errgroup v0.20.0 — BSD-3-Clause');
        expect(library).toBeGreaterThan(0);
        expect(notice).toContain('Copyright The Go Authors');
        expect(library).toBeLessThan(notice.indexOf('react 19.0.0 — MIT'));
    });

    it('fails when the report or a license file of it cannot be read, or a line of it is not one', () => {
        expect(run(['notice', '--go=' + join(root, 'missing.tsv')], root)).toMatchObject({
            code: 1,
            messages: [expect.stringMatching(/^the report of the Go modules cannot be read: /)],
        });
        write('go-report.tsv', 'golang.org/x/sync\tv0.20.0\tBSD-3-Clause\t/no/such/LICENSE\n');
        expect(run(['notice', go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringMatching(/^the license of golang.org\/x\/sync v0.20.0 cannot be read: /)],
        });
        write('go-report.tsv', 'golang.org/x/sync v0.20.0\n');
        expect(run(['notice', go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringContaining('a line that is not a name, a version, a license and a file')],
        });
    });

    it('fails when a package that ships is not installed', () => {
        writeLock({
            'node_modules/react': { version: '19.0.0', license: 'MIT' },
            'node_modules/gone': { license: 'MIT' },
        });
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: ['node_modules/gone is not installed, and NOTICE needs its license: run just ci-build first'],
        });
    });

    it('takes the text licenses.json keeps for a package of that version and license that ships none', () => {
        writeLock({ 'node_modules/bare': { version: '1.0.0', license: 'MIT' } });
        write('node_modules/bare/index.js', '');
        write('texts/bare.txt', 'MIT License\n\nCopyright the authors of bare\n');
        const text = {
            name: 'bare',
            version: '1.0.0',
            license: 'MIT',
            file: 'texts/bare.txt',
            reason: 'it ships none',
        };
        write('licenses.json', JSON.stringify({ exceptions: [], texts: [text] }));
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const notice = readFileSync(join(root, 'NOTICE'), 'utf8');
        expect(notice).toContain('bare 1.0.0 — MIT');
        expect(notice).toContain('Copyright the authors of bare');

        // Another version or license of the package is not the one the text was kept for.
        for (const other of [{ version: '1.0.1' }, { license: 'ISC' }]) {
            write('licenses.json', JSON.stringify({ exceptions: [], texts: [{ ...text, ...other }] }));
            expect(run(['notice', go()], root)).toEqual({
                code: 1,
                messages: ['node_modules/bare has no license file, and NOTICE needs its text'],
            });
        }

        write('licenses.json', JSON.stringify({ exceptions: [], texts: [{ ...text, file: 'texts/gone.txt' }] }));
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: ['licenses.json: the text of bare 1.0.0, texts/gone.txt, cannot be read'],
        });
    });

    it('fails on a kept text that no package without a license file takes', () => {
        const text = { name: 'react', version: '19.0.0', license: 'MIT', file: 'texts/react.txt', reason: 'r' };
        write('licenses.json', JSON.stringify({ exceptions: [], texts: [text] }));
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: no package, optional or with no license file of its own, takes the text of react 19.0.0 (MIT): remove it, or name the version and license the lock has',
            ],
        });
    });

    it('fails when a package that ships has no license file, a folder named LICENSE not being one', () => {
        writeLock({ 'node_modules/bare': { version: '1.0.0', license: 'MIT' } });
        write('node_modules/bare/index.js', '');
        write('node_modules/bare/LICENSE/MIT.txt', 'MIT License\n');
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: ['node_modules/bare has no license file, and NOTICE needs its text'],
        });
    });
});

describe('an optional package', () => {
    // npm installs on each machine the build of the tool for its own platform, and the lock has them all.
    const builds = {
        'node_modules/draw-linux-arm64': { version: '1.0.0', license: 'MIT', optional: true, cpu: ['arm64'] },
        'node_modules/draw-linux-x64': { version: '1.0.0', license: 'MIT', optional: true, cpu: ['x64'] },
    };
    const text = (name: string) => ({ name, version: '1.0.0', license: 'MIT', file: 'texts/draw.txt', reason: 'r' });
    const writeTexts = (texts: object[]) => write('licenses.json', JSON.stringify({ exceptions: [], texts }));
    const install = (name: string, license: string) => write(`node_modules/${name}/LICENSE`, license);

    beforeEach(() => {
        writeLock({ 'node_modules/draw': { version: '1.0.0', license: 'MIT' }, ...builds });
        install('draw', 'MIT License\n\nCopyright Draw\n');
        write('texts/draw.txt', 'MIT License\n\nCopyright the builds of Draw\n\nNotices of Draw\n');
        writeTexts([text('draw-linux-arm64'), text('draw-linux-x64')]);
    });

    it('is in NOTICE with the text licenses.json keeps, the same whichever is installed', () => {
        const notices = ['draw-linux-x64', 'draw-linux-arm64'].map((installed) => {
            install(installed, 'MIT License\r\n\r\nCopyright the builds of Draw\r\n');
            write(`node_modules/${installed}/NOTICE`, 'Notices of Draw\n');
            expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
            expect(run(['check', ALLOWED, go()], root)).toMatchObject({ code: 0 });
            rmSync(join(root, 'node_modules', installed), { recursive: true });
            return readFileSync(join(root, 'NOTICE'), 'utf8');
        });
        expect(notices[0]).toContain('draw-linux-arm64 1.0.0 — MIT');
        expect(notices[0]).toContain('draw-linux-x64 1.0.0 — MIT');
        expect(notices[0]?.split('Copyright the builds of Draw')).toHaveLength(3);
        expect(notices[1]).toBe(notices[0]);
    });

    it.each([
        ['installed', true],
        ['not installed', false],
    ])('fails with no text kept for it, %s', (_, installed) => {
        writeTexts([text('draw-linux-arm64')]);
        if (installed) {
            install('draw-linux-x64', 'MIT License\n\nCopyright the builds of Draw\n');
        }
        const messages = [
            'node_modules/draw-linux-x64 is optional, so npm may not install it on every platform, and NOTICE needs its text: keep it in tools/licenses/texts/, named by the list "texts" of licenses.json, as draw-linux-x64 1.0.0 (MIT)',
        ];
        expect(run(['notice', go()], root)).toEqual({ code: 1, messages });
        expect(run(['check', ALLOWED, go()], root)).toEqual({ code: 1, messages });
    });

    it('fails when the text kept is not what the one installed ships', () => {
        install('draw-linux-x64', 'MIT License\n\nCopyright Others\n');
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: the text of draw-linux-x64 1.0.0, texts/draw.txt, does not hold LICENSE of node_modules/draw-linux-x64',
            ],
        });
    });

    it('is one npm marks devOptional too, a tool of development and an optional package of the binary', () => {
        writeLock({ 'node_modules/both': { version: '1.0.0', license: 'MIT', devOptional: true } });
        writeTexts([text('both')]);
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        expect(readFileSync(join(root, 'NOTICE'), 'utf8')).toContain('both 1.0.0 — MIT');
    });
});

describe('embedded', () => {
    const file = {
        name: 'github.com/moby/profiles seccomp/default.json',
        version: '8c7b0d2',
        license: 'Apache-2.0',
        path: 'internal/seccomp.json',
        file: 'texts/moby.txt',
        reason: 'the binary embeds it',
    };
    const writeEmbedded = (embedded: object[]) =>
        write(
            'licenses.json',
            JSON.stringify({
                exceptions: [{ name: 'tool', license: 'MPL-2.0', reason: 'a tool of development' }],
                embedded,
            }),
        );

    beforeEach(() => {
        write('internal/seccomp.json', '{}');
        write('texts/moby.txt', 'Apache License\n\nVersion 2.0\n');
    });

    it('gives a file the binary embeds after the Go libraries and before the packages, with its license', () => {
        writeEmbedded([file]);
        expect(run(['notice', go()], root)).toEqual({ code: 0, messages: ['NOTICE written'] });
        const notice = readFileSync(join(root, 'NOTICE'), 'utf8');
        const named = notice.indexOf('github.com/moby/profiles seccomp/default.json 8c7b0d2 — Apache-2.0');
        expect(named).toBeGreaterThan(notice.indexOf('golang.org/x/sync/errgroup'));
        expect(named).toBeLessThan(notice.indexOf('react 19.0.0'));
        expect(notice.slice(named)).toContain('Apache License\n\nVersion 2.0\n');
        expect(run(['check', ALLOWED, go()], root)).toMatchObject({ code: 0 });
    });

    it('fails on a file that is no longer in the repository, is not a file, or whose text cannot be read', () => {
        writeEmbedded([{ ...file, path: 'internal/gone.json' }]);
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: the embedded github.com/moby/profiles seccomp/default.json 8c7b0d2, internal/gone.json, is not in the repository: remove its entry',
            ],
        });
        writeEmbedded([{ ...file, path: 'internal' }]);
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: the embedded github.com/moby/profiles seccomp/default.json 8c7b0d2, internal, is not a file',
            ],
        });
        writeEmbedded([{ ...file, path: 'internal/seccomp.json/x' }]);
        expect(run(['notice', go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringMatching(/^licenses\.json: the embedded .*, internal\/seccomp\.json\/x: ENOTDIR/)],
        });
        writeEmbedded([{ ...file, file: 'texts/gone.txt' }]);
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: the text of the license of github.com/moby/profiles seccomp/default.json 8c7b0d2, texts/gone.txt, cannot be read',
            ],
        });
    });

    it('takes a file of an npm package of the version installed alone', () => {
        write('node_modules/react/other.js', '');
        const other = { ...file, name: 'react other.js', path: 'node_modules/react/other.js' };
        writeEmbedded([{ ...other, version: '19.0.0' }]);
        expect(run(['notice', go()], root)).toMatchObject({ code: 0 });
        expect(readFileSync(join(root, 'NOTICE'), 'utf8')).toContain('react other.js 19.0.0 — Apache-2.0');
        writeEmbedded([{ ...other, version: '18.0.0' }]);
        expect(run(['notice', go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: the embedded react other.js is named of version 18.0.0, and package-lock.json has node_modules/react 19.0.0: read its license anew',
            ],
        });
        writeEmbedded([{ ...other, path: 'node_modules/gone/other.js' }]);
        expect(run(['notice', go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringContaining('package-lock.json has node_modules/gone of none')],
        });
    });

    it('fails on a file under a license the allowed ones do not satisfy, or under none SPDX knows', () => {
        writeEmbedded([{ ...file, license: 'GPL-3.0-only' }]);
        run(['notice', go()], root);
        expect(run(['check', ALLOWED, go()], root)).toEqual({
            code: 1,
            messages: [
                'licenses.json: the embedded github.com/moby/profiles seccomp/default.json 8c7b0d2 is under GPL-3.0-only, which the allowed licenses do not satisfy',
            ],
        });
        writeEmbedded([{ ...file, license: 'MIT AND' }]);
        run(['notice', go()], root);
        expect(run(['check', ALLOWED, go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringMatching(/^licenses\.json: the embedded .* is under MIT AND \(.+\), which/)],
        });
    });
});

describe('check', () => {
    it('passes allowed and excepted licenses with NOTICE up to date', () => {
        run(['notice', go()], root);
        expect(run(['check', ALLOWED, go()], root)).toEqual({
            code: 0,
            messages: ['the licenses of the npm packages are allowed, and NOTICE is up to date'],
        });
    });

    it('fails a forbidden license, and says NOTICE is missing', () => {
        writeLock({
            'node_modules/react': { version: '19.0.0', license: 'MIT' },
            'node_modules/gpl': { version: '1.0.0', license: 'GPL-3.0-only', dev: true },
        });
        expect(run(['check', ALLOWED, go()], root)).toEqual({
            code: 1,
            messages: [
                'package-lock.json: node_modules/gpl (gpl 1.0.0): its license GPL-3.0-only is not among ALLOWED_LICENSES, and licenses.json names no exception for it',
                'NOTICE is missing: run just notice and commit what it writes',
            ],
        });
    });

    it('says the licenses found wrong when NOTICE cannot be made', () => {
        writeLock({
            'node_modules/gpl': { version: '1.0.0', license: 'GPL-3.0-only', dev: true },
            'node_modules/gone': { version: '1.0.0', license: 'MIT' },
        });
        expect(run(['check', ALLOWED, go()], root)).toEqual({
            code: 1,
            messages: [
                'package-lock.json: node_modules/gpl (gpl 1.0.0): its license GPL-3.0-only is not among ALLOWED_LICENSES, and licenses.json names no exception for it',
                'node_modules/gone is not installed, and NOTICE needs its license: run just ci-build first',
            ],
        });
    });

    it('fails a NOTICE that is out of date, for a package or for a Go library', () => {
        run(['notice', go()], root);
        write('node_modules/react/LICENSE', 'MIT License\n\nCopyright React, a new year\n');
        expect(run(['check', ALLOWED, go()], root)).toEqual({
            code: 1,
            messages: ['NOTICE is out of date: run just notice and commit what it writes'],
        });
        run(['notice', go()], root);
        write('go-report.tsv', `golang.org/x/sync/errgroup\tv0.21.0\tBSD-3-Clause\t${join(root, 'gomod/LICENSE')}\n`);
        expect(run(['check', ALLOWED, go()], root)).toEqual({
            code: 1,
            messages: ['NOTICE is out of date: run just notice and commit what it writes'],
        });
    });

    it('fails a package whose license is not the one of its exception', () => {
        run(['notice', go()], root);
        writeExceptions([{ name: 'tool', license: 'MPL-1.1', reason: 'a tool of development' }]);
        expect(run(['check', ALLOWED, go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringContaining('the license changed, so the exception no longer holds')],
        });
    });

    it('fails without licenses.json, or with one that is not JSON or names no reason', () => {
        rmSync(join(root, 'licenses.json'));
        expect(run(['check', ALLOWED, go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringMatching(/^licenses\.json cannot be read: /)],
        });
        write('licenses.json', '{');
        expect(run(['check', ALLOWED, go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringMatching(/^licenses\.json is not JSON: /)],
        });
        writeExceptions([{ name: 'tool', license: 'MPL-2.0' }]);
        expect(run(['check', ALLOWED, go()], root)).toMatchObject({
            code: 1,
            messages: [expect.stringContaining('exception 1 has no "reason"')],
        });
    });

    it('fails with no allowed license', () => {
        expect(run(['check', '--allowed= ,', go()], root)).toMatchObject({
            code: 2,
            messages: ['--allowed names no license', expect.stringMatching(/^usage: /)],
        });
    });
});

describe('run', () => {
    it.each([
        [[]],
        [['check']],
        [['check', 'MIT']],
        [['check', '--allowed=MIT']],
        [['check', '--allowed=MIT', '--allowed=ISC']],
        [['notice']],
        [['notice', 'x']],
        [['notice', '--go=a', '--go=b']],
        [['notice', '--allowed=MIT']],
        [['other', '--go=a']],
    ])('gives the usage for %j', (args) => {
        expect(run(args, root)).toEqual({
            code: 2,
            messages: ['usage: main.ts check --allowed=LICENSE,... --go=REPORT | main.ts notice --go=REPORT'],
        });
    });
});
