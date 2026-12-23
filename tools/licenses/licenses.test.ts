import { describe, expect, it } from 'vitest';

import {
    checkLicenses,
    type Exception,
    LICENSE_FILE,
    type Lock,
    NOTICE_FILE,
    packageName,
    parseEmbedded,
    parseExceptions,
    parseExpression,
    parseGoReport,
    parseTexts,
    renderNotice,
    satisfies,
    shippedPackages,
} from './licenses.ts';

const ALLOWED = new Set(['MIT', 'ISC', 'Apache-2.0']);

const allows = (text: string) => satisfies(parseExpression(text), ALLOWED);

describe('parseExpression and satisfies', () => {
    it('allow a license of the list and no other', () => {
        expect(allows('MIT')).toBe(true);
        expect(allows('GPL-3.0-only')).toBe(false);
    });

    it('take one allowed license of an OR', () => {
        expect(allows('MIT OR GPL-3.0-only')).toBe(true);
        expect(allows('GPL-3.0-only OR MIT')).toBe(true);
        expect(allows('GPL-3.0-only OR MPL-2.0')).toBe(false);
    });

    it('need every license of an AND', () => {
        expect(allows('MIT AND ISC')).toBe(true);
        expect(allows('MIT AND GPL-3.0-only')).toBe(false);
        expect(allows('GPL-3.0-only AND MIT')).toBe(false);
    });

    it('bind AND tighter than OR, and group by brackets', () => {
        // MIT OR (GPL AND MPL): the MIT alone is enough.
        expect(allows('MIT OR GPL-3.0-only AND MPL-2.0')).toBe(true);
        // (GPL AND MPL) OR ISC.
        expect(allows('GPL-3.0-only AND MPL-2.0 OR ISC')).toBe(true);
        expect(allows('(MIT OR GPL-3.0-only) AND MPL-2.0')).toBe(false);
        expect(allows('(MIT OR GPL-3.0-only) AND (ISC OR MPL-2.0)')).toBe(true);
        expect(allows('((MIT))')).toBe(true);
    });

    it('take a license WITH an exception as one license, allowed only by its whole name', () => {
        expect(parseExpression('GPL-2.0-only WITH Classpath-exception-2.0')).toEqual({
            kind: 'license',
            id: 'GPL-2.0-only WITH Classpath-exception-2.0',
        });
        expect(allows('MIT WITH Some-exception')).toBe(false);
        expect(satisfies(parseExpression('MIT WITH Some-exception'), new Set(['MIT WITH Some-exception']))).toBe(true);
    });

    it('read LicenseRef and "or later" identifiers', () => {
        expect(parseExpression('LicenseRef-Own')).toEqual({ kind: 'license', id: 'LicenseRef-Own' });
        expect(allows('Apache-2.0+')).toBe(false);
    });

    it.each([
        ['', 'it ends where a license is expected'],
        ['MIT OR', 'it ends where a license is expected'],
        ['(MIT', 'a bracket is not closed'],
        ['MIT)', '")" follows a whole expression'],
        ['MIT ISC', '"ISC" follows a whole expression'],
        ['SEE LICENSE IN LICENSE.txt', '"LICENSE" follows a whole expression'],
        ['AND MIT', '"AND" stands where a license is expected'],
        ['MIT or ISC', '"or" follows a whole expression'],
        ['MIT/X11', '"MIT/X11" is not an identifier'],
        ['()', '")" stands where a license is expected'],
    ])('rejects %j', (text, why) => {
        expect(() => parseExpression(text)).toThrow(`"${text}" is not a license expression of SPDX: ${why}`);
    });
});

describe('packageName', () => {
    it('is the last name of the path, a scoped one too', () => {
        expect(packageName('node_modules/react', {})).toBe('react');
        expect(packageName('node_modules/@types/react', {})).toBe('@types/react');
        expect(packageName('node_modules/a/node_modules/@s/b', {})).toBe('@s/b');
    });

    it('is the name the lock gives, under an alias', () => {
        expect(packageName('node_modules/alias', { name: 'real' })).toBe('real');
    });

    it('is the path itself outside node_modules/', () => {
        expect(packageName('packages/own', {})).toBe('packages/own');
    });
});

