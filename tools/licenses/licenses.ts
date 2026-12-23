// The licenses of the npm packages, as package-lock.json records them: which of them the licenses
// gradus may be built from allow; and the NOTICE of what the binary is built from, the Go libraries
// of go-licenses' report and the npm packages. Nothing here reads a file; main.ts does, and hands
// the contents in.

/** A package of package-lock.json, as much of it as the check reads. */
export interface LockPackage {
    readonly name?: string;
    readonly version?: string;
    readonly license?: unknown;
    readonly dev?: boolean;
    /** Installed where it can be: a package of another platform is in the lock and not in node_modules/. */
    readonly optional?: boolean;
    /** A tool of development, and an optional package of the binary. */
    readonly devOptional?: boolean;
    readonly link?: boolean;
}

/** package-lock.json, lockfileVersion 2 or 3: every package under its path in node_modules/. */
export interface Lock {
    readonly packages?: Readonly<Record<string, LockPackage>>;
}

/** A package let in under a license outside the allowed ones, for a reason. */
export interface Exception {
    /** The name of the package, or a prefix of names ended by *: lightningcss-* */
    readonly name: string;
    /** The license as the lock gives it: once the package's license changes, the exception is void. */
    readonly license: string;
    readonly reason: string;
}

/**
 * The text of the license of a package that ships none, or is optional, so that npm may not install it
 * here, kept in gradus's repository, for a reason. It names the package by its version too: a later version may ship a text of its own.
 */
export interface LicenseText {
    readonly name: string;
    readonly version: string;
    /** The license as the lock gives it: once the package's license changes, the text is void. */
    readonly license: string;
    /** The file of the text, from the root of the repository. */
    readonly file: string;
    readonly reason: string;
}

/**
 * A file of others the binary embeds, as licenses.json lists it, its list "embedded": not a Go module
 * nor an npm package, so neither go-licenses nor the lock names it. Its name, its version as its
 * source pins it, its license, its path in the repository, the file of its license's text and the
 * reason.
 */
export interface EmbeddedFile {
    readonly name: string;
    readonly version: string;
    readonly license: string;
    /** The embedded file, from the root of the repository. */
    readonly path: string;
    /** The file of its license's text, from the root of the repository. */
    readonly file: string;
    readonly reason: string;
}

/** A license expression of SPDX, parsed: a license, or two expressions joined by AND or OR. */
export type Expression =
    | { readonly kind: 'license'; readonly id: string }
    | { readonly kind: 'and' | 'or'; readonly left: Expression; readonly right: Expression };

const OPERATORS = new Set(['AND', 'OR', 'WITH']);

// A license or an exception of SPDX: its short identifier, LicenseRef-, DocumentRef-...:LicenseRef-,
// or an identifier with + for "or a later version".
const IDENTIFIER = /^[A-Za-z0-9.+:-]+$/;

/**
 * Parses a license expression of SPDX. OR binds weaker than AND, AND weaker than WITH, and
 * brackets group. `A WITH B` is one license, which an allowed list allows only by that whole name.
 * Throws on what is not such an expression: an empty one, "SEE LICENSE IN ...", "UNLICENSED".
 */
export function parseExpression(text: string): Expression {
    const tokens = text.match(/[()]|[^\s()]+/g) ?? [];
    let at = 0;

    const fail = (what: string): never => {
        throw new Error(`"${text}" is not a license expression of SPDX: ${what}`);
    };

    const identifier = (): string => {
        const token = tokens[at];
        if (token === undefined || token === '(' || token === ')' || OPERATORS.has(token)) {
            return fail(
                token === undefined
                    ? 'it ends where a license is expected'
                    : `"${token}" stands where a license is expected`,
            );
        }
        if (!IDENTIFIER.test(token)) {
            return fail(`"${token}" is not an identifier`);
        }
        at++;
        return token;
    };

    const primary = (): Expression => {
        if (tokens[at] === '(') {
            at++;
            const inner = or();
            if (tokens[at] !== ')') {
                return fail('a bracket is not closed');
            }
            at++;
            return inner;
        }
        let id = identifier();
        if (tokens[at] === 'WITH') {
            at++;
            id = `${id} WITH ${identifier()}`;
        }
        return { kind: 'license', id };
    };

    const and = (): Expression => {
        let left = primary();
        while (tokens[at] === 'AND') {
            at++;
            left = { kind: 'and', left, right: primary() };
        }
        return left;
    };

    const or = (): Expression => {
        let left = and();
        while (tokens[at] === 'OR') {
            at++;
            left = { kind: 'or', left, right: and() };
        }
        return left;
    };

    const expression = or();
    if (at < tokens.length) {
        return fail(`"${tokens[at]}" follows a whole expression`);
    }
    return expression;
}

