// The kits of the learner's own the boards draft/mockup/KitOwn.dc.html and KitsOwn.dc.html draw
// (DECISIONS.md, entry 45), which the comparison puts into the folder of the learner's kits: one as the
// learner confirmed it before, and as it is now; one confirmed as it is, whose example has run; and a folder that is no kit. None
// is ever built — the docker of the comparison is not a Docker —, and they lie here as text, so
// that no check of the repository's own images takes its Dockerfile for one.
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { ask } from './token.mjs';

/** The name of the folder of the kit, which is its id without own-. */
export const OWN_KIT = 'haskell';

const lines = (...all) => `${all.join('\n')}\n`;

const files = {
    'kit.yaml': lines(
        'id: haskell',
        'name: Haskell',
        'purpose:',
        '  en: "Learn Haskell: from functions and types to monads, with tests and GHCi."',
        '  ru: "Изучать Haskell: от функций и типов до монад — с тестами и GHCi."',
        'description:',
        '  en: A kit for courses on Haskell.',
        '  ru: Набор для курсов по Haskell.',
        'categories:',
        '  - id: languages',
        '    name: {en: Programming languages, ru: Языки программирования}',
        '  - id: functional',
        '    name: {en: Functional programming, ru: Функциональное программирование}',
        'tutor: Courses on Haskell.',
        'examples:',
        '  - title: {en: Haskell from scratch, ru: Haskell с нуля}',
        '    level: {en: From scratch, ru: С нуля}',
        '    request: {en: I want to learn Haskell from scratch., ru: Хочу выучить Haskell с нуля.}',
        '    topics:',
        '      - {en: types, ru: типы}',
        'hosts:',
        '  - what: {en: code-server, ru: code-server}',
        '    hosts: [registry-1.docker.io, auth.docker.io]',
        '  - what: {en: GHC and cabal, ru: GHC и cabal}',
        '    hosts: [downloads.haskell.org]',
        '  - what: {en: Libraries, ru: Библиотеки}',
        '    hosts: [hackage.haskell.org]',
        'build:',
        '  contents: {en: A container with GHC., ru: Контейнер с GHC.}',
        '  time: {en: 6–8 minutes, ru: 6–8 минут}',
        '  download: {en: about 1.1 GB, ru: "около 1,1 ГБ"}',
        '  disk: {en: about 4.2 GB, ru: "около 4,2 ГБ"}',
        'container:',
        '  relay: [/usr/bin/relay, /run/ide/ide.sock]',
        '  codeServer:',
        '    settings: /home/coder/data/User/settings.json',
        '  tmpfs: [/home/coder, /run/ide]',
        '  widen: [aslr]',
    ),
    'kit.svg': lines(
        '<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90" viewBox="0 0 150 90"><path d="M12 14 H30 L52 45 L30 76 H12 L34 45 Z" fill="#7a6bb0"/><path d="M40 14 H58 L102 76 H84 L70 57 L56 76 H40 L62 45 Z" fill="#9b8ad6"/><path d="M84 32 H136 V44 H92 Z M98 50 H136 V62 H106 Z" fill="#9b8ad6"/></svg>',
    ),
    'prompt.md': lines('The course is on Haskell.'),
    'teacher.yaml': lines(
        'limit: 2m',
        'commands:',
        '  - run: [cabal, test]',
        '    flags: [--offline, "--test-options="]',
        '  - run: [cabal, build]',
        '    flags: [--offline]',
        '  - run: [runghc]',
        '    flags: [-Wall]',
        '    paths: true',
        'example: [cabal, test, --offline]',
    ),
    'image/Dockerfile': lines(
        '# step: code-server',
        'FROM codercom/code-server:4.149.1',
        'USER root',
        '# step: GHC 9.12.2',
        'RUN curl -fsSL https://downloads.haskell.org/ghcup/x86_64-linux-ghcup -o /usr/local/bin/ghcup \\',
        '    && chmod +x /usr/local/bin/ghcup \\',
        '    && ghcup install ghc 9.12.2 --set \\',
        '    && ghcup install cabal 3.14.2.0 --set',
        "# step: The learner's user",
        'ARG UID',
        'ARG GID',
        'RUN usermod -u "$UID" coder',
        'USER coder',
        'CMD ["/usr/local/bin/start.sh"]',
    ),
    'image/settings.json': lines('{"telemetry.telemetryLevel": "off"}'),
    // A character that turns the text after it from right to left, which no editor shows.
    'image/start.sh': lines(
        '#!/bin/sh',
        '# the IDE of the lesson \u202e.',
        'exec code-server --socket /run/ide/ide.sock',
    ),
    'example/lesson.cabal': lines('cabal-version: 3.0', 'name: lesson', 'version: 0.1'),
    'example/src/Lesson.hs': lines('module Lesson where', '', 'double :: Int -> Int', 'double = (* 2)'),
    'example/src/Spec.hs': lines(
        'module Main where',
        '',
        'import Test.Hspec',
        '',
        'main :: IO ()',
        'main = hspec $ pure ()',
    ),
    // A file that is not text.
    'example/words.bin': Buffer.alloc(1536),
};

