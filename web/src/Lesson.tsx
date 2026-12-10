// The lesson's screen, as the interface mockup draws it in draft/mockup/Lesson.dc.html and the boards
// of its states (DECISIONS.md, entry 35): the top line — the way back to the course's page, the
// course's name, the title of the lesson's node and the switch of the chat, which hides and shows
// the chat —; the IDE, code-server of the course's container, in the whole main area, or the card of
// its state in its place (IDE.tsx); and on the right the course's chat, from the lesson on.
//
// With no lesson open, the screen says that the tutor prepares one while a call runs — the action
// of the course's page that continues the lesson brings the learner here as it asks for one —, and
// else that no lesson is open, with that same action. The chat begins at the tutor's turn that
// opened the lesson, or after the learner's last ask for one, with the way to the whole conversation
// over it when anything is left out. Its width is the mockup's until the learner drags the separator
// beside it (ChatSeparator.tsx), by the owner's wish of 2026-12-10.
import { useCallback, useRef, useState } from 'react';

import './lesson.css';
import {
    answerWidget,
    askLesson,
    buildEnvironment,
    checkLesson,
    confirmFinish,
    confirmGoal,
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
import { fromLesson, nameOf } from './conversation';
import { type BuildEnvironment, IDE, type StartIDE } from './IDE';
import { BackLargeIcon, ChatIcon, ForwardIcon } from './icons';
import { chatPath, coursePath } from './paths';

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
    const [chatOpen, setChatOpen] = useState(true);
    // The chat's width, which the separator beside it sets (ChatSeparator.tsx).
    const body = useRef<HTMLDivElement>(null);
    const side = useRef<HTMLElement>(null);
    const chatWidth = useChatWidth(body, side, store);
    // The ask on its way, then the seq of its entry until the stream gives it: the screen says that
    // the tutor prepares the lesson from the press on, not only once the stream has said so.
    const [asking, setAsking] = useState<number | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    const busy = useRef(false);

    const ready = state.kind === 'ready';
    const name = ready ? (nameOf(conversation) ?? state.course.name) : '';
    const lesson = route?.lesson ?? null;
    const node =
        lesson === null ? null : (route?.nodes.find((each) => each.node === lesson.node)?.title ?? lesson.title);
    const from = fromLesson(conversation, lesson?.seq ?? null);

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
                <button
                    type="button"
                    className="lesson-toggle"
                    aria-pressed={chatOpen}
                    onClick={() => setChatOpen((open) => !open)}
                >
                    <ChatIcon />
                    <span>Чат</span>
                </button>
            </header>
            <div ref={body} className={chatWidth.dragging ? 'lesson-body lesson-body-dragging' : 'lesson-body'}>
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
                        <IDE id={id} state={conversation.ide} start={startIDE} build={build} />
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
                {chatOpen && <ChatSeparator row={body} state={chatWidth} />}
                {/* Hidden, not taken away: what is typed in its field stays. */}
                <aside
                    ref={side}
                    aria-label="Чат с тьютором"
                    className="chat-side"
                    hidden={!chatOpen}
                    style={chatWidth.width === null ? undefined : { flex: `0 0 ${chatWidth.width}px` }}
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
                        stale={again}
                        from={from}
                        side
                    >
                        {from > 0 && (
                            <a className="chat-whole" href={chatPath(id)}>
                                Весь разговор
                            </a>
                        )}
                    </ChatColumn>
                </aside>
            </div>
        </div>
    );
}
