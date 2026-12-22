// The state of the course's IDE as the lesson's screen has it: what the course's stream gives, and, in a
// course on a kit of the learner's own, what the server says when the learner comes back to the page
// (DECISIONS.md, entry 45). A change of the kit's folder by hand wakes no stream — gradus watches no
// folder —, so the page asks: on the return, and after a build refused for the kit. A start so refused
// comes with the state itself.
import { useCallback, useEffect, useRef, useState } from 'react';

import { type IDEState, KitNotFound, ServerError, type Started } from './api';
import { ownFolder } from './paths';
import { useReturns } from './returns';

/** Reads the state of the IDE of the course with the id; by default on gradus's server. */
export type ReadIDE = (id: string) => Promise<IDEState>;

/** Gives an answer of the server to a start or a build as it came, the state taken from it, or asked anew, where it is of the kit. */
export type Heed = (answer: Promise<Started>) => Promise<Started>;

/**
 * The state of the IDE of the course, `given` by its stream. What the page asked for is taken only where
 * it says why the kit may not be used, or no longer does: every other state is the stream's, but when the
 * server refused what the page showed, `askAnew`, which takes the state whatever it is. It holds
 * until the stream speaks again, and an answer that comes after the stream has spoken is let go: what the
 * stream said since has the kit in it too.
 */
export function useCourseIDE(id: string, given: IDEState | null, read: ReadIDE) {
    const [asked, setAsked] = useState<{ over: IDEState | null; state: IDEState } | null>(null);
    const state = asked !== null && asked.over === given ? asked.state : given;
    const now = useRef({ given, state });
    useEffect(() => {
        now.current = { given, state };
    });
    const count = useRef(0);
    const askFor = useCallback(
        (whatever: boolean) => {
            const over = now.current.given;
            if (ownFolder(now.current.state?.kit ?? '') === null) {
                return;
            }
            const n = ++count.current;
            read(id).then(
                (answer) => {
                    const was = now.current;
                    if (n !== count.current || was.given !== over) {
                        return;
                    }
                    if (whatever || answer.why !== undefined || was.state?.why !== undefined) {
                        setAsked({ over, state: answer });
                    }
                },
                // What is shown stays: the next return asks again.
                () => {},
            );
        },
        [id, read],
    );
    const ask = useCallback(() => askFor(false), [askFor]);
    const askAnew = useCallback(() => askFor(true), [askFor]);
    useReturns(ask);
    const heed = useCallback<Heed>(
        async (answer) => {
            try {
                const started = await answer;
                if (started.state.why !== undefined) {
                    // The refusal is the server's last word of the kit, and is shown as it came: the kit
                    // may be usable by now, its file saved meanwhile, and the start asked for once would
                    // not be asked for again. An answer on its way to an earlier question is let go.
                    count.current++;
                    setAsked({ over: now.current.given, state: started.state });
                }
                return started;
            } catch (error) {
                if (error instanceof KitNotFound || (error instanceof ServerError && error.why !== '')) {
                    ask();
                }
                throw error;
            }
        },
        [ask],
    );
    return { state, heed, askAnew };
}
