// The frame of every screen, as the interface mockup draws it (draft/mockup/README.md, "The rail and
// the panel"; DECISIONS.md, entry 25): a rail of icons on the left, each with its name as a tooltip
// on hover and on focus, which the icon of gradus opens into a panel with the same items in words
// and the recent courses, those changed last first. The screen's own content, its <main>, comes as
// the children, and `screen` says which screen it is.
//
// The item of the courses leads to the list of the courses. It is lit on the rail on the list, on a
// course's page and on its lesson, and in the panel on the list, as the mockup draws it. The item
// of the kits leads to the kits built into gradus (DECISIONS.md, entry 36): it is lit on the rail
// on the kits and on a kit's page, and in the panel on the kits, as draft/mockup/Kits.dc.html and
// Kit.dc.html draw it.
import {
    type FocusEvent,
    type KeyboardEvent,
    type MouseEvent,
    type ReactNode,
    type RefObject,
    useEffect,
    useId,
    useRef,
    useState,
} from 'react';

import './frame.css';
import { type ListedCourse, listCourses } from './api';
import { ClosePanelIcon, CoursesIcon, KitsIcon, LogoIcon, OpenPanelIcon } from './icons';
import { coursesPath, kitsPath, openingPath, type Screen } from './paths';

/** The items of the rail. */
type Item = 'panel' | 'courses' | 'kits';

/** Reads the courses for the recent ones of the panel; by default from gradus's server. */
export type ReadCourses = () => Promise<ListedCourse[]>;

export function Frame({
    screen = { kind: 'start' },
    readCourses = listCourses,
    children,
}: {
    screen?: Screen;
    readCourses?: ReadCourses;
    children: ReactNode;
}) {
    const [open, setOpen] = useState(false);
    // The item under the pointer, and the item with a focus the browser draws a ring for: not the
    // focus a click leaves, nor the one the panel moves after a click. Each is lit, and the icon
    // of gradus under either becomes the icon of the panel.
    const [hovered, setHovered] = useState<Item | null>(null);
    const [focused, setFocused] = useState<Item | null>(null);
    // Escape hid the tooltip; the next item the pointer or the focus comes to shows it again.
    const [dismissed, setDismissed] = useState(false);
    const openButton = useRef<HTMLButtonElement>(null);
    const closeButton = useRef<HTMLButtonElement>(null);
    // The button that opened or closed the panel leaves the page with the rail or the panel, so the
    // focus goes to the one that takes its place: with the ring the browser draws for the keyboard
    // when the keyboard did it, without when the pointer did. Null on the first render: the page
    // does not take the focus by itself.
    const focusRing = useRef<boolean | null>(null);
    // The Escape that folded the panel. React moves the focus, and so shows the tooltip of the icon
    // that opens the panel, while that key is still on its way to the document.
    const foldingEscape = useRef<Event | null>(null);

    // One tooltip at a time: the pointer's, or else the focus's.
    const tip = dismissed ? null : (hovered ?? focused);
    const lit = (item: Item) => hovered === item || focused === item;
    // The item of the courses on the rail is lit on the list of the courses, on a course's page and
    // on its lesson, as the mockup draws them; the chat of a course and the start screen leave it
    // unlit.
    const inCourses = screen.kind === 'courses' || screen.kind === 'course' || screen.kind === 'lesson';
    // The item of the kits on the rail is lit on the kits and on a kit's page, as the mockup draws them.
    const inKits = screen.kind === 'kits' || screen.kind === 'kit';

    useEffect(() => {
        if (focusRing.current !== null) {
            (open ? closeButton : openButton).current?.focus({ focusVisible: focusRing.current });
        }
    }, [open]);

    // Escape hides a tooltip without moving the pointer or the focus (WCAG 1.4.13), whatever a
    // screen does with the key. A tooltip may be shown by the pointer alone, with the focus
    // elsewhere, so it listens on the document.
    useEffect(() => {
        if (tip === null) {
            return;
        }
        const hide = (event: globalThis.KeyboardEvent) => {
            if (event.key === 'Escape' && event !== foldingEscape.current) {
                setDismissed(true);
            }
        };
        document.addEventListener('keydown', hide);
        return () => document.removeEventListener('keydown', hide);
    }, [tip]);

    const toggle = (byKeyboard: boolean) => {
        focusRing.current = byKeyboard;
        setOpen((wasOpen) => !wasOpen);
        // The items leave the page with the rail or the panel, and no event says that the pointer or
        // the focus has left them.
        setHovered(null);
        setFocused(null);
        setDismissed(false);
    };

    // A click the keyboard makes, by Enter or Space, has no count of clicks: its detail is 0.
    const toggleOnClick = (event: MouseEvent) => toggle(event.detail === 0);

    // Escape folds the panel while the focus is in it; elsewhere it is left to the screen.
    const foldOnEscape = (event: KeyboardEvent) => {
        if (event.key === 'Escape') {
            foldingEscape.current = event.nativeEvent;
            toggle(true);
        }
    };

    // Leaving an item forgets it, and only it: the other may still be under the pointer or the focus.
    const forget = (item: Item) => (current: Item | null) => (current === item ? null : current);
    const tracking = (item: Item) => ({
        onMouseEnter: () => {
            setHovered(item);
            setDismissed(false);
        },
        onMouseLeave: () => setHovered(forget(item)),
        onFocus: (event: FocusEvent<HTMLElement>) => {
            if (event.currentTarget.matches(':focus-visible')) {
                setFocused(item);
                setDismissed(false);
            }
        },
        onBlur: () => setFocused(forget(item)),
    });

    return (
        <div className="frame">
            {open ? (
                <Panel
                    screen={screen}
                    readCourses={readCourses}
                    closeButton={closeButton}
                    onClose={toggleOnClick}
                    onKeyDown={foldOnEscape}
                />
            ) : (
                <nav aria-label="Разделы" className="rail">
                    <div className="rail-item rail-item-app">
                        <button
                            ref={openButton}
                            type="button"
                            className={lit('panel') ? 'rail-button active' : 'rail-button'}
                            aria-label="Открыть панель"
                            aria-expanded="false"
                            onClick={toggleOnClick}
                            {...tracking('panel')}
                        >
                            {lit('panel') ? <OpenPanelIcon /> : <LogoIcon />}
                        </button>
                        {tip === 'panel' && <Tooltip text="Открыть панель" />}
                    </div>
                    <div className="rail-item">
                        <a
                            href={coursesPath}
                            className={lit('courses') || inCourses ? 'rail-button active' : 'rail-button'}
                            aria-label="Мои курсы"
                            aria-current={screen.kind === 'courses' ? 'page' : undefined}
                            {...tracking('courses')}
                        >
                            <CoursesIcon />
                        </a>
                        {tip === 'courses' && <Tooltip text="Мои курсы" />}
                    </div>
                    <div className="rail-item">
                        <a
                            href={kitsPath}
                            className={lit('kits') || inKits ? 'rail-button active' : 'rail-button'}
                            aria-label="Наборы"
                            aria-current={screen.kind === 'kits' ? 'page' : undefined}
                            {...tracking('kits')}
                        >
                            <KitsIcon />
                        </a>
                        {tip === 'kits' && <Tooltip text="Наборы" />}
                    </div>
                </nav>
            )}
            {children}
        </div>
    );
}