/** The files that differ from those the learner confirmed before; null, a file that was not there. */
const before = {
    'image/Dockerfile': files['image/Dockerfile'].replaceAll('9.12.2', '9.10.1'),
    'image/start.sh': files['image/start.sh'].replace(' \u202e', ''),
    'example/src/Lesson.hs': null,
};

/** A file of the kit that is not text, which the tutor, whose tool writes texts alone, cannot write. */
export const NOT_TEXT = 'example/words.bin';

/**
 * The same kit as the tutor writes its draft, on the board draft/mockup/ChatKit.dc.html: its files that are
 * text, by their paths.
 */
export const DRAFT = Object.fromEntries(Object.entries(files).filter(([name]) => name !== NOT_TEXT));

/** A kit the learner confirmed as it is: that above, but for what its tile shows. */
const elixir = {
    ...files,
    'kit.yaml': files['kit.yaml']
        .replace('id: haskell', 'id: elixir')
        .replace('name: Haskell', 'name: Elixir')
        .replace(
            /^ {2}en: "Learn Haskell.*$/m,
            '  en: "Learn Elixir: from pattern matching to processes and OTP, with tests and IEx."',
        )
        .replace(
            /^ {2}ru: "Изучать Haskell.*$/m,
            '  ru: "Изучать Elixir: от сопоставления с образцом до процессов и OTP — с тестами и IEx."',
        ),
    'kit.svg': lines(
        '<svg xmlns="http://www.w3.org/2000/svg" width="150" height="90" viewBox="0 0 150 90"><path d="M75 8 C62 26 52 40 52 56 A23 23 0 0 0 98 56 C98 42 84 30 75 8 Z" fill="#8e5bb5"/><path d="M64 56 A11 11 0 0 0 75 67" fill="none" stroke="#d9c3ec" stroke-width="5" stroke-linecap="round"/></svg>',
    ),
};

/** The name of a folder that cannot be a kit's. */
const NO_KIT = 'Мой набор';

async function put(folder, of) {
    await fs.rm(folder, { recursive: true, force: true });
    for (const [name, content] of Object.entries(of)) {
        if (content !== null) {
            await fs.mkdir(path.dirname(path.join(folder, name)), { recursive: true });
            await fs.writeFile(path.join(folder, name), content);
        }
    }
}

/** Puts the kit as it was into the folder of courses of the gradus at `url`, and the learner confirms it, by gradus's API. Its id in gradus. */
export async function putFormerKit(url, courses) {
    await put(path.join(courses, 'kits', OWN_KIT), { ...files, ...before });
    return confirm(url, OWN_KIT);
}

/** Puts the kit there: the learner confirms it as it was, and it changes in its folder. Its id in gradus. */
export async function putOwnKit(url, courses) {
    const id = await putFormerKit(url, courses);
    await put(path.join(courses, 'kits', OWN_KIT), files);
    return id;
}

/**
 * Puts another version of the kit the learner confirmed in its place, that of putOwnKit, and the learner confirms
 * it: the one before it lies where gradus keeps a version replaced, until the image of the new one is built.
 * gradus removes that folder whenever it lets go of the kits and the folder is empty, so it comes there by one
 * rename, with the version in it.
 */
