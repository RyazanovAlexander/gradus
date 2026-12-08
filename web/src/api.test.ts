// The client of the courses in Node, with fetch replaced: what it sends, and what it makes of each
// answer.
import { afterEach, describe, expect, it, vi } from 'vitest';

import { CourseNotFound, createCourse, getCourse, ServerError } from './api';

const course = { id: '2026-12-08-153012-k7f2', name: 'Go', created: '2026-12-08T15:30:12.345+03:00' };

function answer(status: number, body: unknown) {
    const fetch = vi.fn(async () => new Response(typeof body === 'string' ? body : JSON.stringify(body), { status }));
    vi.stubGlobal('fetch', fetch);
    return fetch;
}

afterEach(() => {
    vi.unstubAllGlobals();
});

describe('createCourse', () => {
    it('posts the request as JSON and returns the course created', async () => {
        const fetch = answer(201, course);
        await expect(createCourse('Go')).resolves.toEqual(course);
        expect(fetch).toHaveBeenCalledWith('/api/courses', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"request":"Go"}',
        });
    });

    it('fails with what the server said', async () => {
        answer(400, { error: 'a course is created with a request, and it is empty' });
        const failure = createCourse(' ');
        await expect(failure).rejects.toBeInstanceOf(ServerError);
        await expect(failure).rejects.toMatchObject({
            status: 400,
            message: 'a course is created with a request, and it is empty',
        });
    });

    it('fails on an answer that is not a course', async () => {
        answer(201, { id: 1 });
        await expect(createCourse('Go')).rejects.toMatchObject({ status: 201, message: 'the server answered 201' });
        answer(502, 'Bad Gateway');
        await expect(createCourse('Go')).rejects.toMatchObject({ status: 502 });
        answer(500, null);
        await expect(createCourse('Go')).rejects.toMatchObject({ status: 500 });
    });
});

describe('getCourse', () => {
    it('reads the course by its id', async () => {
        const fetch = answer(200, course);
        await expect(getCourse(course.id)).resolves.toEqual(course);
        expect(fetch).toHaveBeenCalledWith(`/api/courses/${course.id}`);
    });

    it('escapes the id into one segment of the path', async () => {
        const fetch = answer(404, { error: 'there is no such course' });
        await expect(getCourse('../x')).rejects.toBeInstanceOf(CourseNotFound);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx');
    });

    it('says that a course is not there, apart from other failures', async () => {
        answer(404, 'not found');
        await expect(getCourse('x')).rejects.toMatchObject({ message: 'there is no such course' });
        answer(500, { error: 'read the journal: line 1' });
        const failure = getCourse('x');
        await expect(failure).rejects.toBeInstanceOf(ServerError);
        await expect(failure).rejects.toMatchObject({ message: 'read the journal: line 1' });
    });
});
