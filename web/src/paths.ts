// The paths of the interface's pages, which gradus's server gives (DECISIONS.md, entries 32 and
// 36): the start screen at /, the list of the courses at /courses, a course at /courses/{id} — its
// page, once its route has a node, else the server sends the browser on to its chat —, its lesson
// at /courses/{id}/lesson, which the server sends on so too, the course's chat at
// /courses/{id}/chat, the kits at /kits, a kit at /kits/{id} and the settings of
// gradus at /settings.

/** The list of the courses. */
export const coursesPath = '/courses';

/** The page of the course with the id. */
export const coursePath = (id: string) => `${coursesPath}/${encodeURIComponent(id)}`;

/** The chat of the course with the id. */
export const chatPath = (id: string) => `${coursePath(id)}/chat`;

/** The lesson of the course with the id: the screen of its open lesson. */
export const lessonPath = (id: string) => `${coursePath(id)}/lesson`;

/** The lesson of the course with the id, on the page of its lesson the call of show_page numbered seq made. */
export const lessonPagePath = (id: string, seq: number) => `${lessonPath(id)}?page=${seq}`;

/**
 * The page of a lesson the call of show_page numbered seq made, as gradus serves it in its sandbox
 * (DECISIONS.md, entry 24, "the page of a lesson").
 */
export const pagePath = (id: string, seq: number) => `/pages/${encodeURIComponent(id)}/${seq}`;

/** The kits: those built into gradus and the learner's own. */
export const kitsPath = '/kits';

/** The page of the kit with the id. */
export const kitPath = (id: string) => `${kitsPath}/${encodeURIComponent(id)}`;

/**
 * The name of the folder of a kit of the learner's own, from its id, which gradus makes of the name with
 * own- before it (DECISIONS.md, entry 45); null for a kit built into gradus, whose id never begins so.
 */
export const ownFolder = (id: string) => (id.startsWith('own-') ? id.slice('own-'.length) : null);

/** The settings of gradus. */
export const settingsPath = '/settings';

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
    | { kind: 'chat'; id: string }
    | { kind: 'lesson'; id: string }
    | { kind: 'kits' }
    | { kind: 'kit'; id: string }
    | { kind: 'settings' };

const pathOfCourse = /^\/courses\/([^/]+)(\/chat|\/lesson)?$/;
const pathOfKit = /^\/kits\/([^/]+)$/;

/**
 * The screen of the path: the list of the courses, a course's page, its chat or its lesson, the kits,
 * a kit or the settings, or else the start screen.
 */
export function screenOf(path: string): Screen {
    if (path === coursesPath) {
        return { kind: 'courses' };
    }
    if (path === kitsPath) {
        return { kind: 'kits' };
    }
    if (path === settingsPath) {
        return { kind: 'settings' };
    }
    const kit = pathOfKit.exec(path);
    if (kit !== null) {
        const id = decoded(kit[1] ?? '');
        return id === null ? { kind: 'start' } : { kind: 'kit', id };
    }
    const match = pathOfCourse.exec(path);
    if (match === null) {
        return { kind: 'start' };
    }
    const [, segment = '', page] = match;
    const id = decoded(segment);
    if (id === null) {
        return { kind: 'start' };
    }
    return page === undefined ? { kind: 'course', id } : { kind: page === '/chat' ? 'chat' : 'lesson', id };
}

/** The segment of a path decoded, or null if it is not a whole escape. */
function decoded(segment: string): string | null {
    try {
        return decodeURIComponent(segment);
    } catch {
        return null;
    }
}

/** Goes to the page at the path: by default the browser loads it, as a link would. */
export type Open = (path: string) => void;

export const openPage: Open = (path) => window.location.assign(path);

/** Goes to the page at the path in place of this one, which the browser's back no longer returns to. */
export const replacePage: Open = (path) => window.location.replace(path);

/**
 * The start screen with the request in its field (DECISIONS.md, entry 41, "Decided in the task of
 * the examples of courses"): the address an example of a course on a kit's page leads to, and the action
 * that creates a kit on the page of the kits.
 */
export const startPath = (request: string) => `/?${new URLSearchParams({ request })}`;

/** The request the address of the start screen asks to put into its field, `?request=`; null for none. */
export function requestAsked(search: string): string | null {
    const asked = new URLSearchParams(search).get('request');
    return asked === null || asked.trim() === '' ? null : asked;
}

/**
 * Whether the learner came from a page of gradus's own that brings a request to the start screen: a kit's,
 * by its examples, or that of the kits, by the action that creates one (DECISIONS.md, entry 45). Another
 * site's link cannot put a request into its field.
 */
export function cameFromKit(referrer: string, origin: string): boolean {
    if (!URL.canParse(referrer)) {
        return false;
    }
    const came = new URL(referrer);
    const { kind } = screenOf(came.pathname);
    return came.origin === origin && (kind === 'kit' || kind === 'kits');
}