/** Whether the licenses allowed satisfy an expression: one side of an OR, both sides of an AND. */
export function satisfies(expression: Expression, allowed: ReadonlySet<string>): boolean {
    switch (expression.kind) {
        case 'license':
            return allowed.has(expression.id);
        case 'and':
            return satisfies(expression.left, allowed) && satisfies(expression.right, allowed);
        case 'or':
            return satisfies(expression.left, allowed) || satisfies(expression.right, allowed);
    }
}

/** The name a package of the lock is installed under: the last name in its path. */
export function packageName(path: string, pkg: LockPackage): string {
    if (pkg.name !== undefined) {
        return pkg.name;
    }
    const marker = 'node_modules/';
    const at = path.lastIndexOf(marker);
    return at < 0 ? path : path.slice(at + marker.length);
}

function matches(exception: Exception, name: string): boolean {
    return exception.name.endsWith('*') ? name.startsWith(exception.name.slice(0, -1)) : exception.name === name;
}

/**
 * The exceptions of licenses.json, checked: an object whose exceptions each name a package, its
 * license and the reason. Throws on anything else, saying what.
 */
export function parseExceptions(json: unknown): Exception[] {
    const fail = (what: string): never => {
        throw new Error(`licenses.json: ${what}`);
    };
    if (typeof json !== 'object' || json === null || !Array.isArray((json as { exceptions?: unknown }).exceptions)) {
        return fail('it is not an object with a list "exceptions"');
    }
    const list: unknown[] = (json as { exceptions: unknown[] }).exceptions;
    return list.map((entry, index) => {
        const fields = (typeof entry === 'object' && entry !== null ? entry : {}) as Record<string, unknown>;
        const field = (key: string): string => {
            const value = fields[key];
            return typeof value === 'string' && value.trim() !== ''
                ? value
                : fail(`exception ${index + 1} has no "${key}": each names the package, its license and the reason`);
        };
        return { name: field('name'), license: field('license'), reason: field('reason') };
    });
}

/**
 * The license texts of licenses.json, its list "texts": each names the package, its version, its
 * license, the file of the text and the reason. A licenses.json with no such list has none.
 */
export function parseTexts(json: unknown): LicenseText[] {
    const fail = (what: string): never => {
        throw new Error(`licenses.json: ${what}`);
    };
    const list = typeof json === 'object' && json !== null ? (json as { texts?: unknown }).texts : undefined;
    if (list === undefined) {
        return [];
    }
    if (!Array.isArray(list)) {
        return fail('its "texts" is not a list');
    }
    return list.map((entry, index) => {
        const fields = (typeof entry === 'object' && entry !== null ? entry : {}) as Record<string, unknown>;
        const field = (key: string): string => {
            const value = fields[key];
            return typeof value === 'string' && value.trim() !== ''
                ? value
                : fail(
                      `text ${index + 1} has no "${key}": each names the package, its version, its license, the file and the reason`,
                  );
        };
        return {
            name: field('name'),
            version: field('version'),
            license: field('license'),
            file: field('file'),
            reason: field('reason'),
        };
    });
}

/**
 * The files of others the binary embeds, licenses.json's list "embedded": each names the file, its
 * version, its license, its path, the file of its license's text and the reason. A licenses.json
 * with no such list has none.
 */
