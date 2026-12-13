// The icons of the frame, of the start screen, of the chat, of the course's page, of the list of
// the courses, of the states of the IDE and of the page of a kit, drawn as in the mockup,
// draft/mockup/. Each is hidden from a screen reader: the control that holds it, or the heading or
// the text beside it, has the name.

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

/** Two layers: the list of the courses. */
export function CoursesIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M3 7 L10 3.5 L17 7 L10 10.5 Z" />
            <path d="M3 11 L10 14.5 L17 11" />
        </svg>
    );
}

/** Four tiles: the kits. */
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

/** An arrow up: the button of the start screen that sends the request and starts the course. */
export function SendIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M10 16 V4 M5 9 L10 4 L15 9" />
        </svg>
    );
}

/** The arrow up of the button that sends in the chat beside the lesson, smaller, as Course.dc.html draws it. */
export function SendSmallIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 18 18">
            <path d="M9 14.5 V3.5 M4.5 8 L9 3.5 L13.5 8" />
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

/** A check: an answer sent, or the image of a kit built. */
export function CheckIcon() {
    return (
        <svg aria-hidden="true" className="icon-check" width="16" height="16" viewBox="0 0 16 16">
            <path d="M3 8.5 L6.5 12 L13 4.5" />
        </svg>
    );
}

/** A chevron to the left: the way back to the list of the courses, or to the kits. */
export function BackIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="16" height="16" viewBox="0 0 16 16">
            <path d="M10 3.5 L5.5 8 L10 12.5" />
        </svg>
    );
}

/** An arrow to the left, larger: the way from the lesson back to the course's page. */
export function BackLargeIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M12.5 4.5 L7 10 L12.5 15.5" />
        </svg>
    );
}

/** A bubble: the switch of the chat on the lesson, which hides and shows the chat. */
export function ChatIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="16" height="16" viewBox="0 0 16 16">
            <path d="M2.5 3.5 H13.5 V10.5 H7 L4 13 V10.5 H2.5 Z" />
        </svg>
    );
}

/** An arrow to the right: the action that continues the lesson. */
export function ForwardIcon() {
    return (
        <svg aria-hidden="true" className="icon-forward" width="18" height="18" viewBox="0 0 18 18">
            <path d="M4 9 H14 M10 5 L14 9 L10 13" />
        </svg>
    );
}

/** A check: a node of the route the learner proved by a run. */
export function ProvenIcon() {
    return (
        <svg aria-hidden="true" className="icon-node" width="18" height="18" viewBox="0 0 16 16">
            <path d="M3 8.5 L6.5 12 L13 4.5" />
        </svg>
    );
}

/** An eye: a node of the route whose solution the tutor checked by reading it. */
export function EyeIcon() {
    return (
        <svg aria-hidden="true" className="icon-node" width="18" height="18" viewBox="0 0 16 16">
            <path d="M1.5 8 C3.5 4.5 5.5 3.5 8 3.5 C10.5 3.5 12.5 4.5 14.5 8 C12.5 11.5 10.5 12.5 8 12.5 C5.5 12.5 3.5 11.5 1.5 8 Z M8 6 A2 2 0 1 0 8 10 A2 2 0 1 0 8 6 Z" />
        </svg>
    );
}

/** A speech bubble: a node of the route covered by the learner's words. */
export function SaidIcon() {
    return (
        <svg aria-hidden="true" className="icon-node" width="18" height="18" viewBox="0 0 16 16">
            <path d="M2.5 3.5 H13.5 V10.5 H7 L4 13 V10.5 H2.5 Z" />
        </svg>
    );
}

/** A plus: a node of the route the tutor added from another. */
export function AddedIcon() {
    return (
        <svg aria-hidden="true" className="icon-node" width="18" height="18" viewBox="0 0 16 16">
            <path d="M8 3 V13 M3 8 H13" />
        </svg>
    );
}

/** Lines and stops: a course with a route, on its card in the list of the courses. */
export function RoutedCourseIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M4 6 H16 M4 10 H16 M4 14 H16 M7 4 V8 M13 8 V12 M9 12 V16" />
        </svg>
    );
}

