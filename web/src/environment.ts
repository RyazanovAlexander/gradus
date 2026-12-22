// What the page of a kit of the learner's own (OwnKit.tsx) and the card of a draft confirmed in the chat
// (ChatKit.tsx) share of the environment of the kit (DECISIONS.md, entry 45): how its state is followed, while
// its image is built or its example runs; how an action of the learner's there is sent, once; and where the
// focus goes when what had it goes. This file holds no look.
import { type RefObject, useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';

import { type IDEState, KitNotFound, ServerError, type WatchEnvironment } from './api';
import { useReturns } from './returns';

/**
 * The state of the environment of the kit with the id, by the hash of its files, while it is `watched`: one
 * stream of it, closed once nothing is under way there or to come, since the browser holds six connections
 * to gradus at most: a build, or a run of its example, which gradus begins as the build ends. A build is to
 * come while the confirmation is `pressed`, whose entry in the journal comes before it. The stream is opened
 * anew by `watchAgain`, after an action, and when the learner comes back. `gone` is called when the stream is
 * refused, or gives the state of other files than those, which is not to be shown: the kit is another by now.
 */
export function useEnvironment(
    { id, hash }: { id: string; hash: string | undefined },
    watched: boolean,
    watch: WatchEnvironment,
    gone: () => void,
    pressed?: { readonly current: boolean },
) {
    const [image, setImage] = useState<IDEState | null>(null);
    const [round, setRound] = useState(0);
    const watchAgain = useCallback(() => setRound((n) => n + 1), []);
    useReturns(watchAgain);
    const left = useRef(gone);
    useEffect(() => {
        left.current = gone;
    });
    /** Takes the state if it is of the very files, and says whether it was. */
    const take = useCallback(
        (next: IDEState) => {
            const own = next.version === undefined || next.version === hash;
            setImage(own ? next : null);
            if (!own) {
                left.current();
            }
            return own;
        },
        [hash],
    );
    // biome-ignore lint/correctness/useExhaustiveDependencies: a round is a stream opened anew
    useEffect(() => {
        if (!watched) {
            setImage(null);
            return;
        }
        let stop: (() => void) | null = null;
        let over = false;
        const close = () => {
            over = true;
            stop?.();
            stop = null;
        };
        stop = watch(id, (next) => {
            if (over) {
                return;
            }
            if (next === null) {
                close();
                left.current();
                return;
            }
            const more =
                next.state === 'building' ||
                next.example?.state === 'running' ||
                (next.state === 'not-built' && pressed?.current === true);
            if (!take(next) || !more) {
                close();
            }
        });
        if (over) {
            stop();
        }
        return close;
    }, [id, watched, watch, round, take, pressed]);
    return { image, take, watchAgain };
}

/**
 * An action of the learner's on the environment, sent once until its answer: the state it answers with, if
 * it answers with one, goes to `onState`, and `onRefused` is told that gradus may not use the kit as it is
 * now. A failure, in the words given, or those made of it, is of the state `of` its action was pressed in, and
 * goes with it.
 */
export function useAction(of: string, onState: (state: IDEState) => void, onRefused: () => void) {
    const [failure, setFailure] = useState<{ of: string; said: string } | null>(null);
    const [busy, setBusy] = useState(false);
    const pressed = useRef(false);
    const press =
        (action: () => Promise<IDEState | null>, failed: string | ((error: unknown) => string)) => async () => {
            if (pressed.current) {
                return;
            }
            pressed.current = true;
            setBusy(true);
            setFailure(null);
            try {
                const next = await action();
                if (next !== null) {
                    onState(next);
                }
            } catch (error) {
                if (error instanceof KitNotFound || (error instanceof ServerError && error.why !== '')) {
                    onRefused();
                } else {
                    setFailure({ of, said: typeof failed === 'string' ? failed : failed(error) });
                }
            } finally {
                pressed.current = false;
                setBusy(false);
            }
        };
    return { press, busy, failure: failure?.of === of ? failure.said : null };
}

/**
 * What had the focus in a part of the page — an action pressed, a file open — goes with what stood there:
 * the focus is taken to `lead`. Gives what the part tells of the focus: React tells no blur of an element it
 * takes away.
 */
export function useHeldFocus(lead: RefObject<HTMLElement | null>) {
    const held = useRef<Element | null>(null);
    useLayoutEffect(() => {
        if (held.current !== null && !held.current.isConnected) {
            held.current = null;
            lead.current?.focus();
        }
    });
    return {
        onFocus: (event: { target: Element }) => {
            held.current = event.target;
        },
        onBlur: () => {
            held.current = null;
        },
    };
}
