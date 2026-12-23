// What the interface asks of gradus's server about the courses (DECISIONS.md, entries 28, 29 and
// 32): to list them, to create one with the learner's request, to read one and its route, to send
// the tutor a message, to answer a widget, to confirm a draft of the goal or a proposal of the
// finish (entry 34), to ask for the next lesson, to hand in its solution or skip it, to start its IDE
// and build the image of its container (entry 35), and to watch what happens in one; and to read
// the kits, built into gradus and the learner's own, and the state of the image of the courses' containers
// (entry 36), and what a kit of the learner's own is, to confirm it (entry 45); and to read and change the
// learner's settings, what the model is called through (entry 27). The server
// answers in JSON, and an error as {"error": "…"}; it streams a course's events as server-sent
// events.

import { type Language, languages } from './language';
import { type Theme, themes } from './theme';
import type { Answer, GoalInput } from './widget';

/** A course as the server gives it: its id, the name of its folder, its name, and when it was created. */
export type Course = {
    id: string;
    name: string;
    created: string;
};

/** The server has no course with the id. */
export class CourseNotFound extends Error {}

/**
 * The server refused or failed: its status and what it said, and, for a refusal it names, the word
 * that names it — of a confirmation of the finish, `replaced`, `confirmed` or `before-goal`.
 */
export class ServerError extends Error {
    constructor(
        readonly status: number,
        message: string,
        readonly why: string = '',
    ) {
        super(message);
    }
}

async function course(response: Response): Promise<Course> {
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isCourse(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    if (response.status === 404) {
        throw new CourseNotFound(said || 'there is no such course');
    }
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

function isCourse(value: unknown): value is Course {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { id, name, created } = value as Record<string, unknown>;
    return typeof id === 'string' && typeof name === 'string' && typeof created === 'string';
}

/** Creates a course with the request; the server trims it and refuses an empty one. */
export async function createCourse(request: string): Promise<Course> {
    return course(
        await fetch('/api/courses', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ request }),
        }),
    );
}

/** Reads the course with the id. */
export async function getCourse(id: string): Promise<Course> {
    return course(await fetch(`/api/courses/${encodeURIComponent(id)}`));
}

/**
 * A course as the list of the courses gives it: the course, when its journal was last appended to,
 * whether its route has a node, the title of its current node — the open lesson's —, whether a
 * lesson was ever opened in it, when the learner confirmed the finish of its goal confirmed last —
 * none while it has none (DECISIONS.md, entry 34) —, and whether its journal cannot be read — such a
 * course is named by its id.
 */
export type ListedCourse = Course & {
    changed: string;
    routed: boolean;
    current?: string;
    begun?: boolean;
    finished?: string;
    broken?: boolean;
};

