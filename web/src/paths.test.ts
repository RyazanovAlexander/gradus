// The paths of the interface's pages: what a path shows, and the path of each page of a course and
// of a kit.
import { describe, expect, it } from 'vitest';

import {
    cameFromKit,
    chatPath,
    coursePath,
    coursesPath,
    kitPath,
    kitsPath,
    lessonPagePath,
    lessonPath,
    openingPath,
    ownFolder,
    pagePath,
    requestAsked,
    screenOf,
    settingsPath,
    startPath,
} from './paths';

describe('paths', () => {
    it('gives the page and the chat of a course, the id escaped into one segment', () => {
        expect(coursePath('2026-12-08-153012-k7f2')).toBe('/courses/2026-12-08-153012-k7f2');
        expect(chatPath('2026-12-08-153012-k7f2')).toBe('/courses/2026-12-08-153012-k7f2/chat');
        expect(coursePath('a/b')).toBe('/courses/a%2Fb');
        expect(chatPath('a/b')).toBe('/courses/a%2Fb/chat');
        expect(lessonPath('a/b')).toBe('/courses/a%2Fb/lesson');
    });

    it('gives the lesson on a page of it, and the page itself as gradus serves it, the id escaped', () => {
        expect(lessonPagePath('a/b', 34)).toBe('/courses/a%2Fb/lesson?page=34');
        expect(pagePath('a/b', 34)).toBe('/pages/a%2Fb/34');
        // The lesson on a page is the lesson's screen.
        expect(screenOf('/courses/x/lesson')).toEqual({ kind: 'lesson', id: 'x' });
    });

    it('tells the folder of a kit of the learner from its id, and none of a kit of the binary', () => {
        expect(ownFolder('own-haskell')).toBe('haskell');
        expect(ownFolder('own-Мой набор')).toBe('Мой набор');
        expect(ownFolder('own-own-x')).toBe('own-x');
        expect(ownFolder('go')).toBeNull();
        expect(screenOf('/kits/own-%D0%9C')).toEqual({ kind: 'kit', id: 'own-М' });
    });

    it('gives the start screen with a request in its address, which it reads back whole', () => {
        const request = 'Хочу выучить Go & C++: с нуля?';
        expect(startPath(request)).toMatch(/^\/\?request=[^&#]+$/);
        expect(screenOf(new URL(startPath(request), 'http://127.0.0.1').pathname)).toEqual({ kind: 'start' });
        expect(requestAsked(new URL(startPath(request), 'http://127.0.0.1').search)).toBe(request);
        // Only a kit's page of this origin brings a request.
        const origin = 'http://127.0.0.1:8158';
        expect(cameFromKit(`${origin}/kits/go`, origin)).toBe(true);
        expect(cameFromKit(`${origin}/kits/system-design?x=1`, origin)).toBe(true);
        // The page of the kits brings the beginning of a request for a new one, whatever it shows.
        expect(cameFromKit(`${origin}/kits`, origin)).toBe(true);
        expect(cameFromKit(`${origin}/kits?own`, origin)).toBe(true);
        for (const referrer of [
            '',
            'x',
            `${origin}/courses/go`,
            `${origin}/kits/go/environment`,
            'http://127.0.0.1:9999/kits/go',
            'https://example.com/kits/go',
            'https://example.com/kits',
        ]) {
            expect(cameFromKit(referrer, origin), referrer).toBe(false);
        }
        // No request, or a blank one, asks for none.
        for (const search of ['', '?request=', '?request=%20%20', '?category=x']) {
            expect(requestAsked(search), search).toBeNull();
        }
    });

    it('gives the page of the kits and of a kit, the id escaped into one segment', () => {
        expect(kitsPath).toBe('/kits');
        expect(kitPath('go')).toBe('/kits/go');
        expect(kitPath('a/b')).toBe('/kits/a%2Fb');
    });

    it('opens a course with a route at its page, one without at its chat, and one that cannot be read at its page', () => {
        expect(openingPath({ id: 'a', routed: true })).toBe('/courses/a');
        expect(openingPath({ id: 'a', routed: false })).toBe('/courses/a/chat');
        expect(openingPath({ id: 'a', routed: false, broken: true })).toBe('/courses/a');
    });

    it('takes the screen from the path, and the start screen from any other', () => {
        expect(screenOf(coursesPath)).toEqual({ kind: 'courses' });
        expect(screenOf('/courses/2026-12-08-153012-k7f2')).toEqual({ kind: 'course', id: '2026-12-08-153012-k7f2' });
        expect(screenOf('/courses/a%2Fb/chat')).toEqual({ kind: 'chat', id: 'a/b' });
        expect(screenOf('/courses/a%2Fb/lesson')).toEqual({ kind: 'lesson', id: 'a/b' });
        expect(screenOf(kitsPath)).toEqual({ kind: 'kits' });
        expect(screenOf('/kits/go')).toEqual({ kind: 'kit', id: 'go' });
        expect(screenOf('/kits/a%2Fb')).toEqual({ kind: 'kit', id: 'a/b' });
        expect(settingsPath).toBe('/settings');
        expect(screenOf(settingsPath)).toEqual({ kind: 'settings' });
        for (const path of [
            '/',
            '/courses/',
            '/courses/a/b',
            '/courses/a/chat/x',
            '/courses/a/lesson/x',
            '/courses/a/lessons',
            '/x/courses/a',
            '/x/courses',
            '/courses/%E0%A4%A',
            '/courses/%E0%A4%A/chat',
            '/courses/%E0%A4%A/lesson',
            '/kits/',
            '/kits/go/x',
            '/x/kits',
            '/kits/%E0%A4%A',
            '/settings/',
            '/settings/x',
        ]) {
            expect(screenOf(path), path).toEqual({ kind: 'start' });
        }
    });
});
