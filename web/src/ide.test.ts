// What the lesson's screen makes of the state of the course's IDE, in Node.
import { describe, expect, it } from 'vitest';

import type { IDEState } from './api';
import { texts } from './i18n';
import {
    causeSaid,
    comesAlone,
    crashedOf,
    doneOf,
    elapsedOf,
    factsOf,
    failedOf,
    hasArea,
    kitSaid,
    noLimitsSaid,
    stepOf,
    TAIL,
    tailOf,
    unsupportedSaid,
    viewOf,
} from './ide';

const { ru, en } = { ru: texts.ru.ide, en: texts.en.ide };

describe('viewOf', () => {
    it('gives each state its card, the image built the container about to start, and nothing to one not known', () => {
        for (const state of [
            'no-docker',
            'no-access',
            'unsupported',
            'no-limits',
            'not-built',
            'building',
            'failed',
            'running',
            'crashed',
        ]) {
            expect(viewOf({ state })).toBe(state);
        }
        expect(viewOf({ state: 'built' })).toBe('starting');
        expect(viewOf({ state: 'starting' })).toBe('starting');
        expect(viewOf({ state: 'later' })).toBe('unknown');
        expect(viewOf(null)).toBe('unknown');
    });
});

describe('a kit gradus may not use now', () => {
    const whys = ['unconfirmed', 'unreadable', 'gone'] as const;

    it('takes the IDE’s place, but not that of an IDE that runs from the version confirmed earlier', () => {
        for (const why of whys) {
            expect(viewOf({ state: 'no-kit', kit: 'own-haskell', why })).toBe('kit');
            for (const state of ['starting', 'running']) {
                const lives = { state, kit: 'own-haskell', why };
                expect(viewOf({ ...lives, interface: 'code-server' })).toBe(state);
                expect(viewOf({ ...lives, interface: 'web' })).toBe(state);
                // A container of no web interface has nothing to leave in its place.
                expect(viewOf(lives)).toBe('kit');
            }
        }
        expect(viewOf({ state: 'no-kit' })).toBe('unknown');
    });

    it('has an area to be said in, though a course of no kit has none', () => {
        for (const why of whys) {
            expect(hasArea({ state: 'no-kit', kit: 'own-haskell', why })).toBe(true);
            expect(hasArea({ state: 'running', kit: 'own-haskell', why })).toBe(true);
        }
    });

    it('is named by its folder, and leads to its page, or to the kits where it has none', () => {
        expect(kitSaid('unconfirmed', 'own-haskell', en)).toEqual({
            title: 'The course’s kit waits to be confirmed',
            text: en.kitWaitsText,
            name: 'kits/haskell',
            action: 'Open the kit',
            href: '/kits/own-haskell',
        });
        // A folder whose name is no id.
        expect(kitSaid('unreadable', 'own-Мой набор', ru)).toMatchObject({
            title: 'Набор курса не читается',
            name: 'kits/Мой набор',
            href: `/kits/${encodeURIComponent('own-Мой набор')}`,
        });
        expect(kitSaid('gone', 'own-haskell', ru)).toMatchObject({
            text: ru.kitGoneText,
            name: 'kits/haskell',
            action: 'Открыть «Наборы»',
            href: '/kits',
        });
        // One of the binary, which another version of gradus had: it has no folder to put back.
        expect(kitSaid('gone', 'forth', ru)).toMatchObject({ text: ru.kitAbsentText, name: 'forth', href: '/kits' });
        for (const said of [ru, en]) {
            for (const text of [said.kitWaitsText, said.kitUnreadableText, said.kitGoneText, said.kitAbsentText]) {
                expect(text.split('{}')).toHaveLength(2);
            }
        }
    });
});

