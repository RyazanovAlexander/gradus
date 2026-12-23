// The comparison of gradus's screens with the interface mockup by snapshots: both are drawn in the
// same Chrome Headless Shell, state by state, at the size the mockup draws the screen at, and must
// be the same to the pixel. The mockup is the reference as it is in draft/mockup/, served by
// tools/mockup/serve.mjs; gradus is the binary, served by its own server. No snapshot is kept.
//
// The screens are the start screen, the list of the courses with no course and with courses, the
// course's chat, the course's page, the lesson with its IDE and in each state of the IDE, its kit of the
// learner's own waiting to be confirmed among them, and the
// finish — the chat, the page and the list of the courses at it —, and the kits, those built into
// gradus alone and with the learner's own among them, and the page of a kit, its image built and not, and
// of a kit of the learner's own that waits to be confirmed; and, alone, the card of a kit the tutor wrote, in the chat
// of a course and in that of a lesson, against the sheet of its states; and, alone too, the places where the learner
// waits for the tutor, against the board that draws them. The chat's conversation is the mockup's: gradus calls a tutor of tutor.mjs, an
// OpenAI-compatible API that answers with the mockup's words and calls its tools for the mockup's
// widgets, and the learner's words and answers are given as the mockup has them; once the goal is
// confirmed, the tutor builds the mockup's route, and the chat opens the course's page; the action
// that continues the lesson there has the tutor open a lesson on each node the mockup draws as
// proven by a run, which the learner's check has it check by a run, and then the mockup's lesson,
// whose files it writes; past it, the tutor takes the course to the finish the mockup draws. gradus
// runs a docker of the comparison's own, FAKE_DOCKER, which answers as a Docker in the state a
// screen draws and gives the board's drawing of code-server's workbench in place of the live IDE.
// Each screen is drawn by a gradus of its own, so that the courses one makes are not seen on
// another.
//
// gradus departs from the mockup where the owner decided so. Those departures are written here, in
// the departures of a screen and in the step `mockup` of a state, and applied to the mockup before
// it is drawn; the rest of the screen is compared whole. The step `mockup` of a state may also draw
// on a board what the mockup's README says in words and no board draws: a state of the page of a
// kit.
//
// The page asks the network for nothing: a request to another address than the server's own is
// aborted, so the mockup takes the system's font, as gradus does.

import { spawn } from 'node:child_process';
import { once } from 'node:events';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from 'playwright';

import { createServer } from '../mockup/serve.mjs';
import {
    changeCourseKit,
    changeDraft,
    forgetExample,
    OWN_KIT,
    putCourseKit,
    putFormerKit,
    putNewVersion,
    putOwnKit,
    putOwnKits,
} from './ownkit.mjs';
import { ask, contextFor, keepToken } from './token.mjs';
import {
    ANSWER,
    ANSWER_TO_SCALE,
    ANSWERS,
    CHOSEN,
    DESIGN,
    DRAWN_KIT,
    FINISH_ASK,
    FINISH_WORDS,
    GOAL,
    KIT_AGAIN,
    KIT_ASK,
    LEAKS,
    PAGE as LESSON_PAGE,
    LESSON_REPLIES,
    MESSAGE,
    MODEL,
    NOT_READY,
    PROVEN,
    QUESTION,
    REPLIES,
    SYNC,
    serveTutor,
    TOPICS,
    WAITS,
} from './tutor.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));

/** Where a comparison that failed leaves its snapshots: ignored by git. */
export const OUT = path.resolve(HERE, '../../.screens');

/** A point with nothing under it, in a page of the size: the pointer waits there, so it lights nothing it should not. */
const away = (viewport) => ({ x: viewport.width - 1, y: viewport.height - 1 });

const FIELD = 'Что и зачем вы хотите изучить';

/** The chat's button that sends has nothing to send while the field is empty: it is drawn muted then. */
const sendMuted = (seen) => ({
    name: '«Отправить» muted, not amber, while the field is empty',
    seen,
    css: ':has(> input:placeholder-shown) > button[aria-label="Отправить"] { background: #23272e !important; } :has(> input:placeholder-shown) > button[aria-label="Отправить"] svg { stroke: #a3abb6 !important; }',
});

/**
 * The field of the request and the chat's field draw no ring of the focus around their text, by the
 * owner's decision: the mockup leaves the browser's ring, outline-offset 6px, inside the rounded field.
 */
const noRing = (seen) => ({
    name: 'no ring of the focus around the text of the field',
    seen,
    css: 'input[type="text"] { outline: none !important; }',
});

/**
 * The button of the menu of a course's actions, as draft/mockup/CourseList.dc.html draws it on its
 * pinned card: gradus has it on every card of the list, beside the course's name on its page and at
 * the end of its chat's header (DECISIONS.md, entry 37), where no other board draws it. A departure
 * adds it to the mockup in a frame of its own, `margin` around it, as gradus holds it.
 */
const menuOfACourse = (margin = '0') =>
    `<div style="position: relative; flex-shrink: 0; display: inline-flex; vertical-align: top; margin: ${margin}"><button type="button" aria-label="Действия с курсом" style="width: 44px; height: 44px; flex-shrink: 0; display: flex; align-items: center; justify-content: center; border: 0; border-radius: 12px; background: #2F353E; color: #ECEEF1; cursor: pointer"><svg aria-hidden="true" width="20" height="20" viewBox="0 0 20 20" style="fill: currentColor; stroke: none"><circle cx="5" cy="10" r="1.5"></circle><circle cx="10" cy="10" r="1.5"></circle><circle cx="15" cy="10" r="1.5"></circle></svg></button></div>`;

/** The item `label` of the rail under the pointer, and its tooltip shown. */
function hover(label) {
    return async (page) => {
        await page.locator('nav').getByLabel(label, { exact: true }).hover();
        await page.getByRole('tooltip').waitFor();
    };
}

/**
 * The example `label` chosen, which puts `request` in the field. gradus moves the focus into the
 * field when an example is chosen, by the owner's choice, with the caret at the end; the mockup
 * leaves it on the example. The field draws no ring of the focus, and the snapshot no caret, so the
 * focus is seen on neither. A request that wraps, `wraps`, grows gradus's field downwards, by the
 * owner's decision of 2026-12-13, where the mockup's field of one line scrolls it: the mockup's field
 * becomes a textarea drawn as web/src/start.css draws gradus's, as high as its text.
 */
function example(label, request, wraps = false) {
    const state = {
        name: `the example «${label}» chosen`,
        act: async (page, viewport) => {
            await page.getByRole('button', { name: label, exact: true }).click();
            await page.mouse.move(away(viewport).x, away(viewport).y);
            const field = await page.getByLabel(FIELD, { exact: true }).elementHandle();
            await page.waitForFunction(([input, text]) => input.value === text, [field, request]);
        },
    };
    if (wraps) {
        state.mockup = async (page) => {
            await page.getByLabel(FIELD, { exact: true }).evaluate((input) => {
                const area = document.createElement('textarea');
                area.rows = 1;
                area.value = input.value;
                area.style.cssText = input.style.cssText;
                Object.assign(area.style, { display: 'block', padding: '13px 0', resize: 'none', outline: 'none' });
                input.parentElement.style.alignItems = 'flex-end';
                input.replaceWith(area);
                area.style.height = `${area.scrollHeight}px`;
            });
        };
    }
    return state;
}

/**
 * The start screen, draft/mockup/Start.dc.html, against gradus's page at /.
 *
 * Its departure, a style laid over the mockup, with the state it is seen in: the button that starts
 * the course has nothing to send while the field is empty: it is drawn muted then, not amber.
 *
 * Its states, what is done to the page before its snapshot: `mockup`, where there is one, is a
 * departure of the owner's, done to the mockup alone after `act`.
 */
export const START = {
    name: 'the start screen',
    mockup: 'Start.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: (page) => page.getByRole('heading', { name: 'Чему хотите научиться?' }).waitFor(),
    departures: [
        {
            name: '«Начать курс» muted, not amber, while the field is empty',
            seen: 'the start',
            css: ':has(> input:placeholder-shown) > a[aria-label="Начать курс"] { background: #23272e !important; } :has(> input:placeholder-shown) > a[aria-label="Начать курс"] svg { stroke: #a3abb6 !important; }',
        },
    ],
    states: [
        { name: 'the start', act: async () => {} },
        { name: 'the tooltip of «Открыть панель»', act: hover('Открыть панель') },
        { name: 'the tooltip of «Мои курсы»', act: hover('Мои курсы') },
        { name: 'the tooltip of «Наборы»', act: hover('Наборы') },
        {
            name: 'the panel open',
            act: async (page, viewport) => {
                await page.getByLabel('Открыть панель', { exact: true }).click();
                await page.getByLabel('Свернуть панель', { exact: true }).waitFor();
                await page.mouse.move(away(viewport).x, away(viewport).y);
            },
        },
        example('Конкурентность в Go', 'Составь мне курс по конкурентности в Go от азов до продвинутого уровня.', true),
        example('Профилирование и ускорение кода на Go', 'Научи меня профилировать и ускорять код на Go.'),
    ],
};

const MESSAGE_FIELD = 'Сообщение тьютору';

/**
 * The conversation of the mockup's chat, had in gradus at `url` as a learner has it: the course made
 * from the start screen, the scale answered, the message sent, until the tutor drafts the goal.
 */
async function converse(page, url) {
    await page.goto(url);
    await page.getByRole('button', { name: 'Конкурентность в Go', exact: true }).click();
    await page.getByRole('button', { name: 'Начать курс', exact: true }).click();
    await page.getByText(ANSWERS[0], { exact: true }).waitFor();
    await page.locator('textarea[aria-disabled="false"]').waitFor();
    for (const [i, topic] of TOPICS.entries()) {
        await page.getByLabel(topic, { exact: true }).fill(String(CHOSEN[i]));
    }
    await page.getByRole('button', { name: 'Отправить ответы', exact: true }).click();
    await page.getByText(ANSWER_TO_SCALE, { exact: true }).waitFor();
    await page.locator('textarea[aria-disabled="false"]').waitFor();
    const field = page.getByLabel(MESSAGE_FIELD, { exact: true });
    await field.fill(MESSAGE);
    await field.press('Enter');
    await page.getByText(ANSWERS.at(-1), { exact: true }).waitFor();
    await page.getByRole('button', { name: REPLIES[0], exact: true }).waitFor();
}

/**
 * The course's chat, draft/mockup/Main.dc.html, against the chat of a course gradus made from the
 * mockup's request, with the mockup's conversation: the request; the tutor's words and its scale,
 * which the learner answers with the mockup's steps; the tutor's answer to the scale; the learner's
 * message; the tutor's words, its draft of the goal and its ready replies.
 *
 * Its departures, each seen in the conversation: a scale sent calls the tutor (DECISIONS.md, entry 29), whose answer the mockup leaves
 * out: a step adds it to the mockup, since no style adds a text. The course's name is the subject
 * of its goal's draft (entry 28), which says more than the mockup's name: a step. The
 * conversation fits the mockup's window, as gradus draws it. The button that
 * sends is muted while the field is empty, as the one that starts the course is. The menu of the
 * course's actions ends the header (entry 37): a step.
 */
export const CHAT = {
    name: 'the chat',
    mockup: 'Main.dc.html',
    viewport: { width: 1440, height: 1407 },
    // The mockup's title, or gradus's once the conversation is all there and the field open.
    ready: async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
        if (await page.locator('.chat').count()) {
            await page.getByText(ANSWERS.at(-1), { exact: true }).waitFor();
            await page.getByRole('button', { name: REPLIES[0], exact: true }).waitFor();
            await page.locator('textarea[aria-disabled="false"]').waitFor();
            // The card of the goal names its kit by the kit's id until the names of the kits are read.
            await page.waitForFunction((id) => {
                const values = [...document.querySelectorAll('.chat-goal-label')]
                    .filter((label) => label.nextElementSibling?.classList.contains('chat-goal-value'))
                    .map((label) => label.nextElementSibling?.textContent);
                return values.length > 0 && !values.includes(id);
            }, DRAWN_KIT);
        }
    },
    // The course is made once, through the start screen, as the learner makes one, and the
    // conversation is had in it; each state opens it anew.
    prepare: async (browser, url) => {
        const context = await contextFor(browser, url);
        try {
            const page = await context.newPage();
            await offline(page, url);
            await converse(page, url);
            return page.url();
        } finally {
            await context.close();
        }
    },
    departures: [
        {
            // A turn of its own after the scale's, parted from it by a line, as gradus parts two turns
            // of the tutor with no message of the learner between them.
            name: 'the tutor’s answer to the scale, which the mockup leaves out',
            seen: 'the conversation',
            step: async (page, answer) => {
                await page
                    .locator('main section')
                    .first()
                    .evaluate((scale, text) => {
                        const said = document.createElement('div');
                        said.style.cssText = 'padding-top: 24px; border-top: 1px solid #2F353E';
                        said.textContent = text;
                        scale.parentElement.after(said);
                    }, answer);
            },
            arg: ANSWER_TO_SCALE,
        },
        {
            name: 'the subject of the goal as the course’s name',
            seen: 'the conversation',
            step: async (page, subject) => {
                await page.getByRole('heading', { level: 1 }).evaluate((title, text) => {
                    title.textContent = text;
                }, subject);
            },
            arg: GOAL.subject,
        },
        {
            name: '«Отправить» muted, not amber, while the field is empty',
            seen: 'the conversation',
            css: ':has(> input:placeholder-shown) > button[aria-label="Отправить"] { background: #23272e !important; } :has(> input:placeholder-shown) > button[aria-label="Отправить"] svg { stroke: #a3abb6 !important; }',
        },
        {
            name: 'the menu of the course’s actions at the header’s end',
            seen: 'the conversation',
            step: async (page, menu) => {
                await page.locator('header').evaluate((header, markup) => {
                    header.style.display = 'flex';
                    header.style.alignItems = 'center';
                    header.style.gap = '16px';
                    const title = header.querySelector('h1');
                    title.style.flexGrow = '1';
                    title.style.minWidth = '0';
                    header.insertAdjacentHTML('beforeend', markup);
                }, menu);
            },
            arg: menuOfACourse('-10px 0'),
        },
        noRing('a message typed'),
    ],
    states: [
        { name: 'the conversation', act: async () => {} },
        {
            name: 'a message typed',
            act: async (page) => {
                await page.getByLabel(MESSAGE_FIELD, { exact: true }).fill('Когда начнём?');
            },
        },
    ],
};

/**
 * The conversation of the chat had in gradus at `url`, then the goal confirmed: the tutor builds the
 * mockup's route, and the chat opens the course's page by itself.
 */
async function route(page, url) {
    await converse(page, url);
    await page.getByRole('button', { name: 'Подтвердить и построить маршрут', exact: true }).click();
    await page.waitForURL(/\/courses\/[^/]+$/);
    await page.getByRole('region', { name: 'Маршрут курса' }).waitFor();
}

/**
 * The route built, then the action that continues the lesson on the course's page, and the lesson's
 * screen comes: the tutor opens a lesson on each node of PROVEN in turn, which the learner's check
 * from its tasks has it check by a run and close with a verdict that the solution is right, and the
 * same action of the screen asks for the next; last the mockup's lesson, whose files the tutor
 * writes, and its IDE in its place; then the learner's question in the chat, the panel's other tab,
 * and the tutor's answer and ready replies.
 */
async function lesson(page, url) {
    await route(page, url);
    await page
        .getByRole('region', { name: 'Текущий урок' })
        .getByRole('button', { name: 'Продолжить урок', exact: true })
        .click();
    await page.waitForURL(/\/courses\/[^/]+\/lesson$/);
    for (const { title } of PROVEN) {
        await page.getByRole('heading', { level: 1, name: title, exact: true }).waitFor();
        await checkByTasks(page, 'Вердикт · проверено запуском');
        await page
            .getByRole('region', { name: 'Урок не открыт' })
            .getByRole('button', { name: 'Продолжить урок', exact: true })
            .click();
    }
    await page.getByRole('heading', { level: 1, name: 'Модель памяти и гонки данных', exact: true }).waitFor();
    await page.getByRole('region', { name: 'IDE урока' }).waitFor();
    // The first check, from the tasks: its first task right, the second current (DECISIONS.md, entry 40).
    const tasks = page.getByRole('tabpanel', { name: 'Задачи' });
    await tasks.locator('button[aria-disabled="false"]', { hasText: 'Проверить' }).waitFor();
    await tasks.getByRole('button', { name: 'Проверить', exact: true }).click();
    await tasks.getByText('Задача 2 из 3', { exact: true }).waitFor();
    await tasks.locator('button[aria-disabled="false"]', { hasText: 'Проверить' }).waitFor();
    // The question is asked in the chat, the panel's other tab.
    await page.getByRole('button', { name: /^Чат/ }).click();
    const chat = page.getByRole('tabpanel', { name: 'Чат с тьютором' });
    await chat.locator('textarea[aria-disabled="false"]').waitFor();
    const field = chat.getByLabel(MESSAGE_FIELD, { exact: true });
    await field.fill(QUESTION);
    await field.press('Enter');
    await chat.getByText(ANSWER, { exact: true }).waitFor();
    await chat.getByRole('button', { name: LESSON_REPLIES[0], exact: true }).waitFor();
}

