// The start screen of gradus against draft/mockup/Start.dc.html, state by state: the check of
// `just ci-web-mockup`. GRADUS names the binary to compare, which the recipe builds.
//
// A state that differs fails and leaves in .screens/ the mockup's snapshot, gradus's and their
// difference, red over gradus's.

import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import path from 'node:path';
import { after, before, test } from 'node:test';

import { compare, launch, OUT, record, STATES, serveMockup, shoot, startGradus, style } from '../screens.mjs';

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
    gradus = await startGradus(binary);
});

after(async () => {
    await gradus?.close();
    await mockup?.close();
    await browser?.close();
});

for (const state of STATES) {
    test(`${state.name}: gradus is drawn as the mockup`, async () => {
        const expected = await shoot(browser, new URL('Start.dc.html', mockup.url).href, state, {
            style: style(),
            mockup: true,
        });
        const actual = await shoot(browser, gradus.url, state);
        const { pixels, box, diff } = await compare(page, expected, actual);
        if (pixels > 0) {
            const base = await record(OUT, state.name, { expected, actual, diff });
            assert.fail(
                `${pixels} pixels differ from the mockup, within [${box.join(', ')}]: ${path.relative(process.cwd(), base)}.{mockup,gradus,diff}.png`,
            );
        }
    });
}