describe('parseExceptions', () => {
    it('reads the exceptions, each with a name, a license and a reason', () => {
        const json = { exceptions: [{ name: 'a', license: 'MPL-2.0', reason: 'a tool' }] };
        expect(parseExceptions(json)).toEqual([{ name: 'a', license: 'MPL-2.0', reason: 'a tool' }]);
        expect(parseExceptions({ exceptions: [] })).toEqual([]);
    });

    it.each([null, 'x', [], {}, { exceptions: {} }])('rejects %j, which has no list', (json) => {
        expect(() => parseExceptions(json)).toThrow('licenses.json: it is not an object with a list "exceptions"');
    });

    it.each([
        [{ license: 'MPL-2.0', reason: 'r' }, 'name'],
        [{ name: 'a', reason: 'r' }, 'license'],
        [{ name: 'a', license: 'MPL-2.0' }, 'reason'],
        [{ name: 'a', license: 'MPL-2.0', reason: ' ' }, 'reason'],
        [{ name: 'a', license: 7, reason: 'r' }, 'license'],
    ])('rejects an exception %j with no %s', (entry, field) => {
        expect(() => parseExceptions({ exceptions: [{ name: 'ok', license: 'X', reason: 'r' }, entry] })).toThrow(
            `licenses.json: exception 2 has no "${field}"`,
        );
    });

    it('rejects an exception that is not an object', () => {
        expect(() => parseExceptions({ exceptions: ['a'] })).toThrow('exception 1 has no "name"');
    });
});

describe('parseTexts', () => {
    const text = { name: 'a', version: '1.0.0', license: 'MIT', file: 'texts/a.txt', reason: 'it ships none' };

    it('reads the texts, each with a name, a version, a license, a file and a reason', () => {
        expect(parseTexts({ exceptions: [], texts: [text] })).toEqual([text]);
        expect(parseTexts({ exceptions: [] })).toEqual([]);
        expect(parseTexts(null)).toEqual([]);
    });

    it('rejects a list "texts" that is not a list', () => {
        expect(() => parseTexts({ texts: {} })).toThrow('licenses.json: its "texts" is not a list');
    });

    it.each(['name', 'version', 'license', 'file', 'reason'])('rejects a text with no %s', (field) => {
        expect(() => parseTexts({ texts: [text, { ...text, [field]: ' ' }] })).toThrow(
            `licenses.json: text 2 has no "${field}"`,
        );
        expect(() => parseTexts({ texts: ['a'] })).toThrow('text 1 has no "name"');
    });
});

describe('parseEmbedded', () => {
    const file = {
        name: 'a profile',
        version: 'abc123',
        license: 'Apache-2.0',
        path: 'internal/a.json',
        file: 'texts/a.txt',
        reason: 'the binary embeds it',
    };

    it('reads the files, each with a name, a version, a license, a path, a file and a reason', () => {
        expect(parseEmbedded({ exceptions: [], embedded: [file] })).toEqual([file]);
        expect(parseEmbedded({ exceptions: [] })).toEqual([]);
        expect(parseEmbedded(null)).toEqual([]);
    });

    it('rejects a list "embedded" that is not a list', () => {
        expect(() => parseEmbedded({ embedded: {} })).toThrow('licenses.json: its "embedded" is not a list');
    });

    it.each(['name', 'version', 'license', 'path', 'file', 'reason'])('rejects a file with no %s', (field) => {
        expect(() => parseEmbedded({ embedded: [file, { ...file, [field]: ' ' }] })).toThrow(
            `licenses.json: embedded file 2 has no "${field}"`,
        );
        expect(() => parseEmbedded({ embedded: ['a'] })).toThrow('embedded file 1 has no "name"');
    });
});

