// The client of the courses in Node, with fetch and EventSource replaced: what it sends, and what it
// makes of each answer and of each event of a course's stream.
import { afterEach, describe, expect, it, vi } from 'vitest';

import {
    answerWidget,
    askLesson,
    buildEnvironment,
    ChoiceRefused,
    CourseElsewhere,
    CourseNotFound,
    checkLesson,
    confirmDraft,
    confirmFinish,
    confirmGoal,
    confirmKit,
    createCourse,
    deleteCourse,
    deleteKit,
    getConfirmation,
    getCourse,
    getDraftFiles,
    getEnvironment,
    getIDE,
    getKit,
    getKitDeletion,
    getPaths,
    getRoute,
    getSettings,
    giveFailure,
    KitNotFound,
    kitEnvironment,
    kitPicture,
    listCourses,
    listKits,
    NotShown,
    putBackKit,
    runExample,
    ServerError,
    type StreamEvent,
    saveLanguage,
    saveSettings,
    saveTheme,
    sendMessage,
    showPath,
    skipLesson,
    startIDE,
    TutorBusy,
    watchCourse,
    watchEnvironment,
} from './api';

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

describe('getRoute', () => {
    const route = {
        goal: { subject: 'Go', why: 'Писать конкурентный код', term: 'T', finish: ['Нахожу гонку'] },
        nodes: [
            { node: 'a', title: 'Горутины', said: true, known: 'said' },
            { node: 'b', title: 'Паттерны', area: true, after: ['a'], known: 'proven' },
            { node: 'd', title: 'Утечки', known: 'judged' },
            { node: 'c', title: 'sync.Cond', after: ['a'], from: 'a' },
        ],
        lesson: {
            seq: 12,
            node: 'a',
            title: 'тест падает',
            dir: 'lessons/01',
            theory: 'Т',
            task: 'З',
            path: '/home/l/courses/x/workspace/lessons/01',
            steps: ['Найдите гонку.', 'Исправьте её.'],
            done: [true, false],
            skipped: [false, false],
            step: 2,
            pages: [{ seq: 14, title: 'Две горутины' }],
        },
        begun: true,
        finish: { at: '2026-12-09T18:40:00+03:00', nodes: [{ node: 'a', title: 'Горутины', known: 'proven' }] },
        proposals: [{ tool: 30, nodes: [{ node: 'a', title: 'Горутины', said: true, known: 'said' }] }],
    };

    it('reads the route of the course by its id', async () => {
        const fetch = answer(200, route);
        await expect(getRoute('../x')).resolves.toEqual(route);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/route');
        const none = { goal: null, nodes: [], lesson: null, begun: false, finish: null, proposals: [] };
        answer(200, none);
        await expect(getRoute('x')).resolves.toEqual(none);
    });

    it('takes no answer of another shape', async () => {
        for (const body of [
            null,
            { nodes: [] },
            { goal: null },
            { goal: { subject: 'S', why: 'W', term: 'T', finish: [1] }, nodes: [] },
            { goal: null, nodes: [null] },
            { goal: null, nodes: [{ node: 'a' }] },
            { goal: null, nodes: [{ node: 'a', title: 'A', area: 'yes' }] },
            { goal: null, nodes: [{ node: 'a', title: 'A', after: 'b' }] },
            { goal: null, nodes: [{ node: 'a', title: 'A', from: 1 }] },
            { goal: null, nodes: [{ node: 'a', title: 'A', said: 1 }] },
            { goal: null, nodes: [{ node: 'a', title: 'A', known: 'executed' }] },
            { goal: null, nodes: [{ node: 'a', title: 'A', known: 1 }] },
            { goal: null, nodes: [], lesson: null },
            { goal: null, nodes: [], begun: false, finish: null, proposals: [] },
            { goal: null, nodes: [], lesson: { ...route.lesson, seq: '12' }, begun: true, finish: null, proposals: [] },
            {
                goal: null,
                nodes: [],
                lesson: { ...route.lesson, path: null },
                begun: true,
                finish: null,
                proposals: [],
            },
            { goal: null, nodes: [], lesson: { ...route.lesson, pages: {} }, begun: true, finish: null, proposals: [] },
            {
                goal: null,
                nodes: [],
                lesson: { ...route.lesson, skipped: [1] },
                begun: true,
                finish: null,
                proposals: [],
            },
            { goal: null, nodes: [], lesson: { ...route.lesson, step: 0 }, begun: true, finish: null, proposals: [] },
            { goal: null, nodes: [], lesson: { ...route.lesson, step: 1.5 }, begun: true, finish: null, proposals: [] },
            {
                goal: null,
                nodes: [],
                lesson: { ...route.lesson, pages: [{ seq: '14', title: 'T' }] },
                begun: true,
                finish: null,
                proposals: [],
            },
            {
                goal: null,
                nodes: [],
                lesson: { ...route.lesson, pages: [{ seq: 14 }] },
                begun: true,
                finish: null,
                proposals: [],
            },
            {
                goal: null,
                nodes: [],
                lesson: { ...route.lesson, pages: [null] },
                begun: true,
                finish: null,
                proposals: [],
            },
            { goal: null, nodes: [], lesson: 1, begun: true, finish: null, proposals: [] },
            { goal: null, nodes: [], lesson: null, begun: true, proposals: [] },
            { goal: null, nodes: [], lesson: null, begun: true, finish: { at: 1, nodes: [] }, proposals: [] },
            { goal: null, nodes: [], lesson: null, begun: true, finish: { at: 'a', nodes: [1] }, proposals: [] },
            { goal: null, nodes: [], lesson: null, begun: true, finish: null },
            { goal: null, nodes: [], lesson: null, begun: true, finish: null, proposals: [null] },
            { goal: null, nodes: [], lesson: null, begun: true, finish: null, proposals: [{ tool: '1', nodes: [] }] },
            { goal: null, nodes: [], lesson: null, begun: true, finish: null, proposals: [{ tool: 1 }] },
        ].map((body) =>
            body !== null && !('begun' in body) && !('lesson' in body)
                ? { ...body, lesson: null, begun: false, finish: null, proposals: [] }
                : body,
        )) {
            answer(200, body);
            await expect(getRoute('x')).rejects.toBeInstanceOf(ServerError);
        }
    });

    it('says that a course is not there, apart from other failures', async () => {
        answer(404, 'not found');
        await expect(getRoute('x')).rejects.toBeInstanceOf(CourseNotFound);
        answer(404, { error: 'there is no course x' });
        await expect(getRoute('x')).rejects.toMatchObject({ message: 'there is no course x' });
        answer(500, { error: 'read the journal: line 1' });
        await expect(getRoute('x')).rejects.toMatchObject({ status: 500, message: 'read the journal: line 1' });
        answer(502, 'bad gateway');
        await expect(getRoute('x')).rejects.toMatchObject({ message: 'the server answered 502' });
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

describe('listCourses', () => {
    const listed = [
        { ...course, changed: '2026-12-08T16:00:00+03:00', routed: true, current: 'Горутины', begun: true },
        { ...course, changed: course.created, routed: true, begun: true, finished: '2026-12-09T18:40:00+03:00' },
        {
            ...course,
            id: '2026-12-08-153012-aaaa',
            name: '2026-12-08-153012-aaaa',
            changed: course.created,
            routed: false,
            broken: true,
        },
    ];

    it('reads the courses in the order the server gives them', async () => {
        const fetch = answer(200, listed);
        await expect(listCourses()).resolves.toEqual(listed);
        expect(fetch).toHaveBeenCalledWith('/api/courses');
        answer(200, []);
        await expect(listCourses()).resolves.toEqual([]);
    });

    it('fails with what the server said, or on an answer that is not a list of courses', async () => {
        answer(500, { error: 'read the folder of courses: not a directory' });
        const failure = listCourses();
        await expect(failure).rejects.toBeInstanceOf(ServerError);
        await expect(failure).rejects.toMatchObject({
            status: 500,
            message: 'read the folder of courses: not a directory',
        });
        for (const body of [
            course,
            [course],
            [{ ...course, changed: 1, routed: true }],
            [{ ...course, changed: course.created, routed: 'yes' }],
            [{ ...course, changed: course.created, routed: false, broken: 1 }],
            [{ ...course, changed: course.created, routed: true, current: 1 }],
            [{ ...course, changed: course.created, routed: true, begun: 'yes' }],
            [{ ...course, changed: course.created, routed: true, finished: 1 }],
        ]) {
            answer(200, body);
            await expect(listCourses()).rejects.toMatchObject({ status: 200, message: 'the server answered 200' });
        }
        answer(502, 'Bad Gateway');
        await expect(listCourses()).rejects.toMatchObject({ status: 502 });
    });
});

describe('sendMessage', () => {
    const entry = {
        seq: 5,
        at: '2026-12-08T15:31:00.000+03:00',
        by: 'learner',
        type: 'message.sent',
        data: { text: 'Что такое канал?' },
    };

    it('posts the text as JSON to the course and returns the entry written', async () => {
        const fetch = answer(201, entry);
        await expect(sendMessage('../x', 'Что такое канал?')).resolves.toEqual(entry);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/messages', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"text":"Что такое канал?"}',
        });
    });

    it('says that another gradus is using the course, apart from the tutor still answering', async () => {
        answer(409, { error: 'another gradus', why: 'elsewhere' });
        const refused = sendMessage('x', 'Go');
        await expect(refused).rejects.toBeInstanceOf(CourseElsewhere);
        await expect(refused).rejects.not.toBeInstanceOf(TutorBusy);
        await expect(refused).rejects.toMatchObject({ status: 409, message: 'another gradus', why: '' });
    });

    it('says that the tutor is still answering, apart from other refusals', async () => {
        answer(409, { error: 'the tutor is still answering' });
        const busy = sendMessage('x', 'Go');
        await expect(busy).rejects.toBeInstanceOf(TutorBusy);
        await expect(busy).rejects.toMatchObject({ status: 409, message: 'the tutor is still answering' });
        answer(413, 'too long');
        const long = sendMessage('x', 'Go');
        await expect(long).rejects.toBeInstanceOf(ServerError);
        await expect(long).rejects.not.toBeInstanceOf(TutorBusy);
        await expect(long).rejects.toMatchObject({ status: 413, message: 'the server answered 413' });
        answer(404, { error: 'there is no such course' });
        await expect(sendMessage('x', 'Go')).rejects.toBeInstanceOf(CourseNotFound);
    });

    it('fails on an answer that is not an entry', async () => {
        for (const body of [{ ...entry, by: 'someone' }, { ...entry, data: [] }, { ...entry, seq: '5' }, null]) {
            answer(201, body);
            await expect(sendMessage('x', 'Go')).rejects.toMatchObject({ status: 201 });
        }
    });
});

describe('answerWidget and confirmGoal', () => {
    const entry = (type: string, data: Record<string, unknown>) => ({
        seq: 7,
        at: '2026-12-08T15:31:00.000+03:00',
        by: 'learner',
        type,
        data,
    });

    it('post the answer to a widget, and the draft confirmed, as JSON to the course and return the entry written', async () => {
        const answered = entry('widget.answered', { tool: 4, answer: { steps: [1, 0] } });
        let fetch = answer(201, answered);
        await expect(answerWidget('../x', 4, { steps: [1, 0] })).resolves.toEqual(answered);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/answers', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"tool":4,"answer":{"steps":[1,0]}}',
        });
        const confirmed = entry('goal.confirmed', { tool: 9 });
        fetch = answer(201, confirmed);
        await expect(confirmGoal('x', 9)).resolves.toEqual(confirmed);
        expect(fetch).toHaveBeenCalledWith('/api/courses/x/goal', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"tool":9}',
        });
        const finished = entry('finish.confirmed', { tool: 30 });
        fetch = answer(201, finished);
        await expect(confirmFinish('x', 30)).resolves.toEqual(finished);
        expect(fetch).toHaveBeenCalledWith('/api/courses/x/finish', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"tool":30}',
        });
    });

    it('say a refusal as a message does', async () => {
        answer(409, { error: 'a later draft of the goal has replaced this one' });
        await expect(confirmGoal('x', 9)).rejects.toBeInstanceOf(TutorBusy);
        answer(409, { error: 'this proposal of the finish is confirmed already', why: 'confirmed' });
        const refused = confirmFinish('x', 30);
        await expect(refused).rejects.toBeInstanceOf(TutorBusy);
        // The refusal keeps the word that names it; one that names none has none.
        await expect(refused).rejects.toMatchObject({ why: 'confirmed' });
        answer(409, { error: 'the tutor is still answering' });
        await expect(confirmFinish('x', 30)).rejects.toMatchObject({ why: '' });
        answer(400, { error: 'the answer does not fit its widget' });
        const bad = answerWidget('x', 4, { text: '' });
        await expect(bad).rejects.not.toBeInstanceOf(TutorBusy);
        await expect(bad).rejects.toMatchObject({ status: 400, message: 'the answer does not fit its widget' });
        answer(404, { error: 'there is no such course' });
        await expect(answerWidget('x', 4, { chosen: [0] })).rejects.toBeInstanceOf(CourseNotFound);
        answer(201, { error: 'no entry' });
        await expect(confirmGoal('x', 9)).rejects.toMatchObject({ status: 201, message: 'no entry' });
    });
});

