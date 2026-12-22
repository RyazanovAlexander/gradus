// The interface of gradus: the frame of the screens, with the rail and its panel, around the screen
// of the page's path (paths.ts) — the list of the courses, the page of a course, its chat and its
// lesson, which the server gives only for a course that is there, the kits built into gradus and
// the page of a kit, of the binary or of the learner's own, which the server gives only for a kit that is
// there, the settings of gradus, and
// the start screen at any other — in the language of the interface the page was given in, which the
// page of the settings changes for them all (i18n.tsx), and in the theme the page was given in,
// which the page of the settings changes in place (theme.ts).
import { getSettings } from './api';
import { Chat } from './Chat';
import { CoursePage } from './CoursePage';
import { Courses } from './Courses';
import { Frame } from './Frame';
import { type Language, LanguageProvider } from './i18n';
import { KitPage } from './Kit';
import { Kits } from './Kits';
import { Lesson } from './Lesson';
import { OwnKitPage } from './OwnKit';
import { ownFolder, screenOf } from './paths';
import { Settings } from './Settings';
import { Start } from './Start';
import { type ReadTheme, useRestoredTheme } from './theme';

/** Reads the theme the settings keep, from gradus's server. */
const readTheme: ReadTheme = async () => (await getSettings()).theme;

export function App({ path, language }: { path: string; language?: Language }) {
    const screen = screenOf(path);
    useRestoredTheme(readTheme);
    // A screen of another course is another screen, with nothing of the one before.
    return (
        <LanguageProvider initial={language}>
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
                    ownFolder(screen.id) === null ? (
                        <KitPage key={screen.id} id={screen.id} />
                    ) : (
                        <OwnKitPage key={screen.id} id={screen.id} />
                    )
                ) : screen.kind === 'settings' ? (
                    <Settings />
                ) : (
                    <Start />
                )}
            </Frame>
        </LanguageProvider>
    );
}
