// Which inline code of the tutor's text is a path of the lesson: the codes of the lesson on CPU
// profiles, before and after its benchmark wrote cpu.out.
import { describe, expect, it } from 'vitest';

import { pathOf } from './lessonPaths';

const before = new Set(['01-pprof-cpu/NOTES.md', '01-pprof-cpu/go.mod', '01-pprof-cpu/wordfreq.go', 'README.md']);
const after = new Set([...before, '01-pprof-cpu/cpu.out']);

describe('pathOf', () => {
    it('finds a file of the lesson by its name in the lesson, then in the workspace', () => {
        expect(pathOf('NOTES.md', '01-pprof-cpu', before)).toBe('01-pprof-cpu/NOTES.md');
        expect(pathOf('01-pprof-cpu/NOTES.md', '01-pprof-cpu', before)).toBe('01-pprof-cpu/NOTES.md');
        expect(pathOf(' wordfreq.go ', '01-pprof-cpu/', before)).toBe('01-pprof-cpu/wordfreq.go');
        expect(pathOf('README.md', '01-pprof-cpu', before)).toBe('README.md');
        expect(pathOf('NOTES.md', null, before)).toBeNull();
        expect(pathOf('01-pprof-cpu/NOTES.md', null, before)).toBe('01-pprof-cpu/NOTES.md');
    });

    it('takes what is there: cpu.out once the benchmark wrote it, a folder once the environment shows one', () => {
        expect(pathOf('cpu.out', '01-pprof-cpu', before)).toBeNull();
        expect(pathOf('cpu.out', '01-pprof-cpu', after)).toBe('01-pprof-cpu/cpu.out');
        expect(pathOf('01-pprof-cpu', '01-pprof-cpu', before)).toBeNull();
        expect(pathOf('01-pprof-cpu/', '01-pprof-cpu', new Set(['01-pprof-cpu']))).toBe('01-pprof-cpu');
    });

    it('lets the slashes at the end go, of the text and of the lesson’s folder, in a time in line with them', () => {
        const folders = new Set([...before, '01-pprof-cpu/data']);
        expect(pathOf('data///', '01-pprof-cpu//', folders)).toBe('01-pprof-cpu/data');
        const started = performance.now();
        const slashes = '/'.repeat(50_000);
        expect(pathOf(`a${slashes}b`, `x${slashes}y`, before)).toBeNull();
        expect(pathOf('NOTES.md', `01-pprof-cpu${slashes}`, before)).toBe('01-pprof-cpu/NOTES.md');
        expect(performance.now() - started).toBeLessThan(200);
    });

    it('guesses nothing from the look of the text', () => {
        for (const text of [
            'wordfreq',
            'go test',
            'go tool pprof cpu.out',
            '-benchmem',
            'top -cum',
            '../01-pprof-cpu/NOTES.md',
            './NOTES.md',
            '/workspace/01-pprof-cpu/NOTES.md',
            '01-pprof-cpu\\NOTES.md',
            '01-pprof-cpu//NOTES.md',
            '',
            '/',
        ]) {
            expect(pathOf(text, '01-pprof-cpu', after)).toBeNull();
        }
    });
});
