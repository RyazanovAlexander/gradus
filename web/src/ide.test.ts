// What the lesson's screen makes of the state of the course's IDE, in Node.
import { describe, expect, it } from 'vitest';

import { texts } from './i18n';
import {
    comesAlone,
    crashedOf,
    doneOf,
    elapsedOf,
    factsOf,
    failedOf,
    hasArea,
    stepOf,
    TAIL,
    tailOf,
    viewOf,
} from './ide';

const { ru, en } = { ru: texts.ru.ide, en: texts.en.ide };

describe('viewOf', () => {
    it('gives each state its card, the image built the container about to start, and nothing to one not known', () => {
        for (const state of ['no-docker', 'no-access', 'not-built', 'building', 'failed', 'running', 'crashed']) {
            expect(viewOf({ state })).toBe(state);
        }
        expect(viewOf({ state: 'built' })).toBe('starting');
        expect(viewOf({ state: 'starting' })).toBe('starting');
        expect(viewOf({ state: 'later' })).toBe('unknown');
        expect(viewOf(null)).toBe('unknown');
    });
});

describe('comesAlone', () => {
    it('takes from an answer the states the stream may not give, and leaves it a build, a start and a crash', () => {
        expect(['no-docker', 'no-access', 'not-built', 'built', 'failed'].every((state) => comesAlone({ state }))).toBe(
            true,
        );
        expect(['building', 'starting', 'running', 'crashed'].some((state) => comesAlone({ state }))).toBe(false);
    });
});

describe('the build', () => {
    it('says its step, with its name if it has one, and how many it has done', () => {
        expect(stepOf({ n: 4, of: 8, name: 'Go 1.27.4' }, ru)).toBe('Шаг 4 из 8: Go 1.27.4');
        expect(stepOf({ n: 4, of: 9, name: '' }, ru)).toBe('Шаг 4 из 9');
        expect(doneOf({ n: 4, of: 8, name: '' })).toEqual({ done: 3, of: 8 });
        expect(doneOf({ n: 0, of: 8, name: '' })).toEqual({ done: 0, of: 8 });
        expect(doneOf({ n: 12, of: 8, name: '' })).toEqual({ done: 8, of: 8 });
        expect(doneOf({ n: 1, of: 0, name: '' })).toBeNull();
        expect(doneOf(undefined)).toBeNull();
    });

    it('says how long it has run, in minutes and seconds, and hours past one', () => {
        expect(elapsedOf(63_000)).toBe('1:03');
        expect(elapsedOf(999)).toBe('0:00');
        expect(elapsedOf(-5_000)).toBe('0:00');
        expect(elapsedOf(3_723_000)).toBe('1:02:03');
    });

    it('shows the last lines of its output', () => {
        const output = Array.from({ length: TAIL + 3 }, (_, i) => `#${i}`);
        expect(tailOf(output)).toEqual(output.slice(3));
        expect(tailOf(['a'])).toEqual(['a']);
        expect(tailOf(undefined)).toEqual([]);
    });

    it('says where a failed build stopped, and shows its last lines, or its error alone', () => {
        expect(failedOf({ state: 'failed', step: { n: 3, of: 8, name: 'gcc' }, output: ['#7 ERROR'] }, ru)).toEqual({
            said: 'Сборка остановилась на шаге 3 из 8. Последние строки её вывода:',
            lines: ['#7 ERROR'],
        });
        expect(failedOf({ state: 'failed', output: ['unknown flag'] }, ru)).toEqual({
            said: 'Сборка не удалась. Последние строки её вывода:',
            lines: ['unknown flag'],
        });
        expect(failedOf({ state: 'failed', error: 'gradus builds no image for root' }, ru)).toEqual({
            said: 'Сборка не удалась:',
            lines: ['gradus builds no image for root'],
        });
        expect(failedOf({ state: 'failed' }, ru)).toEqual({ said: 'Сборка не удалась.', lines: [] });
    });
});

describe('crashedOf', () => {
    it('says the code a fallen container exited with, or that it did not start, and why', () => {
        expect(crashedOf({ state: 'crashed', exitCode: 137, error: 'code-server ended with 137' }, ru)).toEqual({
            said: 'Контейнер курса неожиданно завершился, код выхода 137.',
            error: null,
        });
        expect(crashedOf({ state: 'crashed', error: 'the container did not start' }, ru)).toEqual({
            said: 'Контейнер курса не запустился.',
            error: 'the container did not start',
        });
        expect(crashedOf({ state: 'crashed' }, ru)).toEqual({ said: 'Контейнер курса не запустился.', error: null });
    });
});

describe('in English', () => {
    it('says the step, the failed build and the fallen container', () => {
        expect(stepOf({ n: 4, of: 8, name: 'Go 1.27.4' }, en)).toBe('Step 4 of 8: Go 1.27.4');
        expect(failedOf({ state: 'failed', step: { n: 3, of: 8, name: 'gcc' }, output: ['#7 ERROR'] }, en)).toEqual({
            said: 'The build stopped at step 3 of 8. The last lines of its output:',
            lines: ['#7 ERROR'],
        });
        expect(failedOf({ state: 'failed', error: 'x' }, en)).toEqual({ said: 'The build failed:', lines: ['x'] });
        expect(crashedOf({ state: 'crashed', exitCode: 137 }, en).said).toBe(
            'The course’s container ended unexpectedly, with exit code 137.',
        );
        expect(crashedOf({ state: 'crashed' }, en).said).toBe('The course’s container did not start.');
    });
});

describe('hasArea', () => {
    it('gives the IDE an area but in a course of no kit, and a kit of no web interface only while the learner acts', () => {
        expect(hasArea(null)).toBe(true);
        expect(hasArea({ state: 'no-kit' })).toBe(false);
        for (const state of ['no-docker', 'no-access', 'not-built', 'building', 'failed', 'crashed']) {
            expect(hasArea({ state })).toBe(true);
        }
        for (const state of ['built', 'starting', 'running']) {
            expect(hasArea({ state })).toBe(false);
            expect(hasArea({ state, interface: 'web' })).toBe(true);
            expect(hasArea({ state, interface: 'code-server' })).toBe(true);
        }
    });
});

describe('factsOf', () => {
    it('lists the facts of the build the kit gives, in their order, by the names of the interface', () => {
        expect(factsOf({ disk: '1 ГБ', time: 'минута', download: '' }, ru)).toEqual([
            { name: 'Время', value: 'минута' },
            { name: 'На диске', value: '1 ГБ' },
        ]);
        expect(factsOf(undefined, en)).toEqual([]);
    });
});
