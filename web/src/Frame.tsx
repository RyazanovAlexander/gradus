// The frame of every screen, as the interface mockup draws it (draft/mockup/README.md, "The rail and
// the panel"; DECISIONS.md, entry 25): a rail of icons on the left, each with its name as a tooltip
// on hover and on focus, which the icon of gradus opens into a panel with the same items in words.
// The screen's own content, its <main>, comes as the children.
//
// «Мои курсы» and «Наборы» have no screens yet: they are shown, take the focus and have their
// tooltips, and do nothing. Each is a button marked aria-disabled, drawn in the secondary colour,
// and becomes a link when its screen comes.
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
import { ClosePanelIcon, CoursesIcon, KitsIcon, LogoIcon, OpenPanelIcon } from './icons';

/** The items of the rail. */
type Item = 'panel' | 'courses' | 'kits';

export function Frame({ children }: { children: ReactNode }) {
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
    // The Escape that folded the panel. React moves the focus, and so shows the tooltip of
    // «Открыть панель», while that key is still on its way to the document.
    const foldingEscape = useRef<Event | null>(null);

    // One tooltip at a time: the pointer's, or else the focus's.
    const tip = dismissed ? null : (hovered ?? focused);
    const lit = (item: Item) => hovered === item || focused === item;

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
        onFocus: (event: FocusEvent<HTMLButtonElement>) => {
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
                <Panel closeButton={closeButton} onClose={toggleOnClick} onKeyDown={foldOnEscape} />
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
                        <button
                            type="button"
                            className="rail-button"
                            aria-label="Мои курсы"
                            aria-disabled="true"
                            {...tracking('courses')}
                        >
                            <CoursesIcon />
                        </button>
                        {tip === 'courses' && <Tooltip text="Мои курсы" />}
                    </div>
                    <div className="rail-item">
                        <button
                            type="button"
                            className="rail-button"
                            aria-label="Наборы"
                            aria-disabled="true"
                            {...tracking('kits')}
                        >
                            <KitsIcon />
                        </button>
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
    closeButton,
    onClose,
    onKeyDown,
}: {
    closeButton: RefObject<HTMLButtonElement | null>;
    onClose: (event: MouseEvent) => void;
    onKeyDown: (event: KeyboardEvent) => void;
}) {
    const recent = useId();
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
                <button type="button" className="panel-item" aria-disabled="true">
                    <CoursesIcon />
                    <span>Мои курсы</span>
                </button>
                <button type="button" className="panel-item" aria-disabled="true">
                    <KitsIcon />
                    <span>Наборы</span>
                </button>
            </div>
            <section className="recent" aria-labelledby={recent}>
                <h2 id={recent} className="recent-title">
                    Недавние
                </h2>
                <p className="recent-empty">Курсы появятся здесь, когда вы создадите первый.</p>
            </section>
        </nav>
    );
}