describe('checkLicenses', () => {
    const lock = (packages: Lock['packages']): Lock => ({ packages: { '': { name: 'gradus' }, ...packages } });
    const mpl: Exception = { name: 'tool', license: 'MPL-2.0', reason: 'a tool of development' };

    it('passes allowed licenses, and skips the root and links', () => {
        const problems = checkLicenses(
            lock({
                'node_modules/a': { version: '1.0.0', license: 'MIT' },
                'node_modules/b': { version: '1.0.0', license: 'MIT OR GPL-3.0-only', dev: true },
                'node_modules/c': { link: true },
            }),
            ALLOWED,
            [],
        );
        expect(problems).toEqual([]);
    });

    it('fails a license outside the allowed ones, a tool of development too', () => {
        expect(
            checkLicenses(
                lock({ 'node_modules/gpl': { version: '2.0.0', license: 'GPL-3.0-only', dev: true } }),
                ALLOWED,
                [],
            ),
        ).toEqual([
            'node_modules/gpl (gpl 2.0.0): its license GPL-3.0-only is not among ALLOWED_LICENSES, and licenses.json names no exception for it',
        ]);
    });

    it('fails an AND with one license outside the allowed ones', () => {
        expect(
            checkLicenses(lock({ 'node_modules/x': { version: '1.0.0', license: 'MIT AND MPL-2.0' } }), ALLOWED, []),
        ).toEqual([
            'node_modules/x (x 1.0.0): its license MIT AND MPL-2.0 is not among ALLOWED_LICENSES, and licenses.json names no exception for it',
        ]);
    });

    it('fails a package that names no license', () => {
        expect(
            checkLicenses(
                lock({
                    'node_modules/none': { version: '1.0.0' },
                    'node_modules/blank': { version: '1.0.0', license: ' ' },
                    'node_modules/object': { license: { type: 'MIT' } },
                }),
                ALLOWED,
                [{ name: 'none', license: 'MIT', reason: 'r' }],
            ),
        ).toEqual([
            'node_modules/none (none 1.0.0): it names no license',
            'node_modules/blank (blank 1.0.0): it names no license',
            'node_modules/object (object of no version): it names no license',
        ]);
    });

    it('says why a license is not an expression', () => {
        expect(
            checkLicenses(
                lock({ 'node_modules/see': { version: '1.0.0', license: 'SEE LICENSE IN LICENSE' } }),
                ALLOWED,
                [],
            ),
        ).toEqual([
            'node_modules/see (see 1.0.0): its license SEE LICENSE IN LICENSE ("SEE LICENSE IN LICENSE" is not a license expression of SPDX: "LICENSE" follows a whole expression) is not among ALLOWED_LICENSES, and licenses.json names no exception for it',
        ]);
    });

    it('passes a package an exception names with its license, by name and by prefix', () => {
        const problems = checkLicenses(
            lock({
                'node_modules/tool': { version: '1.0.0', license: 'MPL-2.0', dev: true },
                'node_modules/tool-linux-x64': { version: '1.0.0', license: 'MPL-2.0', dev: true },
                'node_modules/see': { version: '1.0.0', license: 'SEE LICENSE IN LICENSE', dev: true },
            }),
            ALLOWED,
            [
                mpl,
                { name: 'tool-*', license: 'MPL-2.0', reason: 'its builds' },
                { name: 'see', license: 'SEE LICENSE IN LICENSE', reason: 'read by hand' },
            ],
        );
        expect(problems).toEqual([]);
    });

    it('fails a package an exception names when the binary is built from it', () => {
        expect(
            checkLicenses(lock({ 'node_modules/tool': { version: '1.0.0', license: 'MPL-2.0' } }), ALLOWED, [mpl]),
        ).toEqual([
            'node_modules/tool (tool 1.0.0): its license MPL-2.0 is excepted by licenses.json, and only a tool of development may be, but the binary is built from it',
        ]);
    });

    it('does not take an exception for another package', () => {
        expect(
            checkLicenses(lock({ 'node_modules/tool-x': { version: '1.0.0', license: 'MPL-2.0' } }), ALLOWED, [mpl]),
        ).toHaveLength(1);
    });

    it('fails a package whose license is no longer the one of its exception', () => {
        expect(
            checkLicenses(lock({ 'node_modules/tool': { version: '2.0.0', license: 'GPL-3.0-only' } }), ALLOWED, [mpl]),
        ).toEqual([
            'node_modules/tool (tool 2.0.0): its license is GPL-3.0-only, and licenses.json excepts it under MPL-2.0: the license changed, so the exception no longer holds',
        ]);
    });

    it('reads a lock with no packages as nothing to check', () => {
        expect(checkLicenses({}, ALLOWED, [])).toEqual([]);
    });
});