/** An EventSource of the test's own: it keeps the listeners, and the test dispatches to them. */
class FakeSource {
    readyState = 0;
    closed = false;
    listeners = new Map<string, ((event: Event) => void)[]>();
    addEventListener(name: string, listener: (event: Event) => void) {
        this.listeners.set(name, [...(this.listeners.get(name) ?? []), listener]);
    }
    close() {
        this.closed = true;
    }
    emit(name: string, data?: unknown) {
        const event = new MessageEvent(name, { data: typeof data === 'string' ? data : JSON.stringify(data) });
        for (const listener of this.listeners.get(name) ?? []) {
            listener(event);
        }
    }
}

describe('watchCourse', () => {
    const watching = () => {
        const source = new FakeSource();
        const open = vi.fn(() => source);
        const events: StreamEvent[] = [];
        const stop = watchCourse('../x', (event) => events.push(event), open);
        return { source, open, events, stop };
    };
    const entry = { seq: 1, at: '2026-12-08T15:30:12.345+03:00', by: 'learner', type: 'course.created', data: {} };
    const quota = { status: 'allowed', windows: [{ name: 'five_hour', used: 0.5, resetsAt: '2026-12-08T20:00:00Z' }] };

    it('opens the stream of the course and gives each event of it', () => {
        const { source, open, events } = watching();
        expect(open).toHaveBeenCalledWith('/api/courses/..%2Fx/events');
        source.emit('entry', entry);
        source.emit('call', { call: 2 });
        source.emit('delta', { call: 2, text: 'При' });
        source.emit('partial', { call: 2, text: 'Привет' });
        source.emit('quota', quota);
        source.emit('quota', { status: 'allowed', windows: [{ name: 'seven_day', used: 0 }] });
        source.emit('ide', { state: 'running', image: 'gradus-course:1000-1000-0', address: '/ide/x/' });
        expect(events).toEqual([
            { kind: 'entry', entry },
            { kind: 'call', call: 2 },
            { kind: 'delta', call: 2, text: 'При' },
            { kind: 'partial', call: 2, text: 'Привет' },
            { kind: 'quota', quota },
            { kind: 'quota', quota: { status: 'allowed', windows: [{ name: 'seven_day', used: 0 }] } },
            { kind: 'ide', ide: { state: 'running', image: 'gradus-course:1000-1000-0', address: '/ide/x/' } },
        ]);
    });

    it('passes over an event whose data is not of its shape', () => {
        const { source, events } = watching();
        source.emit('entry', '{');
        source.emit('entry', '[]');
        source.emit('entry', { ...entry, by: 'model?' });
        source.emit('call', { call: '2' });
        source.emit('delta', { call: 2 });
        source.emit('partial', { text: 'x' });
        source.emit('quota', { status: 'allowed', windows: [{ name: 'five_hour' }] });
        source.emit('quota', { status: 'allowed', windows: [null] });
        source.emit('quota', { status: 'allowed', windows: [{ name: 'five_hour', used: 1, resetsAt: 5 }] });
        source.emit('quota', { status: 'allowed' });
        source.emit('ide', { state: 'building', step: { n: '4', of: 8, name: '' } });
        source.emit('ide', { address: '/ide/x/' });
        for (const listener of source.listeners.get('entry') ?? []) {
            listener(new MessageEvent('entry', { data: 5 }));
        }
        expect(events).toEqual([]);
    });

    it('says that the course is deleted, and closes the stream, which the browser would open again', () => {
        const { source, events } = watching();
        source.emit('deleted', {});
        expect(events).toEqual([{ kind: 'deleted' }]);
        expect(source.closed).toBe(true);
    });

    it('says whether a broken stream is opened again or broken for good, and stops', () => {
        const { source, events, stop } = watching();
        source.emit('error');
        source.readyState = 2;
        source.emit('error');
        expect(events).toEqual([{ kind: 'lost' }, { kind: 'closed' }]);
        expect(source.closed).toBe(false);
        stop();
        expect(source.closed).toBe(true);
    });
});

