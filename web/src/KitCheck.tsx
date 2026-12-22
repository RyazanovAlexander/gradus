// The check of a kit of the learner's own by its example (DECISIONS.md, entry 45), under the state of its
// image: gradus runs the example once the image is built, and here is that it runs, or how it ended — with the
// code and the last lines of what the command wrote, or the log of a container that did not start —, what
// follows from it, and the learner's action that runs it again. On the card of the chat (ChatKit.tsx) and on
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
 * `inChat` says that the tutor is there to be written to. `onState` is given the state the action answers
 * with, and `onRefused` is told that gradus may not use the kit as it is now.
 */
export function KitCheck({
    card,
    image,
    run,
    inChat = false,
    onState,
    onRefused,
}: {
    card: Pick<OwnKitCard, 'id' | 'commands' | 'limitSeconds'>;
    image: IDEState | null;
    run: RunExample;
    inChat?: boolean;
    onState: (state: IDEState) => void;
    onRefused: () => void;
}) {
    const t = useText();
    const example = image?.example;
    const { press, busy, failure } = useAction(`${example?.state} ${example?.at}`, onState, onRefused);
    const said = image?.state === 'built' ? saidOf(example, card, t, inChat) : null;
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
                <button
                    type="button"
                    className="chat-card-button kit-check-action"
                    aria-disabled={busy}
                    onClick={busy ? undefined : () => void check()}
                >
                    {said.action}
                </button>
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
    inChat: boolean,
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
    const tell = lost ? say.outputGone : inChat ? say.tellHere : say.tellInCourse;
    const again = t.ide.checkAgain;
    switch (example.state) {
        case 'running':
            return { heard: <p className="kit-check-quiet">{container ? say.containerRunning : say.running}</p> };
        case 'passed':
            return { heard: null };
        case 'failed': {
            const exited = say.exited(example.code ?? 1);
            // Of a command that wrote nothing there are no lines to show the tutor in another place.
            const told = lost || inChat || output.length > 0 ? `${say.harmless} ${tell}` : say.harmless;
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