describe('shippedPackages', () => {
    it('are the packages not marked dev, sorted, each version once', () => {
        // An optional dependency of the ones that ship, which npm marks optional and not dev.
        const optional = { version: '1.0.0', license: 'ISC', optional: true };
        const lock: Lock = {
            packages: {
                '': { name: 'gradus', license: 'Apache-2.0' },
                'node_modules/react-dom': { version: '19.0.0', license: 'MIT' },
                'node_modules/react': { version: '19.0.0', license: 'MIT' },
                'node_modules/vite': { version: '8.0.0', license: 'MIT', dev: true },
                'node_modules/a/node_modules/react': { version: '19.0.0', license: 'MIT' },
                'node_modules/b/node_modules/react': { version: '18.0.0', license: 'MIT' },
                'node_modules/optional': optional,
                'node_modules/nolicense': { version: '1.0.0' },
                'node_modules/linked': { link: true },
            },
        };
        expect(shippedPackages(lock)).toEqual([
            { path: 'node_modules/nolicense', name: 'nolicense', version: '1.0.0', license: '', optional: false },
            { path: 'node_modules/optional', name: 'optional', version: '1.0.0', license: 'ISC', optional: true },
            {
                path: 'node_modules/b/node_modules/react',
                name: 'react',
                version: '18.0.0',
                license: 'MIT',
                optional: false,
            },
            { path: 'node_modules/react', name: 'react', version: '19.0.0', license: 'MIT', optional: false },
            { path: 'node_modules/react-dom', name: 'react-dom', version: '19.0.0', license: 'MIT', optional: false },
        ]);
        expect(shippedPackages({})).toEqual([]);
    });

    it('are optional when every package of that name and version is', () => {
        const x = { version: '1.0.0', license: 'MIT' };
        const optional = (packages: NonNullable<Lock['packages']>) =>
            shippedPackages({ packages }).map((pkg) => pkg.optional);
        const always = { 'node_modules/b/node_modules/x': x };
        const some = { 'node_modules/a/node_modules/x': { ...x, optional: true } };
        const both = { 'node_modules/c/node_modules/x': { ...x, devOptional: true } };
        expect(optional({ ...some, ...both })).toEqual([true]);
        expect(shippedPackages({ packages: { ...some, ...always } })).toMatchObject([
            { path: 'node_modules/b/node_modules/x', optional: false },
        ]);
        expect(shippedPackages({ packages: { ...always, ...some } })).toMatchObject([
            { path: 'node_modules/b/node_modules/x', optional: false },
        ]);
    });

    it('keep the path found first of a name and version found twice', () => {
        const lock: Lock = {
            packages: {
                'node_modules/b/node_modules/x': { version: '1.0.0', license: 'MIT', name: 'x' },
                'node_modules/a/node_modules/x': { version: '1.0.0', license: 'MIT', name: 'x' },
                'node_modules/y': {},
            },
        };
        expect(shippedPackages(lock).map((pkg) => pkg.path)).toEqual([
            'node_modules/b/node_modules/x',
            'node_modules/y',
        ]);
    });
});

