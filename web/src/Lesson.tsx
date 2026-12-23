// The lesson's screen, as the interface mockup draws it in draft/mockup/Lesson.dc.html and the boards
// of its states (DECISIONS.md, entry 35, the lesson in three areas the owner decided on 2026-12-13):
// the top line — the way back to the course's page, the course's name, the title of the lesson's
// node, the tokens the lesson took and the share of the subscription (Tokens.tsx) and the menu of the screen, icons with no words —; the main area, which is the lesson — its
// theory, drawn by its Markdown, and the tutor's words that opened it —, or the lesson's page, the
// tutor's own HTML in a frame of gradus's sandbox (DECISIONS.md, entry 24, "the page of a lesson"),
// or the IDE, code-server of the course's container, or the card of its state in its place
// (IDE.tsx); and on the right the lesson's panel, which hides, with two tabs: the lesson's tasks
// (Tasks.tsx), whose actions hand the solution in and skip the lesson, and the course's chat, from
// the lesson on. The menu's first group chooses the main area — the page's icon there only while
// the lesson has a page, the IDE's only while the course has its area —, the next two icons open
// the panel on their tab, and the last hides and shows the
// panel; the chat's icon counts the tutor's turns that came while the chat was out of sight. The
// page shown is the one the learner chose, or else the one made last; a page that comes chooses
// itself, but does not take the main area from what the learner looks at, and the card of a page
// in the chat opens it here. The IDE stays in its place while the lesson or the page is shown, so that it is not loaded
// again, the page while the others are, so that it keeps the step it is at, and the lesson too, so
// that the learner comes back to the lines they read, scrolled as they left them.
//
// With no lesson open, the screen says that the tutor prepares one while a call runs — the action
// of the course's page that continues the lesson brings the learner here as it asks for one —, and
// else that no lesson is open, with that same action. The chat begins at the tutor's turn that
// opened the lesson, or after the learner's last ask for one, with the way to the whole conversation
// over it when anything is left out; the card of the open lesson is not drawn in it, its tasks being
// the panel's other tab. The panel's width is the mockup's until the learner drags the separator
// beside it (ChatSeparator.tsx), by the owner's wish of 2026-12-10.
import { type ReactNode, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';

import './theme.css';
import './lesson.css';
import {
    answerWidget,
    askLesson,
    buildEnvironment,
    checkLesson,
    confirmFinish,
    confirmGoal,
    type Entry,
    getCourse,
    getIDE,
    getPaths,
    getRoute,
    giveFailure,
    type LessonPage,
    NotShown,
    putBackKit,
    sendMessage,
    showPath,
    skipLesson,
    startIDE as startOnServer,
    type Watch,
    watchCourse,
} from './api';
import {
    type AnswerWidget,
    ChatColumn,
    type Confirm,
    type LessonAct,
    type Read,
    type ReadRoute,
    type Send,
    useCourse,
    useRoute,
} from './Chat';
import { ChatSeparator, useChatWidth } from './ChatSeparator';
import { type PathLinks, PathLinksContext } from './Code';
import type { AskLesson } from './CoursePage';
import { fromLesson, isGiven, nameOf, openingWords, pageOf, turnAfter, turnsOf } from './conversation';
import { type ReadIDE, useCourseIDE } from './courseIDE';
import { failureOf } from './failure';
import { type BuildEnvironment, IDE, type StartIDE } from './IDE';
import { useText } from './i18n';
import { BackLargeIcon, ChatIcon, CodeIcon, ForwardIcon, LessonIcon, PageIcon, PanelIcon, TasksIcon } from './icons';
import { hasArea } from './ide';
import { type Failure, type GiveFailure, type PutBackKit, useTelling } from './KitFailure';
import { pathOf } from './lessonPaths';
import { Markdown } from './Markdown';
import { chatPath, coursePath, type Open, pagePath, replacePage } from './paths';
import { browserStore, type Store } from './store';
import { Tasks } from './Tasks';
import { LessonTokens } from './Tokens';
import { WaitingLesson } from './Waiting';

/** What the main area shows: the lesson's theory, its page, or the IDE. */
type Main = 'lesson' | 'page' | 'ide';
/** The tab of the panel: the lesson's tasks, or the chat. */
type Tab = 'tasks' | 'chat';

/** How long after the last entry of a burst the paths of the lesson are read again, in milliseconds. */
const READ_PATHS_AFTER = 250;

const NO_PATHS: ReadonlySet<string> = new Set();

const NO_PAGES: LessonPage[] = [];

/** The page of the lesson the address asks the screen to open on, `?page=` and the seq of its call; null for none. */
function pageAsked(): number | null {
    const asked = new URLSearchParams(window.location.search).get('page');
    return asked !== null && /^[1-9]\d*$/.test(asked) ? Number(asked) : null;
}

/** A button of the menu: an icon, its name for the reader of the screen and the pointer's hint. */
function MenuButton({
    name,
    pressed,
    disabled = false,
    onClick,
    children,
}: {
    name: string;
    pressed: boolean;
    disabled?: boolean;
    onClick: () => void;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            className="lesson-menu-button"
            aria-label={name}
            title={name}
            aria-pressed={pressed}
            aria-disabled={disabled}
            onClick={disabled ? undefined : onClick}
        >
            {children}
        </button>
    );
}

export function Lesson({
    id,
    read = getCourse,
    watch = watchCourse,
    send = sendMessage,
    answer = answerWidget,
    confirm = confirmGoal,
    finish = confirmFinish,
    readRoute = getRoute,
    ask = askLesson,
    check = checkLesson,
    skip = skipLesson,
    startIDE = startOnServer,
    build = buildEnvironment,
    putBack = putBackKit,
    give = giveFailure,
    readIDE = getIDE,
    store = browserStore(),
    readPaths = getPaths,
    showIn = showPath,
    leave = replacePage,
    page: askedPage = pageAsked(),
}: {
    id: string;
    read?: Read;
    watch?: Watch;
    send?: Send;
    answer?: AnswerWidget;
    confirm?: Confirm;
    finish?: Confirm;
    readRoute?: ReadRoute;
    ask?: AskLesson;
    check?: LessonAct;
    skip?: LessonAct;
    startIDE?: StartIDE;
    build?: BuildEnvironment;
    putBack?: PutBackKit;
    give?: GiveFailure;
    readIDE?: ReadIDE;
    store?: Store;
    readPaths?: (id: string) => Promise<string[]>;
    showIn?: (id: string, path: string) => Promise<string>;
    leave?: Open;
    /** The page of the lesson the screen opens on, by the seq of its call, as `?page=` asks; null for none. */
    page?: number | null;
}) {
    const t = useText();
    const { state, conversation, lost } = useCourse(id, read, watch, leave);
    // The IDE's state: the stream's, and what the page asks of a kit of the learner's own (courseIDE.ts).
    const { state: ideState, heed, askAnew } = useCourseIDE(id, conversation.ide, readIDE);
    const startHere = useCallback<StartIDE>((course) => heed(startIDE(course)), [heed, startIDE]);
    const buildHere = useCallback<BuildEnvironment>((kit) => heed(build(kit)), [heed, build]);
    // Each refusal of the ask for a lesson, of the check or of the skip reads the route again: a
    // lesson may have been opened or closed since.
    const [stale, setStale] = useState(0);
    const again = useCallback(() => setStale((n) => n + 1), []);
    const route = useRoute(id, readRoute, conversation, stale)?.route ?? null;
    const [main, setMain] = useState<Main>(askedPage === null ? 'ide' : 'page');
    // The page the learner chose, by the seq of its call: null for the one made last.
    const [chosen, setChosen] = useState<number | null>(askedPage);
    const [panel, setPanel] = useState(true);
    const [tab, setTab] = useState<Tab>('tasks');
    // The panel's width, which the separator beside it sets (ChatSeparator.tsx).
    const body = useRef<HTMLDivElement>(null);
    const side = useRef<HTMLElement>(null);
    const panelWidth = useChatWidth(body, side, store);
    // The ask on its way, then the seq of its entry until the stream gives it: the screen says that
    // the tutor prepares the lesson from the press on, not only once the stream has said so.
    const [asking, setAsking] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    const busy = useRef(false);
    // The solution handed in or the lesson skipped from the tasks, until the stream gives its entry:
    // the chat's field waits for the call it starts, as it does for its own cards.
    const [handing, setHanding] = useState<number | null>(null);
    // The failure of the course's kit being given from the IDE's place: the field waits for its entry alone, as
    // it does when the chat's card gives one.
    const [giving, setGiving] = useState<Failure | null>(null);
    // A turn of the learner's on its way from the chat: the tasks' actions are closed meanwhile, as
    // the chat's own cards are.
    const [chatWaiting, setChatWaiting] = useState(false);
    // The tutor's turns the learner has seen in the chat: null until the course is read live, when
    // all there is counts as seen.
    const [seen, setSeen] = useState<number | null>(null);

    const ready = state.kind === 'ready';
    const name = ready ? (nameOf(conversation) ?? state.course.name) : '';
    const lesson = route?.lesson ?? null;
    const node =
        lesson === null ? null : (route?.nodes.find((each) => each.node === lesson.node)?.title ?? lesson.title);
    const from = fromLesson(conversation, lesson?.seq ?? null);
    const chatInSight = panel && tab === 'chat';

    // The pages of the open lesson (DECISIONS.md, entry 35, "by the page of a lesson"), the route's.
    const pages = lesson?.pages ?? NO_PAGES;
    const newest = pages.reduce<LessonPage | null>(
        (last, each) => (last === null || each.seq > last.seq ? each : last),
        null,
    );
    // A page chosen that the route does not list is one replaced since, which the page of its title in
    // the route stands for, or one made since the route was read, which the conversation knows.
    const card = chosen === null || pages.some((each) => each.seq === chosen) ? null : pageOf(conversation, chosen);
    const ofCard = card !== null && card.lesson === lesson?.seq ? card : null;
    const current =
        pages.find((each) => each.seq === chosen) ??
        (ofCard === null
            ? null
            : (pages.find((each) => each.title === ofCard.title) ?? { seq: ofCard.latest, title: ofCard.title })) ??
        newest;
    // A page made since chooses itself: the one made last is shown, where the learner looks or not.
    const newestSeq = newest?.seq ?? null;
    const seenNewest = useRef(newestSeq);
    useEffect(() => {
        if (seenNewest.current !== null && newestSeq !== null && newestSeq > seenNewest.current) {
            setChosen(null);
        }
        seenNewest.current = newestSeq;
    }, [newestSeq]);
    // The page's area with no page to show — the lesson replaced, or a page asked for that is not
    // this lesson's — gives way to the IDE, once the route is read.
    useEffect(() => {
        if (main === 'page' && route !== null && current === null) {
            setMain('ide');
        }
    }, [main, route, current]);
    const lessonSeq = lesson?.seq ?? null;
    // The place the lesson's area is scrolled to. The area is hidden, not taken away, while the page or
    // the IDE is shown, but a box that is not drawn may lose its scroll — Chromium keeps it, Firefox
    // does not —: the place is kept here as the learner scrolls, and given back once the lesson is
    // shown again. A new lesson, a new area, begins at its top, as a new box does.
    const lessonArea = useRef<HTMLElement>(null);
    const lessonPlace = useRef<{ of: number; top: number } | null>(null);
    const keepPlace = useCallback(() => {
        const area = lessonArea.current;
        if (area !== null && !area.hidden && lessonSeq !== null) {
            lessonPlace.current = { of: lessonSeq, top: area.scrollTop };
        }
    }, [lessonSeq]);
    useLayoutEffect(() => {
        const area = lessonArea.current;
        const place = lessonPlace.current;
        if (main === 'lesson' && area !== null && place !== null && place.of === lessonSeq) {
            area.scrollTop = place.top;
        }
    }, [main, lessonSeq]);
    const showPage = useCallback((seq: number) => {
        setChosen(seq);
        setMain('page');
    }, []);
    const turns = turnsOf(conversation);

    useEffect(() => {
        if (conversation.live && (seen === null || chatInSight)) {
            setSeen(turns);
        }
    }, [conversation.live, seen, chatInSight, turns]);
    const unread = seen === null || chatInSight ? 0 : Math.max(0, turns - seen);
    // The turns that came while the chat was out of sight, which it marks as new once it is in sight
    // again, until it is out of sight again (by the owner's remark of 2026-12-17): the count of those
    // seen before them, and the last entry when the chat came into sight, so that a turn that comes
    // while it is in sight is no new one; null, nothing new. Taken as the sight changes, before the
    // effect above counts the new ones as seen.
    const [sightWas, setSightWas] = useState(chatInSight);
    const [newSince, setNewSince] = useState<{ after: number; last: number } | null>(null);
    if (chatInSight !== sightWas) {
        setSightWas(chatInSight);
        setNewSince(chatInSight && seen !== null && turns > seen ? { after: seen, last: conversation.last } : null);
    }
    const freshFrom = newSince === null ? null : turnAfter(conversation, newSince.after);
    const fresh = useMemo(
        () => (freshFrom === null || newSince === null ? null : { from: freshFrom, to: newSince.last }),
        [freshFrom, newSince],
    );

    // The paths of the lesson's files (DECISIONS.md, entry 35, decided on 2026-12-14): the paths the
    // course's environment shows, read while a lesson is open — again after the entries of the
    // journal, which a file the tutor wrote or a run comes with, a quarter of a second after the last
    // of a burst, when the window takes the focus back, the learner's terminal in the IDE having
    // written its own, and once the course's kit may be used again, or no longer (entry 45). A read
    // that fails keeps the paths known. The paths read, and the path that waits, are the open
    // lesson's: another lesson, or none, has none of them.
    const [known, setKnown] = useState<{ of: number; paths: ReadonlySet<string> } | null>(null);
    // biome-ignore lint/correctness/useExhaustiveDependencies: the entries of the journal, and the kit, read the paths again
    useEffect(() => {
        if (lessonSeq === null) {
            return;
        }
        let current = true;
        const load = () => {
            readPaths(id).then(
                (paths) => current && setKnown({ of: lessonSeq, paths: new Set(paths) }),
                () => {},
            );
        };
        const later = window.setTimeout(load, READ_PATHS_AFTER);
        window.addEventListener('focus', load);
        return () => {
            current = false;
            window.clearTimeout(later);
            window.removeEventListener('focus', load);
        };
    }, [id, readPaths, lessonSeq, conversation.last, ideState?.why]);

    // A path asked for while the environment did not run waits for it, the last one asked: it is
    // shown once the IDE runs, and the card of the IDE's state says so meanwhile. Only the answer to
    // the latest show counts: an earlier one that comes after it changes nothing.
    const [waiting, setWaiting] = useState<{ of: number; path: string } | null>(null);
    const asked = useRef(0);
    const showNow = useCallback(
        async (path: string, of: number) => {
            const n = ++asked.current;
            try {
                const area = await showIn(id, path);
                if (n !== asked.current) {
                    return;
                }
                if (area === 'ide') {
                    setMain('ide');
                }
                setWaiting(null);
            } catch (error) {
                if (n === asked.current) {
                    setWaiting(error instanceof NotShown ? { of, path } : null);
                }
            }
        },
        [id, showIn],
    );
    const waitingPath = waiting !== null && waiting.of === lessonSeq ? waiting.path : null;
    const ideRunning = ideState?.state === 'running';
    // A course whose goal names no kit gradus has has no container, and its lesson no IDE; a kit with
    // no web interface has the area only while the learner has something to do there (DECISIONS.md,
    // entry 41, hasArea): no area of it, no item of the menu, and no code of the lesson a link to it. A
    // kit gradus may not use now keeps it, to say so (entry 45).
    const noIDE = !hasArea(ideState);
    useEffect(() => {
        if (noIDE && main === 'ide') {
            setMain('lesson');
        }
    }, [noIDE, main]);
    useEffect(() => {
        if (ideRunning && waitingPath !== null && lessonSeq !== null) {
            void showNow(waitingPath, lessonSeq);
        }
    }, [ideRunning, waitingPath, lessonSeq, showNow]);
    const dir = lesson?.dir ?? null;
    const paths = known !== null && known.of === lessonSeq ? known.paths : NO_PATHS;
    // Of one identity while what it rests on stays: the code of the lesson, hidden or not, is not drawn again.
    const links = useMemo<PathLinks>(
        () => ({
            pathOf: (text) => (noIDE ? null : pathOf(text, dir, paths)),
            // The IDE comes into the main area at once, its state's card while it does not run.
            show: (path) => {
                if (lessonSeq === null) {
                    return;
                }
                setMain('ide');
                void showNow(path, lessonSeq);
            },
        }),
        [dir, paths, lessonSeq, showNow, noIDE],
    );

    const continueLesson = async () => {
        if (busy.current) {
            return;
        }
        busy.current = true;
        setAsking(0);
        setFailure(null);
        try {
            setAsking((await ask(id)).seq);
        } catch (error) {
            setAsking(null);
            again();
            setFailure(failureOf(error, t, { busy: t.lesson.busy, failed: t.lesson.askFailed }));
        } finally {
            busy.current = false;
        }
    };
    // Preparing: the ask on its way or not yet given by the stream, or an ask whose call runs; not
    // while the stream is lost, when what runs is not known.
    const preparing =
        !lost && ((asking !== null && (asking === 0 || conversation.last < asking)) || conversation.preparing);

    /** Writes the check or the skip of the tasks, the chat's field waiting for it. */
    const hand = async (write: () => Promise<Entry>) => {
        setHanding(0);
        setGiving(null);
        try {
            const entry = await write();
            setHanding(entry.seq);
            return entry;
        } catch (error) {
            setHanding(null);
            throw error;
        }
    };

    const show = (next: Tab) => {
        setTab(next);
        setPanel(true);
    };

    // The tutor a failure of the course's kit is given to: its answer, and the card of the mended kit, come to
    // the chat, which is opened on it.
    const waitsFor = giving !== null && isGiven(conversation, giving) ? null : handing;
    const telling = useTelling(conversation, conversation.call !== 0 || lost || chatWaiting, async (failure) => {
        const given = hand(() => give(id, failure));
        setGiving(failure);
        await given;
        show('chat');
    });

    return (
        <div className="lesson">
            <header className="lesson-head">
                <a className="lesson-back" href={coursePath(id)} aria-label={t.lesson.back}>
                    <BackLargeIcon />
                </a>
                <div className="lesson-names">
                    {node !== null && <div className="lesson-course">{name}</div>}
                    <h1 className="lesson-title">{node ?? name}</h1>
                </div>
                <LessonTokens tokens={lesson?.tokens ?? null} quota={conversation.quota} />
                <nav className="lesson-menu" aria-label={t.lesson.areas}>
                    <div className="lesson-menu-group">
                        <MenuButton
                            name={t.lesson.lesson}
                            pressed={lesson !== null && main === 'lesson'}
                            disabled={lesson === null}
                            onClick={() => setMain('lesson')}
                        >
                            <LessonIcon />
                        </MenuButton>
                        {/* No page in the lesson, no item of the menu for it (DECISIONS.md, entry 35). */}
                        {lesson !== null && current !== null && (
                            <MenuButton name={t.lesson.page} pressed={main === 'page'} onClick={() => setMain('page')}>
                                <PageIcon />
                            </MenuButton>
                        )}
                        {!noIDE && (
                            <MenuButton
                                name="IDE"
                                pressed={lesson !== null && main === 'ide'}
                                disabled={lesson === null}
                                onClick={() => setMain('ide')}
                            >
                                <CodeIcon />
                            </MenuButton>
                        )}
                    </div>
                    <div className="lesson-menu-group">
                        <MenuButton
                            name={t.lesson.tasks}
                            pressed={panel && tab === 'tasks'}
                            onClick={() => show('tasks')}
                        >
                            <TasksIcon />
                        </MenuButton>
                        <MenuButton
                            name={unread > 0 ? t.lesson.unread(unread) : t.lesson.chat}
                            pressed={chatInSight}
                            onClick={() => show('chat')}
                        >
                            <ChatIcon />
                            {unread > 0 && (
                                <span className="lesson-unread" aria-hidden="true">
                                    {unread}
                                </span>
                            )}
                        </MenuButton>
                    </div>
                    <MenuButton
                        name={panel ? t.lesson.hidePanel : t.lesson.showPanel}
                        pressed={panel}
                        onClick={() => setPanel((open) => !open)}
                    >
                        <PanelIcon />
                    </MenuButton>
                </nav>
            </header>
            <PathLinksContext.Provider value={links}>
                <div ref={body} className={panelWidth.dragging ? 'lesson-body lesson-body-dragging' : 'lesson-body'}>
                    <main className="lesson-main">
                        {state.kind === 'missing' && (
                            <div className="lesson-pane">
                                <p className="lesson-note">{t.lesson.missing}</p>
                            </div>
                        )}
                        {state.kind === 'failed' && (
                            <div className="lesson-pane">
                                <p role="alert" className="lesson-note">
                                    {t.lesson.failed}
                                </p>
                            </div>
                        )}
                        {lesson !== null ? (
                            <>
                                {/* Hidden, not taken away, while the lesson is shown: the IDE is not loaded again. */}
                                {!noIDE && (
                                    <div className="lesson-area" hidden={main !== 'ide'}>
                                        <IDE
                                            id={id}
                                            state={ideState}
                                            start={startHere}
                                            build={buildHere}
                                            putBack={putBack}
                                            telling={telling}
                                            refused={askAnew}
                                            waiting={waitingPath}
                                        />
                                    </div>
                                )}
                                {/* Hidden too, not taken away: the page keeps the step it is at. */}
                                {current !== null && (
                                    <section
                                        className="lesson-area lesson-page"
                                        aria-label={t.lesson.pageLabel}
                                        hidden={main !== 'page'}
                                    >
                                        <div className="lesson-page-head">
                                            <h2 className="lesson-page-title">{current.title}</h2>
                                            {pages.length > 1 && (
                                                <fieldset className="lesson-page-choice" aria-label={t.lesson.pages}>
                                                    {pages.map((each) => (
                                                        <button
                                                            key={each.seq}
                                                            type="button"
                                                            className="lesson-page-chip"
                                                            aria-pressed={each.seq === current.seq}
                                                            onClick={() => setChosen(each.seq)}
                                                        >
                                                            {each.title}
                                                        </button>
                                                    ))}
                                                </fieldset>
                                            )}
                                        </div>
                                        <iframe
                                            key={current.seq}
                                            className="lesson-page-frame"
                                            src={pagePath(id, current.seq)}
                                            title={current.title}
                                            sandbox="allow-scripts"
                                            referrerPolicy="no-referrer"
                                        />
                                    </section>
                                )}
                                {/* Hidden too, not taken away: the lesson keeps the place it is scrolled to. */}
                                <section
                                    key={lesson.seq}
                                    ref={lessonArea}
                                    onScroll={keepPlace}
                                    className="lesson-area lesson-text"
                                    aria-label={t.lesson.lesson}
                                    hidden={main !== 'lesson'}
                                >
                                    <div className="lesson-column">
                                        <div className="lesson-text-head">
                                            <div className="lesson-text-mark">{t.lesson.mark}</div>
                                            <h2 className="lesson-text-title">{node ?? lesson.title}</h2>
                                        </div>
                                        <Markdown className="lesson-theory" text={lesson.theory} />
                                        {openingWords(conversation, lesson.seq).map((words, i) => (
                                            // The words of one turn never change: their place is their key.
                                            // biome-ignore lint/suspicious/noArrayIndexKey: see above
                                            <div key={i} className="lesson-words">
                                                <div className="lesson-words-label">{t.lesson.opening}</div>
                                                <Markdown text={words} />
                                            </div>
                                        ))}
                                    </div>
                                </section>
                            </>
                        ) : (
                            ready &&
                            route !== null &&
                            conversation.live &&
                            (preparing ? (
                                <div className="lesson-pane">
                                    <WaitingLesson label={t.lesson.preparing} />
                                </div>
                            ) : (
                                <section aria-label={t.lesson.notOpen} className="lesson-pane lesson-closed">
                                    <h2 className="lesson-closed-title">{t.lesson.notOpen}</h2>
                                    <p className="lesson-note">{t.lesson.tutorChooses}</p>
                                    <button
                                        type="button"
                                        className="lesson-continue"
                                        onClick={() => void continueLesson()}
                                    >
                                        <span>{t.lesson.continue}</span>
                                        <ForwardIcon />
                                    </button>
                                    {failure !== null && (
                                        <p role="alert" className="lesson-failure">
                                            {failure}
                                        </p>
                                    )}
                                </section>
                            ))
                        )}
                    </main>
                    {panel && <ChatSeparator row={body} state={panelWidth} />}
                    {/* Hidden, not taken away: what is typed in the chat's field stays. */}
                    <aside
                        ref={side}
                        aria-label={t.lesson.panel}
                        className="lesson-panel"
                        hidden={!panel}
                        style={panelWidth.width === null ? undefined : { flex: `0 0 ${panelWidth.width}px` }}
                    >
                        <div className="lesson-tabs" role="tablist" aria-label={t.lesson.panel}>
                            <button
                                type="button"
                                role="tab"
                                className="lesson-tab"
                                aria-selected={tab === 'tasks'}
                                onClick={() => setTab('tasks')}
                            >
                                <TasksIcon />
                                <span>{t.lesson.tasks}</span>
                            </button>
                            <button
                                type="button"
                                role="tab"
                                className="lesson-tab"
                                aria-selected={tab === 'chat'}
                                onClick={() => setTab('chat')}
                            >
                                <ChatIcon />
                                <span>{t.lesson.chat}</span>
                                {unread > 0 && <span className="lesson-tab-unread">{unread}</span>}
                            </button>
                        </div>
                        <section
                            role="tabpanel"
                            aria-label={t.lesson.tasks}
                            className="lesson-tasks"
                            hidden={tab !== 'tasks'}
                        >
                            {lesson !== null ? (
                                <Tasks
                                    key={lesson.seq}
                                    lesson={lesson}
                                    title={node ?? lesson.title}
                                    last={conversation.last}
                                    closed={conversation.call !== 0 || lost || chatWaiting}
                                    checking={conversation.checking}
                                    handed={conversation.handed[lesson.seq] ?? 0}
                                    check={() => hand(() => check(id, lesson.seq, lesson.step ?? 0))}
                                    skip={() => hand(() => skip(id, lesson.seq, lesson.step ?? 0))}
                                    stale={again}
                                />
                            ) : (
                                <p className="lesson-note lesson-tasks-none">{t.lesson.notOpenShort}</p>
                            )}
                        </section>
                        <section
                            role="tabpanel"
                            aria-label={t.lesson.chatLabel}
                            className="chat-side"
                            hidden={tab !== 'chat'}
                        >
                            <ChatColumn
                                id={id}
                                ready={ready}
                                conversation={conversation}
                                lost={lost}
                                route={route}
                                send={send}
                                answer={answer}
                                confirm={confirm}
                                finish={finish}
                                check={check}
                                skip={skip}
                                give={give}
                                stale={again}
                                from={from}
                                leaves={lesson?.seq ?? null}
                                waitsFor={waitsFor}
                                onWaiting={setChatWaiting}
                                showPage={showPage}
                                fresh={fresh}
                                side
                            >
                                {from > 0 && (
                                    <a className="chat-whole" href={chatPath(id)}>
                                        {t.lesson.whole}
                                    </a>
                                )}
                            </ChatColumn>
                        </section>
                    </aside>
                </div>
            </PathLinksContext.Provider>
        </div>
    );
}
