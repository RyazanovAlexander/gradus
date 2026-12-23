// What the learner does about a failure of a kit of their own (DECISIONS.md, entry 45), where they see it: gives
// it to the tutor of the course, which mends the kit, or puts the earlier version of the kit back, whose image
// is there still. A build that failed, with all three actions, is one part, BuildFailed, of the card of the
// chat and the page of the kit (KitBuild.tsx) and of the IDE's place (IDE.tsx); that of an example that did not
// pass is KitCheck.tsx's. Nothing here is done without the learner's action.
import { type ReactNode, useEffect, useId, useLayoutEffect, useRef, useState } from 'react';

import './theme.css';
import './chat.css';
import './ide.css';
import './kitCard.css';
import { type Entry, type IDEState, ServerError, type Started } from './api';
import { Output } from './Building';
import { type Conversation, isGiven, type KitFailure, sameFailure, writesKits } from './conversation';
import { useAction } from './environment';
import { failureOf } from './failure';
import { type Text, useText } from './i18n';
import { failedOf } from './ide';

/** Gives the failure to the tutor of the course with the id; by default on gradus's server. */
export type GiveFailure = (
    id: string,
    failure: { kit: string; hash: string; stage: 'build' | 'example' },
) => Promise<Entry>;

/** Puts the version of the kit whose files have the hash back in the place of the one it `replaces`. */
export type PutBackKit = (id: string, hash: string, replaces: string) => Promise<IDEState>;

/** A failure as the page has it, of the two stages gradus takes. */
export type Failure = KitFailure & { stage: 'build' | 'example' };

/**
 * The tutor of a course, to whom a failure of a kit is given: whether it has one already; how one is given,
 * which is done once the tutor has it; whether the learner's turn may not be taken now; and how many calls of
 * the model ended, each of which may have been what a failure was refused for.
 */
export type Telling = {
    given: (failure: Failure) => boolean;
    give: (failure: Failure) => Promise<void>;
    closed: boolean;
    settled: number;
};

/**
 * The tutor of the course of the conversation, or null where it does not write kits: no failure is given to it.
 * `send` writes the learner's turn. A failure the server says the tutor has is held as given until the journal
 * says so itself, which it may be about to.
 */
export function useTelling(
    conversation: Conversation,
    closed: boolean,
    send: (failure: Failure) => Promise<unknown>,
): Telling | null {
    const [said, setSaid] = useState<Failure | null>(null);
    const told = said !== null && isGiven(conversation, said);
    useEffect(() => {
        if (told) {
            setSaid(null);
        }
    }, [told]);
    if (!writesKits(conversation)) {
        return null;
    }
    return {
        given: (failure) => isGiven(conversation, failure) || (said !== null && sameFailure(said, failure)),
        give: async (failure) => {
            try {
                await send(failure);
            } catch (error) {
                if (!(error instanceof ServerError && error.why === 'given')) {
                    throw error;
                }
                setSaid(failure);
            }
        },
        closed,
        settled: conversation.settled,
    };
}

/**
 * The failure of the build of the kit by the state of its image, or null where there is none to give: Docker
 * said no code of a step, so the build did not fail by the kit's own fault.
 */
export function buildFailureOf(kit: string, image: IDEState): Failure | null {
    const { state, version, startedAt, exitCode } = image;
    if (state !== 'failed' || version === undefined || startedAt === undefined || !exitCode) {
        return null;
    }
    return { kit, hash: version, stage: 'build', at: startedAt };
}

/** The failure of the example of the kit by the state of its environment, its output there or not, or null. */
export function exampleFailureOf(kit: string, { version, example }: IDEState): Failure | null {
    if (
        version === undefined ||
        example?.at === undefined ||
        !['failed', 'timeout', 'no-start'].includes(example.state)
    ) {
        return null;
    }
    return { kit, hash: version, stage: 'example', at: example.at };
}

/** What is said of a failure that could not be given, in the words given. */
export const giveFailedOf = (t: Text) => (error: unknown) =>
    failureOf(error, t, { busy: t.kitFailure.busy, failed: t.kitFailure.giveFailed });

/** The learner's action that gives a failure: filled where it is the main one there. */
export function GiveButton({
    filled = false,
    muted,
    onClick,
}: {
    filled?: boolean;
    muted: boolean;
    onClick: () => Promise<void>;
}) {
    const t = useText();
    return (
        <button
            type="button"
            className={filled ? 'ide-action' : 'chat-card-button'}
            aria-disabled={muted}
            onClick={muted ? undefined : () => void onClick()}
        >
            {t.kitFailure.give}
        </button>
    );
}

/** What a failed build asks of gradus's server, of the kit with the id. */
export type BuildFailedServer = {
    build: (id: string) => Promise<Started>;
    putBack: PutBackKit;
};

