// The check of a kit of the learner's own by its example (DECISIONS.md, entry 45), under the state of its
// image: gradus runs the example once the image is built, and here is that it runs, or how it ended — with the
// code and the last lines of what the command wrote, or the log of a container that did not start —, what
// follows from it, and the learner's actions that give the failure to the tutor of the course, where there is
// one (KitFailure.tsx), and run it again. On the card of the chat (ChatKit.tsx) and on
// the page of the kit (OwnKit.tsx), whose line of an image built says that the example passed. What the
// example wrote is the kit's: it is drawn as text alone.
import type { ReactNode } from 'react';

import './theme.css';
import './chat.css';
import './ide.css';
import './kitCard.css';
import type { IDEState, OwnKitCard, Started } from './api';
import { Output } from './Building';
import { useAction } from './environment';
import { type Text, useText } from './i18n';
import { tailOf } from './ide';
import { exampleFailureOf, GiveButton, giveFailedOf, type Telling } from './KitFailure';

/** Runs the example of the kit with the id. */
export type RunExample = (id: string) => Promise<Started>;

/**
 * What the line of an image built says beside it, by the names given, once the example of the kit passed: of
 * a kit of no command, whose container alone was started, that it starts; null until then.
 */
export function passedOf(
    image: IDEState | null,
    { commands }: Pick<OwnKitCard, 'commands'>,
): 'passed' | 'starts' | null {
    if (image?.state !== 'built' || image.example?.state !== 'passed') {
        return null;
    }
    return commands.length === 0 ? 'starts' : 'passed';
}

/** What is said of the example: what a reader of the screen hears as it changes, and what stands under it. */
type Said = { heard: ReactNode; under?: ReactNode; action?: string };

/**
 * The example of the kit of the card, by the state of its environment; nothing where the image is not built.
 * `telling` is the tutor a failure is given to, null where there is none. `onState` is given the state the action answers
 * with, and `onRefused` is told that gradus may not use the kit as it is now.
 */
export function KitCheck({
    card,
    image,
    run,
    telling = null,
    onState,
    onRefused,
}: {
    card: Pick<OwnKitCard, 'id' | 'commands' | 'limitSeconds'>;
    image: IDEState | null;
    run: RunExample;
    telling?: Telling | null;
    onState: (state: IDEState) => void;
    onRefused: () => void;
}) {
    const t = useText();
    const example = image?.example;
    const failed = image?.state === 'built' ? exampleFailureOf(card.id, image) : null;
    const given = failed !== null && (telling?.given(failed) ?? false);
    // An example whose output went with an earlier gradus is not given: the tutor would learn too little of it.
    const gives = failed !== null && telling !== null && !given && example?.output !== undefined;
    const { press, busy, failure } = useAction(
        `${example?.state} ${example?.at} ${given} ${telling?.settled}`,
        onState,
        onRefused,
    );
    const said = image?.state === 'built' ? saidOf(example, card, t, given ? 'given' : gives ? 'gives' : null) : null;
    const check = press(async () => {
        const { status, state } = await run(card.id);
        if (status === 409 && state.state === 'built') {
            throw new Error('the example was not run');
        }
        return state;
    }, t.ownKit.checkFailed);
    return (
        <>
            {/* There while it says nothing too: a reader of the screen hears what comes into it. */}
            <div role="status" className="kit-check">
                {said?.heard}
            </div>
            {said?.under}
            {said?.action !== undefined && (
                <div className="kit-actions">
                    {gives && (
                        <GiveButton
                            muted={busy || telling.closed}
                            onClick={press(async () => {
                                await telling.give(failed);
                                return null;
                            }, giveFailedOf(t))}
                        />
                    )}
                    <button
                        type="button"
                        className="chat-card-button"
                        aria-disabled={busy}
                        onClick={busy ? undefined : () => void check()}
                    >
                        {said.action}
                    </button>
                </div>
            )}
            {failure !== null && (
                <p role="alert" className="ide-failure">
                    {failure}
                </p>
            )}
        </>
    );
}

function saidOf(
    example: IDEState['example'],
    { commands, limitSeconds }: Pick<OwnKitCard, 'commands' | 'limitSeconds'>,
    t: Text,
    tutor: 'given' | 'gives' | null,
): Said {
    const say = t.kitCheck;
    const container = commands.length === 0;
    if (example === undefined) {
        return {
            heard: <p className="kit-check-quiet">{container ? say.containerUnchecked : say.unchecked}</p>,
            action: say.check,
        };
    }
    const title = (words: string) => <strong className="kit-check-failed">{words}</strong>;
    const output = tailOf(example.output);
    // Kept by the gradus that ran it alone: a gradus started again has the outcome, and no line.
    const lost = example.output === undefined;
    const { given, exampleNote, timeoutNote } = t.kitFailure;
    const tell = tutor === 'given' ? given : lost ? say.outputGone : tutor === 'gives' ? exampleNote : say.tellInCourse;
    const again = t.ide.checkAgain;
    switch (example.state) {
        case 'running':
            return { heard: <p className="kit-check-quiet">{container ? say.containerRunning : say.running}</p> };
        case 'passed':
            return { heard: null };
        case 'failed': {
            const exited = say.exited(example.code ?? 1);
            // Of a command that wrote nothing there are no lines to show the tutor in another place.
            const told = lost || tutor !== null || output.length > 0 ? `${say.harmless} ${tell}` : say.harmless;
            return {
                heard: title(say.failed),
                under: (
                    <>
                        <p>{output.length > 0 ? `${exited} ${say.lastLines}` : exited}</p>
                        <Output lines={output} label={null} />
                        <p>{told}</p>
                    </>
                ),
                action: again,
            };
        }
        case 'timeout':
            return {
                heard: title(say.timeout(limitSeconds)),
                under: (
                    <>
                        <p>{output.length > 0 ? `${say.stopped} ${say.lastLines}` : say.stopped}</p>
                        <Output lines={output} label={null} />
                        {tutor !== null && <p>{tutor === 'given' ? given : timeoutNote}</p>}
                    </>
                ),
                action: again,
            };
        case 'no-start':
            return {
                heard: title(say.noStart),
                under: (
                    <>
                        <Output lines={example.error ? [example.error, ...output] : output} label={null} />
                        <p>{`${say.noIDE} ${tell}`}</p>
                    </>
                ),
                action: again,
            };
        case 'unknown':
            return {
                heard: <p className="ide-failure">{say.unknown}</p>,
                under: <Output lines={example.error ? [example.error] : []} label={null} />,
                action: again,
            };
    }
}
