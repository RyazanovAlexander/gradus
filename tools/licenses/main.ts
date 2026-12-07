// The check of the npm packages' licenses, which go-licenses does not see (DECISIONS.md, entry 24).
// Node runs this TypeScript itself, with no package; the justfile calls it from the root:
//
//   node tools/licenses/main.ts check --allowed=MIT,ISC,...   ci-web-licenses
//   node tools/licenses/main.ts notice                        just notice
//
// check fails on a package of package-lock.json whose license the allowed ones do not satisfy and
// licenses.json does not except, and on a NOTICE that is not what notice would write.

import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

import { checkLicenses, LICENSE_FILE, type Lock, parseExceptions, renderNotice, shippedPackages } from './licenses.ts';

/** What a run says, and its exit code: 0 when all is well. */
export interface Result {
    readonly code: number;
    readonly messages: readonly string[];
}

const USAGE = 'usage: main.ts check --allowed=LICENSE,... | main.ts notice';

/** Runs the command of args in the repository at root. */
export function run(args: readonly string[], root: string): Result {
    const [command, ...rest] = args;
    try {
        if (command === 'check' && rest.length === 1 && rest[0]?.startsWith('--allowed=')) {
            return check(root, rest[0].slice('--allowed='.length));
        }
        if (command === 'notice' && rest.length === 0) {
            writeFileSync(join(root, 'NOTICE'), notice(root));
            return { code: 0, messages: ['NOTICE written'] };
        }
        return { code: 2, messages: [USAGE] };
    } catch (error) {
        return { code: 1, messages: [(error as Error).message] };
    }
}

function check(root: string, allowedList: string): Result {
    const allowed = new Set(allowedList.split(',').map((license) => license.trim()));
    allowed.delete('');
    if (allowed.size === 0) {
        return { code: 2, messages: ['--allowed names no license', USAGE] };
    }
    const exceptions = parseExceptions(readJson(root, 'licenses.json'));
    const problems = checkLicenses(readJson(root, 'package-lock.json') as Lock, allowed, exceptions).map(
        (problem) => `package-lock.json: ${problem}`,
    );

    // A NOTICE that cannot be made is one problem more: the licenses found wrong are still said.
    let wanted: string | undefined;
    try {
        wanted = notice(root);
    } catch (error) {
        problems.push((error as Error).message);
    }
    let committed: string | undefined;
    try {
        committed = readFileSync(join(root, 'NOTICE'), 'utf8');
    } catch {
        committed = undefined;
    }
    if (wanted !== undefined && committed !== wanted) {
        problems.push(
            `NOTICE ${committed === undefined ? 'is missing' : 'is out of date'}: run just notice and commit what it writes`,
        );
    }

    if (problems.length > 0) {
        return { code: 1, messages: problems };
    }
    return { code: 0, messages: ['the licenses of the npm packages are allowed, and NOTICE is up to date'] };
}

/** NOTICE as the lock and the installed packages make it. */
function notice(root: string): string {
    const packages = shippedPackages(readJson(root, 'package-lock.json') as Lock).map((pkg) => {
        let files: string[];
        try {
            // Files alone: a folder named LICENSE holds no text to read.
            files = readdirSync(join(root, pkg.path), { withFileTypes: true })
                .filter((entry) => entry.isFile() && LICENSE_FILE.test(entry.name))
                .map((entry) => entry.name);
        } catch {
            throw new Error(`${pkg.path} is not installed, and NOTICE needs its license: run just ci-build first`);
        }
        if (files.length === 0) {
            throw new Error(`${pkg.path} has no license file, and NOTICE needs its text`);
        }
        // By the code units of the names, as sort() without a function would: the order of NOTICE
        // does not depend on the locale.
        const texts = files
            .sort((a, b) => Number(a > b) - Number(a < b))
            .map((file) => readFileSync(join(root, pkg.path, file), 'utf8'));
        return { pkg, texts };
    });
    return renderNotice(packages);
}

function readJson(root: string, file: string): unknown {
    let text: string;
    try {
        text = readFileSync(join(root, file), 'utf8');
    } catch (error) {
        throw new Error(`${file} cannot be read: ${(error as Error).message}`);
    }
    try {
        return JSON.parse(text);
    } catch (error) {
        throw new Error(`${file} is not JSON: ${(error as Error).message}`);
    }
}

if (import.meta.main) {
    const result = run(process.argv.slice(2), process.cwd());
    for (const message of result.messages) {
        (result.code === 0 ? console.log : console.error)(message);
    }
    process.exitCode = result.code;
}