/** Bars: a course whose goal is still settled in its chat, on its card in the list of the courses. */
export function ChatCourseIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M3 16 H17 M5 16 V10 M9 16 V5 M13 16 V12 M17 16 V8" />
        </svg>
    );
}

/** A plus: the button of a new course. */
export function NewCourseIcon() {
    return (
        <svg aria-hidden="true" className="icon icon-new" width="18" height="18" viewBox="0 0 20 20">
            <path d="M10 4 V16 M4 10 H16" />
        </svg>
    );
}

/** A branching path: the route, a point of the list of the courses with no course. */
export function RoutePointIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M5.5 5 H10 V15 H14.5 M10 10 H14.5" />
            <circle cx="4" cy="5" r="1.5" />
            <circle cx="16" cy="10" r="1.5" />
            <circle cx="16" cy="15" r="1.5" />
        </svg>
    );
}

/** Angle brackets: practice, a point of the list of the courses with no course. */
export function CodePointIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M7 6 L3 10 L7 14 M13 6 L17 10 L13 14" />
        </svg>
    );
}

/** A check: the check of a solution, a point of the list of the courses with no course. */
export function CheckPointIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <path d="M4 10.5 L8 14.5 L16 5.5" />
        </svg>
    );
}

/** A laptop: the learner's machine, a point of the list of the courses with no course. */
export function MachinePointIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="20" height="20" viewBox="0 0 20 20">
            <rect x="4" y="4.5" width="12" height="8" rx="1.5" />
            <path d="M2.5 15.5 H17.5" />
        </svg>
    );
}

/** A target: the current node of the route, the open lesson's, where the learner is. */
export function CurrentIcon() {
    return (
        <svg aria-hidden="true" className="icon-node" width="18" height="18" viewBox="0 0 16 16">
            <circle cx="8" cy="8" r="5.5" />
            <circle cx="8" cy="8" r="1.5" />
        </svg>
    );
}

/** A circle with a mark of exclamation: a state of the IDE that stops it — Docker missing, a build failed, a container fallen. */
export function EnvironmentWarningIcon() {
    return (
        <svg aria-hidden="true" className="ide-mark" width="32" height="32" viewBox="0 0 32 32">
            <circle cx="16" cy="16" r="12" />
            <path d="M16 9.5 V17.5 M16 22 V22.5" />
        </svg>
    );
}

/** A box: the image of the course's container, not built yet or building. */
export function EnvironmentImageIcon() {
    return (
        <svg aria-hidden="true" className="ide-mark" width="32" height="32" viewBox="0 0 32 32">
            <path d="M5 10 L16 4.5 L27 10 V22 L16 27.5 L5 22 Z" />
            <path d="M5 10 L16 15.5 L27 10 M16 15.5 V27.5" />
        </svg>
    );
}

/** A quarter of a ring over the ring: the container starting, turning while it starts. */
export function EnvironmentStartingIcon() {
    return (
        <svg aria-hidden="true" className="ide-mark ide-mark-turning" width="32" height="32" viewBox="0 0 32 32">
            <circle cx="16" cy="16" r="11" className="ide-mark-track" />
            <path d="M16 5 A11 11 0 0 1 27 16" />
        </svg>
    );
}

// The icons of the diagram of a kit's environment.

/** A window of a browser: the lesson's page, which reaches the IDE. */
export function KitBrowserIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <rect x="2.5" y="3.5" width="15" height="13" rx="2" />
            <path d="M2.5 7.5 H17.5" />
        </svg>
    );
}

/** An arrow down: from the browser into the frames. */
export function KitArrowDownIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="12" height="22" viewBox="0 0 12 22">
            <path d="M6 1 V20 M1.5 15.5 L6 20.5 L10.5 15.5" />
        </svg>
    );
}

/** A screen: this machine. */
export function KitMachineIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <rect x="2.5" y="3.5" width="15" height="10.5" rx="2" />
            <path d="M7 17 H13 M10 14 V17" />
        </svg>
    );
}

/** A cube: Docker. */
export function KitDockerIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <path d="M10 2.5 L17 6.25 V13.75 L10 17.5 L3 13.75 V6.25 Z M3 6.25 L10 10 L17 6.25 M10 10 V17.5" />
        </svg>
    );
}

