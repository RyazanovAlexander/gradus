// The frame of every screen, as the interface mockup draws it (draft/mockup/README.md, "The rail and
// the panel"; DECISIONS.md, entry 25): a rail of icons on the left, each with its name as a tooltip
// on hover and on focus, which the icon of gradus opens into a panel with the same items in words.
// The panel opened stays open on the page its item loads, until it is folded (panel.ts).
// The panel holds no list of the courses: the owner dropped it, as the list of the courses holds
// them already (DECISIONS.md, entry 25). The screen's own content, its <main>, comes as the
// children, and `screen` says which screen it is. The rail and the panel stay where they are while
// the window scrolls the page beside them (frame.css). A lesson has neither the rail nor the panel: its
// top line and its IDE take the window from its left edge, and the arrow of that line leads back to
// the course's page (DECISIONS.md, entry 25, the owner's remark of 2026-12-13).
//
// The item of the courses leads to the list of the courses. It is lit on the rail on the list and on
// a course's page, and in the panel on the list, as the mockup draws it. The item
// of the kits leads to the kits built into gradus (DECISIONS.md, entry 36): it is lit on the rail
// on the kits and on a kit's page, and in the panel on the kits, as draft/mockup/Kits.dc.html and
// Kit.dc.html draw it. The item of the settings stands apart, at the bottom of the rail and of the
// panel, by the owner's remark of 2026-12-14 (DECISIONS.md, entry 25): it leads to the settings of
// gradus and is lit on them.
import {
    type FocusEvent,
    type KeyboardEvent,
    type MouseEvent,
    type ReactNode,
    type RefObject,
    useEffect,
    useRef,
    useState,
} from 'react';

import './theme.css';
import './frame.css';
import { useText } from './i18n';
import { ClosePanelIcon, CoursesIcon, KitsIcon, LogoIcon, OpenPanelIcon, SettingsIcon } from './icons';
import { keepOpen, readOpen } from './panel';
import { coursesPath, kitsPath, type Screen, settingsPath } from './paths';
import { browserStore, type Store } from './store';

/** The items of the rail. */
type Item = 'panel' | 'courses' | 'kits' | 'settings';

export function Frame({
    screen = { kind: 'start' },
    store = browserStore(),
    children,
}: {
    screen?: Screen;
    /** The storage that keeps whether the panel is open from one page to the next (panel.ts): the browser's by default. */
    store?: Store;
    children: ReactNode;
}) {
    const t = useText();
    // The panel is as the page before left it: each item loads a page of its own.
    const [open, setOpen] = useState(() => readOpen(store));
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
    // The item of the courses on the rail is lit on the list of the courses and on a course's page,
    // as the mockup draws them; the chat of a course and the start screen leave it unlit.
    const inCourses = screen.kind === 'courses' || screen.kind === 'course';
    // The item of the kits on the rail is lit on the kits and on a kit's page, as the mockup draws them.
    const inKits = screen.kind === 'kits' || screen.kind === 'kit';
    const inSettings = screen.kind === 'settings';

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

    // A page the browser brings back from its cache, by Back or Forward, would show the panel as it
    // was when the page was left: it reads the panel again, as the pages after it left it. The focus
    // stays where it is.
    useEffect(() => {
        const restored = (event: PageTransitionEvent) => {
            if (event.persisted) {
                focusRing.current = null;
                setOpen(readOpen(store));
            }
        };
        window.addEventListener('pageshow', restored);
        return () => window.removeEventListener('pageshow', restored);
    }, [store]);

    const toggle = (byKeyboard: boolean) => {
        const next = !open;
        focusRing.current = byKeyboard;
        setOpen(next);
        keepOpen(store, next);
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
            {screen.kind === 'lesson' ? null : open ? (
                <Panel screen={screen} closeButton={closeButton} onClose={toggleOnClick} onKeyDown={foldOnEscape} />
            ) : (
                <nav aria-label={t.frame.sections} className="rail">
                    <div className="rail-item rail-item-app">
                        <button
                            ref={openButton}
                            type="button"
                            className={lit('panel') ? 'rail-button active' : 'rail-button'}
                            aria-label={t.frame.openPanel}
                            aria-expanded="false"
                            onClick={toggleOnClick}
                            {...tracking('panel')}
                        >
                            {lit('panel') ? <OpenPanelIcon /> : <LogoIcon />}
                        </button>
                        {tip === 'panel' && <Tooltip text={t.frame.openPanel} />}
                    </div>
                    <div className="rail-item">
                        <a
                            href={coursesPath}
                            className={lit('courses') || inCourses ? 'rail-button active' : 'rail-button'}
                            aria-label={t.frame.courses}
                            aria-current={screen.kind === 'courses' ? 'page' : undefined}
                            {...tracking('courses')}
                        >
                            <CoursesIcon />
                        </a>
                        {tip === 'courses' && <Tooltip text={t.frame.courses} />}
                    </div>
                    <div className="rail-item">
                        <a
                            href={kitsPath}
                            className={lit('kits') || inKits ? 'rail-button active' : 'rail-button'}
                            aria-label={t.frame.kits}
                            aria-current={screen.kind === 'kits' ? 'page' : undefined}
                            {...tracking('kits')}
                        >
                            <KitsIcon />
                        </a>
                        {tip === 'kits' && <Tooltip text={t.frame.kits} />}
                    </div>
                    <div className="rail-item rail-item-end">
                        <a
                            href={settingsPath}
                            className={lit('settings') || inSettings ? 'rail-button active' : 'rail-button'}
                            aria-label={t.frame.settings}
                            aria-current={inSettings ? 'page' : undefined}
                            {...tracking('settings')}
                        >
                            <SettingsIcon />
                        </a>
                        {tip === 'settings' && <Tooltip text={t.frame.settings} />}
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
    closeButton,
    onClose,
    onKeyDown,
}: {
    screen: Screen;
    closeButton: RefObject<HTMLButtonElement | null>;
    onClose: (event: MouseEvent) => void;
    onKeyDown: (event: KeyboardEvent) => void;
}) {
    const t = useText();
    const onList = screen.kind === 'courses';
    const onKits = screen.kind === 'kits';
    const onSettings = screen.kind === 'settings';
    return (
        <nav aria-label={t.frame.sections} className="panel" onKeyDown={onKeyDown}>
            <div className="panel-head">
                <LogoIcon />
                <div className="panel-name">gradus</div>
                <button
                    ref={closeButton}
                    type="button"
                    className="panel-close"
                    aria-label={t.frame.closePanel}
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
                    <span>{t.frame.courses}</span>
                </a>
                <a
                    href={kitsPath}
                    className={onKits ? 'panel-item current' : 'panel-item'}
                    aria-current={onKits ? 'page' : undefined}
                >
                    <KitsIcon />
                    <span>{t.frame.kits}</span>
                </a>
            </div>
            <div className="panel-items panel-items-end">
                <a
                    href={settingsPath}
                    className={onSettings ? 'panel-item current' : 'panel-item'}
                    aria-current={onSettings ? 'page' : undefined}
                >
                    <SettingsIcon />
                    <span>{t.frame.settings}</span>
                </a>
            </div>
        </nav>
    );
}
