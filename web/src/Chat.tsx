// The course's chat, as the interface mockup draws it in draft/mockup/Main.dc.html: the course's
// name in a header over one column of messages — the learner's in bubbles on the right, the tutor's
// turns on the left —, the ready replies and the field of the learner's message under it. The name
// is the request until the tutor drafts a goal, then the goal's subject (DECISIONS.md, entry 28),
// and the header cuts it to one line.
//
// What happens in the course comes by its stream (DECISIONS.md, entry 29): the journal, then each
// entry as it is written, the message the model is writing piece by piece, and the share of the
// learner's subscription, which only Claude Code reports. A turn of the tutor is all that one call
// of the model said and showed, its messages and the cards of its widgets and of its lessons in the
// order of the journal (Widgets.tsx), a verdict after the tutor's words. The field, the cards' sending and the ready replies are closed
// while a call runs; a call that ended without an answer is followed by a line of what to do about
// it. The tutor's text is drawn by its Markdown (Markdown.tsx, entry 24); the learner's is text,
// its line breaks kept.
//
// The column of the conversation and its field, ChatColumn, is the chat's on the lesson's screen
// too, beside the IDE (Lesson.tsx), as draft/mockup/Course.dc.html and Lesson.dc.html draw it.
//
// Where gradus departs from the mockup by the owner's decision: the button that sends is muted
// while the field is empty or closed, as the start screen's button that starts the course is; the
// share of the subscription is a pill in the header, the one beside the lesson's tokens with the
// share alone (Tokens.tsx, entries 27 and 42), which the mockup's chat, drawn with a provider that
// reports none, has not. Once the course has a route, a link to the route in the header leads to the course's page, which
// the chat opens by itself when the call that built the first route ends (entry 32).
// At the header's end stands the menu of the course's actions, which deletes the course (entry 37), as
// on its card of the list, for a course whose goal is not confirmed too, which opens its chat alone;
// the chat leaves for the list once the course is deleted, from its menu or elsewhere.
//
// The card of a proposal of the finish (entry 34) counts and names the route as gradus gives it for
// that card; its button for a learner not ready yet opens the field with the beginning of an
// answer, as the button that changes the card of the course's goal does, and that beginning alone
// may be sent: it says that the learner is not ready.
//
// The card of a draft of a kit (entry 45) is ChatKit.tsx's. While the tutor reads and writes a kit, for
// minutes, the skeleton of its card stands under its words in place of the dots.
import {
    type FormEvent,
    type ReactNode,
    useCallback,
    useEffect,
    useId,
    useLayoutEffect,
    useReducer,
    useRef,
    useState,
} from 'react';

import './theme.css';
import './chat.css';
import {
    answerWidget,
    type Course,
    CourseNotFound,
    checkLesson,
    confirmFinish,
    confirmGoal,
    deleteCourse,
    type Entry,
    getCourse,
    getRoute,
    giveFailure,
    type IDEState,
    type KitTile,
    listKits,
    progressOf,
    type Route,
    ServerError,
    sendMessage,
    skipLesson,
    type Watch,
    watchCourse,
} from './api';
import { ChatKit, type ChatKitServer, chatKitServer } from './ChatKit';
import { CourseMenu, type DeleteCourse } from './CourseMenu';
import {
    advice,
    arranged,
    type Conversation,
    currentTask,
    empty,
    endOf,
    finishedAt,
    finishMarkOf,
    goalOf,
    type Item,
    isGiven,
    keptVerdict,
    kitMarkOf,
    lessonOf,
    markOf,
    nameOf,
    pageOf,
    proposalOf,
    reduce,
    runsOf,
} from './conversation';
import { GrownContext } from './Formula';
import { failureOf } from './failure';
import { GrowingField } from './GrowingField';
import { useText } from './i18n';
import { SendIcon, SendSmallIcon } from './icons';
import type { Failure, GiveFailure } from './KitFailure';
import { useTelling } from './KitFailure';
import type { ReadKits } from './Kits';
import { Markdown } from './Markdown';
import {
    coursePath,
    coursesPath,
    lessonPagePath,
    type Open,
    openPage,
    ownFolder,
    pagePath,
    replacePage,
} from './paths';
import { useReturns } from './returns';
import { LessonTokens } from './Tokens';
import { WaitingDots, WaitingKit } from './Waiting';
import { AnswerCard, FinishCard, GoalCard, LessonCard, PageCard, type PageOpen, VerdictCard } from './Widgets';
import { type Answer, isAnswered } from './widget';

/** The course as the screen has it: loading, read, not there, or not read. */
export type CourseState =
    | { kind: 'loading' }
    | { kind: 'ready'; course: Course }
    | { kind: 'missing' }
    | { kind: 'failed' };