/** Three layers stacked: the course's container, the image's layers in it. */
export function KitContainerIcon() {
    return (
        <svg aria-hidden="true" className="icon kit-accent" width="18" height="18" viewBox="0 0 20 20">
            <rect x="3" y="3" width="14" height="4" rx="1.2" />
            <rect x="3" y="8" width="14" height="4" rx="1.2" />
            <rect x="3" y="13" width="14" height="4" rx="1.2" />
        </svg>
    );
}

/** A globe struck through: no network. */
export function KitNoNetworkIcon() {
    return (
        <svg aria-hidden="true" className="icon kit-accent" width="16" height="16" viewBox="0 0 20 20">
            <circle cx="10" cy="10" r="7" />
            <path d="M3 10 H17 M10 3 C7.5 6 7.5 14 10 17 M10 3 C12.5 6 12.5 14 10 17 M4 4 L16 16" />
        </svg>
    );
}

/** A lock: a root that is read only. */
export function KitLockIcon() {
    return (
        <svg aria-hidden="true" className="icon kit-accent" width="16" height="16" viewBox="0 0 20 20">
            <rect x="4.5" y="9" width="11" height="8" rx="2" />
            <path d="M7 9 V6.5 A3 3 0 0 1 13 6.5 V9" />
        </svg>
    );
}

/** A shield: no rights of root. */
export function KitShieldIcon() {
    return (
        <svg aria-hidden="true" className="icon kit-accent" width="16" height="16" viewBox="0 0 20 20">
            <path d="M10 2.5 L16 5 V9.5 C16 13.5 13.5 16 10 17.5 C6.5 16 4 13.5 4 9.5 V5 Z" />
        </svg>
    );
}

/** A window of code: the layer of the IDE. */
export function KitIDEIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <rect x="2.5" y="3.5" width="15" height="13" rx="2" />
            <path d="M8 8 L6 10 L8 12 M12 8 L14 10 L12 12" />
        </svg>
    );
}

/** A plug: the layer of the tools of the language. */
export function KitToolsIcon() {
    return (
        <svg aria-hidden="true" className="icon kit-blue" width="18" height="18" viewBox="0 0 20 20">
            <path d="M7.5 2.5 V6 M12.5 2.5 V6 M5 6 H15 V9 A5 5 0 0 1 5 9 Z M10 14 V17.5" />
        </svg>
    );
}

/** A prompt: the layer of the subject's toolchain. */
export function KitToolchainIcon() {
    return (
        <svg aria-hidden="true" className="icon kit-blue" width="18" height="18" viewBox="0 0 20 20">
            <rect x="2.5" y="3.5" width="15" height="13" rx="2" />
            <path d="M6 8 L8.5 10 L6 12 M10.5 12.5 H14" />
        </svg>
    );
}

/** Two drawers of a server: the layer of the system. */
export function KitSystemIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <rect x="3" y="3.5" width="14" height="5.5" rx="1.5" />
            <rect x="3" y="11" width="14" height="5.5" rx="1.5" />
            <path d="M6 6.25 H6.01 M6 13.75 H6.01" />
        </svg>
    );
}

/** A folder: the course's workspace. */
export function KitFolderIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <path d="M2.5 5.5 H8 L9.5 7 H17.5 V15.5 H2.5 Z" />
        </svg>
    );
}

/** A drum: the cache of the toolchain. */
export function KitCacheIcon() {
    return (
        <svg aria-hidden="true" className="icon" width="18" height="18" viewBox="0 0 20 20">
            <ellipse cx="10" cy="5" rx="6" ry="2.2" />
            <path d="M4 5 V15 C4 16.2 6.7 17.2 10 17.2 C13.3 17.2 16 16.2 16 15 V5 M4 10 C4 11.2 6.7 12.2 10 12.2 C13.3 12.2 16 11.2 16 10" />
        </svg>
    );
}

/** The steps of gradus, small: gradus on this machine. */
export function KitGradusIcon() {
    return (
        <svg aria-hidden="true" className="icon-logo" width="18" height="18" viewBox="0 0 24 24">
            <path d="M3 20 H9 V14 H15 V8 H21" />
        </svg>
    );
}