/**
 * The build of the kit that failed: where it stopped with its last lines, and the learner's actions, one at a
 * time — to give it to the tutor, where there is one, to build again, and to put the earlier version back,
 * where one is there. `onState` is given the state a build begun answers with, `onReturned` that of the version
 * put back; `onRefused` is told that the kit, or the failure, is another by now.
 */
export function BuildFailed(props: {
    kit: string;
    image: IDEState;
    telling: Telling | null;
    server: BuildFailedServer;
    onState: (state: IDEState) => void;
    onReturned: (state: IDEState) => void;
    onRefused: () => void;
}) {
    // Another build that failed has a second step of its own, not one opened over the build before it.
    return <Failed key={`${props.image.version} ${props.image.startedAt}`} {...props} />;
}

function Failed({ kit, image, telling, server, onState, onReturned, onRefused }: Parameters<typeof BuildFailed>[0]) {
    const t = useText();
    const failure = buildFailureOf(kit, image);
    const given = failure !== null && (telling?.given(failure) ?? false);
    const gives = failure !== null && telling !== null && !given;
    const { press, busy, failure: failed } = useAction(`${given} ${telling?.settled}`, onState, onRefused);
    const build = press(async () => (await server.build(kit)).state, t.ide.buildFailed);
    const { said, lines } = failedOf(image, t.ide);
    const { previous, version } = image;
    return (
        <>
            <p className="ide-text">{said}</p>
            <Output lines={lines} label={null} />
            {(gives || given) && <p className="ide-text">{given ? t.kitFailure.given : t.kitFailure.buildNote}</p>}
            <PutBack
                there={previous !== undefined && version !== undefined}
                busy={busy}
                putBack={press(async () => {
                    onReturned(await server.putBack(kit, previous?.hash ?? '', version ?? ''));
                    return null;
                }, t.kitFailure.putBackFailed)}
            >
                {gives && (
                    <GiveButton
                        filled
                        muted={busy || telling.closed}
                        onClick={press(async () => {
                            await telling.give(failure);
                            return null;
                        }, giveFailedOf(t))}
                    />
                )}
                <button
                    type="button"
                    className={gives || given ? 'chat-card-button' : 'ide-action'}
                    aria-disabled={busy}
                    onClick={busy ? undefined : () => void build()}
                >
                    {t.ide.buildAgain}
                </button>
            </PutBack>
            {failed !== null && (
                <p role="alert" className="ide-failure">
                    {failed}
                </p>
            )}
        </>
    );
}

/**
 * The actions given in a row, with the one that puts the earlier version back where it is `there`: it asks once
 * more in its place, under the row, and goes meanwhile. The focus goes to the question, and back to the action
 * once the learner leaves it, by the button or by Escape.
 */
function PutBack({
    there,
    busy,
    putBack,
    children,
}: {
    there: boolean;
    busy: boolean;
    putBack: () => Promise<void>;
    children: ReactNode;
}) {
    const t = useText();
    const [asks, setAsks] = useState(false);
    const title = useId();
    const text = useId();
    const link = useRef<HTMLButtonElement>(null);
    const question = useRef<HTMLFieldSetElement>(null);
    // Moved by the learner's action alone, not as the part is drawn first.
    const moved = useRef(false);
    // biome-ignore lint/correctness/useExhaustiveDependencies: the step opened or left moves the focus
    useLayoutEffect(() => {
        if (moved.current) {
            moved.current = false;
            (question.current ?? link.current)?.focus();
        }
    }, [asks]);
    const ask = (next: boolean) => {
        moved.current = true;
        setAsks(next);
    };
    const leave = () => {
        if (!busy) {
            ask(false);
        }
    };
    return (
        <>
            <div className="kit-actions">
                {children}
                {there && !asks && (
                    <button
                        ref={link}
                        type="button"
                        className="kit-put-back"
                        aria-disabled={busy}
                        onClick={busy ? undefined : () => ask(true)}
                    >
                        {t.kitFailure.putBack}
                    </button>
                )}
            </div>
            {there && asks && (
                <fieldset
                    ref={question}
                    tabIndex={-1}
                    className="kit-put-back-step"
                    aria-labelledby={title}
                    aria-describedby={text}
                    onKeyDown={(event) => {
                        if (event.key === 'Escape') {
                            event.stopPropagation();
                            leave();
                        }
                    }}
                >
                    <strong id={title}>{t.kitFailure.putBackAsk}</strong>
                    <p id={text} className="ide-text">
                        {t.kitFailure.putBackText}
                    </p>
                    <div className="kit-actions">
                        <button
                            type="button"
                            className="chat-card-button"
                            aria-disabled={busy}
                            onClick={busy ? undefined : () => void putBack()}
                        >
                            {t.kitFailure.putBackDo}
                        </button>
                        <button type="button" className="kit-put-back-leave" aria-disabled={busy} onClick={leave}>
                            {t.kitFailure.cancel}
                        </button>
                    </div>
                </fieldset>
            )}
        </>
    );
}
