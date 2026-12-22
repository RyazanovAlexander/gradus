// The build of the image of a kit of the learner's own (DECISIONS.md, entry 45), which is the learner's
// action: what stands under its state — the step and the output while it builds, the last lines once it
// failed, Docker missing or refusing —, with the action that builds it, builds it again or asks Docker
// anew. On the page of the kit (OwnKit.tsx) and on the card of a draft confirmed in the chat (ChatKit.tsx).
import { type ReactNode, useRef, useState } from 'react';

import './theme.css';
import './ide.css';
import './kitCard.css';
import { type IDEState, KitNotFound, ServerError, type Started } from './api';
import { Output, Progress } from './Building';
import { useText } from './i18n';
import { FileOpenIcon } from './icons';
import { failedOf, tailOf, viewOf } from './ide';

/** What the build asks of gradus's server, of the kit with the id. */
export type KitBuildServer = {
    readEnvironment: (id: string) => Promise<IDEState>;
    build: (id: string) => Promise<Started>;
};

/**
 * What is under the state of the image, and the learner's action there is; nothing under an image that is
 * built. `onState` is given the state an action answers with, and `onRefused` is told that gradus may not
 * build the kit as it is now. `folded`, the output stays out of sight until the learner opens it, but of a
 * build that failed; `failedNote` stands between those lines and the action.
 */
export function KitBuild({
    id,
    image,
    server,
    onState,
    onRefused,
    folded = false,
    failedNote,
}: {
    id: string;
    image: IDEState;
    server: KitBuildServer;
    onState: (state: IDEState) => void;
    onRefused: () => void;
    folded?: boolean;
    failedNote?: ReactNode;
}) {
    const t = useText();
    const view = viewOf(image);
    // A failure is of the state its action was pressed in, and goes with it.
    const [failure, setFailure] = useState<{ view: string; said: string } | null>(null);
    const [busy, setBusy] = useState(false);
    const pressed = useRef(false);
    const press = (action: () => Promise<IDEState>, failed: string) => async () => {
        if (pressed.current) {
            return;
        }
        pressed.current = true;
        setBusy(true);
        setFailure(null);
        try {
            onState(await action());
        } catch (error) {
            if (error instanceof KitNotFound || (error instanceof ServerError && error.why !== '')) {
                onRefused();
            } else {
                setFailure({ view, said: failed });
            }
        } finally {
            pressed.current = false;
            setBusy(false);
        }
    };
    const build = press(async () => (await server.build(id)).state, t.ide.buildFailed);
    const check = press(() => server.readEnvironment(id), t.ownKit.checkFailed);
    const action = (label: string, onClick: () => Promise<void>) => (
        <button
            type="button"
            className="ide-action"
            aria-disabled={busy}
            onClick={busy ? undefined : () => void onClick()}
        >
            {label}
        </button>
    );
    const failed = view === 'failed' ? failedOf(image, t.ide) : null;
    const output = tailOf(image.output);
    return (
        <>
            {view === 'building' && (
                <>
                    <Progress state={image} />
                    {folded && output.length > 0 ? (
                        <details className="kit-build-output">
                            <summary>
                                <FileOpenIcon />
                                <span>{t.ide.output}</span>
                            </summary>
                            <Output lines={output} label={null} />
                        </details>
                    ) : (
                        <Output lines={output} />
                    )}
                    <p className="kit-confirm-note">{t.ownKit.buildingNote}</p>
                </>
            )}
            {failed !== null && (
                <>
                    <p>{failed.said}</p>
                    <Output lines={failed.lines} label={null} />
                    {failedNote}
                    {action(t.ide.buildAgain, build)}
                </>
            )}
            {view === 'no-docker' && (
                <>
                    <p>{t.ownKit.noDocker}</p>
                    {action(t.ide.checkAgain, check)}
                </>
            )}
            {view === 'no-access' && (
                <>
                    <p>
                        {t.ide.noAccessText} <span className="ide-word">docker</span>.
                    </p>
                    <p>{t.ide.noAccessDo}</p>
                    <code className="ide-command">sudo usermod -aG docker $USER</code>
                    {action(t.ide.checkAgain, check)}
                </>
            )}
            {view === 'not-built' && action(t.ide.build, build)}
            {failure?.view === view && (
                <p role="alert" className="ide-failure">
                    {failure.said}
                </p>
            )}
        </>
    );
}
