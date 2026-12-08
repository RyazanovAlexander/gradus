// The paths of the interface's pages: what a path shows, and the path of each page of a course.
import { describe, expect, it } from 'vitest';

import { chatPath, coursePath, screenOf } from './paths';

describe('paths', () => {
    it('gives the page and the chat of a course, the id escaped into one segment', () => {
        expect(coursePath('2026-12-08-153012-k7f2')).toBe('/courses/2026-12-08-153012-k7f2');
        expect(chatPath('2026-12-08-153012-k7f2')).toBe('/courses/2026-12-08-153012-k7f2/chat');
        expect(coursePath('a/b')).toBe('/courses/a%2Fb');
        expect(chatPath('a/b')).toBe('/courses/a%2Fb/chat');
    });

    it('takes the screen from the path, and the start screen from any other', () => {
        expect(screenOf('/courses/2026-12-08-153012-k7f2')).toEqual({ kind: 'course', id: '2026-12-08-153012-k7f2' });
        expect(screenOf('/courses/a%2Fb/chat')).toEqual({ kind: 'chat', id: 'a/b' });
        for (const path of [
            '/',
            '/courses',
            '/courses/',
            '/courses/a/b',
            '/courses/a/chat/x',
            '/x/courses/a',
            '/courses/%E0%A4%A',
            '/courses/%E0%A4%A/chat',
        ]) {
            expect(screenOf(path), path).toEqual({ kind: 'start' });
        }
    });
});