describe('deleteCourse', () => {
    it('sends DELETE for the course, and says a course that is not there or a failure', async () => {
        const fetch = vi.fn(async () => new Response(null, { status: 204 }));
        vi.stubGlobal('fetch', fetch);
        await expect(deleteCourse('../x')).resolves.toBeUndefined();
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx', { method: 'DELETE' });

        answer(404, { error: 'there is no such course' });
        await expect(deleteCourse('x')).rejects.toEqual(new CourseNotFound('there is no such course'));
        answer(500, { error: 'erase the course folder: permission denied' });
        const failed = deleteCourse('x');
        await expect(failed).rejects.toBeInstanceOf(ServerError);
        await expect(failed).rejects.toMatchObject({
            status: 500,
            message: 'erase the course folder: permission denied',
        });
        answer(409, { error: 'another gradus', why: 'elsewhere' });
        await expect(deleteCourse('x')).rejects.toBeInstanceOf(CourseElsewhere);
        answer(503, 'not JSON');
        await expect(deleteCourse('x')).rejects.toMatchObject({ status: 503, message: 'the server answered 503' });
    });
});

describe('askLesson', () => {
    it('posts {} to the course and returns the entry written, and says a refusal as a message does', async () => {
        const asked = { seq: 9, at: '2026-12-08T15:31:00.000+03:00', by: 'learner', type: 'lesson.asked', data: {} };
        const fetch = answer(201, asked);
        await expect(askLesson('../x')).resolves.toEqual(asked);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/lesson', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{}',
        });
        answer(409, { error: 'a lesson is open' });
        await expect(askLesson('x')).rejects.toBeInstanceOf(TutorBusy);
    });
});

describe('checkLesson and skipLesson', () => {
    it('post the lesson to the course and return the entry written, and say a refusal as a message does', async () => {
        for (const [act, path, type] of [
            [checkLesson, 'lesson/check', 'lesson.checked'],
            [skipLesson, 'lesson/skip', 'lesson.skipped'],
        ] as const) {
            const written = { seq: 14, at: '2026-12-08T15:31:00.000+03:00', by: 'learner', type, data: { lesson: 12 } };
            const fetch = answer(201, written);
            await expect(act('../x', 12)).resolves.toEqual(written);
            expect(fetch).toHaveBeenCalledWith(`/api/courses/..%2Fx/${path}`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: '{"lesson":12}',
            });
            // The current task of a lesson of steps is named (DECISIONS.md, entry 40).
            const task = answer(201, written);
            await act('x', 12, 2);
            expect(task).toHaveBeenCalledWith(
                `/api/courses/x/${path}`,
                expect.objectContaining({ body: '{"lesson":12,"step":2}' }),
            );
            answer(409, { error: 'the lesson named is not the open one' });
            await expect(act('x', 12)).rejects.toBeInstanceOf(TutorBusy);
            answer(400, { error: 'no lesson named' });
            await expect(act('x', 12)).rejects.toMatchObject({ status: 400, message: 'no lesson named' });
        }
    });
});