/** Sets the text of the element `selector` finds in the page to `text`. */
const say = (selector, text) => async (page) => {
    await page.locator(selector).evaluate((element, said) => {
        element.textContent = said;
    }, text);
};

/**
 * The course's page, draft/mockup/CourseHome.dc.html, against gradus's page of the course whose
 * conversation the chat had, once its goal is confirmed, the tutor has built the mockup's route and
 * opened the mockup's lesson, whose node is where the learner is.
 *
 * Its departures (DECISIONS.md, entries 26 and 32), each a step over the mockup: the course's name
 * the subject of the goal; the goal its why as it is; the link to the chat with the tutor under it.
 * The menu of the course's actions at the right of its name (entry 37).
 * The route — the legend, the graph in rows with its tracks, and the finish with the abilities of
 * the goal — the board draws as gradus does, since the owner's remark of 2026-12-13.
 */
export const PAGE = {
    name: 'the course’s page',
    mockup: 'CourseHome.dc.html',
    viewport: { width: 1440, height: 1240 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
        await page.getByRole('region', { name: 'Маршрут курса' }).waitFor();
    },
    // The conversation of the chat, then the goal confirmed: the chat opens the page by itself once
    // the tutor has built the route; then the lesson asked for and opened.
    prepare: async (browser, url) => {
        const context = await contextFor(browser, url);
        try {
            const page = await context.newPage();
            await offline(page, url);
            await lesson(page, url);
            return page.url().replace(/\/lesson$/, '');
        } finally {
            await context.close();
        }
    },
    departures: [],
    states: [{ name: 'the page', act: async () => {} }],
};

PAGE.departures = pageDepartures('the page');

/**
 * The departures of the course's page seen in the state `seen` (DECISIONS.md, entries 26 and 32);
 * `finished`, those of the page at its finish, whose mockup draws the link to the chat with the
 * tutor. The route — its legend, its graph and its finish — the boards draw as gradus does.
 */
function pageDepartures(seen, finished = false) {
    const all = [
        {
            name: 'the subject of the goal as the course’s name',
            seen,
            step: say('main h1', GOAL.subject),
        },
        {
            name: 'the goal its «зачем» as it is',
            seen,
            step: say('main h1 + div', `Цель: ${GOAL.why}`),
        },
        {
            name: '«Чат с тьютором» under the goal',
            seen,
            step: async (page) => {
                await page.locator('main h1 + div').evaluate((goal) => {
                    const link = document.createElement('a');
                    link.href = '#';
                    link.textContent = 'Чат с тьютором';
                    link.style.cssText =
                        'align-self: flex-start; display: inline-flex; align-items: center; min-height: 44px; font-size: 14px; color: #F2B866; text-decoration: none';
                    goal.after(link);
                });
            },
        },
        // Last: the steps before find the goal right after the name.
        {
            name: 'the menu of the course’s actions at the right of its name',
            seen,
            step: async (page, menu) => {
                await page.locator('main h1').evaluate((title, markup) => {
                    const line = document.createElement('div');
                    line.style.cssText = 'display: flex; align-items: center; gap: 16px';
                    title.before(line);
                    line.append(title);
                    title.style.flexGrow = '1';
                    title.style.minWidth = '0';
                    line.insertAdjacentHTML('beforeend', markup);
                }, menu);
            },
            arg: menuOfACourse('-2px 0'),
        },
    ];
    const drawn = ['«Чат с тьютором» under the goal'];
    return finished ? all.filter((departure) => !drawn.includes(departure.name)) : all;
}

/** The page of the list of the courses of the gradus at `url`. */
const list = (url) => new URL('courses', url).href;

/** Opens the panel and waits for its last item, the link to the kits, in words. */
const openPanel = async (page, viewport) => {
    await page.getByLabel('Открыть панель', { exact: true }).click();
    await page.getByLabel('Свернуть панель', { exact: true }).waitFor();
    await page.locator('nav').getByRole('link', { name: 'Наборы', exact: true }).waitFor();
    await page.mouse.move(away(viewport).x, away(viewport).y);
};

/**
 * The list of the courses with no course, draft/mockup/Courses.dc.html, against gradus's list of
 * courses at /courses, in a gradus with none.
 *
 * Its departures (DECISIONS.md, entry 26), each a style or a step over the mockup: the
 * dialog of a new course, which the mockup draws open, not there — the button of a new course leads to the start screen; the point that promises a
 * check by running says a check by running where it can be run (entry 32). Its point on practice in
 * the IDE is the mockup's (entry 35).
 */
export const EMPTY = {
    name: '«Мои курсы» with no course',
    mockup: 'Courses.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: (page) =>
        page
            .getByRole('heading', { level: 2, name: 'Курс — это разговор с тьютором и маршрут к вашей цели' })
            .waitFor(),
    prepare: async (_browser, url) => list(url),
    departures: [
        {
            name: 'the dialog «Новый курс» not there',
            seen: 'the list with no course',
            step: async (page) => {
                await page.getByRole('button', { name: 'Закрыть', exact: true }).click();
                await page.getByRole('dialog').waitFor({ state: 'detached' });
            },
        },
        {
            name: 'the point of the check as entry 32 has it',
            seen: 'the list with no course',
            step: async (page) => {
                await page
                    .getByText('Решения проверяются запуском, а не на глаз', { exact: true })
                    .evaluate((point) => {
                        point.textContent = 'Решения проверяются запуском, где это возможно';
                    });
            },
        },
    ],
    // Its panel, with no course, is the start screen's: compared there.
    states: [{ name: 'the list with no course', act: async () => {} }],
};

/** The request of the course still in its chat, made from the start screen's example. */
const PROFILING = 'Научи меня профилировать и ускорять код на Go.';

/**
 * The list of the courses with courses, draft/mockup/CourseList.dc.html, against gradus's list of
 * the courses the comparison makes: one from the start screen's example on profiling and speeding
 * up Go code, whose goal is still settled in its chat, and after it the course of the chat's
 * conversation, its goal confirmed, its route built and its lesson opened, so changed last and
 * listed first.
 *
 * Its departures (DECISIONS.md, entry 26), each a style or a step over the mockup: no search and
 * no sorting; one grid of cards, with no sections and no pinning, each card with the button of the
 * menu of the course's actions the board draws on its pinned card, the menu closed (entry 37); the two
 * courses the comparison makes, not the mockup's three; their names the subject of the goal and the
 * request (entry 28). The course with a route has its lesson open, so its second line is the
 * mockup's, the node where the learner is.
 */
export const COURSES = {
    name: '«Мои курсы» with courses',
    mockup: 'CourseList.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: (page) => page.getByRole('link', { name: /Цель уточняется в чате/ }).waitFor(),
    prepare: async (browser, url) => {
        const context = await contextFor(browser, url);
        try {
            const page = await context.newPage();
            await offline(page, url);
            await page.goto(url);
            await page.getByRole('button', { name: 'Профилирование и ускорение кода на Go', exact: true }).click();
            await page.getByRole('button', { name: 'Начать курс', exact: true }).click();
            await page.getByText(ANSWERS[0], { exact: true }).waitFor();
            await page.locator('textarea[aria-disabled="false"]').waitFor();
            await lesson(page, url);
            return list(url);
        } finally {
            await context.close();
        }
    },
    departures: [
        {
            name: 'no search and no sorting',
            seen: 'the list',
            css: 'button[aria-label="Поиск по курсам"], button[aria-label="Сортировка"] { display: none !important; }',
        },
        {
            name: 'one grid of cards, with no sections and no pinning, each with the menu of the course’s actions',
            seen: 'the list',
            step: async (page, menu) => {
                await page.locator('main').evaluate((main, markup) => {
                    const [pinned, rest] = main.querySelectorAll('section');
                    const grid = pinned.querySelector('div');
                    // The pinned card keeps its button of the menu, the menu closed, and has no pin:
                    // every card is drawn so (DECISIONS.md, entry 37).
                    const held = grid.firstElementChild;
                    const link = held.querySelector('a');
                    held.replaceChildren(link);
                    held.insertAdjacentHTML('beforeend', markup);
                    for (const other of rest.querySelectorAll('a')) {
                        const card = held.cloneNode(false);
                        other.style.cssText = link.style.cssText;
                        card.append(other);
                        card.insertAdjacentHTML('beforeend', markup);
                        grid.append(card);
                    }
                    rest.remove();
                    pinned.querySelector('h2').remove();
                }, menu);
            },
            arg: menuOfACourse(),
        },
        {
            name: 'the two courses the comparison makes, not the mockup’s three',
            seen: 'the list',
            step: async (page) => {
                // The card, its link and its menu.
                await page.getByRole('link', { name: /Go с нуля/ }).evaluate((link) => link.parentElement.remove());
            },
        },
        {
            name: 'the names of the courses the subject of the goal and the request',
            seen: 'the list',
            step: async (page, names) => {
                await page.locator('main').evaluate((main, [subject, request]) => {
                    for (const name of main.querySelectorAll('a span[style*="font-weight: 500"]')) {
                        if (name.textContent === 'Конкурентность в Go') {
                            name.textContent = subject;
                        } else if (name.textContent === 'Профилирование кода на Go') {
                            name.textContent = request;
                        }
                    }
                }, names);
            },
            arg: [GOAL.subject, PROFILING],
        },
    ],
    states: [
        { name: 'the list', act: async () => {} },
        {
            name: 'the panel open',
            act: openPanel,
            // Opening the panel draws the mockup's screen anew: the departures' steps are done after it.
            redraws: true,
        },
    ],
};

/** The boards of the mockup, in draft/mockup/. */
const BOARDS = path.resolve(HERE, '../../draft/mockup');

/**
 * The text of an element of a board's markup: its entities read as the browser reads them. Its tags
 * are taken out until none is left: one pass would leave a tag that taking out another put together.
 */
export const textOf = (markup) => {
    let text = markup;
    for (let before = null; before !== text; ) {
        before = text;
        text = text.replace(/<[^<>]*>/g, '');
    }
    return text
        .replace(/&lt;/g, '<')
        .replace(/&gt;/g, '>')
        .replace(/&quot;/g, '"')
        .replace(/&#39;/g, "'")
        .replace(/&amp;/g, '&');
};

/**
 * The lines of the build's output the board draws, draft/mockup/LessonBuilding.dc.html or
 * LessonBuildFailed.dc.html, as text, in their order: the docker of the comparison writes them as
 * its build, a step of k of n written k of `of` (BUILD_STEPS). Of a board that draws a sheet of states,
 * draft/mockup/ChatKit.dc.html, those of the first drawing of the `state`.
 */
export async function outputOf(board, of = BUILD_STEPS, state = null) {
    const whole = await fs.readFile(path.join(BOARDS, board), 'utf8');
    const drawn = whole.split('data-state="');
    const markup = state === null ? whole : (drawn.find((part) => part.startsWith(`${state}"`)) ?? '');
    const lines = [
        ...markup.matchAll(
            /<div style="min-height: 18px; white-space: pre-wrap; overflow-wrap: anywhere">(.*?)<\/div>/g,
        ),
    ];
    return lines.map(([, line]) => textOf(line).replace(/\[(\d+)\/\d+\]/, `[$1/${of}]`));
}

/**
 * The workbench of code-server the board of the lesson draws, draft/mockup/Lesson.dc.html, as a page
 * of its own: what the docker of the comparison gives through the bridge in place of the live IDE,
 * so that the iframe of gradus's lesson shows the same drawing as the board's main area, edge to
 * edge (entry 35, "Decided since … by the frame of the lesson"). The page has the ground of the
 * board under it, and its font.
 */
export async function workbench() {
    const markup = await fs.readFile(path.join(BOARDS, 'Lesson.dc.html'), 'utf8');
    const section =
        /<section aria-label="IDE урока"[^>]*>([\s\S]*?)<\/section>\s*<\/div>\s*<sc-if value="\{\{ pageShown \}\}"/.exec(
            markup,
        );
    if (!section) {
        throw new Error('draft/mockup/Lesson.dc.html draws no workbench in the section «IDE урока»');
    }
    return `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>code-server</title>
<style>
html, body { height: 100%; }
body { margin: 0; display: flex; flex-direction: column; background: #0F1114; color: #ECEEF1; font-family: Inter, system-ui, sans-serif; font-size: 15px; line-height: 22px; }
</style>
</head>
<body>${section[1]}</body>
</html>
`;
}

/**
 * The departures of the lesson's screen in the state `seen`, against a board of the lesson with the
 * IDE (DECISIONS.md, entries 26 and 35), each a style or a step over the mockup: the course's name
 * the subject of the goal, a step; and, in the state `chat` where the chat is in sight, the button
 * that sends muted while the field is empty, as in the chat. The board holds the screen to the
 * window itself, as the lesson in three areas does: its panel's field and the actions of its tasks
 * at the window's bottom.
 */
function lessonDepartures(seen, chat = null) {
    return [
        {
            name: 'the subject of the goal as the course’s name',
            seen,
            step: async (page, subject) => {
                await page.locator('header h1').evaluate((title, text) => {
                    title.previousElementSibling.textContent = text;
                }, subject);
            },
            arg: GOAL.subject,
        },
        ...(chat === null ? [] : [sendMuted(chat)]),
    ];
}

/**
 * Hands the solution of the open lesson in with the action of its tasks, the panel's tab the lesson's
 * screen opens on, and waits for the verdict, in the chat beside them, and the lesson closed.
 */
async function checkByTasks(page, verdict) {
    await page.getByRole('button', { name: 'Задачи', exact: true }).click();
    const tasks = page.getByRole('tabpanel', { name: 'Задачи' });
    await tasks.locator('button[aria-disabled="false"]', { hasText: 'Проверить' }).waitFor();
    await tasks.getByRole('button', { name: 'Проверить', exact: true }).click();
    await page.locator('section[aria-label="Вердикт"]', { hasText: verdict }).first().waitFor({ state: 'attached' });
    await page.getByRole('region', { name: 'Урок не открыт' }).waitFor();
}

/**
 * Waits for the lesson: the board's title, or gradus's lesson with `main` drawn, its tasks — the
 * code of the first task that names the lesson's file counter.go, a link once gradus has read the
 * workspace's paths; the third task, which names task.md, is hidden —, and the chat's answer and
 * replies, out of sight on the panel's other tab. With `links` false the lesson has no link to a file:
 * nothing shows one while gradus may not use the course's kit and no container of it lives.
 */
const lessonReady =
    (main, { links = true } = {}) =>
    async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
        if (await page.locator('.lesson').count()) {
            await main(page);
            const tasks = page.getByRole('tabpanel', { name: 'Задачи' });
            await tasks.locator('button[aria-disabled="false"]').first().waitFor();
            await tasks.getByText('Задача 2 из 3', { exact: true }).waitFor();
            await tasks.locator(links ? 'button.md-path' : 'code', { hasText: 'counter.go' }).waitFor();
            await page.getByRole('button', { name: /; Подписка: неделя/ }).waitFor();
            const chat = page.locator('section[aria-label="Чат с тьютором"]');
            await chat.getByText(ANSWER, { exact: true }).waitFor({ state: 'attached' });
            await chat.locator('button', { hasText: LESSON_REPLIES[0] }).waitFor({ state: 'attached' });
            await chat.locator('textarea[aria-disabled="false"]').waitFor({ state: 'attached' });
        }
    };

/**
 * The share of the subscription the boards of the lesson draw (DECISIONS.md, entry 42, amended on
 * 2026-12-17): the week's window nearest its limit, and the five hours'. Only Claude Code reports a
 * share (entry 27), and the gradus of the comparison calls its tutor through an API: the page's
 * stream of the course is given it in the browser, as gradus's stream gives it, an event `quota` as
 * the stream opens. It resets as the board says at the moment of LESSON's clock, in UTC.
 */
