// The paths of the interface's pages, which gradus's server gives (DECISIONS.md, entry 32): the
// start screen at /, «Мои курсы», the list of the courses, at /courses, a course at /courses/{id} —
// its page, once its route has a node, else the server sends the browser on to its chat — and the
// course's chat at /courses/{id}/chat.

/** «Мои курсы», the list of the courses. */
export const coursesPath = '/courses';

/** The page of the course with the id. */
export const coursePath = (id: string) => `${coursesPath}/${encodeURIComponent(id)}`;

/** The chat of the course with the id. */
export const chatPath = (id: string) => `${coursePath(id)}/chat`;

/**
 * Where a course opens: its page, once its route has a node, else its chat (DECISIONS.md, entries
 * 28 and 32). A course that cannot be read is sent to its page, which the server sends on to its
 * chat, and the chat says what is wrong.
 */
export const openingPath = ({ id, routed, broken }: { id: string; routed: boolean; broken?: boolean }) =>
    routed || broken ? coursePath(id) : chatPath(id);

/** The screen a path shows. */
export type Screen =
    | { kind: 'start' }
    | { kind: 'courses' }
    | { kind: 'course'; id: string }
    | { kind: 'chat'; id: string };

const pathOfCourse = /^\/courses\/([^/]+)(\/chat)?$/;

/** The screen of the path: «Мои курсы», a course's page or its chat, or the start screen at any other path. */
export function screenOf(path: string): Screen {
    if (path === coursesPath) {
        return { kind: 'courses' };
    }
    const match = pathOfCourse.exec(path);
    if (match === null) {
        return { kind: 'start' };
    }
    const [, segment = '', chat] = match;
    try {
        const id = decodeURIComponent(segment);
        return chat === undefined ? { kind: 'course', id } : { kind: 'chat', id };
    } catch {
        return { kind: 'start' };
    }
}

/** Goes to the page at the path: by default the browser loads it, as a link would. */
export type Open = (path: string) => void;

export const openPage: Open = (path) => window.location.assign(path);