describe('startIDE, buildEnvironment and runExample', () => {
    const building = {
        state: 'building',
        image: 'gradus-course:1000-1000-0123456789ab',
        step: { n: 4, of: 8, name: 'Go 1.27.4' },
        startedAt: '2026-12-10T10:00:00Z',
        output: ['#8 [4/8] RUN curl …'],
    };

    it('post {} and give the status and the state the server left', async () => {
        for (const [act, path] of [
            [() => startIDE('../x'), '/api/courses/..%2Fx/ide'],
            [() => buildEnvironment('a/b'), '/api/environment/a%2Fb/build'],
            [() => runExample('own-a/b'), '/api/environment/own-a%2Fb/example'],
        ] as const) {
            const fetch = answer(202, building);
            await expect(act()).resolves.toEqual({ status: 202, state: building });
            expect(fetch).toHaveBeenCalledWith(path, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: '{}',
            });
            answer(200, { state: 'running', address: '/ide/x/' });
            await expect(act()).resolves.toEqual({ status: 200, state: { state: 'running', address: '/ide/x/' } });
            // The image of the course's kit not built: the kit and what its build fetches from where.
            const notBuilt = {
                state: 'not-built',
                kit: 'go',
                hosts: [{ what: 'Go', hosts: ['go.dev', 'dl.google.com'] }],
                widen: ['namespaces', 'tun', 'aslr', 'perf'],
            };
            answer(409, notBuilt);
            await expect(act()).resolves.toEqual({ status: 409, state: notBuilt });
            // Another in Docker's place: which.
            for (const cause of ['podman', 'rootless']) {
                answer(409, { state: 'unsupported', cause });
                await expect(act()).resolves.toEqual({ status: 409, state: { state: 'unsupported', cause } });
            }
            // No image to start a container from, or Docker missing: the state of the image.
            answer(409, { state: 'no-docker', error: 'Cannot connect to the Docker daemon' });
            await expect(act()).resolves.toEqual({
                status: 409,
                state: { state: 'no-docker', error: 'Cannot connect to the Docker daemon' },
            });
        }
    });

    it('take no answer of another shape, and say what the server said', async () => {
        for (const body of [
            null,
            { state: 1 },
            { state: 'built', image: 1 },
            { state: 'building', step: { n: 4, of: 8 } },
            { state: 'building', step: null },
            { state: 'building', startedAt: 5 },
            { state: 'building', output: [1] },
            { state: 'not-built', kit: 1 },
            { state: 'not-built', hosts: [{ what: 'Go' }] },
            { state: 'not-built', hosts: [{ what: 1, hosts: [] }] },
            { state: 'not-built', hosts: {} },
            { state: 'not-built', widen: 'tun' },
            { state: 'not-built', widen: ['NET_ADMIN'] },
            { state: 'not-built', widen: ['ASLR'] },
            { state: 'not-built', widen: ['PERFMON'] },
            { state: 'crashed', exitCode: '137' },
            { state: 'crashed', error: [] },
            { state: 'crashed', cause: 'network' },
            { state: 'unsupported', cause: 'containerd' },
            { state: 'no-limits', lacks: 'memory' },
            { state: 'no-limits', lacks: ['cpu'] },
            { state: 'running', address: 1 },
            { state: 'built', example: null },
            { state: 'built', example: { state: 'built' } },
            { state: 'built', example: { state: 'failed', code: '1' } },
            { state: 'built', example: { state: 'failed', output: [1] } },
            { state: 'built', example: { state: 'no-start', error: 1 } },
            { state: 'built', example: { state: 'running', startedAt: 1 } },
            { state: 'failed', previous: null },
            { state: 'failed', previous: { hash: 1, standing: 'ready' } },
            { state: 'failed', previous: { hash: '9f86', standing: 'gone' } },
        ]) {
            answer(202, body);
            await expect(startIDE('x')).rejects.toMatchObject({ status: 202 });
        }
        for (const example of [
            { state: 'running', startedAt: '2026-12-22T12:00:00Z' },
            { state: 'failed', code: 1, at: '2026-12-22T12:00:00Z', output: ['x'] },
            { state: 'passed' },
            { state: 'timeout', output: [] },
            { state: 'no-start', error: 'x', output: [] },
            { state: 'unknown', error: 'x' },
        ]) {
            answer(202, { state: 'built', example });
            await expect(runExample('own-x')).resolves.toMatchObject({ state: { example } });
        }
        const previous = { hash: '9f86', standing: 'ready' };
        answer(409, { state: 'failed', exitCode: 1, previous });
        await expect(buildEnvironment('own-x')).resolves.toMatchObject({ state: { previous } });
        answer(404, { error: 'a kit of the binary' });
        await expect(runExample('go')).rejects.toBeInstanceOf(KitNotFound);
        answer(503, { error: 'gradus is stopping' });
        await expect(startIDE('x')).rejects.toMatchObject({ status: 503, message: 'gradus is stopping' });
        answer(500, 'oops');
        await expect(buildEnvironment('go')).rejects.toMatchObject({ status: 500, message: 'the server answered 500' });
        answer(404, { error: 'there is no course x' });
        await expect(startIDE('x')).rejects.toBeInstanceOf(CourseNotFound);
        // Of a kit of the learner's own, why its environment is refused.
        answer(409, { error: 'not confirmed', why: 'unconfirmed' });
        await expect(buildEnvironment('own-x')).rejects.toMatchObject({ status: 409, why: 'unconfirmed' });
        answer(404, { error: 'there is no kit own-x' });
        await expect(buildEnvironment('own-x')).rejects.toBeInstanceOf(KitNotFound);
    });
});