const QUOTA = {
    status: 'allowed',
    windows: [
        { name: 'five_hour', used: 0.41, resetsAt: '2026-12-17T14:00:00Z' },
        { name: 'seven_day', used: 0.93, resetsAt: '2026-12-20T07:00:00Z' },
    ],
};

/** The script laid into gradus's page before its own (shoot): each stream of a course gives `quota` as it opens. */
export const QUOTA_STREAM = {
    script: (quota) => {
        const Native = window.EventSource;
        window.EventSource = class extends Native {
            constructor(url, init) {
                super(url, init);
                if (/^\/api\/courses\/[^/]+\/events$/.test(new URL(url, location.href).pathname)) {
                    this.addEventListener('open', () =>
                        this.dispatchEvent(new MessageEvent('quota', { data: JSON.stringify(quota) })),
                    );
                }
            }
        };
    },
    arg: QUOTA,
};

/** The conversation of the chat, the route, then the lesson asked for and the question asked: the lesson's page. */
const lessonPage = async (browser, url) => {
    const context = await contextFor(browser, url);
    try {
        const page = await context.newPage();
        await offline(page, url);
        await lesson(page, url);
        return page.url();
    } finally {
        await context.close();
    }
};

/**
 * The board's workbench in a sandboxed frame, a step: gradus draws the IDE in a frame of another origin
 * (DECISIONS.md, entry 45), a whole number of pixels wide and apart from the page. What stands over the
 * workbench in the IDE's place stays as it is.
 */
const workbenchFramed = (seen) => ({
    name: 'the workbench in a frame of another origin, as gradus draws it',
    seen,
    step: async (page) => {
        // The area is hidden, not gone, while another is shown.
        await page.locator('section[aria-label="IDE урока"]').evaluate(
            (section, html) => {
                const iframe = document.createElement('iframe');
                iframe.className = 'board-ide';
                iframe.setAttribute('sandbox', '');
                iframe.style.cssText = 'flex: 1 1 auto; min-height: 0; width: 100%; border: 0; display: block';
                iframe.srcdoc = html;
                section.lastElementChild.replaceWith(iframe);
            },
            await workbench(),
        );
        if (await page.locator('iframe.board-ide').isVisible()) {
            await page.frameLocator('iframe.board-ide').getByText('EXPLORER', { exact: true }).waitFor();
        }
    },
});

/**
 * The lesson's screen with its IDE running, draft/mockup/Lesson.dc.html, against gradus's lesson of
 * the course whose conversation the chat had, its route built, the mockup's lesson opened by the
 * action that continues the lesson and the mockup's question asked in its chat. The IDE in its
 * iframe is the board's drawing of code-server's workbench, which the docker of the comparison
 * gives through gradus's bridge in place of the live IDE (workbench). Its states are those of the
 * menu of icons: the IDE and the tasks, as the page opens; the tip of the lesson's tokens, beside the
 * menu, under the pointer; the chat; the lesson's text; the lesson's
 * page, which the tutor showed with its answer, the board's own drawing of it in gradus's frame
 * (tutor.mjs, PAGE); the panel hidden.
 *
 * Its departures are those of the lesson (lessonDepartures), and those of its iframes. The page in a
 * frame is laid out a whole number of pixels wide, its width rounded, while the frame beside the
 * panel is 1019.453125 px wide, as the board's main area is, with no rail beside the lesson; and a
 * frame of another origin, as the IDE's is (DECISIONS.md, entry 45), Chrome draws apart from the
 * page, so that the round corners of a tip over it are a shade otherwise: the board's workbench is
 * put in a sandboxed frame too, a step.
 */
export const LESSON = {
    name: 'the lesson',
    mockup: 'Lesson.dc.html',
    viewport: { width: 1440, height: 944 },
    // The moment of the board's tip of the share: the five hours' window resets today, the week's on 20 December.
    clock: Date.parse('2026-12-17T10:00:00Z'),
    timezone: 'UTC',
    init: QUOTA_STREAM,
    ready: lessonReady(async (page) => {
        await page.frameLocator('iframe[title="IDE урока"]').getByText('EXPLORER', { exact: true }).waitFor();
    }),
    prepare: lessonPage,
    departures: [
        ...lessonDepartures('the lesson', 'the chat'),
        workbenchFramed('the tip of the lesson’s tokens'),
        {
            // The board draws the tutor's page in its own document, gradus in a sandboxed frame, which
            // Chrome lays out a whole number of pixels wide and draws apart from the page, the edges of
            // its curves a shade otherwise: the board's page is put in a sandboxed frame too, of the
            // same document the tutor of the comparison sends (tutor.mjs).
            name: 'the lesson’s page in a frame of its own, as gradus draws it',
            seen: 'the lesson’s page',
            step: async (page) => {
                // The area is drawn in its own state alone.
                const drawn = await page.evaluate((html) => {
                    const frame = document.querySelector(
                        'main section[aria-label="Страница урока"] div[title^="Страница урока"]',
                    );
                    if (!frame) {
                        return false;
                    }
                    const iframe = document.createElement('iframe');
                    iframe.className = 'board-page';
                    iframe.setAttribute('sandbox', 'allow-scripts');
                    iframe.style.cssText = 'flex: 1 1 auto; min-height: 0; width: 100%; border: 0; display: block';
                    iframe.srcdoc = html;
                    frame.replaceChildren(iframe);
                    return true;
                }, LESSON_PAGE.html);
                if (drawn) {
                    await page.frameLocator('iframe.board-page').getByText('Шаг 2 из 4', { exact: true }).waitFor();
                }
            },
        },
    ],
    states: [
        { name: 'the lesson', act: async () => {} },
        {
            // The tokens the lesson took, under the pointer: what the number is made of (DECISIONS.md,
            // entry 42). The tutor of the comparison reports the tokens of each request (tutor.mjs).
            name: 'the tip of the lesson’s tokens',
            act: async (page) => {
                await page.getByRole('button', { name: /^Токены урока/ }).hover();
                await page.getByRole('tooltip').waitFor();
            },
            redraws: true,
        },
        {
            name: 'the chat',
            act: async (page) => {
                await page.getByRole('button', { name: /^Чат/ }).click();
                await page.locator('section[aria-label="Чат с тьютором"]').waitFor();
            },
            // The menu draws the mockup's screen anew: the departures' steps are done after it.
            redraws: true,
        },
        {
            name: 'the lesson’s text',
            act: async (page) => {
                await page.getByRole('button', { name: 'Урок', exact: true }).click();
                await page.locator('section[aria-label="Урок"]').waitFor();
                // gradus draws the theory's blocks as they are until the chunk of the languages comes,
                // which the page loads only now: each state opens in a context of its own. The board's
                // blocks name no language by a class.
                const theory = page.locator('section[aria-label="Урок"]');
                if ((await theory.locator('pre code[class^="language-"]').count()) > 0) {
                    await theory.locator('pre code [class^="tok-"]').first().waitFor();
                }
            },
            redraws: true,
        },
        {
            // The page the tutor showed with its answer, in gradus a frame of its sandbox.
            name: 'the lesson’s page',
            act: async (page) => {
                await page.getByRole('button', { name: 'Страница', exact: true }).click();
                await page.locator('main section[aria-label="Страница урока"]').waitFor();
                if (await page.locator('main iframe.lesson-page-frame').count()) {
                    await page
                        .frameLocator('main iframe.lesson-page-frame')
                        .getByText('Шаг 2 из 4', { exact: true })
                        .waitFor();
                }
            },
            redraws: true,
        },
        {
            name: 'the panel hidden',
            act: async (page) => {
                await page.getByRole('button', { name: 'Скрыть панель', exact: true }).click();
                await page.locator('aside[aria-label="Панель урока"]').waitFor({ state: 'hidden' });
            },
            redraws: true,
        },
    ],
};

/** The steps of the build of the kit of ownkit.mjs, by its Dockerfile. */
const OWN_STEPS = 3;

/** The number of the steps of the build of the image of the kit the boards draw, kits/<DRAWN_KIT>/image/Dockerfile. */
export const BUILD_STEPS = 9;

/** The Go of that Dockerfile, which its step names; the mockup's board names 1.27.4. */
export const GO_VERSION = '1.27.5';

/** Asks gradus at `url` for the build of the image of the kit and waits until its state satisfies `done`; returns that state. */
const built = (url, done, kit = DRAWN_KIT) => acted(url, `${kit}/build`, done);

/** Asks gradus at `url` for the `action` on the environment of a kit, <kit>/<action>, as built does for a build. */
async function acted(url, action, done) {
    const kit = action.slice(0, action.lastIndexOf('/'));
    const answer = await ask(new URL(`api/environment/${action}`, url), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{}',
    });
    if (answer.status !== 202) {
        throw new Error(`gradus answered ${action} with ${answer.status}: ${await answer.text()}`);
    }
    return stateOf(url, kit, done);
}

/** Waits until the state of the environment of the kit satisfies `done`, asking gradus at `url` for nothing but it; returns that state. */
async function stateOf(url, kit, done) {
    for (let tries = 0; tries < 200; tries++) {
        const state = await (await ask(new URL(`api/environment/${kit}`, url))).json();
        if (done(state)) {
            return state;
        }
        await new Promise((resolve) => setTimeout(resolve, 50));
    }
    throw new Error(`${kit}: the docker of the comparison did not come to its state`);
}

/**
 * The lesson's screen with the IDE in a state, against the board that draws it: the lesson of
 * LESSON, prepared in a gradus of its own; then, before each snapshot of gradus, gradus started
 * again on the same courses with its docker in `mode` (FAKE_DOCKER), and `after` done to it, so
 * that the state is the same for each snapshot, however long after the one before it is taken.
 * The page itself does what the learner's lesson does: with the image built, it starts the course's
 * container.
 */
function ideState({ name, mockup, mode, title, after, ready, links, departures = [] }) {
    const seen = 'the state';
    const screen = {
        name: `the lesson, ${name}`,
        mockup,
        viewport: { width: 1440, height: 944 },
        ready: lessonReady(
            async (page) => {
                await page
                    .getByRole('region', { name: 'IDE урока' })
                    .getByRole('heading', { level: 2, name: title, exact: true })
                    .waitFor();
                await ready?.(page);
            },
            { links },
        ),
        prepare: lessonPage,
        reset: async (gradus) => {
            await gradus.restart(mode);
            await after?.(screen, gradus.url);
        },
        departures: [...lessonDepartures(seen), ...departures.map((departure) => ({ ...departure, seen }))],
        states: [{ name: seen, act: async () => {} }],
        init: QUOTA_STREAM,
    };
    return screen;
}

/** The lesson with no Docker, or its daemon not answering: draft/mockup/LessonNoDocker.dc.html. */
export const NO_DOCKER = ideState({
    name: 'no Docker',
    mockup: 'LessonNoDocker.dc.html',
    mode: 'no-docker',
    title: 'Нужен Docker',
});

/** The lesson with Docker its user may not reach: draft/mockup/LessonNoAccess.dc.html. */
export const NO_ACCESS = ideState({
    name: 'no access to Docker',
    mockup: 'LessonNoAccess.dc.html',
    mode: 'no-access',
    title: 'Нет доступа к Docker',
});

/** The lesson with Podman in Docker's place: draft/mockup/LessonPodman.dc.html. */
export const PODMAN = ideState({
    name: 'Podman',
    mockup: 'LessonPodman.dc.html',
    mode: 'podman',
    title: 'Вместо Docker здесь Podman',
});

/** The lesson with a Docker that cannot limit a container's memory and processes: draft/mockup/LessonNoLimits.dc.html. */
export const NO_LIMITS = ideState({
    name: 'Docker with no limits',
    mockup: 'LessonNoLimits.dc.html',
    mode: 'no-limits',
    title: 'Docker не ограничивает контейнеры',
});

/** The lesson with the image of the course's container not built: draft/mockup/LessonNoImage.dc.html. */
export const NO_IMAGE = ideState({
    name: 'the environment not built',
    mockup: 'LessonNoImage.dc.html',
    mode: 'not-built',
    title: 'Соберите среду курса',
});

/**
 * The lesson with the image building, at its fourth step: draft/mockup/LessonBuilding.dc.html. The
 * build is asked for through gradus's API, and the docker of the comparison writes the board's lines
 * as its output and goes on. gradus's page is drawn at the moment the board draws, a minute and three
 * seconds after the build began: its clock is set so.
 *
 * Its departure: the step names the Go of the kit's Dockerfile, GO_VERSION, not the board's.
 */
export const BUILDING = ideState({
    name: 'the environment building',
    mockup: 'LessonBuilding.dc.html',
    mode: 'building',
    title: 'Среда собирается',
    after: async (screen, url) => {
        const lines = await outputOf('LessonBuilding.dc.html');
        const state = await built(url, (state) => state.state === 'building' && state.output?.length === lines.length);
        screen.clock = Date.parse(state.startedAt) + 63_000;
    },
    ready: async (page) => {
        await page.getByText('1:03', { exact: true }).waitFor();
    },
    departures: [
        {
            name: 'the Go of the kit’s Dockerfile',
            step: async (page) => {
                await page.getByText('Шаг 4 из 9: Go 1.27.4', { exact: true }).evaluate((element, version) => {
                    element.textContent = element.textContent.replace('1.27.4', version);
                }, GO_VERSION);
            },
        },
    ],
});

/** The lesson with the build of the image failed at its third step: draft/mockup/LessonBuildFailed.dc.html, with no departure. */
export const BUILD_FAILED = ideState({
    name: 'the build failed',
    mockup: 'LessonBuildFailed.dc.html',
    mode: 'failed',
    title: 'Среда не собралась',
    after: async (_screen, url) => {
        await built(url, (state) => state.state === 'failed');
    },
});

/** The lesson with the course's container starting, code-server not answering yet: draft/mockup/LessonStarting.dc.html. */
export const STARTING = ideState({
    name: 'the IDE starting',
    mockup: 'LessonStarting.dc.html',
    mode: 'starting',
    title: 'IDE запускается',
});

/** The lesson with the course's container fallen, its code 137: draft/mockup/LessonFallen.dc.html. */
export const FALLEN = ideState({
    name: 'the IDE fallen',
    mockup: 'LessonFallen.dc.html',
    mode: 'crashed',
    title: 'IDE остановилась',
});

/** The lesson's page of a course on a kit of the learner's own, confirmed (ownkit.mjs), which the tutor drafts the goal with. */
const lessonOnOwnKit = async (browser, url, { courses }) => {
    await putCourseKit(url, courses, DRAWN_KIT);
    return lessonPage(browser, url);
};

/**
 * The lesson of a course whose kit of the learner's own waits to be confirmed, draft/mockup/LessonKitWaits.dc.html
 * (DECISIONS.md, entry 45): a file of the kit is changed, and gradus, started again, starts no container.
 */
export const KIT_WAITS = {
    ...ideState({
        name: 'the kit waiting to be confirmed',
        mockup: 'LessonKitWaits.dc.html',
        mode: 'running',
        title: 'Набор курса ждёт подтверждения',
        links: false,
    }),
    prepare: async (browser, url, gradus) => {
        const page = await lessonOnOwnKit(browser, url, gradus);
        await changeCourseKit(gradus.courses);
        return page;
    },
};

/**
 * The same with the container of the version confirmed earlier still running, draft/mockup/LessonKitLives.dc.html:
 * before each snapshot of gradus the kit is as it was confirmed, the container started, and the kit changed.
 */
export const KIT_LIVES = {
    ...LESSON,
    name: 'the lesson, the IDE on the earlier version of the kit',
    mockup: 'LessonKitLives.dc.html',
    clock: undefined,
    timezone: undefined,
    ready: async (page) => {
        await LESSON.ready(page);
        await page.getByText(/^Набор курса ждёт подтверждения\. IDE работает/).waitFor();
    },
    prepare: lessonOnOwnKit,
    reset: async ({ url, courses, restart }) => {
        await changeCourseKit(courses, { back: true });
        await restart('running');
        await running(url);
        await changeCourseKit(courses);
    },
    departures: [...lessonDepartures('the lesson'), workbenchFramed('the lesson')],
    states: [{ name: 'the lesson', act: async () => {} }],
};

/**
 * The lesson whose container runs on a Docker that cannot limit its swap, draft/mockup/LessonNoSwapLimit.dc.html:
 * the lesson with the IDE, the container started before each snapshot of gradus, and a strip over it.
 */
export const NO_SWAP_LIMIT = {
    ...LESSON,
    name: 'the lesson, Docker with no limit of swap',
    mockup: 'LessonNoSwapLimit.dc.html',
    clock: undefined,
    timezone: undefined,
    ready: async (page) => {
        await LESSON.ready(page);
        await page.getByText(/^Docker на этой машине не ограничивает swap/).waitFor();
    },
    reset: async ({ url, restart }) => {
        await restart('no-swap');
        await running(url);
    },
    departures: [...lessonDepartures('the lesson'), workbenchFramed('the lesson')],
    states: [{ name: 'the lesson', act: async () => {} }],
};