// The tooltip repeats the name the button already has, so no aria-describedby points at it: a
// screen reader would say the name twice.
function Tooltip({ text }: { text: string }) {
    return (
        <div role="tooltip" className="tooltip">
            {text}
        </div>
    );
}

function Panel({
    screen,
    readCourses,
    closeButton,
    onClose,
    onKeyDown,
}: {
    screen: Screen;
    readCourses: ReadCourses;
    closeButton: RefObject<HTMLButtonElement | null>;
    onClose: (event: MouseEvent) => void;
    onKeyDown: (event: KeyboardEvent) => void;
}) {
    const onList = screen.kind === 'courses';
    const onKits = screen.kind === 'kits';
    return (
        <nav aria-label="Разделы" className="panel" onKeyDown={onKeyDown}>
            <div className="panel-head">
                <LogoIcon />
                <div className="panel-name">gradus</div>
                <button
                    ref={closeButton}
                    type="button"
                    className="panel-close"
                    aria-label="Свернуть панель"
                    aria-expanded="true"
                    onClick={onClose}
                >
                    <ClosePanelIcon />
                </button>
            </div>
            <div className="panel-items">
                <a
                    href={coursesPath}
                    className={onList ? 'panel-item current' : 'panel-item'}
                    aria-current={onList ? 'page' : undefined}
                >
                    <CoursesIcon />
                    <span>Мои курсы</span>
                </a>
                <a
                    href={kitsPath}
                    className={onKits ? 'panel-item current' : 'panel-item'}
                    aria-current={onKits ? 'page' : undefined}
                >
                    <KitsIcon />
                    <span>Наборы</span>
                </a>
            </div>
            <Recent screen={screen} readCourses={readCourses} />
        </nav>
    );
}

type Courses = { kind: 'loading' } | { kind: 'ready'; courses: ListedCourse[] } | { kind: 'failed' };

/**
 * The recent courses: every course, as the list of the courses orders them, each leading where it
 * opens; the course whose page or chat is open is the current one. The courses are read when the
 * panel opens.
 */
function Recent({ screen, readCourses }: { screen: Screen; readCourses: ReadCourses }) {
    const title = useId();
    const [courses, setCourses] = useState<Courses>({ kind: 'loading' });

    useEffect(() => {
        let current = true;
        readCourses().then(
            (read) => current && setCourses({ kind: 'ready', courses: read }),
            () => current && setCourses({ kind: 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [readCourses]);

    const open = screen.kind === 'course' || screen.kind === 'chat' || screen.kind === 'lesson' ? screen.id : null;
    const listed = courses.kind === 'ready' && courses.courses.length > 0 ? courses.courses : null;
    return (
        <section className={listed ? 'recent recent-listed' : 'recent'} aria-labelledby={title}>
            <h2 id={title} className="recent-title">
                Недавние
            </h2>
            {listed?.map((course) => (
                <a
                    key={course.id}
                    href={openingPath(course)}
                    className={course.id === open ? 'recent-course current' : 'recent-course'}
                    aria-current={course.id === open ? 'page' : undefined}
                >
                    {course.name}
                </a>
            ))}
            {courses.kind === 'ready' && listed === null && (
                <p className="recent-empty">Курсы появятся здесь, когда вы создадите первый.</p>
            )}
            {courses.kind === 'failed' && <p className="recent-empty">Не удалось загрузить курсы.</p>}
        </section>
    );
}
