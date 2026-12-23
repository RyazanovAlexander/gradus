// The check of the npm packages' licenses, which go-licenses does not see (DECISIONS.md, entry 24),
// and NOTICE. Node runs this TypeScript itself, with no package; the justfile calls it from the
// root, with the report of go-licenses on the binary in a file:
//
//   node tools/licenses/main.ts check --allowed=MIT,ISC,... --go=REPORT   ci-web-licenses
//   node tools/licenses/main.ts notice --go=REPORT                        just notice
//
// check fails on a package of package-lock.json whose license the allowed ones do not satisfy and
// licenses.json does not except, and on a NOTICE that is not what notice would write. A package that
// ships no license file takes the text licenses.json keeps for it, its list "texts", and so does an
// optional one, which npm may not install on every platform: NOTICE is the same on all. A package or a
// Go library that ships a file of notices, NOTICE or NOTICE.md, beside its license has it after it.
// Work of others the binary embeds and neither report names — a file of no Go module and of no npm
// package, or what an npm package builds into its own file and does not say — is named by
// licenses.json's list "embedded", with the text of its license, and comes after the Go libraries;
// check fails on one whose license the allowed ones do not satisfy, whose file is not there, or whose
// npm package has another version in package-lock.json.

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
    type Shipped,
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
 * that ships no license file takes the text licenses.json keeps for its name, version and license, and
 * so does an optional one, installed or not, its kept text holding its notices too; a kept text that
 * no such package takes fails, so that it does not outlive its reason. The files of a package's
 * notices follow its license.
 */
function notice(root: string, goReport: string): string {
    const go = goLibraries(goReport);
    const kept = parseTexts(readJson(root, 'licenses.json'));
    const used = new Set<LicenseText>();
    // The text kept for the package, or undefined where licenses.json has none.
    const keptFor = (pkg: Shipped): { file: string; said: string } | undefined => {
        const text = kept.find(
            (one) => one.name === pkg.name && one.version === pkg.version && one.license === pkg.license,
        );
        if (text === undefined) {
            return undefined;
        }
        used.add(text);
        try {
            return { file: text.file, said: readFileSync(join(root, text.file), 'utf8') };
        } catch {
            throw new Error(`licenses.json: the text of ${pkg.name} ${pkg.version}, ${text.file}, cannot be read`);
        }
    };
    const npm = shippedPackages(readJson(root, 'package-lock.json') as Lock).map((pkg): NoticeEntry => {
        const { name, version, license } = pkg;
        const shipped = shippedTexts(root, pkg.path);
        if (pkg.optional) {
            const text = keptFor(pkg);
            if (text === undefined) {
                throw new Error(
                    `${pkg.path} is optional, so npm may not install it on every platform, and NOTICE needs its text: keep it in tools/licenses/texts/, named by the list "texts" of licenses.json, as ${name} ${version} (${license})`,
                );
            }
            // Where the package is installed, the text kept for the other platforms is held to it.
            const missing = [...(shipped?.licenses ?? []), ...(shipped?.notices ?? [])].find(
                (one) => !plain(text.said).includes(plain(one.text)),
            );
            if (missing !== undefined) {
                throw new Error(
                    `licenses.json: the text of ${name} ${version}, ${text.file}, does not hold ${missing.file} of ${pkg.path}`,
                );
            }
            return { name, version, license, texts: [text.said] };
        }
        if (shipped === undefined) {
            throw new Error(`${pkg.path} is not installed, and NOTICE needs its license: run just ci-build first`);
        }
        const licenses = shipped.licenses.map((one) => one.text);
        if (licenses.length === 0) {
            const text = keptFor(pkg);
            if (text === undefined) {
                throw new Error(`${pkg.path} has no license file, and NOTICE needs its text`);
            }
            licenses.push(text.said);
        }
        // The package's notices follow its license, as it asks them passed on with it.
        return { name, version, license, texts: [...licenses, ...shipped.notices.map((one) => one.text)] };
    });
    const unused = kept.filter((text) => !used.has(text));
    if (unused.length > 0) {
        throw new Error(
            `licenses.json: no package, optional or with no license file of its own, takes the text of ${unused
                .map((text) => `${text.name} ${text.version} (${text.license})`)
                .join(', ')}: remove it, or name the version and license the lock has`,
        );
    }
    return renderNotice([...go, ...embeddedFiles(root)], npm);
}

/** A file of a package, by its name, and its text. */
interface ShippedText {
    readonly file: string;
    readonly text: string;
}

/** The license files and the files of notices of the package installed at the path; undefined where it is not. */
function shippedTexts(root: string, path: string): { licenses: ShippedText[]; notices: ShippedText[] } | undefined {
    let names: string[];
    try {
        // Files alone: a folder named LICENSE holds no text to read.
        names = readdirSync(join(root, path), { withFileTypes: true })
            .filter((entry) => entry.isFile())
            .map((entry) => entry.name);
    } catch {
        return undefined;
    }
    // By the code units of the names, as sort() without a function would: the order of NOTICE
    // does not depend on the locale.
    const read = (pattern: RegExp) =>
        names
            .filter((name) => pattern.test(name))
            .sort((a, b) => Number(a > b) - Number(a < b))
            .map((file) => ({ file, text: readFileSync(join(root, path, file), 'utf8') }));
    return { licenses: read(LICENSE_FILE), notices: read(NOTICE_FILE) };
}

/** The text with one kind of line end, as NOTICE has it, to compare two by. */
function plain(text: string): string {
    return text.replace(/\r\n?/g, '\n').trim();
}

/**
 * The files of others the binary embeds, licenses.json's list "embedded", each with the text of its
 * license; one whose file is not in the repository fails, so that its entry does not outlive it.
 */
function embeddedFiles(root: string): NoticeEntry[] {
    const lock = readJson(root, 'package-lock.json') as Lock;
    return parseEmbedded(readJson(root, 'licenses.json')).map(({ name, version, license, path, file }) => {
        // A file of an npm package is of the version installed, or its license was read of another.
        const [folder] = /^node_modules\/(?:@[^/]+\/)?[^/]+/.exec(path) ?? [];
        const installed = folder === undefined ? version : lock.packages?.[folder]?.version;
        if (installed !== version) {
            throw new Error(
                `licenses.json: the embedded ${name} is named of version ${version}, and package-lock.json has ${folder} ${installed ?? 'of none'}: read its license anew`,
            );
        }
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