/**
 * The kit of the learner's own in the folder of the gradus replaced by a new version, confirmed, with the image of
 * the one before it there still: that image was built, and the build of the new one ends as the docker's `failed`.
 */
async function newVersionFails(gradus) {
    await stateOf(gradus.url, `own-${OWN_KIT}`, (state) => state.state === 'built');
    await gradus.keeps();
    await gradus.restart('failed');
    await putNewVersion(gradus.url, gradus.courses);
}

/** The gradus started again with the build of the image of the learner's kit failed, in the lines the `board` draws in `state`. */
const ownBuildFailed = (board, state) => async (gradus) => {
    await gradus.says('failed', await outputOf(board, OWN_STEPS, state));
    await gradus.restart('failed');
    await built(gradus.url, (now) => now.state === 'failed', `own-${OWN_KIT}`);
};

/**
 * The lesson of a course on a kit of the learner's own whose new version did not build,
 * draft/mockup/LessonKitFailed.dc.html (DECISIONS.md, entry 45): the learner may give the failure to the tutor,
 * build again, and put the earlier version back.
 */
export const KIT_FAILED = {
    ...ideState({
        name: 'the build of the learner’s kit failed',
        mockup: 'LessonKitFailed.dc.html',
        mode: 'failed',
        title: 'Среда не собралась',
        ready: (page) => page.getByRole('button', { name: 'Вернуть прежнюю версию', exact: true }).waitFor(),
    }),
    prepare: async (browser, url, gradus) => {
        const page = await lessonOnOwnKit(browser, url, gradus);
        await newVersionFails(gradus);
        return page;
    },
    reset: ownBuildFailed('LessonKitFailed.dc.html'),
};

/**
 * The lesson of a course on such a kit whose container ends as it starts, draft/mockup/LessonKitFallen.dc.html, as
 * it did when gradus ran the example of the kit: that failure is the one the learner gives.
 */
export const KIT_FALLEN = {
    ...ideState({
        name: 'the container of the learner’s kit never started',
        mockup: 'LessonKitFallen.dc.html',
        mode: 'broken',
        title: 'IDE остановилась',
        ready: (page) => page.getByRole('button', { name: 'Отдать тьютору', exact: true }).waitFor(),
    }),
    prepare: lessonOnOwnKit,
    reset: async (gradus) => {
        // The first line the board draws is gradus's own.
        await gradus.says('broken', (await outputOf('LessonKitFallen.dc.html')).slice(1));
        await gradus.restart('broken');
        await forgetExample(gradus.courses, OWN_KIT);
        await acted(gradus.url, `own-${OWN_KIT}/example`, (now) => now.example?.state === 'no-start');
    },
};