/** Reads the course with the id; by default from gradus's server. */
export type Read = (id: string) => Promise<Course>;

/** Sends the learner's message to the course with the id; by default to gradus's server. */
export type Send = (id: string, text: string) => Promise<Entry>;

/** Sends the learner's answer to the widget numbered tool of the course with the id. */
export type AnswerWidget = (id: string, tool: number, answer: Answer) => Promise<Entry>;

/** Confirms the draft of the goal numbered tool of the course with the id. */
export type Confirm = (id: string, tool: number) => Promise<Entry>;

/** Reads the route of the course with the id; by default from gradus's server. */
export type ReadRoute = (id: string) => Promise<Route>;

/**
 * Hands in the solution of the lesson, by the seq of the call of start_lesson that opened it, or
 * skips it, in the course with the id — its current task, step, by its number from 1, none for a
 * lesson of no steps (DECISIONS.md, entry 40); by default to gradus's server.
 */
export type LessonAct = (id: string, lesson: number, step?: number) => Promise<Entry>;

/**
 * A text with nothing to send: blank, or only what the change of the goal, or that of a kit, opened the
 * field with, one of `amends`. The first and what the button of a proposal of the finish for a learner not ready yet opens
 * the field with — sent alone, it says that the learner is not ready, by the owner's decision when
 * the finish's screen was built — are the words of the interface, text/.
 */
const blank = (text: string, amends: string[]) =>
    text.trim() === '' || amends.some((amend) => text.trim() === amend.trim());

/** Whether the learner has written in a field of the page what is not sent yet: a card sent keeps its answer in its own. */
const holdsText = () =>
    [...document.querySelectorAll('textarea')].some(
        (field) => field.value.trim() !== '' && !field.closest('.chat-card')?.querySelector('.chat-card-sent'),
    );

/**
 * The course with the id, and what happens in it: read, then watched by its stream once it is
 * there; `lost` once the stream is broken for good. Once the stream says that the course is deleted
 * (DECISIONS.md, entry 37), or is broken for good and the course is found gone, `leave` takes the
 * screen to the list of the courses; broken for good for want of gradus's token, to its own address anew,
 * unless a text not sent would be lost.
 */
export function useCourse(id: string, read: Read, watch: Watch, leave: Open) {
    const [state, setState] = useState<CourseState>({ kind: 'loading' });
    const [conversation, dispatch] = useReducer(reduce, empty);
    const [lost, setLost] = useState(false);

    useEffect(() => {
        let current = true;
        setState({ kind: 'loading' });
        read(id).then(
            (course) => current && setState({ kind: 'ready', course }),
            (error: unknown) => current && setState({ kind: error instanceof CourseNotFound ? 'missing' : 'failed' }),
        );
        return () => {
            current = false;
        };
    }, [id, read]);

    const ready = state.kind === 'ready';
    useEffect(() => {
        if (!ready) {
            return;
        }
        return watch(id, (event) => {
            if (event.kind === 'deleted') {
                leave(coursesPath);
                return;
            }
            if (event.kind === 'closed') {
                setLost(true);
                // Broken for good, as for a course that is not there: one deleted while the stream was
                // away, its event missed, leaves too. Where gradus takes the browser's token no more
                // (entry 46), it answers the page's own address with a page that says what to open; a text not
                // sent yet would go with the page, which stays then, and says that the connection is lost.
                read(id).catch((error: unknown) => {
                    if (error instanceof CourseNotFound) {
                        leave(coursesPath);
                    } else if (error instanceof ServerError && error.status === 401 && !holdsText()) {
                        leave(window.location.pathname + window.location.search);
                    }
                });
            }
            dispatch(event);
        });
    }, [id, ready, read, watch, leave]);

    return { state, conversation, lost };
}

/**
 * The course's route as last read, with whether it is the read made when the screen came, how many
 * calls had ended after the page came when it was asked for, and how many lessons were shown; null
 * until a read has come. It is read when the screen comes, again when a call of the model ends,
 * which may have changed it, and when the tutor opens a lesson, whose node becomes the current one —
 * once the stream is live, not for each lesson of the journal it gives first —; and each time
 * `again` changes, as when the server refused what the screen asked of the route it had. A read
 * that fails keeps the last.
 */
export type RouteRead = { route: Route; first: boolean; settled: number; lessons: number; again: number };

