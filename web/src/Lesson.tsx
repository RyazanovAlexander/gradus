// The lesson's screen, as the interface mockup draws it in draft/mockup/Lesson.dc.html and the boards
// of its states (DECISIONS.md, entry 35, the lesson in three areas the owner decided on 2026-12-13):
// the top line — the way back to the course's page, the course's name, the title of the lesson's
// node and the menu of the screen, icons with no words —; the main area, which is the lesson — its
// theory, drawn by its Markdown, and the tutor's words that opened it — or the IDE, code-server of
// the course's container, or the card of its state in its place (IDE.tsx); and on the right the
// lesson's panel, which hides, with two tabs: the lesson's tasks (Tasks.tsx), whose actions hand
// the solution in and skip the lesson, and the course's chat, from the lesson on. The menu's first
// two icons choose the main area, the next two open the panel on their tab, and the last hides and
// shows the panel; the chat's icon counts the tutor's turns that came while the chat was out of
// sight. The IDE stays in its place while the lesson is shown, so that it is not loaded again.
//
// With no lesson open, the screen says that the tutor prepares one while a call runs — the action
// of the course's page that continues the lesson brings the learner here as it asks for one —, and
// else that no lesson is open, with that same action. The chat begins at the tutor's turn that
// opened the lesson, or after the learner's last ask for one, with the way to the whole conversation
// over it when anything is left out; the card of the open lesson is not drawn in it, its tasks being
// the panel's other tab. The panel's width is the mockup's until the learner drags the separator
// beside it (ChatSeparator.tsx), by the owner's wish of 2026-12-10.
import { type ReactNode, useCallback, useEffect, useRef, useState } from 'react';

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
    getRoute,
    sendMessage,
    skipLesson,
    startIDE as startOnServer,
    TutorBusy,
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
import type { AskLesson } from './CoursePage';
import { browserStore, type Store } from './chatWidth';
import { fromLesson, nameOf, openingWords, turnsOf } from './conversation';
import { type BuildEnvironment, IDE, type StartIDE } from './IDE';
import { BackLargeIcon, ChatIcon, CodeIcon, ForwardIcon, LessonIcon, PanelIcon, TasksIcon } from './icons';
import { Markdown } from './Markdown';
import { chatPath, coursePath } from './paths';
import { Tasks } from './Tasks';