/** Starts the container of the one course of the gradus at `url`, as its lesson's page does, and waits until it runs. */
async function running(url) {
    const [{ id }] = await (await ask(new URL('api/courses', url))).json();
    const address = new URL(`api/courses/${id}/ide`, url);
    await ask(address, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
    for (let tries = 0; tries < 200; tries++) {
        const { state } = await (await ask(address)).json();
        if (state === 'running') {
            return;
        }
        await new Promise((resolve) => setTimeout(resolve, 50));
    }
    throw new Error('the container of the docker of the comparison did not come to run');
}

/**
 * The lesson of `lesson` had, then the finish: on the lesson's screen the check of the mockup's
 * lesson, then the lesson asked for and checked on goroutine leaks, and on design under
 * constraints, which the tutor checks by reading; then, in the course's chat, the learner's
 * message, which the first proposal of the finish answers; the button for a learner not ready yet
 * and the mockup's words sent, which the short lesson on «sync: Mutex, WaitGroup» answers; and the
 * check on its card, which proposes the finish again. With `confirm`, the confirmation of the
 * finish on it. Returns the path of the course's chat.
 */
async function finish(page, url, { confirm = false } = {}) {
    await lesson(page, url);
    const check = (verdict) => checkByTasks(page, verdict);
    const next = async (title) => {
        await page
            .getByRole('region', { name: 'Урок не открыт' })
            .getByRole('button', { name: 'Продолжить урок', exact: true })
            .click();
        await page.getByRole('heading', { level: 1, name: title, exact: true }).waitFor();
    };
    // The mockup's lesson closes on its last task, the third (DECISIONS.md, entry 40).
    await check('Вердикт · задача 3 из 3 · проверено запуском');
    await next(LEAKS.title);
    await check('Вердикт · проверено запуском');
    await next(DESIGN.title);
    await check('Вердикт · на глаз');

    const chatPath = page.url().replace(/\/lesson$/, '/chat');
    await page.goto(chatPath);
    const field = page.getByLabel(MESSAGE_FIELD, { exact: true });
    await page.locator('textarea[aria-disabled="false"]').waitFor();
    await field.fill(FINISH_ASK);
    await field.press('Enter');
    await page.locator('button[aria-disabled="false"]', { hasText: 'Ещё не готов' }).click();
    await field.press('End');
    await field.pressSequentially(NOT_READY);
    await field.press('Enter');
    const short = page.getByRole('region', { name: 'Урок' }).last();
    await short.locator('button[aria-disabled="false"]').first().waitFor();
    await short.getByRole('button', { name: 'Проверить', exact: true }).click();
    await page.getByText(FINISH_WORDS[1], { exact: true }).waitFor();
    const confirmable = page.locator('button[aria-disabled="false"]', { hasText: 'Подтвердить финиш' });
    await confirmable.waitFor();
    if (confirm) {
        await confirmable.click();
        await page.getByText(/^Финиш достигнут /).waitFor();
    }
    return chatPath;
}

/** The time zones a finish may be drawn in: 26 hours apart, so the day of a moment differs in them. */
const ZONES = ['Etc/GMT+12', 'Etc/GMT-14'];

/**
 * The time of the finish in the course of the chat at `chat`, and a time zone where its day is not
 * the mockup's, 9 December: in it, the date of the finish departs from the mockup's whatever day the
 * comparison runs on. Each part of the date is said as gradus says it (web/src/finish.ts).
 */
async function finishedIn(page, chat) {
    const at = await page.evaluate(
        async (course) => {
            const response = await fetch(`/api/courses/${course}/route`);
            return (await response.json()).finish.at;
        },
        /\/courses\/([^/]+)\/chat$/.exec(chat)[1],
    );
    const parts = (timeZone) =>
        Object.fromEntries(
            new Intl.DateTimeFormat('ru-RU', {
                timeZone,
                day: 'numeric',
                month: 'long',
                year: 'numeric',
                hour: '2-digit',
                minute: '2-digit',
                hourCycle: 'h23',
            })
                .formatToParts(new Date(at))
                .map(({ type, value }) => [type, value]),
        );
    const zone = ZONES.find((each) => !(parts(each).day === '9' && parts(each).month === 'декабря'));
    const { day, month, year, hour, minute } = parts(zone);
    return {
        zone,
        day: `${day} ${month}`,
        date: `${day} ${month} ${year}`,
        time: `${day} ${month} ${year}, ${hour}:${minute}`,
    };
}

/**
 * The date of the finish in the mockup, the text `board`, said as gradus says the date of the
 * comparison's run: `said` gives it from the screen's `finished`.
 */
const dated = (screen, seen, board, said) => ({
    name: 'the date of the finish, that of the comparison’s run',
    seen,
    step: async (page) => {
        await page.getByText(board, { exact: true }).evaluate((element, text) => {
            element.textContent = text;
        }, said(screen.finished));
    },
});

/**
 * The finish of a gradus, prepared with `confirm` or not: the path of its chat; with `confirm`, the
 * screen's time zone and the date of its finish (finishedIn); and the height of the conversation
 * before the first proposal as the chat draws it at the screen's size, which `before` gives the
 * mockup.
 */
async function finished(screen, browser, url, confirm) {
    const context = await contextFor(browser, url, { viewport: screen.viewport, deviceScaleFactor: 1 });
    try {
        const page = await context.newPage();
        await offline(page, url);
        const chat = await finish(page, url, { confirm });
        if (confirm) {
            const { zone, ...when } = await finishedIn(page, chat);
            screen.timezone = zone;
            screen.finished = when;
        }
        await page.goto(chat);
        await finishReady(confirm)(page);
        screen.before = await page.locator('main').evaluate((main) => {
            const proposal = [...main.querySelectorAll('section')].find((card) =>
                card.textContent.startsWith('Финиш курса'),
            );
            const look = getComputedStyle(main);
            const top = main.getBoundingClientRect().top + Number.parseFloat(look.paddingTop);
            return proposal.closest('.chat-turn').getBoundingClientRect().top - top - Number.parseFloat(look.rowGap);
        });
        return chat;
    } finally {
        await context.close();
    }
}

/**
 * The conversation before the first proposal, which draft/mockup/FinishChat.dc.html leaves out: in
 * gradus, the whole course's, which ends with the learner's message the proposal answers. That
 * message is laid over the mockup, drawn as the mockup draws the learner's, and above it a block as
 * tall as the rest of the conversation in gradus, out of sight: both are scrolled alike to their
 * ends, so the header and the rail leave the window, and Chrome draws the rest of both alike —
 * scrolled otherwise, it smooths the edges of a few corners a shade otherwise.
 */
const before = (screen, seen) => ({
    name: 'the conversation before the first proposal: the learner’s message, and out of sight the rest',
    seen,
    step: async (page) => {
        await page.locator('main').evaluate(
            (main, [height, asked]) => {
                const learner = [...main.children].find((child) =>
                    child.textContent.startsWith('Ещё не готов к финишу:'),
                );
                const message = learner.cloneNode();
                message.textContent = asked;
                main.prepend(message);
                const gap = Number.parseFloat(getComputedStyle(main).rowGap);
                const block = document.createElement('div');
                block.style.cssText = `flex-shrink: 0; height: ${height - gap - message.getBoundingClientRect().height}px`;
                main.prepend(block);
            },
            [screen.before, FINISH_ASK],
        );
    },
});

/**
 * The cards of the short lesson on «sync: Mutex, WaitGroup», which draft/mockup/FinishChat.dc.html
 * tells in the tutor's words alone, that a short lesson checked it, while in gradus a lesson and a
 * verdict are cards (DECISIONS.md, entry 32): the lesson's card, passed, after the learner's message,
 * and the verdict's, its run, after the tutor's words, before the second proposal. Drawn as gradus's
 * LessonCard and VerdictCard are, in web/src/chat.css.
 */
const shortLesson = (seen) => ({
    name: 'the cards of the short lesson, which the mockup tells in words',
    seen,
    step: async (page) => {
        await page.locator('main').evaluate(
            (main, { title, theory, task }) => {
                const element = (tag, css, text) => {
                    const made = document.createElement(tag);
                    made.style.cssText = css;
                    if (text !== undefined) {
                        made.textContent = text;
                    }
                    return made;
                };
                const card =
                    'box-sizing: border-box; padding: 16px; border-radius: 16px; background: #181B20; border: 1px solid #2F353E; display: flex; flex-direction: column';
                const mark = (text) => element('div', 'font-size: 13px; color: #A3ABB6', text);
                const lesson = element('section', `${card}; gap: 12px`);
                const head = element('div', 'display: flex; flex-direction: column; gap: 2px');
                head.append(
                    mark('Урок · пройден'),
                    element('h2', 'margin: 0; font-size: 17px; line-height: 24px; font-weight: 600', title),
                );
                // A part of the card: its label over its words, drawn by their Markdown, one paragraph.
                const text = (label, said) => {
                    const part = element('div', '');
                    const words = element('div', 'min-width: 0; overflow-wrap: anywhere');
                    words.append(element('p', 'margin: 0', said));
                    part.append(
                        element(
                            'div',
                            'margin-bottom: 4px; font-size: 13px; line-height: 18px; font-weight: 500; color: #A3ABB6',
                            label,
                        ),
                        words,
                    );
                    return part;
                };
                lesson.append(head, text('Теория', theory), text('Задача', task));
                const turn = element('div', 'display: flex; flex-direction: column; gap: 14px');
                turn.append(lesson);
                const learner = [...main.children].find((child) =>
                    child.textContent.startsWith('Ещё не готов к финишу:'),
                );
                const second = main.lastElementChild;
                learner.after(turn);
                // The proposal's turn comes after the lesson's with no message of the learner between
                // them: a line parts them, as in gradus.
                second.style.paddingTop = '24px';
                second.style.borderTop = '1px solid #2F353E';

                const verdict = element('section', `${card}; gap: 8px`);
                const runs = element(
                    'ul',
                    'margin: 4px 0 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 4px',
                );
                const run = element(
                    'li',
                    'display: flex; flex-wrap: wrap; gap: 4px 12px; font-size: 13px; line-height: 20px',
                );
                run.append(
                    element(
                        'code',
                        'min-width: 0; overflow-wrap: anywhere; color: #D5DAE3; font-family: "JetBrains Mono", ui-monospace, Menlo, monospace',
                        'gofmt -l .',
                    ),
                    element('span', 'color: #A3ABB6', 'код выхода 0'),
                );
                runs.append(run);
                verdict.append(
                    mark('Вердикт · проверено запуском'),
                    element('div', 'font-size: 28px; line-height: 34px; font-weight: 600; color: #F2B866', 'Верно'),
                    runs,
                );
                second.firstElementChild.after(verdict);
            },
            { title: SYNC.title, theory: SYNC.lesson.theory, task: SYNC.lesson.task },
        );
    },
});

/** The field of the chat at the bottom of the window, and the conversation followed to its end: the chat at the finish is taller than its window. */
const followed = (seen) => [
    {
        name: 'the field at the bottom of the window, over the conversation',
        seen,
        css: 'main + div { position: sticky; bottom: 0; background: #0f1114; }',
    },
    {
        name: 'the conversation followed to its end',
        seen,
        step: async (page) => {
            await page.evaluate(() => window.scrollTo({ top: document.documentElement.scrollHeight }));
        },
    },
];

/** Waits for the chat at the finish: the mockup's title, or gradus's two proposals, counted. */
const finishReady = (confirmed) => async (page) => {
    await page.getByRole('heading', { level: 1 }).waitFor();
    if (await page.locator('.chat').count()) {
        await page.getByText(/^Подтверждено делом: 6 /).waitFor();
        await page.locator('textarea[aria-disabled="false"]').waitFor();
        if (confirmed) {
            await page.getByText(/^Финиш достигнут /).waitFor();
        }
    }
};

/**
 * The course's chat at its finish, draft/mockup/FinishChat.dc.html, against the chat of the course
 * whose lesson LESSON compares, taken on to the finish as the mockup draws it: the first proposal,
 * replaced, the learner not ready, the short lesson, and the second proposal, to confirm.
 *
 * Its departures (DECISIONS.md, entries 26 and 34), each a style or a step over the mockup: the cards
 * of the short lesson, which the mockup tells in words; the field at the bottom of the window and the
 * conversation followed to its end, as in the chat — the conversation is the whole course's —;
 * the button that sends muted while the field is empty. The header, the rail and the conversation
 * before the first proposal are scrolled out of sight. The button for a learner not ready yet opens
 * the field as the mockup does, and the button that sends is amber then: the beginning alone may be
 * sent.
 */
export const FINISH_CHAT = {
    name: 'the chat at its finish',
    mockup: 'FinishChat.dc.html',
    viewport: { width: 1440, height: 1400 },
    ready: finishReady(false),
    prepare: (browser, url) => finished(FINISH_CHAT, browser, url, false),
    departures: [],
    states: [
        { name: 'the proposal', act: async () => {} },
        {
            name: '«Ещё не готов» pressed',
            act: async (page) => {
                await page.getByRole('button', { name: 'Ещё не готов', exact: true }).click();
                await page.waitForFunction((text) => document.activeElement?.value === text, 'Ещё не готов к финишу: ');
            },
            // The button for a learner not ready yet draws the mockup's screen anew: the departures' steps
            // are done after it.
            redraws: true,
        },
    ],
};
FINISH_CHAT.departures = [
    before(FINISH_CHAT, 'the proposal'),
    shortLesson('the proposal'),
    ...followed('the proposal'),
    sendMuted('the proposal'),
    noRing('«Ещё не готов» pressed'),
];

/**
 * The course's chat with its finish confirmed, draft/mockup/FinishChat.dc.html with the button that
 * confirms the finish pressed, against the chat of a gradus of its own whose finish was confirmed
 * as it was prepared: the mockup's button is pressed in the state, gradus has none.
 *
 * Its departures are those of the chat at its finish but the button that sends, and the date and
 * the time of the finish, that of the comparison's run, drawn in a time zone where its day is not
 * the mockup's.
 */
export const FINISHED_CHAT = {
    name: 'the chat with its finish confirmed',
    mockup: 'FinishChat.dc.html',
    viewport: { width: 1440, height: 1400 },
    ready: finishReady(true),
    prepare: (browser, url) => finished(FINISHED_CHAT, browser, url, true),
    departures: [],
    states: [
        {
            name: 'the finish confirmed',
            act: async (page) => {
                const confirm = page.getByRole('button', { name: 'Подтвердить финиш', exact: true });
                if (await confirm.count()) {
                    await confirm.click();
                }
                await page.getByText(/^Финиш достигнут /).waitFor();
            },
            // The date is the mockup's once the confirmation of the finish draws it.
            redraws: true,
        },
    ],
};
FINISHED_CHAT.departures.push(
    before(FINISHED_CHAT, 'the finish confirmed'),
    shortLesson('the finish confirmed'),
    ...followed('the finish confirmed'),
    sendMuted('the finish confirmed'),
    dated(
        FINISHED_CHAT,
        'the finish confirmed',
        'Финиш достигнут 9 декабря 2026, 18:40',
        (when) => `Финиш достигнут ${when.time}`,
    ),
);

/**
 * The course's page at its finish, draft/mockup/FinishHome.dc.html, against the page of the course
 * whose finish the chat confirmed.
 *
 * Its departures (DECISIONS.md, entries 26 and 34), each a step over the mockup: those of the
 * course's page — the course's name the subject of the goal, the goal its why as it is —; and of the
 * card of the finish: its heading the goal's why as it is, and the date of the comparison's run. Its
 * last line, with nothing of what the goal was for, the board says as gradus does since 2026-12-14.
 */
export const FINISH_PAGE = {
    name: 'the course’s page at its finish',
    mockup: 'FinishHome.dc.html',
    viewport: { width: 1440, height: 1640 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
        await page.getByRole('region', { name: 'Финиш курса' }).waitFor();
    },
    prepare: async (browser, url) => (await finished(FINISH_PAGE, browser, url, true)).replace(/\/chat$/, ''),
    departures: [],
    states: [{ name: 'the page at its finish', act: async () => {} }],
};
FINISH_PAGE.departures = [
    ...pageDepartures('the page at its finish', true),
    {
        name: 'the heading of the card of the finish the goal’s «зачем» as it is',
        seen: 'the page at its finish',
        step: async (page, why) => {
            await page
                .getByRole('region', { name: 'Финиш курса' })
                .getByRole('heading', { level: 2 })
                .evaluate((heading, text) => {
                    heading.textContent = text;
                }, why);
        },
        arg: GOAL.why,
    },
    dated(
        FINISH_PAGE,
        'the page at its finish',
        'Финиш достигнут · 9 декабря 2026',
        (when) => `Финиш достигнут · ${when.date}`,
    ),
];

/**
 * The list of the courses at a finish, draft/mockup/FinishList.dc.html, against gradus's list of
 * the courses COURSES makes, the course with a route taken to its finish, confirmed, and no lesson
 * open.
 *
 * Its departures are those of the list of the courses with courses (DECISIONS.md, entry 26), and
 * the date of the finish, that of the comparison's run.
 */
export const FINISH_LIST = {
    name: '«Мои курсы» at a finish',
    mockup: 'FinishList.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: (page) => page.getByRole('link', { name: /Финиш достигнут/ }).waitFor(),
    prepare: async (browser, url) => {
        const context = await contextFor(browser, url);
        try {
            const page = await context.newPage();
            await offline(page, url);
            await page.goto(url);
            await page.getByRole('button', { name: 'Профилирование и ускорение кода на Go', exact: true }).click();
            await page.getByRole('button', { name: 'Начать курс', exact: true }).click();
            await page.getByText(ANSWERS[0], { exact: true }).waitFor();
            await page.locator('textarea[aria-disabled="false"]').waitFor();
        } finally {
            await context.close();
        }
        await finished(FINISH_LIST, browser, url, true);
        return list(url);
    },
    departures: [],
    states: [{ name: 'the list at a finish', act: async () => {} }],
};
FINISH_LIST.departures = [
    ...COURSES.departures
        .filter((departure) => departure.seen === 'the list')
        .map((departure) => ({ ...departure, seen: 'the list at a finish' })),
    dated(
        FINISH_LIST,
        'the list at a finish',
        'Финиш достигнут · 9 декабря',
        (when) => `Финиш достигнут · ${when.day}`,
    ),
];

/**
 * The page of the kits of the gradus at `url`, and the page of the one kit the board Kit.dc.html
 * draws, the one kit the comparison names (DECISIONS.md, entry 41).
 */
const kits = (url) => new URL('kits', url).href;
const kitGo = (url) => new URL(`kits/${DRAWN_KIT}`, url).href;

/**
 * Waits for the pictures of the page to be drawn: the board draws its markup anew on a step. A
 * picture the board loads lazily, as the tiles of the kits, is loaded now, wherever it lies.
 */
const picturesDrawn = async (page) => {
    await page.locator('main img').evaluateAll((images) =>
        Promise.all(
            images.map((image) => {
                image.loading = 'eager';
                return image.decode();
            }),
        ),
    );
};

/** The panel opened on a page of the kits, its pictures drawn again. */
const kitsPanel = {
    name: 'the panel open',
    act: async (page, ...rest) => {
        await openPanel(page, ...rest);
        await picturesDrawn(page);
    },
};

/**
 * The number of the kits a page of the kits draws with a picture: the board's, those the mockup's runtime
 * gives it from kits/, DC_KITS, and the `own` it draws by hand; gradus's, those its server gives, but one
 * that cannot be read.
 */
const kitsDrawn = (page, own) =>
    page.evaluate(async (own) => {
        if (!location.pathname.endsWith('.dc.html')) {
            const { kits } = await (await fetch('/api/kits')).json();
            return kits.filter(({ standing }) => standing !== 'unreadable').length;
        }
        if (!Array.isArray(globalThis.DC_KITS)) {
            throw new Error('the board has no kits: /kits.js of the mockup could not give them');
        }
        return globalThis.DC_KITS.length + own;
    }, own);

/**
 * Waits for the page of the kits: a tile for each kit, its picture over what the kit is for, with no name
 * of its own; the pictures, gradus's from its server and the board's from the runtime, drawn.
 */
const kitsReady = async (page, own = 0) => {
    await page.getByRole('heading', { level: 1, name: 'Наборы' }).waitFor();
    const count = await kitsDrawn(page, own);
    await page.waitForFunction((n) => document.querySelectorAll('main a img').length === n && n > 0, count);
    await picturesDrawn(page);
};

/**
 * The page of the kits, draft/mockup/Kits.dc.html, against gradus's page of the kits built into it,
 * at /kits (DECISIONS.md, entries 36 and 41): a tile for each kit of kits/, the words of its
 * kit.yaml and its picture, kit.svg, which the board's tile reads from what the mockup's runtime
 * gives it. No kit is named. No departure.
 */
export const KITS = {
    name: '«Наборы»',
    mockup: 'Kits.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: (page) => kitsReady(page),
    prepare: async (_browser, url) => kits(url),
    departures: [],
    states: [
        { name: 'the kits', act: async () => {} },
        {
            // The last button of the filter, a category of the fewest kits, pressed and still under
            // the pointer: its kits alone. It names no category.
            name: 'a category of the filter pressed',
            act: async (page) => {
                const buttons = page.getByRole('group', { name: 'Категории наборов' }).getByRole('button');
                const last = buttons.last();
                await last.click();
                await page.waitForFunction(
                    () =>
                        document
                            .querySelector('[aria-label="Категории наборов"] button:last-child')
                            ?.getAttribute('aria-pressed') === 'true',
                );
                await picturesDrawn(page);
            },
        },
        { name: 'the tooltip of «Наборы»', act: hover('Наборы') },
        kitsPanel,
    ],
};

/** The menu of the actions of the kit of the `name` opened, on its tile or on its page. */
const kitMenuOpen = (name) => async (page, viewport) => {
    await page.getByRole('button', { name: `Действия с набором «${name}»`, exact: true }).click();
    await page.getByRole('menuitem', { name: 'Удалить', exact: true }).waitFor();
    await page.mouse.move(away(viewport).x, away(viewport).y);
    await picturesDrawn(page);
};

/**
 * The page of the kits with those of the learner's own among them, draft/mockup/KitsOwn.dc.html
 * (DECISIONS.md, entry 45): the three of ownkit.mjs, one confirmed whose example did not pass, one that
 * waits and one gradus cannot read, which the board draws by hand, each with the menu of its actions. No
 * departure.
 */
export const KITS_OWN = {
    name: '«Наборы» with the learner’s own',
    mockup: 'KitsOwn.dc.html',
    viewport: { width: 1440, height: 1360 },
    ready: (page) => kitsReady(page, 2),
    prepare: async (_browser, url, { courses, example }) => {
        await example('fails', ['no matching clause']);
        await putOwnKits(url, courses);
        return kits(url);
    },
    departures: [],
    states: [
        { name: 'all the kits', act: async () => {} },
        {
            // Their button of the filter pressed and still under the pointer: the three of them alone.
            name: 'the learner’s own alone',
            act: async (page) => {
                const button = page.getByRole('button', { name: /^Пользовательские/ });
                await button.click();
                await page.getByText('Не читается', { exact: true }).waitFor();
                await page.waitForFunction(() => document.querySelectorAll('main a img').length === 2);
                await picturesDrawn(page);
            },
        },
        { name: 'the menu of a kit open', act: kitMenuOpen('Elixir') },
    ],
};

/**
 * Waits for the page of the kit «Go»: its name, the state of the image in its chip, and, in gradus,
 * the kit's description of its environment, framed, loaded and dressed in the theme.
 */
const kitReady = async (page) => {
    await page.getByRole('heading', { level: 1, name: 'Go' }).waitFor();
    await page.getByText(/^Образ (собран на этой машине|ещё не собран)$/).waitFor();
    await page.waitForFunction(() =>
        [...document.querySelectorAll('main iframe')].every(
            (frame) => frame.style.visibility !== 'hidden' && frame.contentDocument?.readyState === 'complete',
        ),
    );
};

/** The panel opened on the page of a kit, the board's diagram framed again once it is drawn anew. */
const kitPanel = { ...kitsPanel, redraws: true };

/**
 * The board's diagram of the environment framed, as gradus frames the kit's description of it
 * (DECISIONS.md, entry 41): a browser draws what is in a frame on a layer of its own, put at a whole
 * pixel, and an edge of a shape it draws there differs by a shade from one drawn on the page, where
 * the board draws the diagram. Framed, the board's diagram is drawn as the kit's document is, and the
 * two are compared to the pixel; the diagram is the board's, as it draws it, in the board's colours
 * and font.
 */
const framedDiagram = (seen) => ({
    name: 'the diagram of the environment in a frame, as gradus frames the kit’s description',
    seen,
    step: async (page) => {
        await page.getByRole('region', { name: 'Среда набора' }).evaluate(async (card) => {
            const diagram = card.querySelector(':scope > p').nextElementSibling;
            const frame = document.createElement('iframe');
            frame.setAttribute(
                'style',
                `display: block; width: 100%; height: ${diagram.getBoundingClientRect().height}px; border: 0`,
            );
            frame.srcdoc = `<!doctype html><html style="overflow: hidden"><body style="margin: 0; color: #ECEEF1; font-family: Inter, system-ui, sans-serif; font-size: 15px; line-height: 22px">${diagram.outerHTML}</body></html>`;
            const loaded = new Promise((resolve) => frame.addEventListener('load', resolve));
            diagram.replaceWith(frame);
            await loaded;
        });
    },
});

/**
 * The page of the kit «Go», draft/mockup/Kit.dc.html, against gradus's at /kits/go (DECISIONS.md,
 * entries 36 and 41), with the image built — the docker of the comparison says so —: its words from
 * its file, the description of its environment, the kit's own kits/go/image/README.ru.html in
 * gradus's frame, and what the tutor may run from kits/go/teacher.yaml, as the board draws them by
 * hand. Its departure: the board's diagram framed, as gradus frames the kit's document.
 */
export const KIT = {
    name: 'the kit «Go»',
    mockup: 'Kit.dc.html',
    viewport: { width: 1440, height: 1440 },
    ready: kitReady,
    prepare: async (_browser, url) => kitGo(url),
    departures: [framedDiagram('the kit')],
    states: [{ name: 'the kit', act: async () => {} }, kitPanel],
};

/**
 * The page of the kit «Go» with the image not built, against draft/mockup/Kit.dc.html, which draws
 * it built: gradus started again with its docker in `not-built` (FAKE_DOCKER). No board draws this
 * state, which the mockup's README says in words: the chip reads that the image is not built yet,
 * with no mark, and the page is otherwise the same — the state's step of the mockup draws it so. Its
 * departure is that of the page with the image built.
 */
export const KIT_NOT_BUILT = {
    name: 'the kit «Go», its image not built',
    mockup: 'Kit.dc.html',
    viewport: { width: 1440, height: 1440 },
    ready: kitReady,
    prepare: async (_browser, url) => kitGo(url),
    reset: (gradus) => gradus.restart('not-built'),
    departures: [framedDiagram('the image not built')],
    states: [
        {
            name: 'the image not built',
            act: async () => {},
            mockup: async (page) => {
                await page.getByText('Образ собран на этой машине', { exact: true }).evaluate((text) => {
                    text.previousElementSibling.remove();
                    text.textContent = 'Образ ещё не собран';
                });
            },
        },
    ],
};

/**
 * The page of a kit of the learner's own that waits to be confirmed, draft/mockup/KitOwn.dc.html
 * (DECISIONS.md, entry 45): the kit of ownkit.mjs in the folder of the learner's kits, confirmed before
 * and changed since, so that the card says what changed; one of its files has a character that is not
 * seen, which the card shows by its code once the file is opened. No departure.
 */
export const KIT_OWN = {
    name: 'a kit of the learner’s own',
    mockup: 'KitOwn.dc.html',
    viewport: { width: 1440, height: 1840 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1, name: 'Haskell' }).waitFor();
        await page.getByRole('heading', { level: 2, name: 'Проверьте набор' }).waitFor();
        await picturesDrawn(page);
    },
    prepare: async (_browser, url, { courses }) => new URL(`kits/${await putOwnKit(url, courses)}`, url).href,
    departures: [],
    states: [
        { name: 'the card', act: async () => {} },
        {
            name: 'a file with characters not seen opened',
            act: async (page, viewport) => {
                await page.locator('summary', { hasText: 'image/start.sh' }).click();
                await page.getByText('U+202E', { exact: true }).waitFor();
                await page.mouse.move(away(viewport).x, away(viewport).y);
            },
        },
        { name: 'the menu of the kit open', act: kitMenuOpen('Haskell') },
    ],
};

/** What gradus answers of the deletion of the kit where the sheet draws one its own gradus is not in: courses on it, say. */
const goes = (over) => ({ courses: [], docker: true, building: false, kept: false, ...over });

/** The names of the courses on the kit the sheet names, and seven more, which it counts. */
const COURSES_ON_KIT = [
    'Haskell с нуля',
    'Монады на практике: Reader, State и трансформеры — от простых функций до своего стека',
    'Парсеры-комбинаторы',
    'Типы и классы типов',
    'Свойства вместо примеров: QuickCheck',
    ...Array.from({ length: 7 }, (_, i) => `Курс ${i + 1}`),
].map((name, i) => ({ id: `course-${i}`, name }));

/** What of the kit the sheet draws left in Docker. */
const OWN_IMAGE = 'gradus-course:1000-1000-own-haskell-3f9c1a7b-';
const LEFT = {
    silent: { images: [`${OWN_IMAGE}*`], volume: 'gradus-cache-1000-own-haskell-3f9c1a7b', silent: true, error: '' },
    refused: { images: [`${OWN_IMAGE}0a1b2c3d4e5f`], silent: false, error: '' },
};

/** Draws a dialog of the page alone in the corner of the window, on the ground of the sheet: neither its place nor the dimmed page. */
const dialogAlone = (page) =>
    page.evaluate((css) => {
        const sheet = new CSSStyleSheet();
        sheet.replaceSync(css);
        document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
    }, 'dialog { margin: 0 !important; } dialog::backdrop { background: #0f1114 !important; }');

