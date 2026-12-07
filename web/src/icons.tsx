// The icons of the rail and of the panel, drawn as in the mockup, draft/mockup/Start.dc.html. Each
// is hidden from a screen reader: the control that holds it has the name.

/** The icon of gradus: three amber steps. */
export function LogoIcon() {
    return (
        <svg aria-hidden="true" className="icon-logo" width="24" height="24" viewBox="0 0 24 24">
            <path d="M3 20 H9 V14 H15 V8 H21" />
        </svg>
    );
}

/** A panel with an arrow out of it: what the icon of gradus becomes under the pointer and the focus. */
export function OpenPanelIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <rect x="3" y="4" width="14" height="12" rx="2.5" />
            <path d="M8 4 V16 M11.5 8 L13.5 10 L11.5 12" />
        </svg>
    );
}

/** A panel: the button that folds it. */
export function ClosePanelIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <rect x="3" y="4" width="14" height="12" rx="2.5" />
            <path d="M8 4 V16" />
        </svg>
    );
}

/** Two layers: «Мои курсы». */
export function CoursesIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M3 7 L10 3.5 L17 7 L10 10.5 Z" />
            <path d="M3 11 L10 14.5 L17 11" />
        </svg>
    );
}

/** Four tiles: «Наборы». */
export function KitsIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <rect x="3.5" y="3.5" width="5" height="5" rx="1.5" />
            <rect x="11.5" y="3.5" width="5" height="5" rx="1.5" />
            <rect x="3.5" y="11.5" width="5" height="5" rx="1.5" />
            <rect x="11.5" y="11.5" width="5" height="5" rx="1.5" />
        </svg>
    );
}