/** What the main area shows: the lesson's theory, or the IDE. */
type Main = 'lesson' | 'ide';
/** The tab of the panel: the lesson's tasks, or the chat. */
type Tab = 'tasks' | 'chat';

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
    store = browserStore(),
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
    store?: Store;
}) {
    const { state, conversation, lost } = useCourse(id, read, watch);
    // Each refusal of the ask for a lesson, of the check or of the skip reads the route again: a
    // lesson may have been opened or closed since.
    const [stale, setStale] = useState(0);
    const again = useCallback(() => setStale((n) => n + 1), []);
    const route = useRoute(id, readRoute, conversation, stale)?.route ?? null;
    const [main, setMain] = useState<Main>('ide');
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
    const turns = turnsOf(conversation);

    useEffect(() => {
        if (conversation.live && (seen === null || chatInSight)) {
            setSeen(turns);
        }
    }, [conversation.live, seen, chatInSight, turns]);
    const unread = seen === null || chatInSight ? 0 : Math.max(0, turns - seen);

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
            setFailure(
                error instanceof TutorBusy
                    ? 'Тьютор ещё отвечает: нажмите, когда он закончит.'
                    : 'Не удалось попросить урок. Попробуйте ещё раз.',
            );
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

    return (
        <div className="lesson">
            <header className="lesson-head">
                <a className="lesson-back" href={coursePath(id)} aria-label="К странице курса">
                    <BackLargeIcon />
                </a>
                <div className="lesson-names">
                    {node !== null && <div className="lesson-course">{name}</div>}
                    <h1 className="lesson-title">{node ?? name}</h1>
                </div>
                <nav className="lesson-menu" aria-label="Области урока">
                    <div className="lesson-menu-group">
                        <MenuButton
                            name="Урок"
                            pressed={lesson !== null && main === 'lesson'}
                            disabled={lesson === null}
                            onClick={() => setMain('lesson')}
                        >
                            <LessonIcon />
                        </MenuButton>
                        <MenuButton
                            name="IDE"
                            pressed={lesson !== null && main === 'ide'}
                            disabled={lesson === null}
                            onClick={() => setMain('ide')}
                        >
                            <CodeIcon />
                        </MenuButton>
                    </div>
                    <div className="lesson-menu-group">
                        <MenuButton name="Задачи" pressed={panel && tab === 'tasks'} onClick={() => show('tasks')}>
                            <TasksIcon />
                        </MenuButton>
                        <MenuButton
                            name={unread > 0 ? `Чат, новых ответов: ${unread}` : 'Чат'}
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
                        name={panel ? 'Скрыть панель' : 'Показать панель'}
                        pressed={panel}
                        onClick={() => setPanel((open) => !open)}
                    >
                        <PanelIcon />
                    </MenuButton>
                </nav>
            </header>
            <div ref={body} className={panelWidth.dragging ? 'lesson-body lesson-body-dragging' : 'lesson-body'}>
                <main className="lesson-main">
                    {state.kind === 'missing' && (
                        <div className="lesson-pane">
                            <p className="lesson-note">Курс не найден.</p>
                        </div>
                    )}
                    {state.kind === 'failed' && (
                        <div className="lesson-pane">
                            <p role="alert" className="lesson-note">
                                Не удалось открыть курс. Обновите страницу.
                            </p>
                        </div>
                    )}
                    {lesson !== null ? (
                        <>
                            {/* Hidden, not taken away, while the lesson is shown: the IDE is not loaded again. */}
                            <div className="lesson-area" hidden={main !== 'ide'}>
                                <IDE id={id} state={conversation.ide} start={startIDE} build={build} />
                            </div>
                            {main === 'lesson' && (
                                <section className="lesson-area lesson-text" aria-label="Урок">
                                    <div className="lesson-column">
                                        <div className="lesson-text-head">
                                            <div className="lesson-text-mark">Урок · текущий узел</div>
                                            <h2 className="lesson-text-title">{node ?? lesson.title}</h2>
                                        </div>
                                        <Markdown className="lesson-theory" text={lesson.theory} />
                                        {openingWords(conversation, lesson.seq).map((words, i) => (
                                            // The words of one turn never change: their place is their key.
                                            // biome-ignore lint/suspicious/noArrayIndexKey: see above
                                            <div key={i} className="lesson-words">
                                                <div className="lesson-words-label">Тьютор, при открытии урока</div>
                                                <Markdown text={words} />
                                            </div>
                                        ))}
                                    </div>
                                </section>
                            )}
                        </>
                    ) : (
                        ready &&
                        route !== null &&
                        conversation.live &&
                        (preparing ? (
                            <div className="lesson-pane">
                                <p className="lesson-note">Тьютор готовит урок…</p>
                            </div>
                        ) : (
                            <section aria-label="Урок не открыт" className="lesson-pane lesson-closed">
                                <h2 className="lesson-closed-title">Урок не открыт</h2>
                                <p className="lesson-note">Тьютор выберет следующий урок по маршруту.</p>
                                <button type="button" className="lesson-continue" onClick={() => void continueLesson()}>
                                    <span>Продолжить урок</span>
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
                    aria-label="Панель урока"
                    className="lesson-panel"
                    hidden={!panel}
                    style={panelWidth.width === null ? undefined : { flex: `0 0 ${panelWidth.width}px` }}
                >
                    <div className="lesson-tabs" role="tablist" aria-label="Панель урока">
                        <button
                            type="button"
                            role="tab"
                            className="lesson-tab"
                            aria-selected={tab === 'tasks'}
                            onClick={() => setTab('tasks')}
                        >
                            <TasksIcon />
                            <span>Задачи</span>
                        </button>
                        <button
                            type="button"
                            role="tab"
                            className="lesson-tab"
                            aria-selected={tab === 'chat'}
                            onClick={() => setTab('chat')}
                        >
                            <ChatIcon />
                            <span>Чат</span>
                            {unread > 0 && <span className="lesson-tab-unread">{unread}</span>}
                        </button>
                    </div>
                    <section role="tabpanel" aria-label="Задачи" className="lesson-tasks" hidden={tab !== 'tasks'}>
                        {lesson !== null ? (
                            <Tasks
                                key={lesson.seq}
                                lesson={lesson}
                                title={node ?? lesson.title}
                                last={conversation.last}
                                closed={conversation.call !== 0 || lost || chatWaiting}
                                checking={conversation.checking}
                                handed={conversation.handed[lesson.seq] ?? 0}
                                check={() => hand(() => check(id, lesson.seq))}
                                skip={() => hand(() => skip(id, lesson.seq))}
                                stale={again}
                            />
                        ) : (
                            <p className="lesson-note lesson-tasks-none">Урок не открыт.</p>
                        )}
                    </section>
                    <section role="tabpanel" aria-label="Чат с тьютором" className="chat-side" hidden={tab !== 'chat'}>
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
                            stale={again}
                            from={from}
                            leaves={lesson?.seq ?? null}
                            waitsFor={handing}
                            onWaiting={setChatWaiting}
                            side
                        >
                            {from > 0 && (
                                <a className="chat-whole" href={chatPath(id)}>
                                    Весь разговор
                                </a>
                            )}
                        </ChatColumn>
                    </section>
                </aside>
            </div>
        </div>
    );
}