/**
 * A state of the dialog that deletes a kit, drawn as `drawn` on the sheet: gradus's page is given the answers
 * `read` and `remove`, each a status and a body, or null for one that does not come; with none its own gradus
 * answers. With `remove` the learner presses the action that deletes. `said` is what the dialog says then.
 */
const deletionState = (name, drawn, { read, remove, said }) => ({
    name,
    part: { mockup: `[data-state="${drawn}"]`, gradus: 'dialog' },
    act: async (page, viewport) => {
        if ((await page.locator('.kit-own-row').count()) === 0) {
            return;
        }
        const answers = (method, path, given) =>
            page.route(path, async (route) => {
                if (route.request().method() !== method) {
                    await route.fallback();
                } else if (given !== null) {
                    await route.fulfill({ status: given[0], json: given[1] });
                }
            });
        if (read !== undefined) {
            await answers('GET', '**/api/kits/*/deletion', read);
        }
        if (remove !== undefined) {
            await answers('DELETE', '**/api/kits/*', remove);
        }
        await dialogAlone(page);
        await kitMenuOpen('Haskell')(page, viewport);
        await page.getByRole('menuitem', { name: 'Удалить', exact: true }).click();
        const dialog = page.getByRole('dialog');
        if (remove !== undefined) {
            await dialog.getByRole('button', { name: 'Удалить', exact: true }).click();
        }
        await dialog.getByText(said).first().waitFor();
        await page.mouse.move(away(viewport).x, away(viewport).y);
    },
});

/**
 * The dialog that deletes a kit of the learner's own (DECISIONS.md, entry 45), alone, against the sheet of its
 * states, draft/mockup/KitDeletion.dc.html, opened by the menu of the kit's page. No departure. The sheet's dialog
 * that waits for gradus's answer, a moment, is not compared.
 */
export const KIT_DELETION = {
    name: 'the dialog that deletes a kit',
    mockup: 'KitDeletion.dc.html',
    viewport: { width: 1440, height: 1000 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
    },
    prepare: async (_browser, url, { courses }) => new URL(`kits/${await putOwnKit(url, courses)}`, url).href,
    departures: [],
    states: [
        deletionState('no course on it', 'plain', { said: /а в Docker — образ и кэш/ }),
        deletionState('never confirmed', 'folder', {
            read: [200, goes({ docker: false })],
            said: /Вернуть его нельзя/,
        }),
        deletionState('three courses on it', 'three', {
            read: [200, goes({ courses: COURSES_ON_KIT.slice(0, 3) })],
            said: 'На нём идут курсы:',
        }),
        deletionState('many courses on it, its image building, files kept', 'many', {
            read: [200, goes({ courses: COURSES_ON_KIT, building: true, kept: true })],
            said: 'и ещё 7 курсов',
        }),
        deletionState('what goes with it not known', 'unread', { read: [500, {}], said: /^Не удалось узнать/ }),
        deletionState('the deletion under way', 'deleting', { remove: null, said: 'Удаляем…' }),
        deletionState('the kit not deleted', 'failed', { remove: [500, {}], said: /^Не удалось удалить/ }),
        deletionState('deleted, Docker silent', 'silent', {
            remove: [200, { left: LEFT.silent }],
            said: /^Папка набора стёрта/,
        }),
        deletionState('deleted, Docker refusing', 'refused', {
            remove: [200, { left: LEFT.refused }],
            said: /^Папка набора стёрта/,
        }),
    ],
};

/**
 * The page of such a kit, confirmed, whose new version did not build, draft/mockup/KitOwnFailed.dc.html: there is no
 * tutor here to give the failure to. No departure.
 */
export const KIT_OWN_FAILED = {
    name: 'a kit of the learner’s own, its build failed',
    mockup: 'KitOwnFailed.dc.html',
    viewport: { width: 1440, height: 1320 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1, name: 'Haskell' }).waitFor();
        await page.getByRole('button', { name: 'Вернуть прежнюю версию', exact: true }).waitFor();
        await picturesDrawn(page);
    },
    prepare: async (_browser, url, gradus) => {
        const id = await putFormerKit(url, gradus.courses);
        await newVersionFails(gradus);
        return new URL(`kits/${id}`, url).href;
    },
    reset: ownBuildFailed('KitOwnFailed.dc.html'),
    departures: [],
    states: [{ name: 'the page', act: async () => {} }],
};

/**
 * The card of a kit in the `state` of the sheet draft/mockup/ChatKit.dc.html, in the chat of a course or, `narrow`,
 * in that of the lesson, against gradus's card, `which` of those in the chat: alone, without the page around it.
 */
const cardOf = (state, { narrow = false, which = 'last' } = {}) => ({
    mockup: `[data-state="${state}"] >> nth=${narrow ? 1 : 0}`,
    gradus: `.kit-chat >> nth=${which === 'last' ? -1 : 0}`,
});

/** Does `act` to the page if it is gradus's: the sheet draws each state by itself. */
const inGradus = (act) => async (page, viewport) => {
    if (await page.locator('.kit-chat').count()) {
        await act(page, viewport);
    }
};

/** The card that waits, once its files are read. */
const kitWaits = inGradus(async (page) => {
    await page.locator('.kit-chat').last().locator('.ide-action[aria-disabled="false"]').waitFor();
});

/** Sends the message in the chat, and waits for the tutor's card of a kit, the `nth` there. */
async function askForKit(page, chat, message, nth) {
    await chat.locator('textarea[aria-disabled="false"]').waitFor();
    const field = chat.getByLabel(MESSAGE_FIELD, { exact: true });
    await field.fill(message);
    await field.press('Enter');
    await page.locator('.kit-chat').nth(nth).waitFor();
    await chat.locator('textarea[aria-disabled="false"]').waitFor();
}

/**
 * The chat of a course made of the `request` for a kit, its card shown; and, with `confirm`, confirmed, until the
 * card says the words of `confirm`.
 */
const kitChat = async (browser, url, { request = KIT_ASK, confirm = null } = {}) => {
    const context = await contextFor(browser, url);
    try {
        const page = await context.newPage();
        await offline(page, url);
        await page.goto(url);
        await page.getByLabel(FIELD, { exact: true }).fill(request);
        await page.getByRole('button', { name: 'Начать курс', exact: true }).click();
        await page.locator('.kit-chat .ide-action[aria-disabled="false"]').waitFor();
        if (confirm !== null) {
            await page.getByRole('button', { name: 'Подтвердить и собрать', exact: true }).click();
            await page.getByText(confirm, { exact: true }).waitFor();
            await page.locator('textarea[aria-disabled="false"]').waitFor();
        }
        return page.url();
    } finally {
        await context.close();
    }
};

/** The sheet's title, or gradus's chat with a card of a kit in it, or what stands in its place while the tutor writes it. */
const kitChatReady = async (page) => {
    await page.getByRole('heading', { level: 1 }).waitFor();
    if (await page.locator('.chat').count()) {
        await page.locator('.kit-chat, .waiting-kit').first().waitFor();
    }
    await picturesDrawn(page);
};

/** The body of an answer of the gradus at `url` to `body` sent to `path` of its API. */
async function post(url, path, body) {
    const answer = await ask(new URL(`api/${path}`, url), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
    });
    if (!answer.ok) {
        throw new Error(`gradus answered ${path} with ${answer.status}: ${await answer.text()}`);
    }
    return answer.json();
}

/** The entries of the journal of the course `id`, those written whole. */
async function journalOf(courses, id) {
    const text = await fs.readFile(path.join(courses, id, 'state', 'journal.jsonl'), 'utf8');
    const whole = text.slice(0, text.lastIndexOf('\n') + 1);
    return whole
        .split('\n')
        .filter(Boolean)
        .map((line) => JSON.parse(line));
}

/** Waits until `count` calls of the model in the course have ended, and returns the seq of the last call of the tool `name`. */
async function toolOf({ courses }, id, count, name) {
    const end = Date.now() + 30_000;
    while (Date.now() < end) {
        const entries = await journalOf(courses, id);
        if (entries.filter((entry) => entry.type === 'call.ended').length >= count) {
            const tool = entries.findLast((entry) => entry.type === 'call.tool' && entry.data.name === name);
            if (tool === undefined) {
                throw new Error(`the tutor of the course ${id} called no ${name}`);
            }
            return tool.seq;
        }
        await new Promise((resolve) => setTimeout(resolve, 25));
    }
    throw new Error(`the tutor of the course ${id} did not answer ${count} times`);
}

/**
 * Makes a course of WAITS in the gradus, by its API, and brings it to the turn the tutor holds, by what the learner
 * does on the way: returns its id. What the learner does is on the screens of the other states; here each snapshot
 * has a course of its own, held since a moment before it, so that none depends on the one before, nor on how long
 * gradus lets a call last.
 */
async function waitingCourse(gradus, wait) {
    const { ask: request, turns } = WAITS[wait];
    const { id } = await post(gradus.url, 'courses', { request });
    // The course of the deletion stops at the draft of its goal.
    const goal = turns.length > 1 ? await toolOf(gradus, id, 1, 'draft_goal') : null;
    if (goal !== null && wait !== 'deletion') {
        await post(gradus.url, `courses/${id}/goal`, { tool: goal });
        await toolOf(gradus, id, 2, 'change_route');
        await post(gradus.url, `courses/${id}/lesson`, {});
    }
    if (wait === 'check') {
        const lesson = await toolOf(gradus, id, 3, 'start_lesson');
        await post(gradus.url, `courses/${id}/lesson/check`, { lesson, step: 1 });
        await toolOf(gradus, id, 4, 'give_verdict');
        await post(gradus.url, `courses/${id}/lesson/check`, { lesson, step: 2 });
    }
    return id;
}

/**
 * A state of a place where the learner waits for the tutor, the element `selector` of gradus's `page` of a course of
 * WAITS, against `drawn` on the board; `act` is what the learner does there first, and `said` words of the place
 * that come after it, once gradus's page has read the route.
 */
const waitState = (name, wait, { selector, drawn, page: screen, act, said }) => ({
    name,
    part: { mockup: drawn, gradus: selector },
    reset: async (gradus) => new URL(`courses/${await waitingCourse(gradus, wait)}/${screen}`, gradus.url).href,
    act: async (page) => {
        if (await page.locator(drawn).count()) {
            return;
        }
        await act?.(page);
        await page.locator(selector, { hasText: said }).waitFor();
    },
});

/** The skeleton of the card of a kit, the tutor at work on it, at the width of the chat of a course or, `narrow`, of a lesson's. */
const kitWritten = (name, narrow = false) =>
    waitState(name, 'kit', {
        selector: '.waiting-kit',
        drawn: `[data-state="writing"] >> nth=${narrow ? 1 : 0}`,
        page: 'chat',
        // The window that leaves the chat of a course 388 px, the width the sheet draws a lesson's chat at.
        act: narrow ? (page) => page.setViewportSize({ width: 500, height: 900 }) : undefined,
    });

/**
 * The card of the draft of a kit in the course's chat (DECISIONS.md, entry 45), against the sheet of its states:
 * the card alone is compared. The draft is that of the Haskell of ownkit.mjs, which the tutor writes and shows at the
 * learner's request. The states go one after another in one course: the card waits, its files are opened, its draft
 * is changed on the disk, and the tutor shows the kit again. The skeleton in the card's place while the tutor writes
 * the kit is of a course of its own, whose tutor is held there. No departure.
 */
export const KIT_CARD = {
    name: 'the card of a kit in the chat',
    mockup: 'ChatKit.dc.html',
    viewport: { width: 1440, height: 1900 },
    ready: kitChatReady,
    prepare: (browser, url) => kitChat(browser, url),
    departures: [],
    states: [
        { name: 'waits', part: cardOf('waits'), act: kitWaits },
        {
            name: 'its files opened',
            part: cardOf('waits'),
            act: async (page, viewport) => {
                await kitWaits(page, viewport);
                const card = page.locator('[data-state="waits"], .kit-chat').first();
                for (const name of ['image/start.sh', 'Ещё 8 файлов', 'example/lesson.cabal']) {
                    await card.locator('summary', { hasText: name }).last().click();
                }
                await card.getByText('U+202E', { exact: true }).waitFor();
                await page.mouse.move(away(viewport).x, away(viewport).y);
            },
        },
        {
            name: 'out of date',
            part: cardOf('stale'),
            reset: ({ courses }) => changeDraft(courses),
            act: inGradus((page) => page.getByText('устарел', { exact: true }).waitFor()),
        },
        {
            name: 'replaced by a later one',
            part: cardOf('replaced', { which: 'first' }),
            act: inGradus(async (page, viewport) => {
                await askForKit(page, page.locator('.chat'), KIT_ASK, 1);
                await page.getByText('заменён', { exact: true }).waitFor();
                await page.mouse.move(away(viewport).x, away(viewport).y);
            }),
        },
        kitWritten('the tutor at work on the kit'),
        kitWritten('the tutor at work on the kit, in a narrow chat', true),
    ],
};

/**
 * How the example of the kit ends on the sheet, by the state it is drawn as: what the docker of the comparison does
 * with it, FAKE_DOCKER, null for an example that has not run, and how many of the lines drawn are gradus's own, which
 * the docker does not write. The sheet's example past its limit is not among them: gradus waits for the limit.
 */
const EXAMPLES = {
    'example-running': { mode: 'runs', state: 'running' },
    'example-passed': { mode: 'passes', state: 'passed' },
    'example-failed': { mode: 'fails', state: 'failed' },
    'example-no-start': { mode: 'no-start', state: 'no-start', own: 1 },
    'example-unchecked': { mode: null },
    'example-unknown': { mode: 'refused', state: 'unknown' },
};

/** What gradus says before the words of Docker, where it could not run a command. */
const NOT_RUN = 'docker exec did not run the command, 1: ';

/**
 * The gradus of the comparison started again with the image of the kit there and its example as the sheet draws it in
 * `drawn`, a state of EXAMPLES: its mark forgotten, and then run, by gradus's API, unless it has not.
 */
const exampleOf = (drawn) => async (gradus) => {
    const { mode, state, own = 0 } = EXAMPLES[drawn];
    const id = `own-${OWN_KIT}`;
    const lines = (await outputOf('ChatKit.dc.html', OWN_STEPS, drawn)).slice(own);
    await gradus.example(
        mode ?? 'passes',
        lines.map((line) => line.replace(NOT_RUN, '')),
    );
    await gradus.restart('running');
    await forgetExample(gradus.courses, OWN_KIT);
    if (mode !== null) {
        await acted(gradus.url, `${id}/example`, (now) => now.example?.state === state);
    }
};

/** What a card shows once the example is as the sheet draws it in `drawn`. */
const EXAMPLE_SAID = {
    'example-running': 'gradus проверяет набор: выполняет его пример.',
    'example-passed': 'Образ собран, пример набора прошёл',
    'example-failed': 'Пример набора не прошёл',
    'example-no-start': 'Контейнер набора не запустился',
    'example-unchecked': 'Пример набора ещё не проверен.',
    'example-unknown': 'Не удалось проверить набор.',
};

/** The state of the comparison of a card whose example is as the sheet draws it in `drawn`. */
const exampleState = (name, drawn, narrow = false) => ({
    name,
    part: cardOf(drawn, { narrow }),
    reset: exampleOf(drawn),
    act: inGradus((page) => page.getByText(EXAMPLE_SAID[drawn], { exact: true }).waitFor()),
});

/** The state of the comparison of a card whose kit the learner has deleted: the last one, for the kit is gone from its gradus. */
const deletedState = (name, narrow = false) => ({
    name,
    part: cardOf('gone', { narrow }),
    reset: async (gradus) => {
        await gradus.restart('running');
        const answer = await ask(new URL(`api/kits/own-${OWN_KIT}`, gradus.url), { method: 'DELETE' });
        if (answer.status !== 204) {
            throw new Error(`gradus answered the deletion of the kit with ${answer.status}: ${await answer.text()}`);
        }
    },
    act: inGradus((page) => page.locator('.kit-chat').last().getByText('Набора больше нет').waitFor()),
});

/** Gives the failure the card shows to the tutor, whose answer ends before the card is drawn. */
const failureGiven = inGradus(async (page, viewport) => {
    const card = page.locator('.kit-chat').last();
    await card.locator('button[aria-disabled="false"]', { hasText: 'Отдать тьютору' }).click();
    await card.getByText('Эта ошибка у тьютора.').waitFor();
    await page.locator('textarea[aria-disabled="false"]').waitFor();
    await page.mouse.move(away(viewport).x, away(viewport).y);
});

