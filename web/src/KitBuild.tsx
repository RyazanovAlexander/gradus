// The build of the image of a kit of the learner's own (DECISIONS.md, entry 45), which is the learner's
// action: what stands under its state — the step and the output while it builds, the last lines once it
// failed (KitFailure.tsx), Docker missing or refusing, or another in its place —, with the action that builds it, builds it again or
// asks Docker anew. On the page of the kit (OwnKit.tsx) and on the card of a draft confirmed in the chat (ChatKit.tsx).
import './theme.css';
import './ide.css';
import './kitCard.css';
import type { IDEState, Started } from './api';
import { Output, Progress } from './Building';
import { useAction } from './environment';
import { useText } from './i18n';
import { FileOpenIcon } from './icons';
import { tailOf, unsupportedSaid, viewOf } from './ide';
import { BuildFailed, type PutBackKit, type Telling } from './KitFailure';

/** What the build asks of gradus's server, of the kit with the id. */
export type KitBuildServer = {
    readEnvironment: (id: string) => Promise<IDEState>;
    build: (id: string) => Promise<Started>;
    putBack: PutBackKit;
};

/**
 * What is under the state of the image, and the learner's action there is; nothing under an image that is
 * built. `telling` is the tutor a failed build may be given to, null where there is none. `onState` is given
 * the state an action answers with, `onReturned` that of the earlier version put back, and `onRefused` is told
 * that gradus may not build the kit as it is now. `folded`, the output stays out of sight until the learner
 * opens it, but of a build that failed.
 */
export function KitBuild({
    id,
    image,
    server,
    telling = null,
    onState,
    onReturned,
    onRefused,
    folded = false,
}: {
    id: string;
    image: IDEState;
    server: KitBuildServer;
    telling?: Telling | null;
    onState: (state: IDEState) => void;
    onReturned: (state: IDEState) => void;
    onRefused: () => void;
    folded?: boolean;
}) {
    const t = useText();
    const view = viewOf(image);
    const { press, busy, failure } = useAction(view, onState, onRefused);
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
    const output = tailOf(image.output);
    const other = unsupportedSaid(image.cause, t.ide);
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
            {view === 'failed' && (
                <BuildFailed
                    kit={id}
                    image={image}
                    telling={telling}
                    server={server}
                    onState={onState}
                    onReturned={onReturned}
                    onRefused={onRefused}
                />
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
            {view === 'unsupported' && (
                <>
                    <p>{other.text}</p>
                    <p>{other.remedy}</p>
                    <code className="ide-command">{other.command}</code>
                    {action(t.ide.checkAgain, check)}
                </>
            )}
            {view === 'not-built' && action(t.ide.build, build)}
            {failure !== null && (
                <p role="alert" className="ide-failure">
                    {failure}
                </p>
            )}
        </>
    );
}
