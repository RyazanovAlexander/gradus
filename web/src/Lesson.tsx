// The lesson's screen, as the interface mockup draws it in draft/mockup/Course.dc.html, with no IDE:
// the learner writes in their own editor (DECISIONS.md, entry 31). The top line — the way back to
// the course's page, the course's name, the title of the lesson's node and the switch of the chat,
// which hides and shows the chat —; where the mockup draws the IDE, the lesson's folder; and on the
// right the course's chat, from the lesson on.
//
// By the owner's decisions of 2026-12-08: the folder is its whole path, with a button that copies
// it, a line that asks the learner to open it in their own editor and its files as the disk holds
// them, their names and sizes — read again when the screen comes, when a call of the model ends and
// when the learner comes back to the window from their editor. In the place of the mockup's
// terminal, under the folder, the runs of the lesson's last check, by the owner's decision of
// 2026-12-09: each its command and its output as the tutor was given it, and how it ended; nothing
// before the lesson is first checked, and while the tutor checks with nothing run yet, that it
// checks. With no lesson open, the screen says that the tutor prepares one while a call runs — the
// action of the course's page that continues the lesson brings the learner here as it asks for one
// —, and else that no lesson is open, with that same action. The chat begins at the tutor's turn
// that opened the lesson, or after the learner's last ask for one, with the way to the whole
// conversation over it when anything is left out.
import { useCallback, useEffect, useRef, useState } from 'react';

import './lesson.css';
import {
    answerWidget,
    askLesson,
    checkLesson,
    confirmFinish,
    confirmGoal,
    getCourse,
    getLessonFiles,
    getRoute,
    type LessonFiles,
    NoLesson,
    type OpenLesson,
    sendMessage,
    skipLesson,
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
import type { AskLesson } from './CoursePage';
import { type Conversation, exitOf, fromLesson, lastCheck, nameOf } from './conversation';
import { counted } from './graph';
import { BackLargeIcon, ChatIcon, ForwardIcon } from './icons';
import { chatPath, coursePath } from './paths';

/** Reads the files of the open lesson of the course with the id; by default from gradus's server. */
export type ReadFiles = (id: string) => Promise<LessonFiles>;

/** Puts the text on the clipboard; by default the browser's. */
export type Copy = (text: string) => Promise<void>;

// Async, so that a browser with no clipboard to write fails as a promise does, not by a throw.
const clipboard: Copy = async (text) => navigator.clipboard.writeText(text);

const sizes = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 1, useGrouping: false });

