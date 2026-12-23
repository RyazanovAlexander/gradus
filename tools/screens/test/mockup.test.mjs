// gradus's screens against the interface mockup, state by state: the start screen against
// draft/mockup/Start.dc.html, the list of the courses with no course against
// draft/mockup/Courses.dc.html, the course's chat against draft/mockup/Main.dc.html, its
// conversation had with the tutor of tutor.mjs, the course's page against
// draft/mockup/CourseHome.dc.html, its route built by the same tutor, the list of the courses with
// courses against draft/mockup/CourseList.dc.html, the lesson against draft/mockup/Lesson.dc.html,
// opened by the same tutor, and with each state of its IDE against the board that draws it, the
// finish against the boards of the finish, and the kits, with none of the learner's own and with
// some, and the page of a kit, its image built and not, and of a kit of the learner's own, against
// draft/mockup/Kits.dc.html, KitsOwn.dc.html, Kit.dc.html and KitOwn.dc.html, the dialog that deletes such a
// kit, alone, against draft/mockup/KitDeletion.dc.html, and the card of a kit in
// the chat of a course and of a lesson, alone, against its states on draft/mockup/ChatKit.dc.html, and the places where
// the learner waits for the tutor, alone, against draft/mockup/Waiting.dc.html. The check of `just ci-web-mockup`. GRADUS names the binary to compare, which the
// recipe builds.
//
// Each screen is drawn by a gradus of its own, with a folder of courses of its own, so that what one
// screen makes is not seen on another. A screen that resets its gradus has it reset before each
// snapshot of gradus, or, where a state resets it by itself, before that one's.
//
// A state that differs fails and leaves in .screens/ the mockup's snapshot, gradus's and their
// difference, red over gradus's.

import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { after, before, test } from 'node:test';

import {
    bring,
    compare,
    launch,
    OUT,
    record,
    SCREENS,
    serveGradus,
    serveMockup,
    shoot,
    steps,
    style,
} from '../screens.mjs';

const binary = process.env.GRADUS;
let browser;
let page;
let mockup;
const servers = [];

before(async () => {
    assert.ok(binary, 'GRADUS names no binary of gradus to compare: run just ci-web-mockup, which builds it.');
    await fs.rm(OUT, { recursive: true, force: true });
    browser = await launch();
    page = await browser.newPage();
    mockup = await serveMockup();
});

after(async () => {
    for (const gradus of servers) {
        await gradus.close();
    }
    await mockup?.close();
    await browser?.close();
});

for (const screen of SCREENS) {
    // The page of gradus the screen is at, in a gradus of its own: what it is prepared with, the
    // conversation of the chat, say, is had once, for all its states, and if it fails, it fails them
    // all, not tried again for each.
    let prepared;
    const at = () => {
        prepared ??= (async () => {
            const gradus = await serveGradus(binary);
            servers.push(gradus);
            return { gradus, url: screen.prepare ? await screen.prepare(browser, gradus.url, gradus) : gradus.url };
        })();
        return prepared;
    };
    for (const state of screen.states) {
        test(`${screen.name}, ${state.name}: gradus is drawn as the mockup`, async () => {
            // gradus is prepared first: a departure may draw what the preparing made, as the date of the finish.
            const { gradus, url } = await at();
            const expected = await shoot(browser, new URL(screen.mockup, mockup.url).href, screen, state, {
                style: style(screen.departures),
                steps: steps(screen.departures),
                mockup: true,
            });
            const actual = await shoot(browser, await bring(gradus, url, screen, state), screen, state);
            const { pixels, box, diff } = await compare(page, expected, actual);
            if (pixels > 0) {
                const base = await record(OUT, `${screen.name} ${state.name}`, { expected, actual, diff });
                assert.fail(
                    `${pixels} pixels differ from the mockup, within [${box.join(', ')}]: ${path.relative(process.cwd(), base)}.{mockup,gradus,diff}.png`,
                );
            }
        });
    }
}
