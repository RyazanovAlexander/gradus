// The build of the image of a kit under way or failed: its step, how long it has run and how far it is,
// and the last lines of its output, as the boards of the lesson with the IDE draw them
// (draft/mockup/LessonBuilding.dc.html and LessonBuildFailed.dc.html): on the card in the place of the
// lesson's IDE (IDE.tsx) and on the page of a kit of the learner's own (OwnKit.tsx).
import { useEffect, useState } from 'react';

import './theme.css';
import './ide.css';
import type { IDEState } from './api';
import { useText } from './i18n';
import { doneOf, elapsedOf, stepOf } from './ide';

/**
 * The step a build is at, how long it has run, and a bar of the steps it has done. A reader of the screen
 * is told of each step as it comes, and of neither the seconds nor the lines of the output.
 */
export function Progress({ state }: { state: IDEState }) {
    const t = useText();
    const now = useNow();
    const done = doneOf(state.step);
    const began = state.startedAt === undefined ? Number.NaN : Date.parse(state.startedAt);
    return (
        <div className="ide-progress">
            <div className="ide-step">
                <span className="ide-step-name" aria-live="polite">
                    {state.step ? stepOf(state.step, t.ide) : t.ide.began}
                </span>
                {!Number.isNaN(began) && <span className="ide-elapsed">{elapsedOf(now - began)}</span>}
            </div>
            <div
                role="progressbar"
                aria-label={t.ide.progress}
                aria-valuemin={0}
                aria-valuemax={done?.of ?? 1}
                aria-valuenow={done?.done ?? 0}
                className="ide-bar"
            >
                <div className="ide-bar-done" style={{ width: done ? `${(done.done / done.of) * 100}%` : '0%' }} />
            </div>
        </div>
    );
}

/** The time now, a second at a time. */
function useNow(): number {
    const [now, setNow] = useState(() => Date.now());
    useEffect(() => {
        const tick = setInterval(() => setNow(Date.now()), 1000);
        return () => clearInterval(tick);
    }, []);
    return now;
}

/** Lines of a build's output, or what failed, in monospace, wrapped; under a label, unless it is null. */
export function Output({ lines, label }: { lines: string[]; label?: string | null }) {
    const t = useText();
    if (lines.length === 0) {
        return null;
    }
    const box = (
        <div className="ide-output">
            {lines.map((line, i) => (
                // biome-ignore lint/suspicious/noArrayIndexKey: the lines are drawn anew, in their order, each time
                <div key={i} className="ide-output-line">
                    {line}
                </div>
            ))}
        </div>
    );
    if (label === null) {
        return box;
    }
    return (
        <div className="ide-output-block">
            <div className="ide-output-label">{label ?? t.ide.output}</div>
            {box}
        </div>
    );
}
