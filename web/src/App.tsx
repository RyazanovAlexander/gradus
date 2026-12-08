// The interface of gradus: the frame of the screens, with the rail and its panel, around the screen
// of the page's path — the chat of a course at /courses/{id}, which the server gives only for a
// course that is there, and the start screen at any other.
import { Chat } from './Chat';
import { Frame } from './Frame';
import { Start } from './Start';

const coursePath = /^\/courses\/([^/]+)$/;

/** The id of the course whose chat is at the path, or null for a path of no course. */
export function courseOf(path: string): string | null {
    const id = coursePath.exec(path)?.[1];
    if (id === undefined) {
        return null;
    }
    try {
        return decodeURIComponent(id);
    } catch {
        return null;
    }
}

export function App({ path }: { path: string }) {
    const course = courseOf(path);
    // A chat of another course is another chat, with nothing of the one before.
    return <Frame>{course === null ? <Start /> : <Chat key={course} id={course} />}</Frame>;
}