describe('getIDE', () => {
    it('reads the state of the course’s IDE, with why its kit may not be used', async () => {
        for (const why of ['unconfirmed', 'unreadable', 'gone']) {
            const fetch = answer(200, { state: 'no-kit', kit: 'own-haskell', why });
            await expect(getIDE('../x')).resolves.toEqual({ state: 'no-kit', kit: 'own-haskell', why });
            expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/ide');
        }
    });

    it('fails with what the server said, on a course that is not there and on an answer that is no state', async () => {
        answer(404, { error: 'there is no course x' });
        await expect(getIDE('x')).rejects.toBeInstanceOf(CourseNotFound);
        answer(500, 'oops');
        await expect(getIDE('x')).rejects.toMatchObject({ status: 500, message: 'the server answered 500' });
        answer(200, { state: 'no-kit', why: 'ready' });
        await expect(getIDE('x')).rejects.toBeInstanceOf(ServerError);
    });
});

describe('listKits', () => {
    const tiles = [
        {
            id: 'go',
            name: 'Go',
            purpose: 'Курсы по Go',
            categories: [{ id: 'languages', name: 'Языки программирования' }],
        },
    ];

    it('reads the kits in the order the server gives them, and what could not be read', async () => {
        const fetch = answer(200, { kits: tiles });
        await expect(listKits()).resolves.toEqual({ kits: tiles });
        expect(fetch).toHaveBeenCalledWith('/api/kits');
        const own = ['ready', 'unconfirmed', 'unreadable'].map((standing) => ({
            ...tiles[0],
            id: `own-${standing}`,
            categories: [],
            standing,
        }));
        const ended = ['passed', 'failed', 'timeout', 'no-start'].map((example) => ({ ...own[0], example }));
        const list = { kits: [...own, { ...own[0], hash: 'ab' }, ...ended], fault: 'a link', marksFault: 'not JSON' };
        answer(200, list);
        await expect(listKits()).resolves.toEqual(list);
    });

    it('fails with what the server said, or on an answer that is not a list of kits', async () => {
        answer(500, { error: 'down' });
        await expect(listKits()).rejects.toMatchObject({ status: 500, message: 'down' });
        for (const body of [
            tiles,
            null,
            {},
            { kits: tiles[0] },
            { kits: tiles, fault: 1 },
            { kits: tiles, marksFault: null },
            ...[
                { id: 'go', name: 'Go' },
                { id: 1, name: 'Go', purpose: '' },
                { id: 'go', name: 'Go', purpose: '' },
                { id: 'go', name: 'Go', purpose: '', categories: 'languages' },
                { id: 'go', name: 'Go', purpose: '', categories: [{ id: 'languages' }] },
                { id: 'go', name: 'Go', purpose: '', categories: [null] },
                { ...tiles[0], standing: 'gone' },
                { ...tiles[0], standing: 'ready', hash: 1 },
                { ...tiles[0], standing: 'ready', example: 'running' },
                null,
            ].map((tile) => ({ kits: [tile] })),
        ]) {
            answer(200, body);
            await expect(listKits()).rejects.toMatchObject({ status: 200, message: 'the server answered 200' });
        }
        answer(502, 'Bad Gateway');
        await expect(listKits()).rejects.toBeInstanceOf(ServerError);
    });
});

describe('getKit', () => {
    const kit = {
        id: 'go',
        name: 'Go',
        purpose: 'Курсы по Go',
        categories: [{ id: 'languages', name: 'Языки программирования' }],
        description: 'Набор для курсов по Go.',
        environment: { form: 'html' },
        examples: [
            {
                title: 'Конкурентность в Go',
                level: 'До продвинутого',
                request: 'Составь мне курс по конкурентности в Go.',
                topics: ['горутины', 'каналы'],
            },
        ],
        commands: [
            { run: ['go', 'test'], flags: ['-race'], paths: true },
            { run: ['go', 'vet'], flags: [], paths: true },
        ],
        limitSeconds: 120,
        widen: [],
    };

    it('gives the address of the picture of a kit, its id escaped into one segment', () => {
        expect(kitPicture('go')).toBe('/api/kits/go/picture');
        expect(kitPicture('../x')).toBe('/api/kits/..%2Fx/picture');
        expect(kitPicture('own-haskell', '9f86')).toBe('/api/kits/own-haskell/picture?files=9f86');
    });

    it("gives the address of the description of a kit's environment, its id escaped into one segment", () => {
        expect(kitEnvironment('go')).toBe('/kits/go/environment');
        expect(kitEnvironment('../x')).toBe('/kits/..%2Fx/environment');
    });

    it('reads a kit with its environment in Markdown, or with none', async () => {
        for (const environment of [{ form: 'markdown', text: 'Счёты.' }, null]) {
            answer(200, { ...kit, environment });
            await expect(getKit('go')).resolves.toEqual({ ...kit, environment });
        }
    });

    it('reads a kit that widens the boundary of its container, by the names gradus knows', async () => {
        answer(200, { ...kit, widen: ['namespaces', 'tun', 'aslr', 'perf'] });
        await expect(getKit('go')).resolves.toEqual({ ...kit, widen: ['namespaces', 'tun', 'aslr', 'perf'] });
    });

    it('reads a command that says it only reads', async () => {
        const commands = [{ run: ['excalidraw-outline'], flags: [], paths: true, reads: true }];
        answer(200, { ...kit, commands });
        await expect(getKit('go')).resolves.toEqual({ ...kit, commands });
    });

    it('reads the kit by its id', async () => {
        const fetch = answer(200, kit);
        await expect(getKit('go')).resolves.toEqual(kit);
        expect(fetch).toHaveBeenCalledWith('/api/kits/go');
    });

    it('says that a kit is not there, its id escaped into one segment, apart from other failures', async () => {
        const fetch = answer(404, { error: 'there is no kit ../x' });
        const missing = getKit('../x');
        await expect(missing).rejects.toBeInstanceOf(KitNotFound);
        await expect(missing).rejects.toMatchObject({ message: 'there is no kit ../x' });
        expect(fetch).toHaveBeenCalledWith('/api/kits/..%2Fx');
        answer(404, 'not found');
        await expect(getKit('x')).rejects.toMatchObject({ message: 'there is no such kit' });
        answer(500, { error: 'down' });
        const failure = getKit('go');
        await expect(failure).rejects.toBeInstanceOf(ServerError);
        await expect(failure).rejects.toMatchObject({ status: 500, message: 'down' });
    });

    it('takes no answer of another shape', async () => {
        for (const body of [
            [kit],
            { ...kit, name: 1 },
            { ...kit, description: null },
            { ...kit, environment: undefined },
            { ...kit, environment: 'html' },
            { ...kit, environment: { form: 'pdf' } },
            { ...kit, environment: { form: 'markdown' } },
            { ...kit, environment: { form: 'markdown', text: 1 } },
            { ...kit, examples: undefined },
            { ...kit, examples: [null] },
            { ...kit, examples: [{ title: 'T', level: 'L', request: 1, topics: [] }] },
            { ...kit, examples: [{ title: 'T', level: 'L', request: 'R', topics: 't' }] },
            { ...kit, examples: [{ title: 'T', level: 'L', request: 'R', topics: [1] }] },
            { ...kit, examples: [{ title: 'T', request: 'R', topics: [] }] },
            { ...kit, commands: {} },
            { ...kit, commands: [null] },
            { ...kit, commands: [{ run: 'go test', flags: [], paths: true }] },
            { ...kit, commands: [{ run: ['go'], flags: [1], paths: true }] },
            { ...kit, commands: [{ run: ['go'], flags: [], paths: 'yes' }] },
            { ...kit, commands: [{ run: ['go'], flags: [], paths: true, reads: 'yes' }] },
            { ...kit, limitSeconds: '120' },
            { ...kit, widen: undefined },
            { ...kit, widen: 'namespaces' },
            { ...kit, widen: ['network'] },
        ]) {
            answer(200, body);
            await expect(getKit('go')).rejects.toMatchObject({ status: 200, message: 'the server answered 200' });
        }
    });
});