export function useRoute(id: string, readRoute: ReadRoute, conversation: Conversation, again = 0): RouteRead | null {
    const [read, setRead] = useState<RouteRead | null>(null);
    const settled = conversation.settled;
    const lessons = conversation.live ? conversation.lessons.length : 0;
    // A finish confirmed calls no model, and fixes what its card shows: the route is read again.
    const finishes = conversation.live ? conversation.finishes.length : 0;
    useEffect(() => {
        let current = true;
        // Asked before anything happened in the course since the screen came.
        const first = settled === 0 && lessons === 0 && finishes === 0 && again === 0;
        readRoute(id).then(
            (route) => current && setRead({ route, first, settled, lessons, again }),
            () => {},
        );
        return () => {
            current = false;
        };
    }, [id, readRoute, settled, lessons, finishes, again]);
    return read;
}

/**
 * The kits as gradus lists them, read once a draft of the goal names one (DECISIONS.md, entry 41), whose card
 * says its name — one of the learner's own not confirmed too (entry 45) —, or once a kit is confirmed by its
 * card, and anew with each one confirmed; then also when the learner comes back to the page, and by `again`:
 * the learner's folder may hold other files by then; and when the course's IDE says that gradus may use its
 * kit no more, or may again, as once the kit is deleted. None until they are read, and if they could not be,
 * which `unread` says of the last read, when the card of a goal names the kit by its id, or one of the
 * learner's own by its folder. The confirmations the journal holds ask once, not one by one.
 */
function useKits(conversation: Conversation, readKits: ReadKits) {
    const [list, setList] = useState<{ kits: KitTile[]; whole: boolean; of: number }>({
        kits: [],
        whole: false,
        of: 0,
    });
    const [unread, setUnread] = useState(false);
    const [asked, setAsked] = useState(0);
    const again = useCallback(() => setAsked((n) => n + 1), []);
    const named = conversation.drafts.some((seq) => goalOf(conversation, seq)?.kit !== undefined);
    const confirmed = conversation.live ? conversation.kitsConfirmed.length : 0;
    const why = conversation.ide?.why;
    // biome-ignore lint/correctness/useExhaustiveDependencies: asked asks anew, and so does what is said of the course's kit
    useEffect(() => {
        if (!named && confirmed === 0) {
            return;
        }
        let current = true;
        readKits().then(
            ({ kits, fault }) => {
                if (current) {
                    setList({ kits, whole: fault === undefined, of: confirmed });
                    setUnread(false);
                }
            },
            () => current && setUnread(true),
        );
        return () => {
            current = false;
        };
    }, [named, confirmed, asked, why, readKits]);
    useReturns(() => {
        if (confirmed > 0) {
            again();
        }
    });
    // A list read before the last confirmation may not hold its kit yet, and one of a folder gradus could not
    // read holds none.
    const absent = (id: string) =>
        list.whole && list.of === confirmed && confirmed > 0 && !list.kits.some((kit) => kit.id === id);
    return { kits: list.kits, unread, again, absent };
}

export function Chat({
    id,
    read = getCourse,
    watch = watchCourse,
    send = sendMessage,
    answer = answerWidget,
    confirm = confirmGoal,
    readRoute = getRoute,
    open = openPage,
    check = checkLesson,
    skip = skipLesson,
    finish = confirmFinish,
    leave = replacePage,
    remove = deleteCourse,
    readKits = listKits,
    kitServer = chatKitServer,
    give = giveFailure,
}: {
    id: string;
    read?: Read;
    watch?: Watch;
    send?: Send;
    answer?: AnswerWidget;
    confirm?: Confirm;
    finish?: Confirm;
    readRoute?: ReadRoute;
    open?: Open;
    check?: LessonAct;
    skip?: LessonAct;
    leave?: Open;
    remove?: DeleteCourse;
    readKits?: ReadKits;
    kitServer?: ChatKitServer;
    give?: GiveFailure;
}) {
    const t = useText();
    const { state, conversation, lost } = useCourse(id, read, watch, leave);
    // Each refusal of the check or the skip of a lesson reads the route again: the lesson may have
    // been replaced or closed since.
    const [stale, setStale] = useState(0);
    const route = useRoute(id, readRoute, conversation, stale);

    // Whether the course had a route when the chat was opened, as the first read says: null until it
    // is known, or if it could not be read. A chat with one leads to the course's page; a chat not
    // known to have one opens the page by itself once a call of the model ends with a route
    // (DECISIONS.md, entry 32), as the call that the confirmation of the goal starts builds it.
    const [routed, setRouted] = useState<boolean | null>(null);
    useEffect(() => {
        if (route === null) {
            return;
        }
        if (route.first) {
            setRouted(route.route.nodes.length > 0);
        } else if (route.settled > 0 && routed !== true && route.route.nodes.length > 0) {
            open(coursePath(id));
        }
    }, [id, open, route, routed]);

    const ready = state.kind === 'ready';
    const title = ready ? (nameOf(conversation) ?? state.course.name) : '';

    return (
        <div className="chat">
            <header className="chat-head">
                <h1 className="chat-title">{title}</h1>
                <LessonTokens tokens={null} quota={conversation.quota} />
                {routed && (
                    <a className="chat-route" href={coursePath(id)}>
                        {t.chat.route}
                    </a>
                )}
                {ready && (
                    <CourseMenu
                        id={id}
                        name={title}
                        answering={conversation.call !== null && conversation.call !== 0}
                        remove={remove}
                        deleted={() => leave(coursesPath)}
                    />
                )}
            </header>
            <ChatColumn
                id={id}
                ready={ready}
                conversation={conversation}
                lost={lost}
                route={route?.route ?? null}
                send={send}
                answer={answer}
                confirm={confirm}
                finish={finish}
                check={check}
                skip={skip}
                stale={() => setStale((n) => n + 1)}
                readKits={readKits}
                kitServer={kitServer}
                give={give}
            >
                {state.kind === 'missing' && <p className="chat-note">{t.chat.missing}</p>}
                {state.kind === 'failed' && (
                    <p role="alert" className="chat-note">
                        {t.chat.failed}
                    </p>
                )}
            </ChatColumn>
        </div>
    );
}