/** Opens the second step of the action that puts the earlier version back. */
const putBackAsked = inGradus(async (page, viewport) => {
    const card = page.locator('.kit-chat').last();
    await card.getByRole('button', { name: 'Вернуть прежнюю версию', exact: true }).click();
    await card.getByRole('button', { name: 'Отмена', exact: true }).waitFor();
    await page.mouse.move(away(viewport).x, away(viewport).y);
});

/** The states of a card whose image did not build, the earlier version of the kit there still. */
const failedStates = (narrow = false) => [
    {
        name: 'the build failed',
        part: cardOf('failed', { narrow }),
        reset: ownBuildFailed('ChatKit.dc.html', 'failed'),
        act: inGradus((page) =>
            page
                .locator('.kit-chat')
                .last()
                .getByRole('button', { name: 'Вернуть прежнюю версию', exact: true })
                .waitFor(),
        ),
    },
    {
        name: 'the return of the earlier version asked for',
        part: cardOf('failed-back', { narrow }),
        reset: ownBuildFailed('ChatKit.dc.html', 'failed-back'),
        act: putBackAsked,
    },
    {
        name: 'the failed build given to the tutor',
        part: cardOf('failed-given', { narrow }),
        reset: ownBuildFailed('ChatKit.dc.html', 'failed-given'),
        act: failureGiven,
    },
];

/**
 * The same card, of a new version of a kit the learner confirmed before, whose image does not build: with the
 * learner's actions on it, one after another, the earlier version put back last.
 */
export const KIT_CARD_FAILED = {
    name: 'the card of a kit in the chat, its new version not built',
    mockup: 'ChatKit.dc.html',
    viewport: { width: 1440, height: 1900 },
    ready: kitChatReady,
    prepare: async (browser, url, gradus) => {
        const id = await putFormerKit(url, gradus.courses);
        await stateOf(url, id, (state) => state.state === 'built');
        await gradus.keeps();
        await gradus.restart('failed');
        return kitChat(browser, url, { request: KIT_AGAIN, confirm: 'Образ не собрался' });
    },
    departures: [],
    states: [
        ...failedStates(),
        {
            name: 'the earlier version put back',
            part: cardOf('returned'),
            reset: ownBuildFailed('ChatKit.dc.html', 'failed'),
            act: async (page, viewport) => {
                await putBackAsked(page, viewport);
                await inGradus(async () => {
                    await page.getByRole('button', { name: 'Вернуть', exact: true }).click();
                    await page.getByText(/^Прежняя версия снова на месте/).waitFor();
                    await page.mouse.move(away(viewport).x, away(viewport).y);
                })(page);
            },
        },
    ],
};

/**
 * The same card confirmed, as the image of the kit is building or with no Docker, and, built, as its
 * example is: before each snapshot gradus is started again on the same course with its docker in that mode, which writes
 * the sheet's lines.
 */
export const KIT_CONFIRMED = {
    name: 'the card of a kit confirmed in the chat',
    mockup: 'ChatKit.dc.html',
    viewport: { width: 1440, height: 1900 },
    ready: kitChatReady,
    prepare: (browser, url) => kitChat(browser, url, { confirm: EXAMPLE_SAID['example-passed'] }),
    departures: [],
    states: [
        exampleState('its example passed', 'example-passed'),
        exampleState('its example running', 'example-running'),
        exampleState('its example failed', 'example-failed'),
        {
            name: 'its failed example given to the tutor',
            part: cardOf('example-given'),
            reset: exampleOf('example-failed'),
            act: failureGiven,
        },
        exampleState('its container did not start', 'example-no-start'),
        exampleState('its example not run', 'example-unchecked'),
        exampleState('its example could not be run', 'example-unknown'),
        ...['closed', 'opened'].map((output) => ({
            name: `the image building, its output ${output}`,
            part: cardOf('building'),
            reset: async (gradus) => {
                const lines = await outputOf('ChatKit.dc.html', OWN_STEPS, 'building');
                await gradus.says('building', lines);
                await gradus.restart('building');
                const all = (state) => state.state === 'building' && state.output?.length === lines.length;
                const { startedAt } = await built(gradus.url, all, `own-${OWN_KIT}`);
                KIT_CONFIRMED.clock = Date.parse(startedAt) + 63_000;
            },
            act: async (page, viewport) => {
                await inGradus(() => page.getByText('1:03', { exact: true }).waitFor())(page);
                if (output === 'opened') {
                    const card = page.locator('[data-state="building"], .kit-chat').first();
                    await card.getByText('Вывод сборки', { exact: true }).click();
                    await page.mouse.move(away(viewport).x, away(viewport).y);
                }
            },
        })),
        {
            name: 'no Docker',
            part: cardOf('no-docker'),
            reset: (gradus) => gradus.restart('no-docker'),
            act: inGradus((page) => page.getByRole('button', { name: 'Проверить снова', exact: true }).waitFor()),
        },
        deletedState('the kit deleted'),
    ],
};

/** The chat of the lesson, the panel's other tab. */
const chatOfLesson = async (page) => {
    await page.getByRole('button', { name: /^Чат/ }).click();
    return page.getByRole('tabpanel', { name: 'Чат с тьютором' });
};

/**
 * The card in the narrow chat of the lesson, 388 px wide at this width of the window, as the sheet draws it: a new
 * version of a kit the learner confirmed before, and then confirmed there, its build failing, with the learner's
 * actions on it, and its example passed and failed. The lesson is that of LESSON on a kit of the learner's own, which is put in the place of its kit once the lesson is had: only the tutor of
 * a course on such a kit is given the tools that change one.
 */
export const KIT_NARROW = {
    name: 'the card of a kit in the chat of the lesson',
    mockup: 'ChatKit.dc.html',
    viewport: { width: 1900, height: 1900 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1 }).waitFor();
        if (await page.locator('.lesson').count()) {
            await chatOfLesson(page);
        }
        await kitChatReady(page);
    },
    prepare: async (browser, url, gradus) => {
        const address = await lessonOnOwnKit(browser, url, gradus);
        const id = await putFormerKit(url, gradus.courses);
        await stateOf(url, id, (state) => state.state === 'built');
        await gradus.keeps();
        const context = await contextFor(browser, url);
        try {
            const page = await context.newPage();
            await offline(page, url);
            await page.goto(address);
            await askForKit(page, await chatOfLesson(page), KIT_AGAIN, 0);
        } finally {
            await context.close();
        }
        return address;
    },
    departures: [],
    states: [
        { name: 'a new version waits', part: cardOf('new-version', { narrow: true }), act: kitWaits },
        {
            name: 'confirmed there, the build failed',
            part: cardOf('failed', { narrow: true }),
            reset: async (gradus) => {
                await gradus.says('failed', await outputOf('ChatKit.dc.html', OWN_STEPS, 'failed'));
                await gradus.restart('failed');
            },
            act: inGradus(async (page, viewport) => {
                await page.getByRole('button', { name: 'Подтвердить и собрать', exact: true }).click();
                await page
                    .locator('.kit-chat')
                    .last()
                    .getByRole('button', { name: 'Вернуть прежнюю версию', exact: true })
                    .waitFor();
                await page.mouse.move(away(viewport).x, away(viewport).y);
            }),
        },
        ...failedStates(true).slice(1),
        exampleState('confirmed there, its example passed', 'example-passed', true),
        exampleState('confirmed there, its example failed', 'example-failed', true),
        deletedState('confirmed there, the kit deleted', true),
    ],
};

/**
 * The places where the learner waits for the tutor (DECISIONS.md, entry 39), draft/mockup/Waiting.dc.html: each a
 * piece of a screen, compared alone, with what stands around it there, in a course whose tutor is held at that
 * moment (WAITS) — the chat before the tutor's words, its turn with a picture it draws, the main area of the lesson
 * before one is opened, and a check in the panel's tasks and on the lesson's card in the chat of the course; and the
 * dialog of a course being deleted, whose request the page keeps to itself. The board draws each piece as wide as
 * gradus does in a window of this width. No departure.
 */
export const WAITING = {
    name: 'the waiting for the tutor',
    mockup: 'Waiting.dc.html',
    viewport: { width: 900, height: 900 },
    ready: (page) => page.getByRole('heading', { level: 1 }).waitFor(),
    departures: [],
    states: [
        waitState('the first words', 'words', {
            selector: '.chat-messages:has(.waiting-dots)',
            drawn: '[data-place="words"]',
            page: 'chat',
        }),
        waitState('a picture', 'picture', {
            selector: '.chat-turn:has(.waiting-picture)',
            drawn: '[data-place="picture"]',
            page: 'chat',
        }),
        waitState('a lesson', 'lesson', {
            selector: '.lesson-pane:has(.waiting-lesson)',
            drawn: '[data-place="lesson"]',
            page: 'lesson',
        }),
        waitState('a check, in the tasks', 'check', {
            selector: '.tasks:has(.waiting-bar)',
            drawn: '[data-place="tasks"]',
            page: 'lesson',
            said: 'Ещё 1 задача',
        }),
        waitState('a check, on the card of the lesson', 'check', {
            selector: '.chat-lesson:has(.waiting-bar)',
            drawn: '[data-place="card"]',
            page: 'chat',
            said: 'Ещё 1 задача',
        }),
        waitState('a course deleted', 'deletion', {
            selector: 'dialog:has(.waiting-ring)',
            drawn: '[data-place="deletion"]',
            page: 'chat',
            act: async (page) => {
                // The request to delete is never answered.
                await page.route('**/api/courses/*', async (route) => {
                    if (route.request().method() !== 'DELETE') {
                        await route.fallback();
                    }
                });
                await dialogAlone(page);
                await page.getByRole('button', { name: /^Действия с/ }).click();
                await page.getByRole('menuitem', { name: 'Удалить', exact: true }).click();
                await page.getByRole('dialog').getByRole('button', { name: 'Удалить', exact: true }).click();
            },
        }),
    ],
};

/** The page of the settings of the gradus at `url`. */
const settings = (url) => new URL('settings', url).href;

/**
 * The settings, draft/mockup/Settings.dc.html, against gradus's at /settings (DECISIONS.md, entry
 * 27): the card of the model with the learner's own Claude Code chosen and no model, as a gradus
 * started with no flag has it. The comparison's gradus calls the tutor of tutor.mjs through an API, so
 * the page is first given Claude Code, as the learner would choose it there, in a gradus of its own.
 * No departure.
 */
export const SETTINGS = {
    name: '«Настройки»',
    mockup: 'Settings.dc.html',
    viewport: { width: 1440, height: 900 },
    ready: async (page) => {
        await page.getByRole('heading', { level: 1, name: 'Настройки' }).waitFor();
        await page.getByRole('heading', { level: 2, name: 'Модель' }).waitFor();
    },
    prepare: async (_browser, url) => {
        const response = await ask(new URL('api/settings', url), {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ provider: 'claude-code', model: '', baseURL: '' }),
        });
        if (!response.ok) {
            throw new Error(`the settings were not kept: ${response.status} ${await response.text()}`);
        }
        return settings(url);
    },
    departures: [],
    states: [
        { name: 'the settings', act: async () => {} },
        { name: 'the tooltip of «Настройки»', act: hover('Настройки') },
        { name: 'the panel open', act: openPanel },
    ],
};

/** The screens compared. */
export const SCREENS = [
    START,
    EMPTY,
    CHAT,
    PAGE,
    COURSES,
    LESSON,
    NO_DOCKER,
    NO_ACCESS,
    PODMAN,
    NO_LIMITS,
    NO_IMAGE,
    BUILDING,
    BUILD_FAILED,
    STARTING,
    FALLEN,
    KIT_WAITS,
    NO_SWAP_LIMIT,
    KIT_LIVES,
    KIT_FAILED,
    KIT_FALLEN,
    FINISH_CHAT,
    FINISHED_CHAT,
    FINISH_PAGE,
    FINISH_LIST,
    KITS,
    KITS_OWN,
    KIT,
    KIT_NOT_BUILT,
    KIT_OWN,
    KIT_OWN_FAILED,
    KIT_DELETION,
    KIT_CARD,
    KIT_CARD_FAILED,
    KIT_CONFIRMED,
    KIT_NARROW,
    WAITING,
    SETTINGS,
];

/** The style that lays the departures over the mockup. */
export function style(departures) {
    return departures
        .filter((departure) => departure.css)
        .map((departure) => departure.css)
        .join('\n');
}

/** The steps over the mockup that the departures take, done once it is drawn. */
export function steps(departures) {
    return departures
        .filter((departure) => departure.step)
        .map((departure) => (page) => departure.step(page, departure.arg));
}
/** The mockup's server on a free port of 127.0.0.1: its address and how to stop it. */
export async function serveMockup(options) {
    const server = createServer(options);
    server.listen(0, '127.0.0.1');
    await once(server, 'listening');
    return {
        url: `http://127.0.0.1:${server.address().port}/`,
        close: () => {
            server.closeAllConnections();
            return new Promise((resolve) => server.close(() => resolve()));
        },
    };
}

/**
 * gradus, the binary at `binary`, on `port` of 127.0.0.1, a free one if 0, with the flags `args`
 * besides, in the environment `env`, the process's if none: the address it prints, without its token,
 * which token.mjs keeps for its requests, and how to stop it. Fails if it ends, or says nothing of its
 * address within `timeout` ms. If it ends later, before
 * it is stopped, what it said goes to the console: the pages that then fail to load would not say
 * why.
 */
export function startGradus(binary, { args = [], timeout = 10_000, env = process.env, port = 0 } = {}) {
    return new Promise((resolve, reject) => {
        const child = spawn(binary, ['-port', String(port), ...args], { stdio: ['ignore', 'pipe', 'pipe'], env });
        let stdout = '';
        let stderr = '';
        let settled = false;
        let stopping = false;
        const fail = (message) => {
            if (settled) {
                return;
            }
            settled = true;
            clearTimeout(timer);
            child.kill();
            reject(new Error(`${message}${stderr ? `: ${stderr.trim()}` : ''}`));
        };
        const timer = setTimeout(() => fail(`${binary} printed no address within ${timeout} ms`), timeout);
        child.stderr.setEncoding('utf8').on('data', (chunk) => {
            stderr += chunk;
        });
        child.stdout.setEncoding('utf8').on('data', (chunk) => {
            if (settled) {
                return;
            }
            stdout += chunk;
            const address = /gradus is at (http:\/\/127\.0\.0\.1:\d+\/)\?token=(\w+)\s/.exec(stdout);
            if (address) {
                settled = true;
                clearTimeout(timer);
                keepToken(address[1], address[2]);
                resolve({
                    url: address[1],
                    close: async () => {
                        stopping = true;
                        if (child.exitCode === null && child.signalCode === null) {
                            child.kill('SIGTERM');
                            await once(child, 'exit');
                        }
                    },
                });
            }
        });
        child.on('error', (error) => fail(`${binary} did not start: ${error.message}`));
        child.on('close', (code, signal) => {
            const how = signal ?? `code ${code}`;
            if (!settled) {
                fail(`${binary} ended before it printed its address, ${how}`);
            } else if (!stopping) {
                console.error(`${binary} ended before it was stopped, ${how}${stderr ? `: ${stderr.trim()}` : ''}`);
            }
        });
    });
}

/**
 * The docker program of the comparison, a shell script: it answers gradus as the learner's Docker
 * would, and runs nothing. What Docker it is, is the mode written in the file `mode` beside it, read
 * at each command; with none, `running`:
 *
 * - `running`: the image is built; a container "runs" until gradus removes it; the bridge to its
 *   code-server answers code-server's health with 200, and any other request with the page `ide.html`
 *   beside it, the board's drawing of the workbench (workbench); a command of the model exits with 0
 *   and no output, as gofmt -l of a file formatted does — the tutor's checks by a run are runs of it —,
 *   and so does the show of a file of the lesson in the IDE;
 * - `no-docker`: its daemon does not answer; `no-access`: it refuses the learner's user;
 * - `podman`: it is Podman's program by that name;
 * - `not-built`: no image; `building`: no image, and a build writes the lines of `building.txt`
 *   beside it and goes on until gradus stops; `failed`: no image, and a build writes `failed.txt`
 *   and fails; but in each of them the image of a tag kept is there: `kept` beside it lists them, those asked
 *   for in the other modes, which `asked` lists;
 * - `starting`: as `running`, but code-server never answers;
 * - `crashed`: as `running`, but a container ends at once, with 137;
 * - `no-limits`: as `running`, but it holds no limit of a container's memory, swap and processes; `no-swap`:
 *   it holds none of swap alone;
 * - `broken`: as `running`, but a container ends at once, with 127, the lines of `broken.txt` its log, and
 *   nothing answers in it.
 *
 * The container of the example of a kit of the learner's own (DECISIONS.md, entry 45), known by its name, is by
 * the file `example` beside it, with the lines of `example.txt`; with none its command passes:
 *
 * - `fails`: the command writes the lines and exits with 1; `runs`: it goes on until gradus stops;
 * - `no-start`: the container ends at once, with 127, the lines its log, and nothing answers in it;
 * - `refused`: the daemon refuses the command, in those lines.
 *
 * The screens are of gradus's pages, not of the container, which the tests of `just ci-image` check;
 * so the comparison needs no Docker, and draws the same with one or none.
 */