export async function putNewVersion(url, courses) {
    const folder = path.join(courses, 'kits', OWN_KIT);
    const previous = await fs.mkdtemp(path.join(courses, 'kits', '.new-previous-'));
    await fs.cp(folder, path.join(previous, OWN_KIT), { recursive: true });
    await put(folder, files);
    await fs.rename(previous, path.join(courses, 'kits', '.previous'));
    return confirm(url, OWN_KIT);
}

/** Changes a file of the draft of the kit in the one course of the folder, as nothing but gradus should. */
export async function changeDraft(courses) {
    const drafts = (await fs.readdir(courses, { withFileTypes: true }))
        .filter((entry) => entry.isDirectory() && entry.name !== 'kits')
        .map((entry) => path.join(courses, entry.name, 'kits', OWN_KIT, 'prompt.md'));
    for (const file of drafts) {
        await fs.appendFile(file, '\nA line more.\n');
    }
}

/**
 * Puts three kits there: that of putOwnKit, which waits, one confirmed, its example run to its end, and one
 * gradus cannot read.
 */
export async function putOwnKits(url, courses) {
    await putOwnKit(url, courses);
    await put(path.join(courses, 'kits', 'elixir'), elixir);
    await exampleEnded(url, await confirm(url, 'elixir'));
    await put(path.join(courses, 'kits', NO_KIT), { 'kit.yaml': files['kit.yaml'] });
}

/** The kits of the repository, which a learner may copy into their own folder. */
const KITS = fileURLToPath(new URL('../../kits/', import.meta.url));

/**
 * Puts a kit of the learner's own a course can be had on: the kit `from` of the repository, copied into
 * the folder by the name of OWN_KIT, as the boards of the lesson name it, confirmed as it is. The commands
 * of the tutor of the comparison are in its list, and the docker of the comparison builds nothing.
 */
export async function putCourseKit(url, courses, from) {
    const folder = path.join(courses, 'kits', OWN_KIT);
    await fs.rm(folder, { recursive: true, force: true });
    await fs.cp(path.join(KITS, from), folder, { recursive: true });
    const file = path.join(folder, 'kit.yaml');
    const text = await fs.readFile(file, 'utf8');
    await fs.writeFile(file, text.replace(/^id: .*$/m, `id: ${OWN_KIT}`));
    return confirm(url, OWN_KIT);
}

/** Changes a file of that kit by hand, or with `back` puts it as it was confirmed. */
export async function changeCourseKit(courses, { back = false } = {}) {
    const file = path.join(courses, 'kits', OWN_KIT, 'prompt.md');
    const text = (await fs.readFile(file, 'utf8')).replace(/\nA line more\.\n$/, '');
    await fs.writeFile(file, back ? text : `${text}\nA line more.\n`);
}

/** Waits until the example of the kit with the id has ended, by its tile. */
async function exampleEnded(url, id) {
    for (let tries = 0; tries < 200; tries++) {
        const { kits } = await (await ask(new URL('api/kits', url))).json();
        if (kits.some((kit) => kit.id === id && kit.example !== undefined)) {
            return;
        }
        await new Promise((resolve) => setTimeout(resolve, 50));
    }
    throw new Error(`the example of the kit ${id} did not end`);
}

/** Takes how the example of the kit of the folder ended from its mark, as of a kit whose example has not run. */
export async function forgetExample(courses, name) {
    const file = path.join(courses, 'kits.json');
    const marks = JSON.parse(await fs.readFile(file, 'utf8'));
    delete marks.kits[`own-${name}`].example;
    await fs.writeFile(file, JSON.stringify(marks));
}

/** Confirms the kit of the folder as it is, by gradus's API: its id in gradus. */
async function confirm(url, name) {
    const id = `own-${name}`;
    const asked = await ask(new URL(`api/kits/${id}/confirmation`, url));
    const { hash } = await asked.json();
    const confirmed = await ask(new URL(`api/kits/${id}/confirm`, url), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ hash }),
    });
    if (!confirmed.ok) {
        throw new Error(`the kit ${name} was not confirmed: ${confirmed.status} ${await confirmed.text()}`);
    }
    return id;
}
