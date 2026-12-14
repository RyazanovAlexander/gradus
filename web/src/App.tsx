// The interface of gradus: the frame of the screens, with the rail and its panel, around the screen
// of the page's path (paths.ts) — the list of the courses, the page of a course, its chat and its
// lesson, which the server gives only for a course that is there, the kits built into gradus and
// the page of a kit, which the server gives only for a kit that is there, the settings of gradus, and
// the start screen at any other.
import { Chat } from './Chat';
import { CoursePage } from './CoursePage';
import { Courses } from './Courses';
import { Frame } from './Frame';
import { KitPage } from './Kit';
import { Kits } from './Kits';
import { Lesson } from './Lesson';
import { screenOf } from './paths';
import { Settings } from './Settings';
import { Start } from './Start';

export function App({ path }: { path: string }) {
    const screen = screenOf(path);
    // A screen of another course is another screen, with nothing of the one before.
    return (
        <Frame screen={screen}>
            {screen.kind === 'courses' ? (
                <Courses />
            ) : screen.kind === 'course' ? (
                <CoursePage key={screen.id} id={screen.id} />
            ) : screen.kind === 'chat' ? (
                <Chat key={screen.id} id={screen.id} />
            ) : screen.kind === 'lesson' ? (
                <Lesson key={screen.id} id={screen.id} />
            ) : screen.kind === 'kits' ? (
                <Kits />
            ) : screen.kind === 'kit' ? (
                <KitPage key={screen.id} id={screen.id} />
            ) : screen.kind === 'settings' ? (
                <Settings />
            ) : (
                <Start />
            )}
        </Frame>
    );
}