/** The size of a file in bytes as the screen says it: bytes, then kilobytes and on, one decimal. */
export function sizeOf(bytes: number): string {
    if (bytes < 1024) {
        return `${bytes} Б`;
    }
    const units = ['КБ', 'МБ', 'ГБ'];
    let value = bytes / 1024;
    let unit = 0;
    while (value >= 1024 && unit < units.length - 1) {
        value /= 1024;
        unit++;
    }
    return `${sizes.format(value)} ${units[unit]}`;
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
    readFiles = getLessonFiles,
    ask = askLesson,
    copy = clipboard,
    check = checkLesson,
    skip = skipLesson,
}: {
    id: string;
    read?: Read;
    watch?: Watch;
    send?: Send;
    answer?: AnswerWidget;
    confirm?: Confirm;
    finish?: Confirm;
    readRoute?: ReadRoute;
    readFiles?: ReadFiles;
    ask?: AskLesson;
    copy?: Copy;
    check?: LessonAct;
    skip?: LessonAct;
}) {
    const { state, conversation, lost } = useCourse(id, read, watch);
    // Each refusal of the ask for a lesson, of the check or of the skip, and each answer of the
    // folder of another lesson, reads the route again: a lesson may have been opened or closed
    // since.
    const [stale, setStale] = useState(0);
    const again = useCallback(() => setStale((n) => n + 1), []);
    const route = useRoute(id, readRoute, conversation, stale)?.route ?? null;
    const [chatOpen, setChatOpen] = useState(true);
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
            <div className="lesson-body">
                <main className="lesson-main">
                    {state.kind === 'missing' && <p className="lesson-note">Курс не найден.</p>}
                    {state.kind === 'failed' && (
                        <p role="alert" className="lesson-note">
                            Не удалось открыть курс. Обновите страницу.
                        </p>
                    )}
                    {lesson !== null ? (
                        <>
                            <Folder
                                key={lesson.seq}
                                id={id}
                                lesson={lesson}
                                settled={conversation.settled}
                                readFiles={readFiles}
                                copy={copy}
                                stale={again}
                            />
                            <Terminal conversation={conversation} lesson={lesson.seq} lost={lost} />
                        </>
                    ) : (
                        ready &&
                        route !== null &&
                        conversation.live &&
                        (preparing ? (
                            <p className="lesson-note">Тьютор готовит урок…</p>
                        ) : (
                            <section aria-label="Урок не открыт" className="lesson-closed">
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
                {/* Hidden, not taken away: what is typed in its field stays. */}
                <aside aria-label="Чат с тьютором" className="chat-side" hidden={!chatOpen}>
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

type Read_ = { kind: 'ready'; files: LessonFiles } | { kind: 'failed' } | { kind: 'loading' };

/**
 * The lesson's folder: its path, to copy and open in the learner's editor, and its files. They are
 * read when the folder is shown, again at the end of each call of the model, `settled`, and when
 * the window takes the focus back from the learner's editor. Nothing calls the model. An answer for
 * another lesson, or that none is open, says that the route the screen has is old: `stale` reads it
 * again, which shows the lesson open now.
 */
function Folder({
    id,
    lesson,
    settled,
    readFiles,
    copy,
    stale,
}: {
    id: string;
    lesson: OpenLesson;
    settled: number;
    readFiles: ReadFiles;
    copy: Copy;
    stale: () => void;
}) {
    const [files, setFiles] = useState<Read_>({ kind: 'loading' });
    const [focused, setFocused] = useState(0);
    const [copied, setCopied] = useState<'no' | 'yes' | 'failed'>('no');

    useEffect(() => {
        const again = () => setFocused((n) => n + 1);
        window.addEventListener('focus', again);
        return () => window.removeEventListener('focus', again);
    }, []);

    // biome-ignore lint/correctness/useExhaustiveDependencies: the folder is read again at the end of each call, settled, and when the window takes the focus back, focused
    useEffect(() => {
        let current = true;
        readFiles(id).then(
            (got) => {
                if (!current) {
                    return;
                }
                if (got.lesson === lesson.seq) {
                    setFiles({ kind: 'ready', files: got });
                } else {
                    stale();
                }
            },
            (error: unknown) => {
                if (!current) {
                    return;
                }
                if (error instanceof NoLesson) {
                    stale();
                } else {
                    setFiles({ kind: 'failed' });
                }
            },
        );
        return () => {
            current = false;
        };
    }, [id, lesson.seq, readFiles, settled, focused, stale]);

    useEffect(() => {
        if (copied === 'no') {
            return;
        }
        const back = setTimeout(() => setCopied('no'), 2000);
        return () => clearTimeout(back);
    }, [copied]);

    const copyPath = () => {
        copy(lesson.path).then(
            () => setCopied('yes'),
            () => setCopied('failed'),
        );
    };

    return (
        <section aria-label="Папка урока" className="lesson-folder">
            <div className="lesson-label">Папка урока</div>
            <div className="lesson-path-row">
                <code className="lesson-path">{lesson.path}</code>
                <button type="button" className="lesson-copy" onClick={copyPath}>
                    {copied === 'yes' ? 'Скопировано' : 'Скопировать путь'}
                </button>
            </div>
            <p className="lesson-hint" aria-live="polite">
                {copied === 'failed'
                    ? 'Не удалось скопировать: выделите путь и скопируйте его сами.'
                    : 'Откройте её в своём редакторе.'}
            </p>
            {files.kind === 'failed' && (
                <p role="alert" className="lesson-note">
                    Не удалось прочитать папку.
                </p>
            )}
            {files.kind === 'ready' &&
                (files.files.missing ? (
                    <p className="lesson-note">Папки нет на диске.</p>
                ) : files.files.files.length === 0 ? (
                    <p className="lesson-note">Папка пуста.</p>
                ) : (
                    <ul aria-label="Файлы урока" className="lesson-files">
                        {files.files.files.map((file) => (
                            <li key={file.path} className="lesson-file">
                                <span className="lesson-file-name">{file.path}</span>
                                <span className="lesson-file-size">{sizeOf(file.size)}</span>
                            </li>
                        ))}
                        {files.files.more > 0 && (
                            <li className="lesson-file lesson-file-more">
                                {`и ещё ${counted(files.files.more, 'файл', 'файла', 'файлов')}`}
                            </li>
                        )}
                    </ul>
                ))}
        </section>
    );
}

/**
 * The runs of the last check of the lesson opened by the call of start_lesson numbered lesson, in the
 * place of the mockup's terminal: each its command, its output as the tutor was given it — its end,
 * when it was long — and how it ended; a run still running, its command alone. Nothing before the
 * lesson is first checked; while the tutor checks with nothing run yet, that it checks. The output
 * is not coloured: that would be reading what a command says.
 */
function Terminal({ conversation, lesson, lost }: { conversation: Conversation; lesson: number; lost: boolean }) {
    const last = lastCheck(conversation, lesson);
    if (last === null) {
        return null;
    }
    const checking = !lost && conversation.checking && last.check === conversation.checks.at(-1);
    return (
        <section aria-label="Терминал" className="lesson-terminal">
            <div className="lesson-terminal-label">Терминал</div>
            {last.runs.length === 0 && checking && <p className="lesson-terminal-note">Тьютор проверяет решение…</p>}
            {last.runs.length === 0 && !checking && !lost && (
                <p className="lesson-terminal-note">Проверка ничего не запускала.</p>
            )}
            {last.runs.map((run, i) => {
                const exit = run.ran === null ? null : exitOf(run.ran);
                return (
                    // biome-ignore lint/suspicious/noArrayIndexKey: the runs of a check only grow, in the order of the journal
                    <div key={i} className="lesson-run">
                        <div className="lesson-run-command">{`$ ${run.command.join(' ')}`}</div>
                        {run.ran?.truncated && <div className="lesson-run-note">…</div>}
                        {run.ran !== null && run.ran.output !== '' && (
                            <pre className="lesson-run-output">{run.ran.output}</pre>
                        )}
                        {exit !== null && <div className="lesson-run-note">{exit}</div>}
                    </div>
                );
            })}
        </section>
    );
}