/**
 * The column of the conversation and the field under it. On the chat's page it follows the window;
 * `side`, beside the lesson, it scrolls in a box of its own, drawn as draft/mockup/Course.dc.html
 * draws the chat there. `from` is the first item drawn — the lesson's screen begins at the lesson —,
 * and `children` stand over the items. `stale` is called when the server refused what the screen
 * asked of a lesson, so that the route is read again. `leaves` is the seq of the call of a lesson
 * whose card is drawn elsewhere — the lesson's screen shows its open lesson apart —, and `waitsFor`
 * an entry of the learner's written beside the column — a solution handed in from there —, 0 while
 * it is on its way, which keeps the field closed as the column's own do. `onWaiting` is told whether
 * a turn of the learner's is on its way, so that what stands beside the column closes as its own
 * cards do. `fresh` are the seqs of the first and of the last of the tutor's turns that came while the
 * column was out of sight, before the first of which that draws something a line says where they
 * begin; null, none.
 */
export function ChatColumn({
    id,
    ready,
    conversation,
    lost,
    route,
    send,
    answer,
    confirm,
    finish = confirmFinish,
    check,
    skip,
    stale,
    from = 0,
    side = false,
    leaves = null,
    waitsFor = null,
    onWaiting,
    showPage,
    fresh = null,
    readKits = listKits,
    kitServer = chatKitServer,
    give = giveFailure,
    children,
}: {
    id: string;
    ready: boolean;
    conversation: Conversation;
    lost: boolean;
    route: Route | null;
    send: Send;
    answer: AnswerWidget;
    confirm: Confirm;
    finish?: Confirm;
    check: LessonAct;
    skip: LessonAct;
    stale: () => void;
    from?: number;
    side?: boolean;
    leaves?: number | null;
    waitsFor?: number | null;
    onWaiting?: (waiting: boolean) => void;
    showPage?: (seq: number) => void;
    fresh?: { from: number; to: number } | null;
    readKits?: ReadKits;
    kitServer?: ChatKitServer;
    give?: GiveFailure;
    children?: ReactNode;
}) {
    const t = useText();
    const { kits, unread: kitsUnread, again: readKitsAgain, absent } = useKits(conversation, readKits);
    // The beginnings the cards open the field with: alone, those of a change have nothing to send.
    const amends = [t.chat.amend, t.chat.amendKit];
    const [message, setMessage] = useState('');
    // The seq of the learner's turn on its way — a message or an answer to a widget —, 0 until the
    // server has answered: the field stays closed until the stream has given it; then the
    // conversation keeps it closed until the call it started begins, or the stream says that none
    // did.
    const [sending, setSending] = useState<number | null>(null);
    // The card of a kit whose confirmation is on its way, or the failure of one being given: the server answers
    // the first once Docker has, long after the stream may have given the entry, which the field waits for alone.
    const [awaited, setAwaited] = useState<number | Failure | null>(null);
    const [failure, setFailure] = useState<string | null>(null);
    // A message whose sending failed when the server may have written it all the same: the answer
    // was lost, or was no entry. Should the stream give it, it was sent; if it came from the field,
    // the field is emptied then.
    const [unsure, setUnsure] = useState<{ after: number; text: string; field: boolean } | null>(null);
    // A second press while the message is on its way sends nothing: the state may not have been
    // drawn yet when it comes.
    const busy = useRef(false);
    // The number of the learner's last turn: the answer to an earlier one, a kit's confirmation, which waits
    // for Docker, says nothing of what is on its way by then.
    const turns = useRef(0);
    const field = useId();
    const input = useRef<HTMLTextAreaElement>(null);
    const list = useRef<HTMLDivElement>(null);
    // How many times the change of the goal, or the finish's button for a learner not ready yet,
    // was pressed: each moves the cursor to the end of the field.
    const [amended, setAmended] = useState(0);

    const written =
        awaited !== null &&
        (typeof awaited === 'number' ? conversation.kitsConfirmed.includes(awaited) : isGiven(conversation, awaited));
    const waiting =
        (sending !== null && !written && (sending === 0 || conversation.last < sending)) ||
        (waitsFor !== null && (waitsFor === 0 || conversation.last < waitsFor));
    const closed = conversation.call !== 0 || waiting || lost;
    useEffect(() => {
        onWaiting?.(waiting);
    }, [onWaiting, waiting]);
    const unavailable = closed || blank(message, amends);

    // The newest message is brought into sight, the field over it, and the one being written is
    // followed as it grows, as is the field growing with the learner's message: while the learner
    // is at the end of the conversation, not once they have scrolled back to read. Beside the lesson
    // the column scrolls in its own box, else in the window.
    const following = useRef(true);
    useEffect(() => {
        const box = side ? list.current : null;
        const track = () => {
            following.current =
                box === null
                    ? window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 48
                    : box.clientHeight + box.scrollTop >= box.scrollHeight - 48;
        };
        const target = box ?? window;
        target.addEventListener('scroll', track, { passive: true });
        return () => target.removeEventListener('scroll', track);
    }, [side]);
    const count = conversation.last;
    const growing = conversation.writing?.text.length ?? -1;
    // The end of the conversation brought into sight, while it is followed.
    const followEnd = useCallback(() => {
        if (!following.current) {
            return;
        }
        if (side) {
            list.current?.scrollTo({ top: list.current.scrollHeight });
        } else {
            window.scrollTo({ top: document.documentElement.scrollHeight });
        }
    }, [side]);
    // Followed as it is drawn, not after: the browser says of a scroll a frame later, and between a turn drawn
    // and its end brought into sight that word would find the learner short of the end, as if they had left it.
    useLayoutEffect(() => {
        if (count > 0 || growing >= 0) {
            followEnd();
        }
    }, [count, growing, followEnd]);

    useEffect(() => {
        if (
            unsure !== null &&
            conversation.items.some(
                (item) => item.kind === 'learner' && item.seq > unsure.after && item.text === unsure.text,
            )
        ) {
            setUnsure(null);
            setFailure(null);
            if (unsure.field) {
                setMessage('');
            }
        }
    }, [conversation.items, unsure]);

    useEffect(() => {
        if (amended === 0 || input.current === null) {
            return;
        }
        const end = input.current.value.length;
        input.current.focus();
        input.current.setSelectionRange(end, end);
    }, [amended]);

    /** Sends the text as the learner's message: the field's, or a ready reply's. */
    const post = async (text: string, fromField: boolean) => {
        if (closed || blank(text, amends) || busy.current) {
            return;
        }
        busy.current = true;
        turns.current++;
        setSending(0);
        setAwaited(null);
        setFailure(null);
        setUnsure(null);
        const after = conversation.last;
        try {
            const entry = await send(id, text);
            if (fromField) {
                setMessage('');
            }
            setSending(entry.seq);
        } catch (error) {
            setSending(null);
            // A refusal of the server wrote nothing; another failure may have come after the write.
            const refused = (error instanceof ServerError && error.status >= 400) || error instanceof CourseNotFound;
            if (!refused) {
                setUnsure({ after, text: text.trim(), field: fromField });
            }
            setFailure(
                failureOf(error, t, {
                    busy: t.chat.busy,
                    failed: error instanceof ServerError && error.status === 413 ? t.chat.tooLong : t.chat.sendFailed,
                }),
            );
        } finally {
            busy.current = false;
        }
    };

    const submit = (event: FormEvent) => {
        event.preventDefault();
        // The learner's own message and what answers it are followed, wherever they had scrolled to.
        following.current = true;
        void post(message, true);
    };

    /**
     * Writes an entry of the learner's that calls the tutor — an answer, a confirmation of the goal,
     * a solution handed in, a lesson skipped, the confirmation of the card of a kit or a failure of one given,
     * `what` is awaited then —: the field waits for it to be written, and then for the call it starts.
     */
    const calling = async (write: () => Promise<Entry>, what: number | Failure | null = null) => {
        const mine = ++turns.current;
        const sent = (seq: number | null) => mine === turns.current && setSending(seq);
        setSending(0);
        setAwaited(what);
        setFailure(null);
        setUnsure(null);
        try {
            const entry = await write();
            sent(entry.seq);
            return entry;
        } catch (error) {
            sent(null);
            throw error;
        }
    };
    /** Sends the answer to the widget numbered tool: a turn of the learner, which calls the tutor. */
    const answerTo = (tool: number) => (given: Answer) => calling(() => answer(id, tool, given));

    /**
     * Opens the field with the beginning, before what is typed there unless it begins so already; the
     * other beginning, if the field begins with it, gives way to it.
     */
    const begin = (beginning: string) => () => {
        if (closed) {
            return;
        }
        setMessage((text) => {
            if (text.startsWith(beginning)) {
                return text;
            }
            const beginnings = [...amends, t.chat.showKit, t.chat.notReady];
            const other = beginnings.find((each) => text.startsWith(each));
            return beginning + (other === undefined ? text : text.slice(other.length));
        });
        setAmended((n) => n + 1);
    };

    const replies = conversation.replies?.texts ?? [];
    const writing = conversation.writing !== null && conversation.writing.text !== '' ? conversation.writing : null;
    const last = conversation.items.at(-1);
    // The message being written goes into the turn of its call, or begins it.
    const writingAlone = writing !== null && !(last?.kind === 'turn' && last.call === writing.call);
    // The tutor works on a kit: the skeleton of its card is in the turn of the call, or begins it.
    const kitting = conversation.kitting !== 0 && conversation.kitting === conversation.call;
    const kittingAlone = kitting && !(last?.kind === 'turn' && last.call === conversation.kitting);
    const skeleton = kitting ? <WaitingKit key="kitting" label={t.chat.kitting} /> : null;

    // The build of an image is shown by one card: that of the kit confirmed last, while the kit in the
    // learner's folder is of its very files, which another course or their own hand may have changed.
    const latestKit = conversation.kitsConfirmed.at(-1);
    const telling = useTelling(conversation, closed, (failure) => calling(() => give(id, failure), failure));
    const kitCard = (seq: number) => {
        const card = conversation.kits[seq];
        if (card === undefined) {
            return null;
        }
        const builds =
            seq === latestKit &&
            kits.some((kit) => kit.id === card.id && kit.standing === 'ready' && kit.hash === card.hash);
        return (
            <ChatKit
                key={seq}
                course={id}
                tool={seq}
                card={card}
                mark={kitMarkOf(conversation, seq)}
                live={conversation.live}
                settled={conversation.settled}
                builds={builds}
                latest={seq === latestKit}
                unread={seq === latestKit && !builds && kitsUnread}
                absent={absent(card.id)}
                ide={conversation.ide?.kit === card.id ? ideWord(conversation.ide) : ''}
                telling={telling}
                closed={closed}
                server={kitServer}
                confirm={() => calling(() => kitServer.confirm(id, seq, card.hash), seq)}
                amend={begin(t.chat.amendKit)}
                again={begin(t.chat.showKit)}
                gone={readKitsAgain}
            />
        );
    };

    const turn = (item: Extract<Item, { kind: 'turn' }>) => {
        // The message being written is the turn's last words, seq 0, with the verdicts after it.
        const growing = writing !== null && writing.call === item.call && item === last ? writing.text : null;
        const parts = arranged(conversation, item.parts, growing).flatMap((part) => {
            if (part.kind === 'text') {
                return [
                    <Markdown
                        key={part.seq === 0 ? 'writing' : part.seq}
                        className="chat-tutor"
                        text={part.text}
                        writing={part.seq === 0}
                    />,
                ];
            }
            if (part.seq === leaves) {
                return [];
            }
            if (part.kind === 'kit') {
                return [kitCard(part.seq)];
            }
            const card = drawCard(conversation, part.seq, {
                last: conversation.last,
                closed,
                route,
                answer: answerTo(part.seq),
                confirm: () => calling(() => confirm(id, part.seq)),
                // A finish confirmed calls no model: the field does not wait for a call.
                finish: () => finish(id, part.seq),
                amend: begin(t.chat.amend),
                notReady: begin(t.chat.notReady),
                check: () => calling(() => check(id, part.seq, stepOf(route, part.seq))),
                skip: () => calling(() => skip(id, part.seq, stepOf(route, part.seq))),
                stale,
                page: (lesson, latest) => pageOpen(id, latest, lesson, route, conversation, showPage),
                kits,
            });
            return card === null ? [] : [card];
        });
        if (skeleton !== null && item === last && item.call === conversation.kitting) {
            parts.push(skeleton);
        }
        // A turn whose widgets were not shown draws nothing, not even its place in the column.
        return parts.length === 0 ? null : (
            <div key={item.seq} className="chat-turn">
                {parts}
            </div>
        );
    };

    // The mark of what is new is brought to the top of the column as it appears, so that the learner
    // reads on from where the new turns begin, not from the end: the column's own box beside the
    // lesson, the one place that marks what is new, and nothing else.
    const mark = useRef<HTMLParagraphElement>(null);
    const freshFrom = fresh?.from ?? null;
    const freshTo = fresh?.to ?? null;
    useEffect(() => {
        const line = mark.current;
        const box = list.current;
        if (freshFrom !== null && freshTo !== null && line !== null && box !== null) {
            box.scrollTop += line.getBoundingClientRect().top - box.getBoundingClientRect().top;
        }
    }, [freshFrom, freshTo]);

    const draw = (item: Item) => {
        switch (item.kind) {
            case 'learner':
                return (
                    <div key={item.seq} className="chat-learner">
                        {item.text}
                    </div>
                );
            case 'turn':
                return turn(item);
            case 'outcome':
                return (
                    <div key={item.seq} className="chat-outcome">
                        <p className="chat-advice">{advice(item.outcome, item.drafted, t.conversation)}</p>
                        {item.detail !== '' && <p className="chat-detail">{item.detail}</p>}
                    </div>
                );
        }
        return null;
    };
    // The line of what is new stands before the first of the fresh turns that draws something, a
    // sibling of its own, so that the turn stays the element it was with or without it; with none
    // drawn, there is no line.
    let marked = fresh === null;
    const items = (
        // A formula may be drawn after the words around it, and make the conversation longer.
        <GrownContext.Provider value={followEnd}>
            {children}
            {conversation.items.slice(from).flatMap((item) => {
                const drawn = draw(item);
                if (drawn === null) {
                    return [];
                }
                if (marked || fresh === null || item.kind !== 'turn' || item.seq < fresh.from || item.seq > fresh.to) {
                    return [drawn];
                }
                marked = true;
                return [
                    <p key="fresh" ref={mark} className="chat-new">
                        {t.chat.fresh}
                    </p>,
                    drawn,
                ];
            })}
            {(writingAlone || kittingAlone) && (
                <div className="chat-turn">
                    {writing !== null && writingAlone && (
                        <Markdown className="chat-tutor" text={writing.text} writing />
                    )}
                    {skeleton}
                </div>
            )}
            {writing === null && !kitting && conversation.call !== null && conversation.call !== 0 && (
                <WaitingDots label={t.chat.writing} />
            )}
            {lost && (
                <p role="alert" className="chat-note">
                    {t.chat.lost}
                </p>
            )}
        </GrownContext.Provider>
    );

    return (
        <>
            {side ? (
                <div ref={list} className="chat-messages">
                    {items}
                </div>
            ) : (
                <main className="chat-messages">{items}</main>
            )}
            {ready && (
                <div className="chat-compose">
                    {replies.length > 0 && (
                        <div className="chat-replies">
                            {replies.map((reply) => (
                                <button
                                    key={reply}
                                    type="button"
                                    className="chat-reply"
                                    aria-disabled={closed}
                                    onClick={() => void post(reply, false)}
                                >
                                    {reply}
                                </button>
                            ))}
                        </div>
                    )}
                    <form className="chat-field" onSubmit={submit}>
                        <label htmlFor={field} className="visually-hidden">
                            {t.chat.fieldLabel}
                        </label>
                        <GrowingField
                            ref={input}
                            id={field}
                            className="chat-input"
                            onResized={followEnd}
                            placeholder={t.chat.placeholder}
                            value={message}
                            readOnly={closed}
                            aria-disabled={closed}
                            onChange={(event) => setMessage(event.target.value)}
                        />
                        <button
                            type="submit"
                            className="chat-send"
                            aria-label={t.chat.send}
                            aria-disabled={unavailable}
                        >
                            {side ? <SendSmallIcon /> : <SendIcon />}
                        </button>
                    </form>
                    {failure !== null && (
                        <p role="alert" className="chat-error">
                            {failure}
                        </p>
                    )}
                </div>
            )}
        </>
    );
}

