// The paths of the interface's pages, which gradus's server gives (DECISIONS.md, entry 32): the
// start screen at /, a course at /courses/{id} — its page, once its route has a node, else the
// server sends the browser on to its chat — and the course's chat at /courses/{id}/chat.

/** The page of the course with the id. */
export const coursePath = (id: string) => `/courses/${encodeURIComponent(id)}`;

/** The chat of the course with the id. */
export const chatPath = (id: string) => `${coursePath(id)}/chat`;

/** The screen a path shows. */
export type Screen = { kind: 'start' } | { kind: 'course'; id: string } | { kind: 'chat'; id: string };

const pathOfCourse = /^\/courses\/([^/]+)(\/chat)?$/;

/** The screen of the path: a course's page or its chat, or the start screen at any other path. */
export function screenOf(path: string): Screen {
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