/** Reads the courses, those changed last first, as the server orders them. */
export async function listCourses(): Promise<ListedCourse[]> {
    const response = await fetch('/api/courses');
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && Array.isArray(body) && body.every(isListed)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

function isListed(value: unknown): value is ListedCourse {
    if (!isCourse(value)) {
        return false;
    }
    const { changed, routed, current, begun, finished, broken } = value as Record<string, unknown>;
    return (
        typeof changed === 'string' &&
        typeof routed === 'boolean' &&
        (current === undefined || typeof current === 'string') &&
        (finished === undefined || typeof finished === 'string') &&
        (begun === undefined || typeof begun === 'boolean') &&
        (broken === undefined || typeof broken === 'boolean')
    );
}

/** A category of kits (DECISIONS.md, entry 41): its key, the same in every kit that names it, and its name. */
export type KitCategory = { id: string; name: string };

/**
 * What a kit of the learner's own is now (DECISIONS.md, entry 45): confirmed as it is, waiting for it, or
 * not to be read.
 */
export type OwnStanding = 'ready' | 'unconfirmed' | 'unreadable';

function isOwnStanding(value: unknown): value is OwnStanding {
    return value === 'ready' || value === 'unconfirmed' || value === 'unreadable';
}

/**
 * How the example of a kit of the learner's own ended (DECISIONS.md, entry 45): its command passed, exited
 * with another code, or did not end within the kit's limit; or the container of the kit did not start.
 */
export type ExampleOutcome = 'passed' | 'failed' | 'timeout' | 'no-start';

function isExampleOutcome(value: unknown): value is ExampleOutcome {
    return value === 'passed' || value === 'failed' || value === 'timeout' || value === 'no-start';
}

/**
 * A kit as its tile gives it (DECISIONS.md, entries 36, 41 and 45): its id, its name — the text of its
 * picture —, what it is for, and its categories, one or more, in the kit's order; and, for a kit of the
 * learner's own alone, what it is now, the hash of its files, if they could be read, and, of one
 * confirmed, how its example ended, if it has run. One that cannot be read is named by its folder, and has
 * no purpose and no category.
 */
export type KitTile = {
    id: string;
    name: string;
    purpose: string;
    categories: KitCategory[];
    standing?: OwnStanding;
    hash?: string;
    example?: ExampleOutcome;
};

/**
 * The kits, and why, in English, the folder of the learner's own or their confirmations could not be read,
 * if they could not.
 */
export type KitList = { kits: KitTile[]; fault?: string; marksFault?: string };

/**
 * A command the tutor may run, as a kit gives it: its words, the flags that may follow them, whether paths
 * may, and whether it only reads, checking nothing, which one that checks does not say, nor the card of a
 * kit in an earlier journal.
 */
export type KitCommand = { run: string[]; flags: string[]; paths: boolean; reads?: boolean };

/**
 * The description of a kit's environment, the kit's own (DECISIONS.md, entry 41): Markdown, whose
 * text the page draws as the chat draws the tutor's words, or HTML, a document of the kit's that the
 * page frames from kitEnvironment.
 */
export type KitEnvironment = { form: 'markdown'; text: string } | { form: 'html' };

/**
 * An example of a course on a kit (DECISIONS.md, entry 41): its title, its level, in the kit's own
 * words, the request a course may start from and its topics, in the language of the interface.
 */
export type KitExample = { title: string; level: string; request: string; topics: string[] };

/**
 * A kit as its page shows it (DECISIONS.md, entries 36 and 41): its tile, its description, the
 * description of its environment, null for a kit with none, its examples of courses, the commands
 * the tutor may run and their limit of time, in seconds, and the names of gradus's short list that
 * widen the boundary of its container, none for most.
 */
export type Kit = KitTile & {
    description: string;
    environment: KitEnvironment | null;
    examples: KitExample[];
    commands: KitCommand[];
    limitSeconds: number;
    widen: Widening[];
};

/**
 * A name of gradus's short list by which a kit widens the boundary of its container (DECISIONS.md,
 * entry 44): namespaces, networks of the learner's own inside it; tun, TUN and TAP devices in them;
 * aslr, the randomization of a program's addresses turned off by the program itself; perf, the
 * hardware's counters of the container's own processes. The interface says each in gradus's own
 * words.
 */
export type Widening = 'namespaces' | 'tun' | 'aslr' | 'perf';

function isWidening(value: unknown): value is Widening {
    return value === 'namespaces' || value === 'tun' || value === 'aslr' || value === 'perf';
}

/** The server has no kit with the id. */
export class KitNotFound extends Error {}

/**
 * The address of the picture of the kit's tile, an SVG file the server gives from the kit's own; with the
 * hash of the files of a kit of the learner's own, so that the browser asks for it anew once they change.
 */
export const kitPicture = (id: string, hash?: string) =>
    `/api/kits/${encodeURIComponent(id)}/picture${hash === undefined ? '' : `?files=${encodeURIComponent(hash)}`}`;

/** The address of the description of the kit's environment in HTML, in the language of the interface. */
export const kitEnvironment = (id: string) => `/kits/${encodeURIComponent(id)}/environment`;

/** Reads the kits, those built into gradus and the learner's own, in the order the server gives them. */
export async function listKits(): Promise<KitList> {
    const response = await fetch('/api/kits');
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isKitList(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

/** Reads the kit with the id. */
export async function getKit(id: string): Promise<Kit> {
    const response = await fetch(`/api/kits/${encodeURIComponent(id)}`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isKit(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    if (response.status === 404) {
        throw new KitNotFound(said || 'there is no such kit');
    }
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

/** Words of a kit in each language of the interface. */
export type Words = Record<Language, string>;

/**
 * A file of a kit of the learner's own as its card lists it (DECISIONS.md, entry 45): its path, its
 * size in bytes and its sha256; whether it is text, which the card opens; and whether that text holds
 * characters that are not seen.
 */
export type OwnKitFile = { path: string; size: number; hash: string; text: boolean; unseen: boolean };

/**
 * The version a kit takes the place of, by the hash of its files, whether the learner confirmed it, and
 * how the files of the two differ, by their paths.
 */
export type OwnKitChanges = {
    hash: string;
    confirmed: boolean;
    added: string[];
    changed: string[];
    removed: string[];
};

/**
 * What the learner is shown of a kit of their own before they confirm it, in both languages, with the
 * hash the confirmation names: the hosts of its build are null if the kit does not say them, and none if
 * it says that it downloads nothing; replaces is null for a kit never confirmed, and for one confirmed as
 * it is; of a draft, null where the learner's folder holds no such kit, or one of the very same files.
 */
export type OwnKitCard = {
    id: string;
    hash: string;
    name: string;
    purpose: Words;
    picture: string;
    commands: KitCommand[];
    limitSeconds: number;
    hosts: { what: Words; hosts: string[] }[] | null;
    build: { contents: Words; time: Words; download: Words; disk: Words };
    widen: Widening[];
    files: OwnKitFile[];
    replaces: OwnKitChanges | null;
};

/**
 * A kit of the learner's own as it is now (DECISIONS.md, entry 45): confirmed, waiting for it, or not to
 * be read, with why, in English; the card and the contents of its files that are text, of one gradus
 * reads; and why the learner's confirmations cannot be read, if they cannot — then no kit of their own is
 * confirmed.
 */
export type KitConfirmation = {
    id: string;
    standing: OwnStanding;
    error?: string;
    card?: OwnKitCard;
    texts?: Record<string, string>;
    marksFault?: string;
};

/** Reads what the kit of the learner's own with the id is now. */
export async function getConfirmation(id: string): Promise<KitConfirmation> {
    const response = await fetch(`/api/kits/${encodeURIComponent(id)}/confirmation`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isKitConfirmation(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    if (response.status === 404) {
        throw new KitNotFound(said || 'there is no such kit');
    }
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

/**
 * Confirms the kit of the learner's own by the hash of the files they were shown, and builds it: the
 * learner's one action (DECISIONS.md, entry 45). The answer is the state of its image, whatever Docker
 * says. Refused, it throws ServerError with why: `changed`, the files being others by now, or
 * `unreadable`.
 */
export async function confirmKit(id: string, hash: string): Promise<IDEState> {
    return changeKit(id, 'confirm', { hash });
}

/**
 * Puts the earlier version of the kit of the learner's own back, by the hash of its files, in the place of
 * the version whose files have the hash `replaces`, which is deleted: the learner's one action (DECISIONS.md,
 * entry 45). The answer is the state of the environment of the version that is back, whose image was kept.
 * Refused, it throws ServerError with why: `changed`, the files in its place being others by now, `none`,
 * no version kept, or `unreadable`; and so when gradus may not use the version that is back.
 */
export async function putBackKit(id: string, hash: string, replaces: string): Promise<IDEState> {
    return changeKit(id, 'previous', { hash, replaces });
}

async function changeKit(id: string, action: 'confirm' | 'previous', asked: unknown): Promise<IDEState> {
    const response = await fetch(`/api/kits/${encodeURIComponent(id)}/${action}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(asked),
    });
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isIDEState(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    const why = typeof body === 'object' && body !== null && 'why' in body ? String(body.why) : '';
    const message = said || `the server answered ${response.status}`;
    if (response.status === 404) {
        throw new KitNotFound(message);
    }
    throw new ServerError(response.status, message, why);
}

/**
 * What the learner is told before they delete a kit of their own (DECISIONS.md, entry 45): the courses on it,
 * those changed last first, which stay; whether Docker may hold something of it; whether its image is being
 * built now; and whether gradus keeps files of it they never confirmed, which go with it.
 */
export type KitDeletion = {
    courses: { id: string; name: string }[];
    docker: boolean;
    building: boolean;
    kept: boolean;
};

/**
 * What of a kit deleted may be in Docker still, by the names there: its images, where Docker was `silent` and
 * did not say which there are by the shape of their names, ending with an asterisk, and the volume of its cache.
 */
export type KitLeft = { images: string[]; volume?: string; silent: boolean };

/** Reads what goes with the kit of the learner's own with the id. */
export async function getKitDeletion(id: string): Promise<KitDeletion> {
    const response = await fetch(`/api/kits/${encodeURIComponent(id)}/deletion`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isKitDeletion(body)) {
        return body;
    }
    throw refusalOf(response, body, KitNotFound);
}

/**
 * Deletes the kit of the learner's own with the id, for good (DECISIONS.md, entry 45), and answers once it is
 * over, in up to a minute: null, or what may be left of it in Docker, the kit deleted all the same. Asked for
 * again, it removes what is left. One that is not there throws KitNotFound.
 */
export async function deleteKit(id: string): Promise<KitLeft | null> {
    const response = await fetch(`/api/kits/${encodeURIComponent(id)}`, { method: 'DELETE' });
    if (response.status === 204) {
        return null;
    }
    const body: unknown = await response.json().catch(() => null);
    const left = typeof body === 'object' && body !== null && 'left' in body ? body.left : null;
    if (response.ok && isKitLeft(left)) {
        return left;
    }
    throw refusalOf(response, body, KitNotFound);
}

function isKitDeletion(value: unknown): value is KitDeletion {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { courses, docker, building, kept } = value as Record<string, unknown>;
    return (
        Array.isArray(courses) &&
        courses.every((each) => typeof each?.id === 'string' && typeof each?.name === 'string') &&
        [docker, building, kept].every((each) => typeof each === 'boolean')
    );
}

function isKitLeft(value: unknown): value is KitLeft {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { images, volume, silent } = value as Record<string, unknown>;
    return isStrings(images) && (volume === undefined || typeof volume === 'string') && typeof silent === 'boolean';
}

function isKitConfirmation(value: unknown): value is KitConfirmation {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { id, standing, error, card, texts, marksFault } = value as Record<string, unknown>;
    return (
        typeof id === 'string' &&
        isOwnStanding(standing) &&
        (error === undefined || typeof error === 'string') &&
        (standing === 'unreadable' ? card === undefined : isOwnKitCard(card)) &&
        (texts === undefined || isTexts(texts)) &&
        (marksFault === undefined || typeof marksFault === 'string')
    );
}

/** The contents of the files of a kit that are text, by their paths. */
function isTexts(value: unknown): value is Record<string, string> {
    return (
        typeof value === 'object' && value !== null && Object.values(value).every((text) => typeof text === 'string')
    );
}

function isWords(value: unknown): value is Words {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const words = value as Record<string, unknown>;
    return languages.every((language) => typeof words[language] === 'string');
}

export function isOwnKitCard(value: unknown): value is OwnKitCard {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { id, hash, name, purpose, picture, commands, limitSeconds, hosts, build, widen, files, replaces } =
        value as Record<string, unknown>;
    return (
        [id, hash, name, picture].every((text) => typeof text === 'string') &&
        isWords(purpose) &&
        Array.isArray(commands) &&
        commands.every(isKitCommand) &&
        typeof limitSeconds === 'number' &&
        (hosts === null || (Array.isArray(hosts) && hosts.every(isOwnKitHosts))) &&
        typeof build === 'object' &&
        build !== null &&
        ['contents', 'time', 'download', 'disk'].every((fact) => isWords((build as Record<string, unknown>)[fact])) &&
        Array.isArray(widen) &&
        widen.every(isWidening) &&
        Array.isArray(files) &&
        files.every(isOwnKitFile) &&
        (replaces === null || isOwnKitChanges(replaces))
    );
}

function isOwnKitHosts(value: unknown): boolean {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { what, hosts } = value as Record<string, unknown>;
    return isWords(what) && isStrings(hosts);
}

function isOwnKitFile(value: unknown): value is OwnKitFile {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { path, size, hash, text, unseen } = value as Record<string, unknown>;
    return (
        typeof path === 'string' &&
        typeof size === 'number' &&
        typeof hash === 'string' &&
        typeof text === 'boolean' &&
        typeof unseen === 'boolean'
    );
}

function isOwnKitChanges(value: unknown): value is OwnKitChanges {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { hash, confirmed, added, changed, removed } = value as Record<string, unknown>;
    return (
        typeof hash === 'string' &&
        typeof confirmed === 'boolean' &&
        isStrings(added) &&
        isStrings(changed) &&
        isStrings(removed)
    );
}

function isKitList(value: unknown): value is KitList {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { kits, fault, marksFault } = value as Record<string, unknown>;
    return (
        Array.isArray(kits) &&
        kits.every(isKitTile) &&
        (fault === undefined || typeof fault === 'string') &&
        (marksFault === undefined || typeof marksFault === 'string')
    );
}

function isKitTile(value: unknown): value is KitTile {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { id, name, purpose, categories, standing, hash, example } = value as Record<string, unknown>;
    return (
        typeof id === 'string' &&
        typeof name === 'string' &&
        typeof purpose === 'string' &&
        Array.isArray(categories) &&
        categories.every(isKitCategory) &&
        (standing === undefined || isOwnStanding(standing)) &&
        (hash === undefined || typeof hash === 'string') &&
        (example === undefined || isExampleOutcome(example))
    );
}

function isKitCategory(value: unknown): value is KitCategory {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { id, name } = value as Record<string, unknown>;
    return typeof id === 'string' && typeof name === 'string';
}

function isKit(value: unknown): value is Kit {
    if (!isKitTile(value)) {
        return false;
    }
    const { description, environment, examples, commands, limitSeconds, widen } = value as Record<string, unknown>;
    return (
        typeof description === 'string' &&
        (environment === null || isKitEnvironment(environment)) &&
        Array.isArray(examples) &&
        examples.every(isKitExample) &&
        Array.isArray(commands) &&
        commands.every(isKitCommand) &&
        typeof limitSeconds === 'number' &&
        Array.isArray(widen) &&
        widen.every(isWidening)
    );
}

function isKitExample(value: unknown): value is KitExample {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { title, level, request, topics } = value as Record<string, unknown>;
    return (
        typeof title === 'string' &&
        typeof level === 'string' &&
        typeof request === 'string' &&
        Array.isArray(topics) &&
        topics.every((topic) => typeof topic === 'string')
    );
}

function isKitEnvironment(value: unknown): value is KitEnvironment {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { form, text } = value as Record<string, unknown>;
    return (form === 'markdown' && typeof text === 'string') || form === 'html';
}

function isKitCommand(value: unknown): value is KitCommand {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { run, flags, paths, reads } = value as Record<string, unknown>;
    return (
        isStrings(run) &&
        isStrings(flags) &&
        typeof paths === 'boolean' &&
        (reads === undefined || typeof reads === 'boolean')
    );
}

/**
 * What is known of the learner on a node (DECISIONS.md, entry 32), as gradus gives it: proven by a
 * run, a verdict that the solution is right reached by running; checked by reading, one reached by
 * judging; known from the learner's words, the model's mark with no verdict. Nothing, when nothing
 * is known.
 */
export type Known = 'proven' | 'judged' | 'said';

/**
 * A node of the course's route as the projection of its journal keeps it (DECISIONS.md, entry 32):
 * the model's key, its title, whether it is a large topic, the nodes it builds on, the node it was
 * added from, whether the model marked it as covered by the learner's words, and what is known of
 * the learner on it, which a verdict decides over that mark.
 */
export type RouteNode = {
    node: string;
    title: string;
    area?: boolean;
    after?: string[];
    from?: string;
    said?: boolean;
    known?: Known;
};

/**
 * The open lesson (DECISIONS.md, entry 32): the seq of the call of start_lesson that opened it, its
 * node, the line that names its task, its folder in the workspace, its theory and task, the steps
 * of its task if it has them — its tasks, given one at a time (entry 40) —, the whole path of its
 * folder on the learner's machine, a mark for each task, done by a verdict and skipped, its current
 * task by its number from 1, its pages, in their order, and the tokens it took so far (entry 42), none
 * from a server that gives none.
 */
export type OpenLesson = {
    seq: number;
    node: string;
    title: string;
    dir: string;
    theory: string;
    task: string;
    steps?: string[];
    path: string;
    done?: boolean[];
    skipped?: boolean[];
    step?: number;
    pages?: LessonPage[];
    tokens?: LessonTokens;
};

/** The calls of a kind a lesson took whose tokens the provider reported, and their tokens added up. */
export type TokensPart = { calls: number; tokens: number };

/**
 * The tokens the open lesson took (DECISIONS.md, entry 42): the call that opened it, the calls of its
 * chat, of its checks and of its skips; the tokens read from the cache, which none of them counts;
 * those of the latest call counted; and how many calls ended with no tokens reported.
 */
export type LessonTokens = {
    opening: TokensPart;
    chat: TokensPart;
    checks: TokensPart;
    skips: TokensPart;
    cache_read: number;
    last: number;
    unknown: number;
};

/**
 * The progress of the lesson through its tasks, as the server gives it: a mark for each, done and
 * skipped — none for marks of another number, which the server never gives —, and the index of the
 * current task, from 0, the one before the hidden ones: the server's, or, from a server that gives
 * none, the first neither done nor skipped; within the tasks, and 0 for a lesson of no steps.
 */
export function progressOf(lesson: OpenLesson): { done: boolean[]; skipped: boolean[]; current: number } {
    const n = lesson.steps?.length ?? 0;
    const done = lesson.done?.length === n ? lesson.done : [];
    const skipped = lesson.skipped?.length === n ? lesson.skipped : [];
    const first = Array.from({ length: n }, (_, i) => i).find((i) => done[i] !== true && skipped[i] !== true);
    const current = lesson.step === undefined ? (first ?? n - 1) : lesson.step - 1;
    return { done, skipped, current: Math.max(0, Math.min(current, n - 1)) };
}

/** A page of the open lesson (DECISIONS.md, entry 24): the seq of the call of show_page that made it, and its title. */
export type LessonPage = { seq: number; title: string };

/**
 * The finish of the goal confirmed last (DECISIONS.md, entry 34): when the learner confirmed it, and
 * the nodes as they were then, each with what was known of the learner on it.
 */
export type Reached = { at: string; nodes: RouteNode[] };

/**
 * A proposal of the finish shown in the chat, by the seq of the call of its tool, with the nodes its
 * card counts and names: a confirmed one as at its confirmation, one that may still be confirmed as
 * the route stands, any other as when it was shown.
 */
export type Proposal = { tool: number; nodes: RouteNode[] };

/**
 * The course's route: the confirmed goal, which is its finish, or null before one is; its nodes; the
 * open lesson, whose node is the current one, or null; whether a lesson was ever opened; the finish
 * of the goal confirmed last, or null; and the proposals of the finish shown, in the order of their
 * calls.
 */
export type Route = {
    goal: GoalInput | null;
    nodes: RouteNode[];
    lesson: OpenLesson | null;
    begun: boolean;
    finish: Reached | null;
    proposals: Proposal[];
};

/** Reads the route of the course with the id. */
export async function getRoute(id: string): Promise<Route> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}/route`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isRoute(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    if (response.status === 404) {
        throw new CourseNotFound(said || 'there is no such course');
    }
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

const isStrings = (value: unknown): value is string[] =>
    Array.isArray(value) && value.every((item) => typeof item === 'string');

function isRoute(value: unknown): value is Route {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { goal, nodes, lesson, begun, finish, proposals } = value as Record<string, unknown>;
    return (
        (goal === null || isGoal(goal)) &&
        isNodes(nodes) &&
        (lesson === null || isLesson(lesson)) &&
        typeof begun === 'boolean' &&
        (finish === null || isReached(finish)) &&
        Array.isArray(proposals) &&
        proposals.every(isProposal)
    );
}

const isNodes = (value: unknown): value is RouteNode[] => Array.isArray(value) && value.every(isNode);

function isReached(value: unknown): value is Reached {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { at, nodes } = value as Record<string, unknown>;
    return typeof at === 'string' && isNodes(nodes);
}

function isProposal(value: unknown): value is Proposal {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { tool, nodes } = value as Record<string, unknown>;
    return typeof tool === 'number' && isNodes(nodes);
}

function isLessonPage(value: unknown): value is LessonPage {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { seq, title } = value as Record<string, unknown>;
    return typeof seq === 'number' && typeof title === 'string';
}

function isLesson(value: unknown): value is OpenLesson {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { seq, node, title, dir, theory, task, path, steps, done, skipped, step, pages } = value as Record<
        string,
        unknown
    >;
    return (
        typeof seq === 'number' &&
        [node, title, dir, theory, task, path].every((text) => typeof text === 'string') &&
        (steps === undefined || (Array.isArray(steps) && steps.every((step) => typeof step === 'string'))) &&
        [done, skipped].every(
            (marks) =>
                marks === undefined || (Array.isArray(marks) && marks.every((mark) => typeof mark === 'boolean')),
        ) &&
        (step === undefined || (typeof step === 'number' && Number.isInteger(step) && step > 0)) &&
        (pages === undefined || (Array.isArray(pages) && pages.every(isLessonPage)))
    );
}

/**
 * The state of the course's IDE (DECISIONS.md, entry 35), as GET /api/courses/{id}/ide and the event
 * ide of the course's stream give it: while the course has no container, the state of the image of
 * the containers — Docker missing or refusing, the image not built, building, built or failed —; then
 * the container's — starting, running or crashed —, with the address of its iframe, on an origin of
 * the IDE's own (entry 45); and the name of the image, unless there is none on this system. A build
 * has its step, the k-th of n by its name, when it began and the last lines of its output; one that
 * failed, and a container that crashed, the code docker or the container exited with and what
 * failed; and the hash of the files of a kit of the learner's own the state is of, as they confirmed
 * them. The course's kit, whose image it is (entry 41), absent for a course whose goal names none,
 * whose state is no-kit; the kind of the kit's web interface — code-server, another, absent for none
 * —; and, while the image is not built, what its build fetches from which hosts, the kit's facts of
 * its build and the names that widen the boundary of its container (entry 44), each absent where the
 * kit gives none; hosts that are none say that the kit's build downloads nothing. `why` is there while gradus may not use the kit the goal names (entry 45), beside
 * no-kit or beside the state of a container that runs from the version confirmed earlier. Of a kit of the
 * learner's own alone, `example` is there in the state of its environment, its image built and its example
 * run, and beside a container of a course that crashed, of which `ran` says that its web interface had
 * answered: it fell later; and `previous`, beside a build that failed, is the
 * version that can be put back and used at once. `cause` is why a container did not start, where gradus knows
 * it: `profile`, Docker does not see the file it is to read the container's profile of seccomp from (entry 44);
 * and what the `unsupported` in Docker's place is: `podman`, or a `rootless` Docker (entry 35).
 */
export type IDEState = {
    state: string;
    image?: string;
    version?: string;
    step?: { n: number; of: number; name: string };
    startedAt?: string;
    output?: string[];
    exitCode?: number;
    error?: string;
    cause?: 'profile' | 'podman' | 'rootless';
    ran?: boolean;
    lacks?: Limit[];
    address?: string;
    kit?: string;
    interface?: 'code-server' | 'web';
    hosts?: BuildHosts[];
    build?: BuildFacts;
    widen?: Widening[];
    why?: KitWhy;
    example?: ExampleState;
    previous?: { hash: string; standing: 'ready' };
};

/**
 * A limit Docker on this machine cannot hold for a container of a course (DECISIONS.md, entry 44): with no
 * limit of memory, or of its processes, none is started; with none of swap one starts and runs.
 */
export type Limit = 'memory' | 'pids' | 'swap';

function isLimit(value: unknown): value is Limit {
    return value === 'memory' || value === 'pids' || value === 'swap';
}

/**
 * The example of a kit of the learner's own as gradus runs it (DECISIONS.md, entry 45): under way, or how it
 * ended, with the code its command, or the container, exited with, if there is one; or not known, gradus
 * having failed to run it, which says nothing of the kit. `output` is the last lines the command wrote, or
 * the log of a container that did not start, empty if there were none; it is absent, as `error` is, once
 * gradus was started again: it keeps the outcome alone. `error` is what failed, in English.
 */
export type ExampleState = {
    state: 'running' | ExampleOutcome | 'unknown';
    startedAt?: string;
    at?: string;
    code?: number;
    output?: string[];
    error?: string;
};

function isExampleState(value: unknown): value is ExampleState {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { state, startedAt, at, code, output, error } = value as Record<string, unknown>;
    return (
        (state === 'running' || state === 'unknown' || isExampleOutcome(state)) &&
        [startedAt, at, error].every((text) => text === undefined || typeof text === 'string') &&
        (code === undefined || typeof code === 'number') &&
        (output === undefined || isStrings(output))
    );
}

/**
 * Why gradus may not use the kit a course's goal names (DECISIONS.md, entry 45): a kit of the learner's
 * own not confirmed, or not to be read; or a kit, of the binary too, that is not there.
 */
export type KitWhy = 'unconfirmed' | 'unreadable' | 'gone';

function isKitWhy(value: unknown): value is KitWhy {
    return value === 'unconfirmed' || value === 'unreadable' || value === 'gone';
}

/**
 * What the build of a kit's image fetches and from which hosts (DECISIONS.md, entries 35 and 41), in the
 * words of the interface: the course's IDE gives them while its kit's image is not built.
 */
export type BuildHosts = { what: string; hosts: string[] };

/**
 * The kit's facts of the build of its image (DECISIONS.md, entry 41), in the words of the interface:
 * what the environment holds, how long the build takes, how much it downloads and takes on the disk.
 */
export type BuildFacts = { contents?: string; time?: string; download?: string; disk?: string };

function isIDEState(value: unknown): value is IDEState {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const {
        state,
        image,
        version,
        step,
        startedAt,
        output,
        exitCode,
        error,
        cause,
        ran,
        lacks,
        address,
        kit,
        interface: iface,
        hosts,
        build,
        widen,
        why,
        example,
        previous,
    } = value as Record<string, unknown>;
    return (
        typeof state === 'string' &&
        (image === undefined || typeof image === 'string') &&
        (version === undefined || typeof version === 'string') &&
        (step === undefined || isStep(step)) &&
        (startedAt === undefined || typeof startedAt === 'string') &&
        (output === undefined || isStrings(output)) &&
        (exitCode === undefined || typeof exitCode === 'number') &&
        (error === undefined || typeof error === 'string') &&
        (cause === undefined || cause === 'profile' || cause === 'podman' || cause === 'rootless') &&
        (ran === undefined || typeof ran === 'boolean') &&
        (lacks === undefined || (Array.isArray(lacks) && lacks.every(isLimit))) &&
        (address === undefined || typeof address === 'string') &&
        (kit === undefined || typeof kit === 'string') &&
        (iface === undefined || iface === 'code-server' || iface === 'web') &&
        (hosts === undefined || (Array.isArray(hosts) && hosts.every(isBuildHosts))) &&
        (build === undefined || isBuildFacts(build)) &&
        (widen === undefined || (Array.isArray(widen) && widen.every(isWidening))) &&
        (why === undefined || isKitWhy(why)) &&
        (example === undefined || isExampleState(example)) &&
        (previous === undefined || isPrevious(previous))
    );
}

function isPrevious(value: unknown): value is IDEState['previous'] {
    const { hash, standing } = (value ?? {}) as Record<string, unknown>;
    return typeof hash === 'string' && standing === 'ready';
}

function isBuildFacts(value: unknown): value is BuildFacts {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { contents, time, download, disk } = value as Record<string, unknown>;
    return [contents, time, download, disk].every((fact) => fact === undefined || typeof fact === 'string');
}

function isBuildHosts(value: unknown): value is BuildHosts {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { what, hosts } = value as Record<string, unknown>;
    return typeof what === 'string' && isStrings(hosts);
}

function isStep(value: unknown): value is IDEState['step'] {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { n, of, name } = value as Record<string, unknown>;
    return typeof n === 'number' && typeof of === 'number' && typeof name === 'string';
}

/**
 * What the server answered a start of the course's IDE, or a build of the image, with the state it
 * left: 202, starting or building; 200, running or built already; 409, with no image to start the
 * container from, or with Docker missing or refusing — the state of the image.
 */
export type Started = { status: number; state: IDEState };

/**
 * Reads the state of the course's IDE as it is now, as the course's stream gives it: the stream is not
 * woken by a change of the folder of the course's kit (DECISIONS.md, entry 45). It starts nothing.
 */
export async function getIDE(id: string): Promise<IDEState> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}/ide`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isIDEState(body)) {
        return body;
    }
    throw refusalOf(response, body, CourseNotFound);
}

/**
 * Starts the course's IDE — the lesson's page that opens with the image built, or the learner's
 * action that checks Docker again or restarts a container that crashed —: the server starts the
 * course's container unless one starts or runs.
 */
export async function startIDE(id: string): Promise<Started> {
    return started(await postEmpty(`/api/courses/${encodeURIComponent(id)}/ide`));
}

/**
 * Builds the image of the kit's containers (DECISIONS.md, entry 41) — the learner's action, from the
 * lesson's page of a course of the kit —, or builds it again after a build that failed.
 */
export async function buildEnvironment(kit: string): Promise<Started> {
    return started(await postEmpty(`/api/environment/${encodeURIComponent(kit)}/build`), KitNotFound);
}

/**
 * Runs the example of the kit of the learner's own (DECISIONS.md, entry 45), again or for the first time, the
 * learner's action: 202, with the state of its environment, the example running, one that runs already not
 * begun twice; 409 with that state where it was not run, the image not there or gradus stopping.
 */
export async function runExample(kit: string): Promise<Started> {
    return started(await postEmpty(`/api/environment/${encodeURIComponent(kit)}/example`), KitNotFound);
}

/**
 * Reads the state of the image of the kit's containers (DECISIONS.md, entries 35 and 41) — Docker
 * missing or refusing, the image not built, building, built or failed —, as the page of the kit
 * shows it (entry 36).
 */
export async function getEnvironment(kit: string): Promise<IDEState> {
    const response = await fetch(`/api/environment/${encodeURIComponent(kit)}`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isIDEState(body)) {
        return body;
    }
    throw refusalOf(response, body, KitNotFound);
}

/**
 * Reads the paths of the course's workspace that its environment shows (DECISIONS.md, entry 35, the
 * paths of the lesson's files): counted from the workspace, with slashes — the files, while the
 * environment shows no folder.
 */
export async function getPaths(id: string): Promise<string[]> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}/paths`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && typeof body === 'object' && body !== null && 'paths' in body && isStrings(body.paths)) {
        return body.paths;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    if (response.status === 404) {
        throw new CourseNotFound(said || 'there is no such course');
    }
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

/** A path not shown since the course's environment does not run: its state, which the page shows. */
export class NotShown extends Error {
    constructor(readonly state: IDEState) {
        super(`the course's environment is ${state.state}`);
    }
}

/**
 * Shows the path of the course's workspace in the course's environment, and gives the area of the
 * lesson's page that shows it — the IDE. While the environment does not run it throws NotShown with
 * its state, and the page asks again once it runs.
 */
export async function showPath(id: string, path: string): Promise<string> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}/show`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ path }),
    });
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && typeof body === 'object' && body !== null && 'area' in body && typeof body.area === 'string') {
        return body.area;
    }
    if (response.status === 409 && isIDEState(body)) {
        throw new NotShown(body);
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    throw new ServerError(response.status, said || `the server answered ${response.status}`);
}

/** Posts {} to the path: the body is JSON, which a page of another site cannot send without a preflight. */
function postEmpty(path: string): Promise<Response> {
    return fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
}

/**
 * What the server refused or failed with: Missing for a 404, CourseElsewhere for a course another gradus is
 * using, else its status and, for a refusal it names, why.
 */
function refusalOf(response: Response, body: unknown, Missing: new (message: string) => Error): Error {
    const { error, why } = (typeof body === 'object' && body !== null ? body : {}) as Record<string, unknown>;
    const said = typeof error === 'string' && error !== '' ? error : `the server answered ${response.status}`;
    if (response.status === 404) {
        return new Missing(said);
    }
    return why === elsewhere
        ? new CourseElsewhere(response.status, said)
        : new ServerError(response.status, said, typeof why === 'string' ? why : '');
}

async function started(response: Response, Missing: new (message: string) => Error = CourseNotFound): Promise<Started> {
    const body: unknown = await response.json().catch(() => null);
    if ([200, 202, 409].includes(response.status) && isIDEState(body)) {
        return { status: response.status, state: body };
    }
    throw refusalOf(response, body, Missing);
}

function isGoal(value: unknown): value is GoalInput {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { subject, why, term, finish } = value as Record<string, unknown>;
    return typeof subject === 'string' && typeof why === 'string' && typeof term === 'string' && isStrings(finish);
}

function isNode(value: unknown): value is RouteNode {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { node, title, area, after, from, said, known } = value as Record<string, unknown>;
    return (
        typeof node === 'string' &&
        typeof title === 'string' &&
        (area === undefined || typeof area === 'boolean') &&
        (after === undefined || isStrings(after)) &&
        (from === undefined || typeof from === 'string') &&
        (said === undefined || typeof said === 'boolean') &&
        (known === undefined || known === 'proven' || known === 'judged' || known === 'said')
    );
}

/**
 * The server refused, 409, and wrote nothing: the tutor is still answering, or the draft of the goal
 * is replaced or confirmed already.
 */
export class TutorBusy extends ServerError {}

/**
 * The server refused, 409, and changed nothing: another gradus over the same folder of courses is using
 * the course (DECISIONS.md, entry 30). It has no `why`, which names what became of a proposal or a kit.
 */
export class CourseElsewhere extends ServerError {}

/** The word the server names that refusal by. */
const elsewhere = 'elsewhere';

/** Who wrote an entry of the journal (DECISIONS.md, entry 30). */
export type Author = 'learner' | 'model' | 'gradus';

/** An entry of a course's journal, as the stream gives it: its envelope, and data its type shapes. */
export type Entry = {
    seq: number;
    at: string;
    by: Author;
    type: string;
    data: Record<string, unknown>;
};

/** Sends the learner's message to the tutor; the server trims it and answers with the entry written. */
export async function sendMessage(id: string, text: string): Promise<Entry> {
    return post(id, 'messages', { text });
}

/**
 * Sends the learner's answer to the widget whose call of a tool is numbered tool (DECISIONS.md,
 * entry 29); the server checks it against the widget, writes it, and calls the tutor on it.
 */
export async function answerWidget(id: string, tool: number, answer: Answer): Promise<Entry> {
    return post(id, 'answers', { tool, answer });
}

/**
 * Confirms the draft of the goal whose call of a tool is numbered tool; the server writes it and
 * calls the tutor, which builds the route. A draft replaced or confirmed already is refused, 409, as
 * while the tutor answers.
 */
export async function confirmGoal(id: string, tool: number): Promise<Entry> {
    return post(id, 'goal', { tool });
}

/**
 * Confirms the proposal of the finish shown by the call of a tool numbered tool — the learner's
 * confirmation of the finish (DECISIONS.md, entry 34) —: the server writes it, and calls no model.
 * A proposal not the latest, confirmed already or made before the latest goal confirmed is refused,
 * 409, with the word that names which, as while the tutor answers, with none.
 */
export async function confirmFinish(id: string, tool: number): Promise<Entry> {
    return post(id, 'finish', { tool });
}

/**
 * What the learner may open on the card of a draft of a kit (DECISIONS.md, entry 45), which the journal
 * holds with no contents: the contents of its files that are text, by their paths, of the very files of the
 * card's hash; and why the learner's confirmations cannot be read, if they cannot.
 */
export type DraftFiles = { hash: string; texts: Record<string, string>; marksFault?: string };

/**
 * Reads the files of the draft whose card the call of show_kit numbered tool showed. It is refused, with
 * why, as the confirmation of the card would be, so that the card says that it no longer holds before the
 * learner acts: `replaced`, `confirmed`, `changed`, `unreadable` or `none`.
 */
export async function getDraftFiles(id: string, tool: number): Promise<DraftFiles> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}/kit/${tool}`);
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isDraftFiles(body)) {
        return body;
    }
    throw refusalOf(response, body, CourseNotFound);
}

function isDraftFiles(value: unknown): value is DraftFiles {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { hash, texts, marksFault } = value as Record<string, unknown>;
    return typeof hash === 'string' && isTexts(texts) && (marksFault === undefined || typeof marksFault === 'string');
}

/**
 * Confirms the draft of a kit by the card the call of show_kit numbered tool showed, and the hash of its
 * files — the learner's one action, which builds it too (DECISIONS.md, entry 45) —: the server puts the
 * draft into the place of the kit, writes the entry and calls the tutor, and answers once Docker has, by
 * when the course's stream may have given the entry. Refused, 409, it writes nothing: with the word that
 * names why, as getDraftFiles, or with none while the tutor answers.
 */
export async function confirmDraft(id: string, tool: number, hash: string): Promise<Entry> {
    return post(id, 'kit', { tool, hash });
}

/**
 * Gives the tutor of the course the failure of the build, or of the example, of the kit of the learner's own
 * whose files have the hash: the learner's one action (DECISIONS.md, entry 45), which calls the tutor. What
 * failed gradus knows itself. While the tutor answers it is refused, TutorBusy with no why; and with one:
 * `given`, the tutor has it already, or that the failure, the kit or its output is no longer there to give.
 */
export async function giveFailure(
    id: string,
    { kit, hash, stage }: { kit: string; hash: string; stage: 'build' | 'example' },
): Promise<Entry> {
    return post(id, 'kit/failure', { kit, hash, stage });
}

/**
 * Asks for the next lesson — the action that continues the lesson, taken with no lesson open —: the
 * server writes it and calls the tutor, which opens one. While a lesson is open, before the goal is
 * confirmed, and while the tutor answers, it is refused, 409.
 */
export async function askLesson(id: string): Promise<Entry> {
    return post(id, 'lesson', {});
}

/**
 * Hands in the solution of the open lesson whose call of start_lesson is numbered lesson, of its
 * current task numbered step from 1 — none for a lesson of no steps (DECISIONS.md, entry 40) —: the
 * learner's check. The server writes it with the snapshot of the lesson's folder and calls the
 * tutor, which checks it (entry 32). With no lesson open, on another lesson or task, with a folder
 * that cannot be read and while the tutor answers, it is refused, 409.
 */
export async function checkLesson(id: string, lesson: number, step = 0): Promise<Entry> {
    return post(id, 'lesson/check', step > 0 ? { lesson, step } : { lesson });
}

/**
 * Skips the current task numbered step of the open lesson whose call of start_lesson is numbered
 * lesson, or the lesson whole with no step — the learner's skip —: the server writes it, which makes
 * the next task current or closes the lesson, and calls the tutor. With no lesson open, on another
 * lesson or task and while the tutor answers, it is refused, 409.
 */
export async function skipLesson(id: string, lesson: number, step = 0): Promise<Entry> {
    return post(id, 'lesson/skip', step > 0 ? { lesson, step } : { lesson });
}

/**
 * Deletes the course with the id (DECISIONS.md, entry 37): the server interrupts the tutor if it
 * answers, removes the course's container and erases its folder whole. A course that is not there
 * is CourseNotFound.
 */
export async function deleteCourse(id: string): Promise<void> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}`, { method: 'DELETE' });
    if (response.ok) {
        return;
    }
    const answer: unknown = await response.json().catch(() => null);
    throw refusalOf(response, answer, CourseNotFound);
}

/** Posts the body as JSON to the course's path and returns the entry the server wrote. */
async function post(id: string, path: string, body: unknown): Promise<Entry> {
    const response = await fetch(`/api/courses/${encodeURIComponent(id)}/${path}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
    });
    const answer: unknown = await response.json().catch(() => null);
    if (response.ok && isEntry(answer)) {
        return answer;
    }
    const said = typeof answer === 'object' && answer !== null && 'error' in answer ? String(answer.error) : '';
    const why = typeof answer === 'object' && answer !== null && 'why' in answer ? String(answer.why) : '';
    const message = said || `the server answered ${response.status}`;
    if (response.status === 404) {
        throw new CourseNotFound(message);
    }
    if (response.status === 409) {
        throw why === elsewhere
            ? new CourseElsewhere(response.status, message)
            : new TutorBusy(response.status, message, why);
    }
    throw new ServerError(response.status, message);
}

/** One window of the learner's subscription: the share used, from 0 to 1, and when it resets. */
export type Window = { name: string; used: number; resetsAt?: string };

/** How much of the learner's subscription is used, as its engine last said it. */
export type Quota = { status: string; windows: Window[] };

/**
 * What the stream of a course gives (DECISIONS.md, entry 29): an entry of the journal; the call
 * under way when the stream began, 0 for none; a piece of the message the model is writing, or the
 * whole of it so far; the share of the subscription; the state of the course's IDE (entry 35).
 * `deleted` is the course deleted (entry 37): the stream ends with it, and is not opened again.
 * `lost` is the stream broken, which the browser opens again by itself; `closed`, broken for good,
 * as for a course that is not there.
 */
export type StreamEvent =
    | { kind: 'entry'; entry: Entry }
    | { kind: 'call'; call: number }
    | { kind: 'delta'; call: number; text: string }
    | { kind: 'partial'; call: number; text: string }
    | { kind: 'quota'; quota: Quota }
    | { kind: 'ide'; ide: IDEState }
    | { kind: 'deleted' }
    | { kind: 'lost' }
    | { kind: 'closed' };

/** Watches the course with the id, giving each event to `on`; returns how to stop. */
export type Watch = (id: string, on: (event: StreamEvent) => void) => () => void;

/** EventSource.CLOSED, which Node, where the logic is tested, does not define. */
const closedState = 2;

/** What watchCourse needs of an EventSource; a test gives its own. */
export type Source = {
    addEventListener(name: string, listener: (event: Event) => void): void;
    close(): void;
    readonly readyState: number;
};

/**
 * Watches the course with the id through gradus's stream of its events. The browser comes again
 * by itself when the stream breaks, with the id of the last entry it was given, and is given what
 * it missed. An event whose data is not of its shape is passed over.
 */
export function watchCourse(
    id: string,
    on: (event: StreamEvent) => void,
    open: (url: string) => Source = (url) => new EventSource(url),
): () => void {
    const source = open(`/api/courses/${encodeURIComponent(id)}/events`);
    const listen = (name: string, take: (data: Record<string, unknown>) => StreamEvent | null) =>
        source.addEventListener(name, (event: Event) => {
            const data = parse((event as MessageEvent).data);
            const taken = data === null ? null : take(data);
            if (taken !== null) {
                on(taken);
            }
        });
    listen('entry', (data) => (isEntry(data) ? { kind: 'entry', entry: data } : null));
    listen('call', (data) => (typeof data.call === 'number' ? { kind: 'call', call: data.call } : null));
    for (const kind of ['delta', 'partial'] as const) {
        listen(kind, (data) =>
            typeof data.call === 'number' && typeof data.text === 'string'
                ? { kind, call: data.call, text: data.text }
                : null,
        );
    }
    listen('quota', (data) => (isQuota(data) ? { kind: 'quota', quota: data } : null));
    listen('ide', (data) => (isIDEState(data) ? { kind: 'ide', ide: data } : null));
    // The course is deleted: the browser would come again for a course that is not there.
    source.addEventListener('deleted', () => {
        source.close();
        on({ kind: 'deleted' });
    });
    source.addEventListener('error', () => {
        on({ kind: source.readyState === closedState ? 'closed' : 'lost' });
    });
    return () => source.close();
}

/** What the stream of the environment of a kit gives: its state, each time it changes, or null, broken for good. */
export type WatchEnvironment = (kit: string, on: (state: IDEState | null) => void) => () => void;

/**
 * Watches the state of the environment of the kit through gradus's stream of it (DECISIONS.md, entry 35),
 * which gives it when it is opened and each time a build of its image, or a run of its example, changes it;
 * returns how to stop. The stream ends once the kit is no longer one a course may take, and the browser, which comes again, is refused.
 */
export function watchEnvironment(
    kit: string,
    on: (state: IDEState | null) => void,
    open: (url: string) => Source = (url) => new EventSource(url),
): () => void {
    const source = open(`/api/environment/${encodeURIComponent(kit)}/events`);
    source.addEventListener('state', (event: Event) => {
        const data = parse((event as MessageEvent).data);
        if (isIDEState(data)) {
            on(data);
        }
    });
    source.addEventListener('error', () => {
        if (source.readyState === closedState) {
            on(null);
        }
    });
    return () => source.close();
}

function parse(data: unknown): Record<string, unknown> | null {
    if (typeof data !== 'string') {
        return null;
    }
    try {
        const value: unknown = JSON.parse(data);
        return typeof value === 'object' && value !== null && !Array.isArray(value)
            ? (value as Record<string, unknown>)
            : null;
    } catch {
        return null;
    }
}

function isEntry(value: unknown): value is Entry {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { seq, at, by, type, data } = value as Record<string, unknown>;
    return (
        typeof seq === 'number' &&
        typeof at === 'string' &&
        (by === 'learner' || by === 'model' || by === 'gradus') &&
        typeof type === 'string' &&
        typeof data === 'object' &&
        data !== null &&
        !Array.isArray(data)
    );
}

function isQuota(value: Record<string, unknown>): value is Quota {
    return (
        typeof value.status === 'string' &&
        Array.isArray(value.windows) &&
        value.windows.every((w: unknown) => {
            if (typeof w !== 'object' || w === null) {
                return false;
            }
            const { name, used, resetsAt } = w as Record<string, unknown>;
            return (
                typeof name === 'string' &&
                typeof used === 'number' &&
                (resetsAt === undefined || typeof resetsAt === 'string')
            );
        })
    );
}

/** The providers the model may be called through (DECISIONS.md, entry 27), by gradus's names of them. */
export const providers = ['claude-code', 'codex', 'openai', 'anthropic'] as const;

/** A provider the model may be called through. */
export type ProviderName = (typeof providers)[number];

/** What the model is called through: the provider, its model and, for an API, its base URL; "" for none. */
export type Choice = { provider: ProviderName; model: string; baseURL: string };

/**
 * The settings as the server gives them: the choice, whether the environment gives an API a key, and
 * the language and the theme of the interface.
 */
export type Settings = Choice & { key: boolean; language: Language; theme: Theme };

/** The server refused a choice that cannot be called: what it said, and the field to blame. */
export class ChoiceRefused extends Error {
    constructor(
        message: string,
        readonly field: string,
    ) {
        super(message);
    }
}

/** Reads the learner's settings. */
export async function getSettings(): Promise<Settings> {
    return settingsOf(await fetch('/api/settings'));
}

/**
 * Makes the choice the learner's settings: the server writes it and calls the model through it from
 * the next call on, and gives the settings back. A choice that cannot be called is refused with
 * ChoiceRefused.
 */
export async function saveSettings(choice: Choice): Promise<Settings> {
    return settingsOf(
        await fetch('/api/settings', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(choice),
        }),
    );
}

/**
 * Makes the language the one of the interface: the server writes it into the settings and gives
 * the pages and its own words in it from then on, and gives the settings back.
 */
export async function saveLanguage(language: Language): Promise<Settings> {
    return settingsOf(
        await fetch('/api/settings/language', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ language }),
        }),
    );
}