/**
 * A word for the state of a kit in the course's IDE, another one once its version or the state of its image is
 * another; the container, which comes and goes over an image that is built, does not change it.
 */
function ideWord({ state, version, startedAt }: IDEState): string {
    return ['built', 'starting', 'running', 'crashed'].includes(state)
        ? `built ${version}`
        : `${state} ${version} ${startedAt}`;
}

/** The current task of the lesson opened by the call of start_lesson numbered seq, as the route says it: 0 for a lesson of no steps, or not the open one. */
function stepOf(route: Route | null, seq: number): number {
    return route?.lesson?.seq === seq ? (route.lesson.step ?? 0) : 0;
}

/** The card of the call of a tool numbered seq, or null while it is not shown or is no card. */
function drawCard(
    conversation: Conversation,
    seq: number,
    on: {
        last: number;
        closed: boolean;
        route: Route | null;
        answer: (answer: Answer) => Promise<Entry>;
        confirm: () => Promise<Entry>;
        finish: () => Promise<Entry>;
        amend: () => void;
        notReady: () => void;
        check: () => Promise<Entry>;
        skip: () => Promise<Entry>;
        stale: () => void;
        page: (lesson: number, latest: number) => PageOpen;
        kits: KitTile[];
    },
) {
    const verdict = keptVerdict(conversation, seq);
    if (verdict !== null) {
        return <VerdictCard key={seq} verdict={verdict} runs={runsOf(conversation, verdict)} />;
    }
    const shown = conversation.widgets[seq];
    if (shown === undefined || !shown.shown || shown.widget === null) {
        return null;
    }
    if (isAnswered(shown.widget)) {
        return <AnswerCard key={seq} shown={shown} last={on.last} closed={on.closed} send={on.answer} />;
    }
    const lesson = lessonOf(conversation, seq);
    if (lesson !== null) {
        // The node's title as the route names it; a node removed since names the lesson by its task.
        const node = on.route?.nodes.find((each) => each.node === lesson.node);
        // A lesson passed or skipped is not open, though the route read before says it is.
        const end = endOf(conversation, seq);
        const open = on.route?.lesson?.seq === seq && end === 'closed' ? on.route.lesson : null;
        // Its tasks after the current one are hidden while it may be open (DECISIONS.md, entry 40): by
        // the route's progress, or, while no route is read, by the conversation's, for the last lesson
        // not ended.
        const unread = on.route === null && end === 'closed' && conversation.lessons.at(-1) === seq;
        const current = open !== null ? progressOf(open).current : unread ? currentTask(conversation, seq) : null;
        return (
            <LessonCard
                key={seq}
                lesson={lesson}
                title={node?.title ?? lesson.title}
                open={open !== null}
                current={current}
                end={end}
                last={on.last}
                closed={on.closed}
                checking={conversation.checking}
                handed={conversation.handed[seq] ?? 0}
                check={on.check}
                skip={on.skip}
                stale={on.stale}
            />
        );
    }
    const page = pageOf(conversation, seq);
    if (page !== null) {
        return <PageCard key={seq} title={page.title} open={on.page(page.lesson, page.latest)} />;
    }
    const proposal = proposalOf(conversation, seq);
    if (proposal !== null) {
        const mark = finishMarkOf(conversation, seq);
        // The nodes gradus gives for this card; until the route is read again, the route as it
        // stands, which is what a proposal not replaced shows.
        const given = on.route?.proposals.find((each) => each.tool === seq)?.nodes;
        const nodes = given ?? (mark === 'replaced' ? null : (on.route?.nodes ?? null));
        return (
            <FinishCard
                key={seq}
                proposal={proposal}
                mark={mark}
                nodes={nodes}
                at={finishedAt(conversation, seq)}
                last={on.last}
                closed={on.closed}
                confirm={on.finish}
                notReady={on.notReady}
                stale={on.stale}
            />
        );
    }
    const goal = goalOf(conversation, seq);
    if (goal === null) {
        return null;
    }
    return (
        <GoalCard
            key={seq}
            goal={goal}
            kit={goal.kit === undefined ? undefined : kitNameOf(goal.kit, on.kits)}
            mark={markOf(conversation, seq)}
            last={on.last}
            closed={on.closed}
            confirm={on.confirm}
            amend={on.amend}
        />
    );
}

/** The name of the kit with the id, or, while the kits are not read, of one of the learner's own its folder, or the id. */
function kitNameOf(id: string, kits: KitTile[]): string {
    return kits.find((kit) => kit.id === id)?.name ?? ownFolder(id) ?? id;
}

/**
 * How the card of a page opens it (DECISIONS.md, entry 35, "by the page of a lesson"): the page
 * numbered seq that stands for the card's now, the last of its title in its lesson. A page of the
 * open lesson — or of a lesson the route, not read yet, may still hold open — on the lesson's screen,
 * in its area, `show`, else the lesson's screen on it; a page of a lesson closed since, or one the page
 * cannot tell, in a tab of its own, which gradus frames as the lesson does.
 */
function pageOpen(
    id: string,
    seq: number,
    lesson: number,
    route: Route | null,
    conversation: Conversation,
    show: ((seq: number) => void) | undefined,
): PageOpen {
    const open =
        lesson !== 0 && (route === null || route.lesson?.seq === lesson) && endOf(conversation, lesson) === 'closed';
    if (!open) {
        return { href: pagePath(id, seq), newTab: true };
    }
    return show === undefined ? { href: lessonPagePath(id, seq), newTab: false } : { show: () => show(seq) };
}