export function parseEmbedded(json: unknown): EmbeddedFile[] {
    const fail = (what: string): never => {
        throw new Error(`licenses.json: ${what}`);
    };
    const list = typeof json === 'object' && json !== null ? (json as { embedded?: unknown }).embedded : undefined;
    if (list === undefined) {
        return [];
    }
    if (!Array.isArray(list)) {
        return fail('its "embedded" is not a list');
    }
    return list.map((entry, index) => {
        const fields = (typeof entry === 'object' && entry !== null ? entry : {}) as Record<string, unknown>;
        const field = (key: string): string => {
            const value = fields[key];
            return typeof value === 'string' && value.trim() !== ''
                ? value
                : fail(
                      `embedded file ${index + 1} has no "${key}": each names the file, its version, its license, its path, the file of its license's text and the reason`,
                  );
        };
        return {
            name: field('name'),
            version: field('version'),
            license: field('license'),
            path: field('path'),
            file: field('file'),
            reason: field('reason'),
        };
    });
}

/**
 * Checks the license of every package of the lock, the tools of development too, and returns what
 * is wrong, one line each; nothing when all is well. A license passes when the allowed ones
 * satisfy it, or when an exception names the package with that very license and the package is
 * a tool of development, which npm marks dev in the lock.
 */
export function checkLicenses(lock: Lock, allowed: ReadonlySet<string>, exceptions: readonly Exception[]): string[] {
    const problems: string[] = [];
    for (const [path, pkg] of Object.entries(lock.packages ?? {})) {
        // The root is gradus itself; a link stands for a folder whose own entry is checked.
        if (path === '' || pkg.link === true) {
            continue;
        }
        const name = packageName(path, pkg);
        const where = `${path} (${name} ${pkg.version ?? 'of no version'})`;
        const license = pkg.license;
        if (typeof license !== 'string' || license.trim() === '') {
            problems.push(`${where}: it names no license`);
            continue;
        }

        let allowedByList: boolean;
        let invalid = '';
        try {
            allowedByList = satisfies(parseExpression(license), allowed);
        } catch (error) {
            allowedByList = false;
            invalid = ` (${(error as Error).message})`;
        }
        if (allowedByList) {
            continue;
        }

        const named = exceptions.filter((exception) => matches(exception, name));
        const excepted = named.some((exception) => exception.license === license);
        if (excepted && pkg.dev === true) {
            continue;
        }
        if (excepted) {
            // An exception is for a tool of development, which the binary is not built from
            // (DECISIONS.md, entry 24): ALLOWED_LICENSES are the licenses it may be built from.
            problems.push(
                `${where}: its license ${license} is excepted by licenses.json, and only a tool of development may be, but the binary is built from it`,
            );
        } else if (named.length > 0) {
            const was = named.map((exception) => exception.license).join(', ');
            problems.push(
                `${where}: its license is ${license}, and licenses.json excepts it under ${was}: the license changed, so the exception no longer holds`,
            );
        } else {
            problems.push(
                `${where}: its license ${license}${invalid} is not among ALLOWED_LICENSES, and licenses.json names no exception for it`,
            );
        }
    }
    return problems;
}

/** A package the binary is built from, under its path in node_modules/. */
export interface Shipped {
    readonly path: string;
    readonly name: string;
    readonly version: string;
    readonly license: string;
    /** Whether npm may leave it out, as a package of another platform. */
    readonly optional: boolean;
}

/**
 * The packages the binary is built from: the dependencies of package.json and theirs, which npm
 * marks in the lock by leaving out "dev". Sorted by name and version, each version once,
 * by a path npm always installs where it has one.
 */
export function shippedPackages(lock: Lock): Shipped[] {
    const shipped = new Map<string, Shipped>();
    for (const [path, pkg] of Object.entries(lock.packages ?? {})) {
        if (path === '' || pkg.link === true || pkg.dev === true) {
            continue;
        }
        const name = packageName(path, pkg);
        const version = pkg.version ?? '';
        const license = typeof pkg.license === 'string' ? pkg.license : '';
        const optional = pkg.optional === true || pkg.devOptional === true;
        const key = `${name}@${version}`;
        const found = shipped.get(key);
        if (found === undefined || (found.optional && !optional)) {
            shipped.set(key, { path, name, version, license, optional });
        }
    }
    return [...shipped.values()].sort(
        (a, b) => compare(a.name, b.name) || compare(a.version, b.version) || compare(a.path, b.path),
    );
}