describe('getConfirmation and confirmKit', () => {
    const words = { en: 'a', ru: 'а' };
    const card = {
        id: 'own-haskell',
        hash: 'aa',
        name: 'Haskell',
        purpose: words,
        picture: '<svg/>',
        commands: [{ run: ['cabal', 'test'], flags: ['--offline'], paths: false }],
        limitSeconds: 120,
        hosts: [{ what: words, hosts: ['hackage.haskell.org'] }],
        build: { contents: words, time: words, download: words, disk: words },
        widen: ['aslr'],
        files: [{ path: 'image/Dockerfile', size: 5, hash: 'bb', text: true, unseen: false }],
        replaces: { hash: 'cc', confirmed: true, added: [], changed: ['image/Dockerfile'], removed: [] },
    };
    const waiting = {
        id: 'own-haskell',
        standing: 'unconfirmed',
        hash: 'aa',
        card,
        texts: { 'image/Dockerfile': 'FROM ' },
    };

    it('reads what a kit of the learner is, the id escaped into one segment', async () => {
        const fetch = answer(200, waiting);
        await expect(getConfirmation('own-Мой набор')).resolves.toEqual(waiting);
        expect(fetch).toHaveBeenCalledWith(`/api/kits/${encodeURIComponent('own-Мой набор')}/confirmation`);
        for (const shown of [
            // The kit does not say its hosts, or says there are none; it was never confirmed before.
            { ...waiting, card: { ...card, hosts: null, replaces: null } },
            { ...waiting, card: { ...card, hosts: [] }, marksFault: 'it is not a file' },
            { ...waiting, standing: 'ready' },
            { id: 'own-ocaml', standing: 'unreadable', error: 'kit.yaml: no' },
        ]) {
            answer(200, shown);
            await expect(getConfirmation('own-haskell')).resolves.toEqual(shown);
        }
    });

    it('does not take an answer that is not one', async () => {
        for (const body of [
            '<!doctype html>',
            null,
            { ...waiting, id: 1 },
            { ...waiting, standing: 'gone' },
            { ...waiting, card: undefined },
            { ...waiting, error: 1 },
            { ...waiting, marksFault: 1 },
            { ...waiting, texts: null },
            { ...waiting, texts: { a: 1 } },
            { id: 'own-ocaml', standing: 'unreadable', card },
            ...[
                { hash: 1 },
                { purpose: 'a' },
                { purpose: { en: 'a' } },
                { commands: [{ run: 'cabal' }] },
                { limitSeconds: '2m' },
                { hosts: undefined },
                { hosts: ['a'] },
                { hosts: [null] },
                { build: null },
                { build: { ...card.build, time: 'a' } },
                { widen: ['network'] },
                { files: [null] },
                { files: [{ ...card.files[0], size: '5' }] },
                { replaces: 'aa' },
                { replaces: { hash: 'cc' } },
                { replaces: { ...card.replaces, confirmed: undefined } },
            ].map((over) => ({ ...waiting, card: { ...card, ...over } })),
        ]) {
            answer(200, body);
            await expect(getConfirmation('own-haskell')).rejects.toMatchObject({ status: 200 });
        }
        answer(404, { error: 'there is no kit of your own' });
        await expect(getConfirmation('own-none')).rejects.toEqual(new KitNotFound('there is no kit of your own'));
        answer(500, { error: 'the disk' });
        await expect(getConfirmation('own-haskell')).rejects.toEqual(new ServerError(500, 'the disk'));
    });

    it('confirms the very files, by their hash, and gives the state of the image', async () => {
        const fetch = answer(202, { state: 'building' });
        await expect(confirmKit('own-../x', 'aa')).resolves.toEqual({ state: 'building' });
        expect(fetch).toHaveBeenCalledWith('/api/kits/own-..%2Fx/confirm', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"hash":"aa"}',
        });
        answer(200, { state: 'no-docker' });
        await expect(confirmKit('own-haskell', 'aa')).resolves.toEqual({ state: 'no-docker' });
    });

    it('says why a confirmation was refused', async () => {
        answer(409, { error: 'the files are others', why: 'changed' });
        await expect(confirmKit('own-haskell', 'aa')).rejects.toMatchObject({ status: 409, why: 'changed' });
        answer(404, { error: 'there is no such kit' });
        await expect(confirmKit('own-haskell', 'aa')).rejects.toEqual(new KitNotFound('there is no such kit'));
        answer(500, 'oops');
        await expect(confirmKit('own-haskell', 'aa')).rejects.toMatchObject({
            status: 500,
            why: '',
            message: 'the server answered 500',
        });
    });
});