/**
 * Makes the theme the one of the interface: the server writes it into the settings, gives the pages
 * in it from then on and writes it into the IDE of every course whose container runs, and gives the
 * settings back.
 */
export async function saveTheme(theme: Theme): Promise<Settings> {
    return settingsOf(
        await fetch('/api/settings/theme', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ theme }),
        }),
    );
}

async function settingsOf(response: Response): Promise<Settings> {
    const body: unknown = await response.json().catch(() => null);
    if (response.ok && isSettings(body)) {
        return body;
    }
    const said = typeof body === 'object' && body !== null && 'error' in body ? String(body.error) : '';
    const field = typeof body === 'object' && body !== null && 'field' in body ? String(body.field) : '';
    const message = said || `the server answered ${response.status}`;
    if (response.status === 400 && field !== '') {
        throw new ChoiceRefused(message, field);
    }
    throw new ServerError(response.status, message);
}

function isSettings(value: unknown): value is Settings {
    if (typeof value !== 'object' || value === null) {
        return false;
    }
    const { provider, model, baseURL, key, language, theme } = value as Record<string, unknown>;
    return (
        providers.some((known) => known === provider) &&
        typeof model === 'string' &&
        typeof baseURL === 'string' &&
        typeof key === 'boolean' &&
        languages.some((known) => known === language) &&
        themes.some((known) => known === theme)
    );
}
