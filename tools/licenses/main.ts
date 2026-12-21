// The check of the npm packages' licenses, which go-licenses does not see (DECISIONS.md, entry 24),
// and NOTICE. Node runs this TypeScript itself, with no package; the justfile calls it from the
// root, with the report of go-licenses on the binary in a file:
//
//   node tools/licenses/main.ts check --allowed=MIT,ISC,... --go=REPORT   ci-web-licenses
//   node tools/licenses/main.ts notice --go=REPORT                        just notice
//
// check fails on a package of package-lock.json whose license the allowed ones do not satisfy and
// licenses.json does not except, and on a NOTICE that is not what notice would write. A package that
// ships no license file takes the text licenses.json keeps for it, its list "texts". A package or a
// Go library that ships a file of notices, NOTICE or NOTICE.md, beside its license has it after it.
// A file of others the binary embeds, neither a Go module nor an npm package, is named by
// licenses.json's list "embedded", with the text of its license, and comes after the Go libraries;
// check fails on one whose license the allowed ones do not satisfy, or that is not in the repository.

import { readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

import {
    checkLicenses,
    type EmbeddedFile,
    LICENSE_FILE,
    type LicenseText,
    type Lock,
    NOTICE_FILE,
    type NoticeEntry,
    parseEmbedded,
    parseExceptions,
    parseExpression,
    parseGoReport,
    parseTexts,
    renderNotice,
    satisfies,
    shippedPackages,
} from './licenses.ts';

/** What a run says, and its exit code: 0 when all is well. */
export interface Result {
    readonly code: number;
    readonly messages: readonly string[];
}

const USAGE = 'usage: main.ts check --allowed=LICENSE,... --go=REPORT | main.ts notice --go=REPORT';

/** Runs the command of args in the repository at root. */
export function run(args: readonly string[], root: string): Result {
    const [command, ...rest] = args;
    const options = parseOptions(rest);
    try {
        const allowed = options?.get('allowed');
        const go = options?.get('go');
        if (command === 'check' && options?.size === 2 && allowed !== undefined && go !== undefined) {
            return check(root, allowed, go);
        }
        if (command === 'notice' && options?.size === 1 && go !== undefined) {
            writeFileSync(join(root, 'NOTICE'), notice(root, go));
            return { code: 0, messages: ['NOTICE written'] };
        }
        return { code: 2, messages: [USAGE] };
    } catch (error) {
        return { code: 1, messages: [(error as Error).message] };
    }
}

/** The options --allowed= and --go= by name, each once; undefined for any other argument. */
function parseOptions(args: readonly string[]): Map<string, string> | undefined {
    const options = new Map<string, string>();
    for (const arg of args) {
        const match = /^--(allowed|go)=(.*)$/s.exec(arg);
        const name = match?.[1];
        if (name === undefined || options.has(name)) {
            return undefined;
        }
        options.set(name, match?.[2] ?? '');
    }
    return options;
}

function check(root: string, allowedList: string, goReport: string): Result {
    const allowed = new Set(allowedList.split(',').map((license) => license.trim()));
    allowed.delete('');
    if (allowed.size === 0) {
        return { code: 2, messages: ['--allowed names no license', USAGE] };
    }
    const exceptions = parseExceptions(readJson(root, 'licenses.json'));
    const problems = checkLicenses(readJson(root, 'package-lock.json') as Lock, allowed, exceptions).map(
        (problem) => `package-lock.json: ${problem}`,
    );
    problems.push(...embeddedProblems(parseEmbedded(readJson(root, 'licenses.json')), allowed));

    // A NOTICE that cannot be made is one problem more: the licenses found wrong are still said.
    let wanted: string | undefined;
    try {
        wanted = notice(root, goReport);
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

/** What is wrong with the files of others the binary embeds: a license the allowed ones do not satisfy. */
function embeddedProblems(embedded: readonly EmbeddedFile[], allowed: ReadonlySet<string>): string[] {
    return embedded.flatMap(({ name, version, license }) => {
        let allowedByList: boolean;
        let invalid = '';
        try {
            allowedByList = satisfies(parseExpression(license), allowed);
        } catch (error) {
            allowedByList = false;
            invalid = ` (${(error as Error).message})`;
        }
        return allowedByList
            ? []
            : [
                  `licenses.json: the embedded ${name} ${version} is under ${license}${invalid}, which the allowed licenses do not satisfy`,
              ];
    });
}

/**
 * NOTICE as the report of the Go libraries, the files of others the binary embeds, the lock and the
 * installed packages make it. A package
 * that ships no license file takes the text licenses.json keeps for its name, version and license;
 * a kept text that no such package takes fails, so that it does not outlive its reason. The files
 * of a package's notices follow its license.
 */
function notice(root: string, goReport: string): string {
    const go = goLibraries(goReport);
    const kept = parseTexts(readJson(root, 'licenses.json'));
    const used = new Set<LicenseText>();
    const npm = shippedPackages(readJson(root, 'package-lock.json') as Lock).map((pkg): NoticeEntry => {
        let names: string[];
        try {
            // Files alone: a folder named LICENSE holds no text to read.
            names = readdirSync(join(root, pkg.path), { withFileTypes: true })
                .filter((entry) => entry.isFile())
                .map((entry) => entry.name);
        } catch {
            throw new Error(`${pkg.path} is not installed, and NOTICE needs its license: run just ci-build first`);
        }
        // By the code units of the names, as sort() without a function would: the order of NOTICE
        // does not depend on the locale.
        const ordered = (pattern: RegExp) =>
            names.filter((name) => pattern.test(name)).sort((a, b) => Number(a > b) - Number(a < b));
        const read = (file: string) => readFileSync(join(root, pkg.path, file), 'utf8');
        const files = ordered(LICENSE_FILE);
        // The package's notices follow its license, as it asks them passed on with it.
        const notices = ordered(NOTICE_FILE).map(read);
        if (files.length === 0) {
            const text = kept.find(
                (one) => one.name === pkg.name && one.version === pkg.version && one.license === pkg.license,
            );
            if (text === undefined) {
                throw new Error(`${pkg.path} has no license file, and NOTICE needs its text`);
            }
            used.add(text);
            let said: string;
            try {
                said = readFileSync(join(root, text.file), 'utf8');
            } catch {
                throw new Error(`licenses.json: the text of ${pkg.name} ${pkg.version}, ${text.file}, cannot be read`);
            }
            return { name: pkg.name, version: pkg.version, license: pkg.license, texts: [said, ...notices] };
        }
        return { name: pkg.name, version: pkg.version, license: pkg.license, texts: [...files.map(read), ...notices] };
    });
    const unused = kept.filter((text) => !used.has(text));
    if (unused.length > 0) {
        throw new Error(
            `licenses.json: no package that ships without a license file takes the text of ${unused
                .map((text) => `${text.name} ${text.version} (${text.license})`)
                .join(', ')}: remove it, or name the version and license the lock has`,
        );
    }
    return renderNotice([...go, ...embeddedFiles(root)], npm);
}

/**
 * The files of others the binary embeds, licenses.json's list "embedded", each with the text of its
 * license; one whose file is not in the repository fails, so that its entry does not outlive it.
 */
function embeddedFiles(root: string): NoticeEntry[] {
    return parseEmbedded(readJson(root, 'licenses.json')).map(({ name, version, license, path, file }) => {
        let embedded: boolean;
        try {
            embedded = statSync(join(root, path)).isFile();
        } catch (error) {
            if ((error as NodeJS.ErrnoException).code !== 'ENOENT') {
                throw new Error(`licenses.json: the embedded ${name} ${version}, ${path}: ${(error as Error).message}`);
            }
            throw new Error(
                `licenses.json: the embedded ${name} ${version}, ${path}, is not in the repository: remove its entry`,
            );
        }
        if (!embedded) {
            throw new Error(`licenses.json: the embedded ${name} ${version}, ${path}, is not a file`);
        }
        let text: string;
        try {
            text = readFileSync(join(root, file), 'utf8');
        } catch {
            throw new Error(`licenses.json: the text of the license of ${name} ${version}, ${file}, cannot be read`);
        }
        return { name, version, license, texts: [text] };
    });
}

/** The Go libraries of the report at the path, each with the texts of its license files, which the report names by their paths. */
function goLibraries(path: string): NoticeEntry[] {
    let report: string;
    try {
        report = readFileSync(path, 'utf8');
    } catch (error) {
        throw new Error(`the report of the Go modules cannot be read: ${(error as Error).message}`);
    }
    return parseGoReport(report).map(({ name, version, license, files }) => {
        const read = (file: string) => {
            try {
                return readFileSync(file, 'utf8');
            } catch (error) {
                throw new Error(`the license of ${name} ${version} cannot be read: ${(error as Error).message}`);
            }
        };
        const texts = files.map(read);
        // The notices of a library lie beside its license, as NOTICE does in a module under Apache-2.0.
        const notices = [...new Set(files.map((file) => dirname(file)))].flatMap((folder) =>
            readdirSync(folder, { withFileTypes: true })
                .filter((entry) => entry.isFile() && NOTICE_FILE.test(entry.name))
                .map((entry) => entry.name)
                .sort((a, b) => Number(a > b) - Number(a < b))
                .map((file) => read(join(folder, file))),
        );
        return { name, version, license, texts: [...texts, ...notices] };
    });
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