describe('getKitDeletion and deleteKit', () => {
    const id = 'own-a\\b/../c d';
    const path = '/api/kits/own-a%5Cb%2F..%2Fc%20d';
    const goes = { courses: [{ id: 'c', name: 'Go' }], docker: true, building: false, kept: false };

    it('read what goes with the kit, its id encoded in the address', async () => {
        const fetch = answer(200, goes);
        await expect(getKitDeletion(id)).resolves.toEqual(goes);
        expect(fetch).toHaveBeenCalledExactlyOnceWith(`${path}/deletion`);
    });

    it.each([
        null,
        {},
        { ...goes, courses: null },
        { ...goes, courses: [{ id: 'c' }] },
        { ...goes, courses: [null] },
        { ...goes, kept: 'no' },
        'not JSON',
    ])('refuse an answer that is not that, %j', async (body) => {
        answer(200, body);
        await expect(getKitDeletion('own-x')).rejects.toMatchObject({ status: 200 });
    });

    it('delete the kit, with nothing left, or say what is', async () => {
        const fetch = vi.fn(async () => new Response(null, { status: 204 }));
        vi.stubGlobal('fetch', fetch);
        await expect(deleteKit(id)).resolves.toBeNull();
        expect(fetch).toHaveBeenCalledExactlyOnceWith(path, { method: 'DELETE' });
        const left = { images: ['a', 'b'], volume: 'v', error: 'no answer', silent: true };
        answer(200, { left });
        await expect(deleteKit('own-x')).resolves.toEqual(left);
        answer(200, { left: { images: [], silent: false } });
        await expect(deleteKit('own-x')).resolves.toEqual({ images: [], silent: false });
    });

    it.each([null, {}, { left: null }, { left: { images: [1], silent: true } }, { left: { images: [], volume: 1 } }])(
        'take no other answer for a deletion, %j',
        async (body) => {
            answer(200, body);
            await expect(deleteKit('own-x')).rejects.toMatchObject({ status: 200 });
        },
    );

    it('fail with what the server said, and with KitNotFound of a kit that is not there', async () => {
        for (const ask of [getKitDeletion, deleteKit]) {
            answer(404, { error: 'there is no such kit' });
            await expect(ask('own-x')).rejects.toBeInstanceOf(KitNotFound);
            answer(500, { error: 'permission denied' });
            await expect(ask('own-x')).rejects.toMatchObject({ status: 500, message: 'permission denied' });
        }
    });
});

describe('putBackKit and giveFailure', () => {
    it('put the earlier version of a kit back in the place of the one that did not build', async () => {
        const fetch = answer(200, { state: 'built', version: 'bb' });
        await expect(putBackKit('own-../x', 'bb', 'aa')).resolves.toEqual({ state: 'built', version: 'bb' });
        expect(fetch).toHaveBeenCalledWith('/api/kits/own-..%2Fx/previous', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"hash":"bb","replaces":"aa"}',
        });
        // The version is back, and gradus may not use it: the page asks what the kit is.
        answer(200, { why: 'unconfirmed' });
        await expect(putBackKit('own-x', 'bb', 'aa')).rejects.toMatchObject({ why: 'unconfirmed' });
        answer(409, { error: 'no version is kept', why: 'none' });
        await expect(putBackKit('own-x', 'bb', 'aa')).rejects.toMatchObject({ status: 409, why: 'none' });
        answer(404, { error: 'there is no such kit' });
        await expect(putBackKit('own-x', 'bb', 'aa')).rejects.toBeInstanceOf(KitNotFound);
        answer(500, 'oops');
        await expect(putBackKit('own-x', 'bb', 'aa')).rejects.toMatchObject({ status: 500, why: '' });
    });

    it('give a failure to the tutor of a course, and say why it is not given', async () => {
        const entry = { seq: 9, at: 'now', by: 'learner', type: 'kit.failed', data: {} };
        const fetch = answer(201, entry);
        const failure = { kit: 'own-x', hash: 'aa', stage: 'build', at: 'then' } as const;
        await expect(giveFailure('x', failure)).resolves.toEqual(entry);
        expect(fetch).toHaveBeenCalledWith('/api/courses/x/kit/failure', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"kit":"own-x","hash":"aa","stage":"build"}',
        });
        answer(409, { error: 'the tutor has it', why: 'given' });
        await expect(giveFailure('x', failure)).rejects.toMatchObject({ why: 'given' });
        answer(409, { error: 'the tutor is still answering' });
        const busy = giveFailure('x', failure);
        await expect(busy).rejects.toBeInstanceOf(TutorBusy);
        await expect(busy).rejects.toMatchObject({ why: '' });
    });
});

describe('getDraftFiles and confirmDraft', () => {
    it('read the files of a card, and nothing else as them', async () => {
        const files = { hash: 'aa', texts: { 'image/Dockerfile': 'FROM ' } };
        const fetch = answer(200, files);
        await expect(getDraftFiles('../x', 7)).resolves.toEqual(files);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/kit/7');
        answer(200, { ...files, marksFault: 'it is not a file' });
        await expect(getDraftFiles('x', 7)).resolves.toEqual({ ...files, marksFault: 'it is not a file' });
        for (const body of [null, 'oops', { hash: 'aa' }, { ...files, texts: { a: 1 } }, { ...files, marksFault: 1 }]) {
            answer(200, body);
            await expect(getDraftFiles('x', 7)).rejects.toMatchObject({ status: 200, why: '' });
        }
    });

    it('confirm a card by its call and the hash of its files, and return the entry', async () => {
        const confirmed = {
            seq: 9,
            at: '2026-12-22T15:31:00.000+03:00',
            by: 'learner',
            type: 'kit.confirmed',
            data: {},
        };
        const fetch = answer(201, confirmed);
        await expect(confirmDraft('x', 7, 'aa')).resolves.toEqual(confirmed);
        expect(fetch).toHaveBeenCalledWith('/api/courses/x/kit', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"tool":7,"hash":"aa"}',
        });
    });

    it('say why they are refused, and with no word that the tutor is still answering', async () => {
        for (const ask of [() => getDraftFiles('x', 7), () => confirmDraft('x', 7, 'aa')]) {
            answer(409, { error: 'the files are others', why: 'changed' });
            await expect(ask()).rejects.toMatchObject({ status: 409, why: 'changed' });
            answer(404, { error: 'there is no such course' });
            await expect(ask()).rejects.toBeInstanceOf(CourseNotFound);
        }
        answer(409, { error: 'the tutor is still answering' });
        const busy = confirmDraft('x', 7, 'aa');
        await expect(busy).rejects.toBeInstanceOf(TutorBusy);
        await expect(busy).rejects.toMatchObject({ why: '' });
    });
});

describe('watchEnvironment', () => {
    it('gives each state of the image, and null once the stream is broken for good', () => {
        const source = new FakeSource();
        const states: unknown[] = [];
        let address = '';
        const stop = watchEnvironment(
            'own-../x',
            (state) => states.push(state),
            (url) => {
                address = url;
                return source;
            },
        );
        expect(address).toBe('/api/environment/own-..%2Fx/events');
        source.emit('state', { state: 'building' });
        source.emit('state', { state: 1 });
        source.emit('state', 'no');
        // Broken, the browser comes again by itself; closed, it does not.
        source.emit('error');
        expect(states).toEqual([{ state: 'building' }]);
        source.readyState = 2;
        source.emit('error');
        expect(states).toEqual([{ state: 'building' }, null]);
        stop();
        expect(source.closed).toBe(true);
    });
});

