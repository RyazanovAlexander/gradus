// The kit of the learner's own the board draft/mockup/KitOwn.dc.html draws (DECISIONS.md, entry 45), which
// the comparison puts into the folder of the learner's kits: as the learner confirmed it before, and as it
// is now. It is never built — the docker of the comparison is not a Docker —, and lies here as text, so
// that no check of the repository's own images takes its Dockerfile for one.
import fs from 'node:fs/promises';
import path from 'node:path';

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

async function put(folder, of) {
    await fs.rm(folder, { recursive: true, force: true });
    for (const [name, content] of Object.entries(of)) {
        if (content !== null) {
            await fs.mkdir(path.dirname(path.join(folder, name)), { recursive: true });
            await fs.writeFile(path.join(folder, name), content);
        }
    }
}

/**
 * Puts the kit into the folder of courses of the gradus at `url`: the learner confirms it as it was, by
 * gradus's API, and it changes in its folder. Its id in gradus.
 */
export async function putOwnKit(url, courses) {
    const folder = path.join(courses, 'kits', OWN_KIT);
    const id = `own-${OWN_KIT}`;
    await put(folder, { ...files, ...before });
    const asked = await fetch(new URL(`api/kits/${id}/confirmation`, url));
    const { hash } = await asked.json();
    const confirmed = await fetch(new URL(`api/kits/${id}/confirm`, url), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ hash }),
    });
    if (!confirmed.ok) {
        throw new Error(`the kit was not confirmed: ${confirmed.status} ${await confirmed.text()}`);
    }
    await put(folder, files);
    return id;
}