describe('unsupportedSaid', () => {
    it('says what stands in Docker’s place, by the cause, and what to do', () => {
        expect(unsupportedSaid('podman', ru)).toEqual({
            title: 'Вместо Docker здесь Podman',
            text: 'За командой docker на этой машине стоит Podman. IDE урока и проверки тьютора работают в контейнере курса, а gradus запускает его только в Docker.',
            remedy: 'Установите Docker и запустите его службу. Что стоит за командой docker, покажет она сама:',
            command: 'docker version',
        });
        const rootless = unsupportedSaid('rootless', en);
        expect(rootless.title).toBe('Docker runs without root');
        expect(rootless.text).toMatch(/cannot write files in the course’s folder/);
        // The variable is stronger than the context, and gradus holds the one it was started with.
        expect(rootless.remedy).toMatch(/DOCKER_HOST.*start gradus again/);
        expect(rootless.command).toBe('docker context use default');
    });
});

describe('noLimitsSaid', () => {
    it('names the limits Docker cannot hold, those of them alone', () => {
        expect(noLimitsSaid(['memory', 'pids'], ru)).toEqual({
            title: 'Docker не ограничивает контейнеры',
            text: 'Docker на этой машине не может ограничить ни память контейнера, ни число процессов в нём. Без этих пределов программа урока, вышедшая из-под контроля, заняла бы всю машину, поэтому gradus не запускает контейнер курса.',
            remedy: 'Пределы Docker ставит через cgroup, и контроллеры memory и pids ему здесь недоступны. Строки о cgroup и предупреждения покажет команда в терминале:',
            command: 'docker info',
        });
        const memory = noLimitsSaid(['memory'], en);
        expect(memory.text).toMatch(
            /^Docker on this machine cannot limit the memory of a container\. Without that limit a program/,
        );
        expect(memory.remedy).toMatch(/the memory controller is not available to it here\. A command/);
        const pids = noLimitsSaid(['pids'], en);
        expect(pids.text).toMatch(/^Docker on this machine cannot limit the number of processes in a container\. /);
        expect(pids.remedy).toMatch(/the pids controller is not available/);
    });
});

describe('comesAlone', () => {
    it('takes from an answer the states the stream may not give, and leaves it a build, a start and a crash', () => {
        expect(
            ['no-docker', 'no-access', 'unsupported', 'not-built', 'built', 'failed'].every((state) =>
                comesAlone({ state }),
            ),
        ).toBe(true);
        expect(['building', 'starting', 'running', 'crashed', 'no-limits'].some((state) => comesAlone({ state }))).toBe(
            false,
        );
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

describe('causeSaid', () => {
    const lines = ['docker: opening seccomp profile (/tmp/x) failed'];
    const crashed: IDEState = { state: 'crashed', error: 'the docker program could not read it', output: lines };

    it('says of a Docker that does not see the temporary folder what is the matter and what to do, in both languages', () => {
        const command = 'mkdir -p ~/gradus-tmp && TMPDIR=~/gradus-tmp gradus';
        expect(causeSaid({ ...crashed, cause: 'profile' }, ru)).toEqual({
            text: 'Docker не видит временную папку, через которую gradus передаёт ему настройки контейнера. Так бывает с Docker, установленным из snap.',
            lines,
            remedy: 'Остановите gradus и запустите его с временной папкой в домашнем каталоге, имя которой не начинается с точки. Или установите Docker из пакетов самого Docker.',
            command,
        });
        expect(causeSaid({ ...crashed, cause: 'profile' }, en)).toEqual({
            text: 'Docker does not see the temporary folder through which gradus gives it the container’s settings. It is so with Docker installed as a snap.',
            lines,
            remedy: 'Stop gradus and start it with a temporary folder in your home folder whose name does not begin with a dot. Or install Docker from Docker’s own packages.',
            command,
        });
    });

    it('says nothing of a container that fell by any other cause', () => {
        expect(causeSaid(crashed, ru)).toBeNull();
        expect(causeSaid({ state: 'unsupported', cause: 'podman' }, ru)).toBeNull();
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
        for (const state of [
            'no-docker',
            'no-access',
            'unsupported',
            'no-limits',
            'not-built',
            'building',
            'failed',
            'crashed',
        ]) {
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
