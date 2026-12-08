// What the interface asks of gradus's server about the courses (DECISIONS.md, entry 28): to create
// one with the learner's request, and to read one. The server answers in JSON, and an error as
// {"error": "…"}.

/** A course as the server gives it: its id, the name of its folder, its name, and when it was created. */
export type Course = {
    id: string;
    name: string;
    created: string;
};

/** The server has no course with the id. */
export class CourseNotFound extends Error {}

/** The server refused or failed: its status and what it said. */
export class ServerError extends Error {
    constructor(
        readonly status: number,
        message: string,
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
