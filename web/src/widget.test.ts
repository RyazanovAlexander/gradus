// The widgets as the screen reads them from the journal, in Node: the input of each tool against
// the shape of its schema in internal/widget/schemas/, internal/lesson/ and internal/pages/, and the
// answers kept to a scale, a choice and a free text.
import { describe, expect, it } from 'vitest';

import { answerOf, isAnswered, MAX_PAGE, runOf, verdictOf, type Widget, widgetOf } from './widget';

const scale = { title: 'Насколько уверенно', steps: ['не знаком', 'слышал'], topics: ['Каналы'] };
const choice = { title: 'Что применяли', options: ['Mutex', 'Cond'] };
const goal = { subject: 'Go', why: 'Писать конкурентный код', term: 'Месяц', finish: ['Нахожу гонку'] };
const lesson = { node: 'memory', title: 'тест падает', dir: 'lessons/01', theory: 'Т', task: 'З' };

describe('widgetOf', () => {
    it('reads the input of each tool of the chat', () => {
        expect(widgetOf('ask_scale', scale)).toEqual({ name: 'ask_scale', input: scale });
        expect(widgetOf('ask_choice', choice)).toEqual({ name: 'ask_choice', input: { ...choice, multiple: false } });
        expect(widgetOf('ask_choice', { ...choice, multiple: true })?.input).toMatchObject({ multiple: true });
        expect(widgetOf('ask_text', { title: 'Где?' })).toEqual({ name: 'ask_text', input: { title: 'Где?' } });
        expect(widgetOf('offer_replies', { replies: ['Да'] })).toEqual({
            name: 'offer_replies',
            input: { replies: ['Да'] },
        });
        expect(widgetOf('draft_goal', goal)).toEqual({ name: 'draft_goal', input: goal });
        // The kit of the course, by its id (DECISIONS.md, entry 41); a draft written before the kits names none.
        expect(widgetOf('draft_goal', { ...goal, kit: 'abacus' })).toEqual({
            name: 'draft_goal',
            input: { ...goal, kit: 'abacus' },
        });
        expect(widgetOf('start_lesson', lesson)).toEqual({ name: 'start_lesson', input: lesson });
        // A theory of 32768 characters, room for pictures of SVG beside its words.
        const long = { ...lesson, theory: 'x'.repeat(32768) };
        expect(widgetOf('start_lesson', long)).toEqual({ name: 'start_lesson', input: long });
        // A step of 8000 characters, room for the description of its task whole (DECISIONS.md, entry 40).
        const described = { ...lesson, steps: ['x'.repeat(8000)] };
        expect(widgetOf('start_lesson', described)).toEqual({ name: 'start_lesson', input: described });
        expect(widgetOf('propose_finish', { summary: 'Готово.' })).toEqual({
            name: 'propose_finish',
            input: { summary: 'Готово.' },
        });
    });

    it('refuses an input not of the shape of its schema, and a tool that is none', () => {
        const refused: [unknown, unknown][] = [
            ['ask_scale', null],
            ['ask_scale', []],
            ['ask_scale', { ...scale, steps: ['один'] }],
            ['ask_scale', { ...scale, steps: ['а', 'а'] }],
            ['ask_scale', { ...scale, topics: [] }],
            ['ask_scale', { ...scale, topics: [' '] }],
            ['ask_scale', { ...scale, title: 'x'.repeat(201) }],
            ['ask_scale', { ...scale, extra: 1 }],
            ['ask_scale', { title: 'x', steps: scale.steps }],
            ['ask_choice', { ...choice, multiple: 'yes' }],
            ['ask_choice', { ...choice, options: Array.from({ length: 11 }, (_, i) => `${i}`) }],
            ['ask_text', { title: ' ' }],
            ['offer_replies', { replies: ['x'.repeat(121)] }],
            ['draft_goal', { ...goal, finish: [] }],
            ['draft_goal', { ...goal, why: 5 }],
            ['draft_goal', { ...goal, kit: ' ' }],
            ['draft_goal', { ...goal, kit: 'x'.repeat(65) }],
            ['draft_goal', { ...goal, kit: 1 }],
            ['start_lesson', { ...lesson, node: 'x'.repeat(41) }],
            ['start_lesson', { ...lesson, title: 'x'.repeat(121) }],
            ['start_lesson', { ...lesson, dir: 'x'.repeat(201) }],
            ['start_lesson', { ...lesson, theory: 'x'.repeat(32769) }],
            ['start_lesson', { ...lesson, steps: ['x'.repeat(8001)] }],
            ['start_lesson', { ...lesson, task: ' ' }],
            ['start_lesson', { ...lesson, extra: 1 }],
            ['start_lesson', { node: 'a', title: 'b', dir: 'c', theory: 'd' }],
            ['propose_finish', { summary: ' ' }],
            // Blank as gradus reads it: Unicode's spaces, U+0085 among them, which ECMAScript's \s leaves out.
            ['propose_finish', { summary: '\u00a0\u3000' }],
            ['propose_finish', { summary: '\u0085' }],
            ['propose_finish', { summary: 'x'.repeat(16385) }],
            ['propose_finish', { summary: 'Готово.', extra: 1 }],
            ['propose_finish', {}],
            ['run_command', { command: 'ls' }],
            [5, {}],
        ];
        for (const [name, input] of refused) {
            expect(widgetOf(name, input), JSON.stringify([name, input])).toBeNull();
        }
        // A bound counts characters, as JSON Schema does, not the units of a string.
        expect(widgetOf('ask_text', { title: '😀'.repeat(200) })).not.toBeNull();
    });
});