describe('getEnvironment', () => {
    it("reads the state of the kit's image", async () => {
        const fetch = answer(200, { state: 'built', image: 'gradus-course:1000-1000-0' });
        await expect(getEnvironment('go')).resolves.toEqual({ state: 'built', image: 'gradus-course:1000-1000-0' });
        expect(fetch).toHaveBeenCalledWith('/api/environment/go');
    });

    it('fails with what the server said, or on an answer that is not a state', async () => {
        answer(500, { error: 'down' });
        await expect(getEnvironment('go')).rejects.toMatchObject({ status: 500, message: 'down' });
        answer(200, { image: 'x' });
        await expect(getEnvironment('go')).rejects.toMatchObject({ status: 200, message: 'the server answered 200' });
        answer(409, { error: 'not confirmed', why: 'unconfirmed' });
        await expect(getEnvironment('own-x')).rejects.toMatchObject({ status: 409, why: 'unconfirmed' });
        answer(404, { error: 'there is no kit own-x' });
        await expect(getEnvironment('own-x')).rejects.toBeInstanceOf(KitNotFound);
    });
});

describe('getPaths and showPath', () => {
    it('read the paths the environment shows, and ask to show one as JSON', async () => {
        const fetch = answer(200, { paths: ['01-pprof-cpu/NOTES.md', '01-pprof-cpu/wordfreq.go'] });
        await expect(getPaths('../x')).resolves.toEqual(['01-pprof-cpu/NOTES.md', '01-pprof-cpu/wordfreq.go']);
        expect(fetch).toHaveBeenCalledWith('/api/courses/..%2Fx/paths');

        const shown = answer(200, { area: 'ide' });
        await expect(showPath('../x', '01-pprof-cpu/NOTES.md')).resolves.toBe('ide');
        expect(shown).toHaveBeenCalledWith('/api/courses/..%2Fx/show', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: '{"path":"01-pprof-cpu/NOTES.md"}',
        });
    });

    it('say that the environment does not run, with its state, apart from other failures', async () => {
        answer(409, { state: 'starting', address: '/ide/x/' });
        const refused = showPath('x', 'a.go');
        await expect(refused).rejects.toBeInstanceOf(NotShown);
        await expect(refused).rejects.toMatchObject({ state: { state: 'starting', address: '/ide/x/' } });
        answer(504, { error: 'no window of the course’s IDE took the file' });
        await expect(showPath('x', 'a.go')).rejects.toMatchObject({ status: 504 });
        answer(409, { error: 'not a state' });
        await expect(showPath('x', 'a.go')).rejects.toBeInstanceOf(ServerError);
        answer(200, { area: 1 });
        await expect(showPath('x', 'a.go')).rejects.toBeInstanceOf(ServerError);
    });

    it('take no list of another shape, and say that a course is not there', async () => {
        for (const body of [null, {}, { paths: [1] }, { paths: 'a' }]) {
            answer(200, body);
            await expect(getPaths('x')).rejects.toBeInstanceOf(ServerError);
        }
        answer(404, { error: 'there is no course x' });
        await expect(getPaths('x')).rejects.toBeInstanceOf(CourseNotFound);
        answer(500, 'oops');
        await expect(getPaths('x')).rejects.toMatchObject({ status: 500, message: 'the server answered 500' });
    });
});

describe('getSettings, saveSettings, saveLanguage and saveTheme', () => {
    const settings = {
        provider: 'codex',
        model: 'gpt-6.2-sol',
        baseURL: '',
        key: false,
        language: 'en',
        theme: 'dark',
    };

    it('reads the settings', async () => {
        const fetch = answer(200, settings);
        await expect(getSettings()).resolves.toEqual(settings);
        expect(fetch).toHaveBeenCalledWith('/api/settings');
    });

    it('puts the choice as JSON and returns the settings given back', async () => {
        const fetch = answer(200, settings);
        await expect(saveSettings({ provider: 'codex', model: 'gpt-6.2-sol', baseURL: '' })).resolves.toEqual(settings);
        expect(fetch).toHaveBeenCalledWith('/api/settings', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: '{"provider":"codex","model":"gpt-6.2-sol","baseURL":""}',
        });
    });

    it('puts the language as JSON and returns the settings given back', async () => {
        const fetch = answer(200, { ...settings, language: 'ru' });
        await expect(saveLanguage('ru')).resolves.toEqual({ ...settings, language: 'ru' });
        expect(fetch).toHaveBeenCalledWith('/api/settings/language', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: '{"language":"ru"}',
        });
        answer(400, { error: 'the interface is in en or ru, not "de"' });
        await expect(saveLanguage('ru')).rejects.toMatchObject({ status: 400 });
    });

    it('puts the theme as JSON and returns the settings given back', async () => {
        const fetch = answer(200, { ...settings, theme: 'light' });
        await expect(saveTheme('light')).resolves.toEqual({ ...settings, theme: 'light' });
        expect(fetch).toHaveBeenCalledWith('/api/settings/theme', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: '{"theme":"light"}',
        });
        answer(400, { error: 'the interface is dark or light, not "sepia"' });
        await expect(saveTheme('light')).rejects.toMatchObject({ status: 400 });
    });

    it('fails on a choice refused with the field to blame', async () => {
        answer(400, { error: '-provider codex needs -model NAME', field: 'model' });
        const failure = saveSettings({ provider: 'codex', model: '', baseURL: '' });
        await expect(failure).rejects.toBeInstanceOf(ChoiceRefused);
        await expect(failure).rejects.toMatchObject({ field: 'model', message: '-provider codex needs -model NAME' });
    });

    it('fails with what the server said on a fault, and on an answer that is not the settings', async () => {
        answer(500, { error: 'permission denied' });
        await expect(getSettings()).rejects.toMatchObject({ status: 500, message: 'permission denied' });
        answer(400, { error: 'the body is not …' });
        await expect(getSettings()).rejects.toBeInstanceOf(ServerError);
        answer(200, { ...settings, provider: 'gemini' });
        await expect(getSettings()).rejects.toMatchObject({ status: 200 });
        answer(200, { ...settings, language: 'de' });
        await expect(getSettings()).rejects.toMatchObject({ status: 200, message: 'the server answered 200' });
        answer(200, { ...settings, theme: 'sepia' });
        await expect(getSettings()).rejects.toMatchObject({ status: 200 });
        answer(200, null);
        await expect(getSettings()).rejects.toMatchObject({ status: 200 });
    });
});