export const FAKE_DOCKER = `#!/bin/sh
here="$(dirname "$0")"
mode="$(cat "$here/mode" 2>/dev/null || echo running)"
example=
case "$*" in
*-kit-example-*) example="$(cat "$here/example" 2>/dev/null)" ;;
esac
case "$1" in
version)
    case "$mode" in
    no-docker) echo 'Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?' >&2; exit 1 ;;
    no-access) echo 'permission denied while trying to connect to the Docker daemon socket at unix:///var/run/docker.sock' >&2; exit 1 ;;
    podman) echo '{"Client":{"APIVersion":"6.2.1","Version":"6.2.1","BuiltTime":"Tue Nov 24 00:00:00 2026","OsArch":"linux/amd64","Os":"linux"}}'; exit 0 ;;
    esac
    echo '{"Client":{"Version":"29.10.1","BuildTime":"Tue Nov 24 19:47:54 2026"},"Server":{"Version":"29.10.1","Components":[{"Name":"Engine","Version":"29.10.1"}]}}' ;;
image)
    case "$mode" in
    not-built|building|failed)
        if ! grep -qxF "$5" "$here/kept" 2>/dev/null; then echo "Error response from daemon: No such image: $5" >&2; exit 1; fi ;;
    *) echo "$5" >>"$here/asked" ;;
    esac
    echo sha256:0000000000000000000000000000000000000000000000000000000000000000 ;;
build)
    cat >/dev/null
    case "$mode" in
    building) cat "$here/building.txt"; exec sleep 3600 ;;
    failed) cat "$here/failed.txt"; exit 1 ;;
    esac ;;
volume) echo "$3" ;;
info)
    limits='"MemoryLimit":true,"SwapLimit":true,"PidsLimit":true'
    case "$mode" in
    no-limits) limits='"MemoryLimit":false,"SwapLimit":false,"PidsLimit":false' ;;
    no-swap) limits='"MemoryLimit":true,"SwapLimit":false,"PidsLimit":true' ;;
    esac
    echo '{"MemTotal":8589934592,'"$limits"'}' ;;
run) echo 0000000000000000 ;;
logs)
    if [ "$mode" = broken ]; then cat "$here/broken.txt"; exit 0; fi
    if [ "$example" = no-start ]; then cat "$here/example.txt"; fi ;;
wait)
    if [ "$mode" = broken ] || [ "$example" = no-start ]; then echo 127; exit 0; fi
    if [ "$mode" = crashed ]; then echo 137; else exec sleep 3600; fi ;;
exec)
    case "$example $*" in
    'fails '*' timeout -s KILL '*) cat "$here/example.txt"; exit 1 ;;
    'refused '*' timeout -s KILL '*) cat "$here/example.txt" >&2; exit 1 ;;
    'runs '*' timeout -s KILL '*) exec sleep 3600 ;;
    esac
    if [ "$2" = --interactive ]; then
        if [ "$mode" = starting ] || [ "$mode" = broken ] || [ "$example" = no-start ]; then exit 0; fi
        cr="$(printf '\\r')"
        IFS= read -r request
        while IFS= read -r line && [ "$line" != "$cr" ]; do :; done
        case "$request" in
        "GET /healthz "*) printf 'HTTP/1.1 200 OK\\r\\nContent-Length: 2\\r\\nConnection: close\\r\\n\\r\\nok' ;;
        *)
            printf 'HTTP/1.1 200 OK\\r\\nContent-Type: text/html; charset=utf-8\\r\\nContent-Length: %d\\r\\nConnection: close\\r\\n\\r\\n' "$(($(wc -c < "$here/ide.html")))"
            cat "$here/ide.html" ;;
        esac
    fi ;;
esac
`;

/**
 * A folder of its own with the docker program of the comparison in it, FAKE_DOCKER, the page its
 * code-server answers with, the drawing of the workbench if none is given, and the output of its
 * builds; how to set its mode, the output of its builds, or of its containers, in one, and how the examples of
 * kits end; how to keep the images asked for so far in the modes with no image; and its removal.
 */
export async function fakeDocker({ ide } = {}) {
    const bin = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-docker-'));
    await fs.writeFile(path.join(bin, 'docker'), FAKE_DOCKER, { mode: 0o755 });
    await fs.writeFile(path.join(bin, 'ide.html'), ide ?? (await workbench()));
    await fs.writeFile(path.join(bin, 'building.txt'), `${(await outputOf('LessonBuilding.dc.html')).join('\n')}\n`);
    await fs.writeFile(path.join(bin, 'failed.txt'), `${(await outputOf('LessonBuildFailed.dc.html')).join('\n')}\n`);
    return {
        bin,
        mode: (mode) => fs.writeFile(path.join(bin, 'mode'), mode),
        says: (mode, lines) => fs.writeFile(path.join(bin, `${mode}.txt`), `${lines.join('\n')}\n`),
        example: async (mode, lines = []) => {
            await fs.writeFile(path.join(bin, 'example.txt'), `${lines.join('\n')}\n`);
            await fs.writeFile(path.join(bin, 'example'), mode);
        },
        keeps: () => fs.copyFile(path.join(bin, 'asked'), path.join(bin, 'kept')),
        close: () => fs.rm(bin, { recursive: true, force: true }),
    };
}

/**
 * gradus as the comparison runs it: its model the tutor of tutor.mjs, its Docker the fake one of
 * FAKE_DOCKER, first on its PATH, and its courses in a folder of its own, which is removed when it
 * is stopped, so that no course of the learner's is touched; the interface in Russian, the language
 * the mockup was drawn in, by the settings of that folder (DECISIONS.md, entry 24). `restart` stops
 * it and starts it again on the same port and courses, its Docker in the mode given: what it kept in
 * memory of the courses' containers and of the build is gone; `says` sets the output of the builds of a mode,
 * `example` how the examples of kits end from then on, and `keeps` keeps the images asked for so far. `ide` is the page its IDE answers with,
 * the drawing of the workbench if none is given.
 */
export async function serveGradus(binary, { ide } = {}) {
    const tutor = await serveTutor();
    const docker = await fakeDocker({ ide });
    const courses = await fs.mkdtemp(path.join(os.tmpdir(), 'gradus-screens-'));
    await fs.writeFile(path.join(courses, 'settings.json'), `${JSON.stringify({ language: 'ru' })}\n`, { mode: 0o600 });
    const stop = async () => {
        await tutor.close();
        await docker.close();
        await fs.rm(courses, { recursive: true, force: true });
    };
    const options = {
        args: ['-provider', 'openai', '-base-url', tutor.baseURL, '-model', MODEL, '-courses', courses],
        env: { ...process.env, PATH: `${docker.bin}${path.delimiter}${process.env.PATH ?? ''}` },
    };
    let gradus;
    try {
        gradus = await startGradus(binary, options);
    } catch (error) {
        await stop();
        throw error;
    }
    const port = Number(new URL(gradus.url).port);
    return {
        url: gradus.url,
        courses,
        says: docker.says,
        example: docker.example,
        keeps: docker.keeps,
        restart: async (mode) => {
            await gradus.close();
            await docker.mode(mode);
            gradus = await startGradus(binary, { ...options, port });
        },
        close: async () => {
            await gradus.close();
            await stop();
        },
    };
}

/**
 * Chrome Headless Shell, the browser of the image, which playwright finds by PLAYWRIGHT_BROWSERS_PATH.
 *
 * It draws a part of a page that changed whole, not the changed pieces alone: with those drawn over
 * what was there, the round corners in the panel beside the lesson's IDE came out a shade otherwise by
 * the order in which the IDE's frame and the panel were drawn, and the comparison failed by chance.
 * Of 150 snapshots of the lesson's chat taken 24 at a time on 2026-12-22, 40 differed so, by 58 or 86
 * pixels, though the whole page was painted anew (repaint); a wait of half a second before the snapshot
 * left 4 of 100, this none of 100.
 */
export function launch() {
    return chromium.launch({ args: ['--disable-partial-raster'] });
}

/**
 * Aborts every request of `page` to another origin than `origin`'s, but those of the IDE of a course,
 * a name under localhost on the same port (DECISIONS.md, entry 45).
 */
export async function offline(page, origin) {
    const own = new URL(origin);
    const known = (url) =>
        url.origin === own.origin ||
        (url.protocol === own.protocol && url.port === own.port && url.hostname.endsWith('.localhost'));
    await page.route('**/*', (route) => (known(new URL(route.request().url())) ? route.continue() : route.abort()));
}

/**
 * Brings the gradus of `screen` to what `state` draws, by its `reset`, the state's or else the screen's, and returns the
 * page to draw: the one a reset of a course of its own gives, else `url`, that of the screen.
 */
export async function bring(gradus, url, screen, state) {
    const opened = await (state.reset ?? screen.reset)?.(gradus);
    return typeof opened === 'string' ? opened : url;
}

/**
 * Paints the whole page anew, the background of its root changed for two frames and changed back:
 * once many changes have been made to a page, Chrome may draw what they left untouched with edges
 * smoothed a shade otherwise than a page drawn at once, and not the same from one load to the next.
 * Painted whole, both snapshots are drawn as a page drawn at once.
 */
async function repaint(page) {
    await page.evaluate(async () => {
        const frames = () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
        const root = document.documentElement;
        root.style.backgroundColor = 'rgb(1, 2, 3)';
        await frames();
        root.style.backgroundColor = '';
        await frames();
    });
}

/**
 * The snapshot of `screen` at `url` in `state`, a PNG, at the size of the screen, in its time zone,
 * and, gradus's, at its clock, if it has one. `style` is laid over the page once it is drawn, and
 * `steps` are done to it then — or, for a state that `redraws` the screen, after its `act`, which
 * would draw the mockup anew without them; `mockup` says whether the page is the mockup, which
 * takes the state's step of its own. Of a state with a `part` the snapshot is of that element alone, by its
 * selector on the mockup and in gradus, laid as wide as it is there into the corner of the window, which is
 * as high as it: Chrome smooths an edge a shade otherwise by where on the page it stands.
 *
 * Both are drawn for a learner who asked for less motion, so nothing moves on either. To stop a motion as the
 * snapshot is taken is not enough: a mark that moved is drawn in a layer of its own, and half seen, as a dot of the
 * waiting is, it came out a shade otherwise by whether it still had one.
 */
export async function shoot(browser, url, screen, state, { style, steps = [], mockup = false } = {}) {
    // A screen of the finish is drawn in the time zone its preparing chose: there the day of the finish is not the mockup's.
    const context = await contextFor(browser, url, {
        viewport: screen.viewport,
        deviceScaleFactor: 1,
        timezoneId: screen.timezone,
        reducedMotion: 'reduce',
    });
    try {
        // gradus's page of a screen with a clock of its own is drawn at that moment: the moment the board draws.
        if (!mockup && screen.clock !== undefined) {
            await context.clock.setFixedTime(screen.clock);
        }
        // What gradus's page is given that its own gradus cannot give it: the share of the subscription (QUOTA_STREAM).
        if (!mockup && screen.init !== undefined) {
            await context.addInitScript(screen.init.script, screen.init.arg);
        }
        const page = await context.newPage();
        await offline(page, url);
        await page.goto(url);
        await screen.ready(page);
        if (style) {
            // A sheet of the CSSOM, not a <style>: the policy of gradus's pages lets no inline style
            // in, and it is not loosened for a snapshot.
            await page.evaluate((css) => {
                const sheet = new CSSStyleSheet();
                sheet.replaceSync(css);
                document.adoptedStyleSheets = [...document.adoptedStyleSheets, sheet];
            }, style);
        }
        const depart = async () => {
            for (const step of steps) {
                await step(page);
            }
        };
        if (!state.redraws) {
            await depart();
        }
        const { x, y } = away(screen.viewport);
        await page.mouse.move(x, y);
        await state.act(page, screen.viewport);
        if (state.redraws) {
            await depart();
        }
        if (mockup && state.mockup) {
            await state.mockup(page);
        }
        await page.evaluate(() => document.fonts.ready);
        const seen = state.part === undefined ? page : page.locator(state.part[mockup ? 'mockup' : 'gradus']);
        if (seen !== page) {
            await seen.evaluate((element) => {
                const { width } = element.getBoundingClientRect();
                Object.assign(element.style, {
                    willChange: 'transform',
                    position: 'fixed',
                    zIndex: 999,
                    top: 0,
                    left: 0,
                    width: `${width}px`,
                });
                // One ground for both, which shows at the round corners.
                const ground = document.createElement('div');
                Object.assign(ground.style, { position: 'fixed', zIndex: 998, inset: 0, background: '#0f1114' });
                element.before(ground);
            });
        }
        await repaint(page);
        return await seen.screenshot({ caret: 'hide', animations: 'disabled' });
    } finally {
        await context.close();
    }
}

/**
 * How two PNGs differ, as the browser decodes them: the number of pixels whose colour differs in
 * any channel, the box they lie in, [left, top, right, bottom], and a PNG that shows them red over
 * a dimmed `actual`. Snapshots of different sizes differ in every pixel of the larger.
 */
export async function compare(page, expected, actual) {
    const result = await page.evaluate(
        async ([a, b]) => {
            const decode = async (data) => {
                const image = new Image();
                image.src = `data:image/png;base64,${data}`;
                await image.decode();
                const canvas = new OffscreenCanvas(image.width, image.height);
                const context = canvas.getContext('2d');
                context.drawImage(image, 0, 0);
                return context.getImageData(0, 0, image.width, image.height);
            };
            const [one, two] = [await decode(a), await decode(b)];
            const width = Math.max(one.width, two.width);
            const height = Math.max(one.height, two.height);
            const canvas = new OffscreenCanvas(width, height);
            const context = canvas.getContext('2d');
            context.putImageData(two, 0, 0);
            context.fillStyle = 'rgba(0, 0, 0, 0.75)';
            context.fillRect(0, 0, width, height);
            const shown = context.getImageData(0, 0, width, height);
            const same = one.width === two.width && one.height === two.height;
            let pixels = 0;
            const box = [width, height, -1, -1];
            for (let y = 0; y < height; y++) {
                for (let x = 0; x < width; x++) {
                    const i = (y * width + x) * 4;
                    if (
                        same &&
                        one.data[i] === two.data[i] &&
                        one.data[i + 1] === two.data[i + 1] &&
                        one.data[i + 2] === two.data[i + 2] &&
                        one.data[i + 3] === two.data[i + 3]
                    ) {
                        continue;
                    }
                    pixels++;
                    box[0] = Math.min(box[0], x);
                    box[1] = Math.min(box[1], y);
                    box[2] = Math.max(box[2], x);
                    box[3] = Math.max(box[3], y);
                    shown.data.set([255, 0, 0, 255], i);
                }
            }
            context.putImageData(shown, 0, 0);
            const bytes = new Uint8Array(await (await canvas.convertToBlob({ type: 'image/png' })).arrayBuffer());
            let binary = '';
            for (let i = 0; i < bytes.length; i += 0x8000) {
                binary += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
            }
            return { pixels, box: pixels ? box : null, diff: btoa(binary) };
        },
        [expected.toString('base64'), actual.toString('base64')],
    );
    return { pixels: result.pixels, box: result.box, diff: Buffer.from(result.diff, 'base64') };
}

/** The name of a state as a file's: its letters and digits, the rest dashes. */
export function slug(name) {
    return name
        .toLowerCase()
        .replace(/[^\p{L}\p{N}]+/gu, '-')
        .replace(/^-|-$/g, '');
}

/**
 * Leaves in `out` the snapshots of a state that differs, named by its slug: `.mockup.png`,
 * `.gradus.png` and `.diff.png`. Returns the path they share, without the endings.
 */
export async function record(out, name, { expected, actual, diff }) {
    await fs.mkdir(out, { recursive: true });
    const base = path.join(out, slug(name));
    await fs.writeFile(`${base}.mockup.png`, expected);
    await fs.writeFile(`${base}.gradus.png`, actual);
    await fs.writeFile(`${base}.diff.png`, diff);
    return base;
}