describe('answerOf', () => {
    const asked = (name: string, input: unknown) => widgetOf(name, input) as Widget;

    it('reads the answer kept to a scale, a choice and a free text', () => {
        expect(answerOf(asked('ask_scale', scale), { steps: [1] })).toEqual({ steps: [1] });
        expect(answerOf(asked('ask_choice', choice), { chosen: [1] })).toEqual({ chosen: [1] });
        expect(answerOf(asked('ask_choice', { ...choice, multiple: true }), { chosen: [1, 0] })).toEqual({
            chosen: [1, 0],
        });
        expect(answerOf(asked('ask_text', { title: 'Где?' }), { text: 'В сервисах' })).toEqual({ text: 'В сервисах' });
    });

    it('passes over an answer that does not fit its widget', () => {
        const misfits: [Widget, unknown][] = [
            [asked('ask_scale', scale), null],
            [asked('ask_scale', scale), { steps: [2] }],
            [asked('ask_scale', scale), { steps: [0, 0] }],
            [asked('ask_scale', scale), { steps: [0.5] }],
            [asked('ask_scale', scale), { steps: [0], more: 1 }],
            [asked('ask_choice', choice), { chosen: [] }],
            [asked('ask_choice', choice), { chosen: [0, 1] }],
            [asked('ask_choice', { ...choice, multiple: true }), { chosen: [0, 0] }],
            [asked('ask_choice', choice), { chosen: [2] }],
            [asked('ask_text', { title: 'Где?' }), { text: ' ' }],
            [asked('ask_text', { title: 'Где?' }), { text: '\u0085' }],
            [asked('draft_goal', goal), {}],
        ];
        for (const [widget, answer] of misfits) {
            expect(answerOf(widget, answer), JSON.stringify([widget.name, answer])).toBeNull();
        }
    });

    it('says which widgets the learner answers', () => {
        expect(isAnswered(asked('ask_scale', scale))).toBe(true);
        expect(isAnswered(asked('ask_text', { title: 'Где?' }))).toBe(true);
        expect(isAnswered(asked('draft_goal', goal))).toBe(false);
        expect(isAnswered(asked('offer_replies', { replies: ['Да'] }))).toBe(false);
    });
});

describe('runOf and verdictOf', () => {
    it('read the input of run as internal/workspace/run.json shapes it', () => {
        const run = { command: ['go', 'test', '-race', './...'], dir: 'lessons/01' };
        expect(runOf(run)).toEqual(run);
        for (const input of [
            null,
            { command: [], dir: 'a' },
            { command: ['go', ' '], dir: 'a' },
            { command: ['go'], dir: ' ' },
            { command: ['go'] },
            { command: 'go', dir: 'a' },
            { command: ['go'], dir: 'a', env: [] },
            { command: Array.from({ length: 41 }, () => 'x'), dir: 'a' },
            { command: ['x'.repeat(401)], dir: 'a' },
        ]) {
            expect(runOf(input), JSON.stringify(input)).toBeNull();
        }
        // Arguments may repeat, as a command's do.
        expect(runOf({ command: ['go', 'go'], dir: 'a' })).not.toBeNull();
    });

    it('read the input of give_verdict as internal/lesson/give_verdict.json shapes it', () => {
        expect(verdictOf({ passed: true, runs: ['run-0a'] })).toEqual({ passed: true, runs: ['run-0a'] });
        expect(verdictOf({ passed: false, runs: [] })).toEqual({ passed: false, runs: [] });
        for (const input of [
            null,
            { passed: 'yes', runs: [] },
            { passed: true },
            { runs: [] },
            { passed: true, runs: [' '] },
            { passed: true, runs: ['x'.repeat(41)] },
            { passed: true, runs: Array.from({ length: 21 }, (_, i) => `run-${i}`) },
            { passed: true, runs: [], mark: 'executed' },
        ]) {
            expect(verdictOf(input), JSON.stringify(input)).toBeNull();
        }
    });
});

describe('show_page', () => {
    it('reads the page of a lesson as internal/pages/show_page.json shapes it, and keeps its title alone', () => {
        const page = { title: 'Две горутины и счётчик', html: '<!doctype html><p>шаг</p>' };
        expect(widgetOf('show_page', page)).toEqual({ name: 'show_page', input: { title: page.title } });
        // The bound in bytes, as gradus's: a page of exactly 64 KiB is one, a byte more is none.
        expect(widgetOf('show_page', { title: 'T', html: 'я'.repeat(MAX_PAGE / 2) })).not.toBeNull();
        for (const input of [
            { title: 'T' },
            { html: '<p>x</p>' },
            { title: ' ', html: '<p>x</p>' },
            { title: 'x'.repeat(121), html: '<p>x</p>' },
            { title: 'T', html: '\u0085' },
            { title: 'T', html: 'я'.repeat(MAX_PAGE / 2 + 1) },
            { title: 'T', html: 'x'.repeat(65537) },
            { title: 'T', html: '<p>x</p>', css: '' },
        ]) {
            expect(widgetOf('show_page', input), JSON.stringify(input).slice(0, 80)).toBeNull();
        }
    });
});
