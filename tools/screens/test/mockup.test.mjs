// gradus's screens against the interface mockup, state by state: the start screen against
// draft/mockup/Start.dc.html, the course's chat against draft/mockup/Main.dc.html, its
// conversation had with the tutor of tutor.mjs, and the course's page against
// draft/mockup/CourseHome.dc.html, its route built by the same tutor. The check of
// `just ci-web-mockup`. GRADUS names the binary to compare, which the recipe builds.
//
// A state that differs fails and leaves in .screens/ the mockup's snapshot, gradus's and their
// difference, red over gradus's.

import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { after, before, test } from 'node:test';

import { compare, launch, OUT, record, SCREENS, serveGradus, serveMockup, shoot, steps, style } from '../screens.mjs';

let browser;
let page;
let mockup;
let gradus;

before(async () => {
    const binary = process.env.GRADUS;
    assert.ok(binary, 'GRADUS names no binary of gradus to compare: run just ci-web-mockup, which builds it.');
    await fs.rm(OUT, { recursive: true, force: true });
    browser = await launch();
    page = await browser.newPage();
    mockup = await serveMockup();
    gradus = await serveGradus(binary);
});

after(async () => {
    await gradus?.close();
    await mockup?.close();
    await browser?.close();
});

for (const screen of SCREENS) {
    // The page of gradus the screen is at: the conversation of the chat is had once, for all its states.
    let url;
    const at = async () => {
        url ??= screen.prepare ? await screen.prepare(browser, gradus.url) : gradus.url;
        return url;
    };
    for (const state of screen.states) {
        test(`${screen.name}, ${state.name}: gradus is drawn as the mockup`, async () => {
            const expected = await shoot(browser, new URL(screen.mockup, mockup.url).href, screen, state, {
                style: style(screen.departures),
                steps: steps(screen.departures),
                mockup: true,
            });
            const actual = await shoot(browser, await at(), screen, state);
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