describe('LICENSE_FILE', () => {
    it.each(['LICENSE', 'license', 'LICENSE.md', 'LICENCE.txt', 'COPYING', 'LICENSE-MIT'])('takes %s', (file) => {
        expect(LICENSE_FILE.test(file)).toBe(true);
    });

    it.each(['README.md', 'package.json', 'LICENSES', 'my-license'])('leaves %s', (file) => {
        expect(LICENSE_FILE.test(file)).toBe(false);
    });
});

describe('NOTICE_FILE', () => {
    it.each(['NOTICE', 'notice', 'NOTICE.md', 'NOTICE.txt'])('takes %s', (file) => {
        expect(NOTICE_FILE.test(file)).toBe(true);
    });

    it.each(['NOTICES', 'README.md', 'LICENSE', 'my-notice'])('leaves %s', (file) => {
        expect(NOTICE_FILE.test(file)).toBe(false);
    });
});

describe('parseGoReport', () => {
    it('takes a library once, its licenses joined, sorted by name and version', () => {
        const report = [
            'golang.org/x/sys/cpu\tv0.44.0\tBSD-3-Clause\t/m/sys/LICENSE',
            '',
            'github.com/modelcontextprotocol/go-sdk\tv1.9.0\tMIT\t/m/sdk/LICENSE',
            'github.com/modelcontextprotocol/go-sdk\tv1.9.0\tApache-2.0\t/m/sdk/LICENSE',
            '',
        ].join('\n');
        expect(parseGoReport(report)).toEqual([
            {
                name: 'github.com/modelcontextprotocol/go-sdk',
                version: 'v1.9.0',
                license: 'Apache-2.0 AND MIT',
                files: ['/m/sdk/LICENSE'],
            },
            { name: 'golang.org/x/sys/cpu', version: 'v0.44.0', license: 'BSD-3-Clause', files: ['/m/sys/LICENSE'] },
        ]);
    });

    it('is empty for an empty report', () => {
        expect(parseGoReport('')).toEqual([]);
    });

    it.each(['a\tv1\tMIT', 'a\tv1\tMIT\t/f\tmore', 'a\t\tMIT\t/f'])('refuses the line %j', (line) => {
        expect(() => parseGoReport(line)).toThrow('a line that is not a name, a version, a license and a file');
    });
});

describe('renderNotice', () => {
    it('names each Go library, then each package, and gives its texts with LF line ends', () => {
        const notice = renderNotice(
            [{ name: 'golang.org/x/sync', version: 'v0.20.0', license: 'BSD-3-Clause', texts: ['BSD text'] }],
            [
                { name: 'a', version: '1.0.0', license: 'MIT', texts: ['MIT License\r\n\r\nCopyright A\r\n\r\n'] },
                { name: 'b', version: '2.0.0', license: 'MIT OR Apache-2.0', texts: ['Apache text\n', 'MIT text'] },
            ],
        );
        const rule = '='.repeat(80);
        expect(notice.startsWith('gradus\n\n')).toBe(true);
        expect(notice).toContain(
            `\n\n${rule}\ngolang.org/x/sync v0.20.0 — BSD-3-Clause\n${rule}\n\nBSD text\n\n${rule}\na 1.0.0`,
        );
        expect(notice).toContain(`\n\n${rule}\na 1.0.0 — MIT\n${rule}\n\nMIT License\n\nCopyright A\n\n${rule}\n`);
        expect(notice.endsWith(`b 2.0.0 — MIT OR Apache-2.0\n${rule}\n\nApache text\n\nMIT text\n`)).toBe(true);
        expect(notice).not.toContain('\r');
    });

    it('is the opening alone with nothing to name', () => {
        expect(renderNotice([], [])).toMatch(/^gradus\n[^=]*out of date\.\n$/);
    });
});