function compare(a: string, b: string): number {
    if (a === b) {
        return 0;
    }
    return a < b ? -1 : 1;
}

/** A Go library the binary is built from, as go-licenses reports it: its name, its version, its licenses and the files of their texts. */
export interface GoLibrary {
    readonly name: string;
    readonly version: string;
    readonly license: string;
    readonly files: readonly string[];
}

/**
 * The Go libraries of go-licenses' report on the binary, a line each as tools/licenses/go-report.tpl
 * writes it: the name, the version, the license and the file of its text, split by tabs. A library
 * reported under several licenses, as a file that grants some of its code under one and the rest
 * under another, is one library, its licenses joined by AND in order of name. Sorted by name and
 * version.
 */
export function parseGoReport(report: string): GoLibrary[] {
    const libraries = new Map<string, { name: string; version: string; licenses: Set<string>; files: Set<string> }>();
    for (const line of report.split('\n')) {
        if (line.trim() === '') {
            continue;
        }
        const fields = line.split('\t');
        const [name, version, license, file] = fields;
        if (fields.length !== 4 || !name || !version || !license || !file) {
            throw new Error(
                `the report of the Go modules has a line that is not a name, a version, a license and a file: ${JSON.stringify(line)}`,
            );
        }
        const key = `${name}@${version}`;
        const library = libraries.get(key) ?? { name, version, licenses: new Set<string>(), files: new Set<string>() };
        library.licenses.add(license);
        library.files.add(file);
        libraries.set(key, library);
    }
    return [...libraries.values()]
        .map(({ name, version, licenses, files }) => ({
            name,
            version,
            license: [...licenses].sort(compare).join(' AND '),
            files: [...files].sort(compare),
        }))
        .sort((a, b) => compare(a.name, b.name) || compare(a.version, b.version));
}

/** The names of the files a package keeps its license text in: LICENSE, LICENCE.md, COPYING, LICENSE-MIT. */
export const LICENSE_FILE = /^(?:licen[cs]e|copying)(?:[-.][^/]*)?$/i;

/**
 * The names of the files a package keeps its notices in, NOTICE or NOTICE.md: the texts it must pass
 * on beside its license, as those of the code it adapted from others under theirs.
 */
export const NOTICE_FILE = /^notice(?:[-.][^/]*)?$/i;

const RULE = '='.repeat(80);

/** A part of NOTICE: what it names — a Go library or an npm package —, its version and its license, and the texts of its license files. */
export interface NoticeEntry {
    readonly name: string;
    readonly version: string;
    readonly license: string;
    readonly texts: readonly string[];
}

/**
 * NOTICE: the Go libraries the binary is built from and the files of others it embeds, then the npm
 * packages its interface is built with, each with its version, its license and the texts of its
 * license files, in the order given. Line ends are LF, whatever the files have.
 */
export function renderNotice(go: readonly NoticeEntry[], npm: readonly NoticeEntry[]): string {
    const lines = [
        'gradus',
        '',
        'The binary of gradus is built from the Go modules below and embeds the',
        'files of others after them, and its interface, which is built with the npm',
        'packages after those. Each is named with its version and its license, and',
        'the text of its license follows.',
        '',
        'This file is written by `just notice` from the report of go-licenses on',
        'cmd/gradus, the list "embedded" of licenses.json, package-lock.json and the',
        'packages installed in node_modules/; `just check` fails when it is out of date.',
    ];
    for (const { name, version, license, texts } of [...go, ...npm]) {
        lines.push('', RULE, `${name} ${version} — ${license}`, RULE);
        for (const text of texts) {
            lines.push('', text.replace(/\r\n?/g, '\n').trimEnd());
        }
    }
    return `${lines.join('\n')}\n`;
}
