// The icons of the frame, of the start screen and of the chat, drawn as in the mockup, draft/mockup/. Each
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

/** An arrow up: «Начать курс», the button that sends the request. */
export function SendIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M10 16 V4 M5 9 L10 4 L15 9" />
        </svg>
    );
}

/** An arrow up and to the right: an example of a request, which goes into the field. */
export function ExampleIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 18 18">
            <path d="M5 13 L13 5 M7 5 H13 V11" />
        </svg>
    );
}

/** A check: an answer sent. */
export function CheckIcon() {
    return (
        <svg aria-hidden="true" className="icon-check" width="16" height="16" viewBox="0 0 16 16">
            <path d="M3 8.5 L6.5 12 L13 4.5" />
        </svg>
    );
}
