// What the lesson's screen makes of the state of the course's IDE (DECISIONS.md, entry 35), as the
// boards of the lesson with the IDE draw it (draft/mockup/README.md, "The lesson with the IDE"):
// which card takes the IDE's place, or the IDE itself; the step of a build, how long it has run and
// how far it is; the last lines of its output; what a failed build and a fallen container say; and
// which states the screen takes from an answer of the server, not only from the course's stream.
// This file holds no look.
import type { IDEState } from './api';
import type { Text } from './i18n';

/**
 * What stands in the IDE's place: Docker missing or not answering, the learner's user not in its
 * group, the image not built, building, failed; the container starting — or about to be, the image
 * built —, the IDE running, the container fallen; nothing while the state is not known.
 */
export type View =
    | 'no-docker'
    | 'no-access'
    | 'not-built'
    | 'building'
    | 'failed'
    | 'starting'
    | 'running'
    | 'crashed'
    | 'unknown';

/** The view of the state: the image built is the container about to start, which the screen asks for. */
export function viewOf(state: IDEState | null): View {
    switch (state?.state) {
        case 'no-docker':
        case 'no-access':
        case 'not-built':
        case 'building':
        case 'failed':
        case 'running':
        case 'crashed':
            return state.state;
        case 'built':
        case 'starting':
            return 'starting';
        default:
            return 'unknown';
    }
}

/**
 * Whether the state, given in the server's answer to a start or a build, is one the course's stream
 * may not give: Docker asked anew — it was missing, refused or is back —, an image found built, or
 * none to build on this system. The stream gives a build, a start and a crash itself, each when it
 * changes, and an answer of the server may come after a later one of them: those it is left to.
 */
export function comesAlone(state: IDEState): boolean {
    return ['no-docker', 'no-access', 'not-built', 'built', 'failed'].includes(state.state);
}

/** The step a build is at, in the words given: its number, of how many, and its name if it has one. */
export function stepOf(step: NonNullable<IDEState['step']>, say: Text['ide']): string {
    const said = say.step(step.n, step.of);
    return step.name === '' ? said : `${said}: ${step.name}`;
}

/** The steps a build has done, of all of them: those before the one it is at. */
export function doneOf(step: IDEState['step']): { done: number; of: number } | null {
    if (step === undefined || step.of <= 0) {
        return null;
    }
    return { done: Math.min(Math.max(step.n - 1, 0), step.of), of: step.of };
}

/** How long a build has run, in minutes and seconds — in hours too past one —, from ms of it. */
export function elapsedOf(ms: number): string {
    const seconds = Math.max(0, Math.floor(ms / 1000));
    const two = (n: number) => String(n).padStart(2, '0');
    const [h, m, s] = [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60];
    return h > 0 ? `${h}:${two(m)}:${two(s)}` : `${m}:${two(s)}`;
}

/** How many of the last lines of a build's output the screen shows. */
export const TAIL = 12;

/** The last lines of a build's output the screen shows, oldest first. */
export function tailOf(output: string[] | undefined): string[] {
    return (output ?? []).slice(-TAIL);
}

/**
 * What a failed build says over what it shows, in the words given: the step it stopped at and its
 * last lines; or, with no step, that it failed, with its last lines, or with its error alone, or with
 * nothing.
 */
export function failedOf(state: IDEState, say: Text['ide']): { said: string; lines: string[] } {
    const lines = tailOf(state.output);
    if (lines.length === 0) {
        return state.error
            ? { said: say.buildFailedAt, lines: [state.error] }
            : { said: say.buildFailedPlain, lines: [] };
    }
    const where = state.step ? say.stoppedAt(state.step.n, state.step.of) : say.buildFailedPlain;
    return { said: `${where} ${say.lastLines}`, lines };
}

/**
 * What a fallen container says, in the words given: that it ended, with its exit code; or, with none —
 * it did not start, or code-server never answered —, that it did not start, and what failed.
 */
export function crashedOf(state: IDEState, say: Text['ide']): { said: string; error: string | null } {
    if (state.exitCode !== undefined) {
        return { said: say.exited(state.exitCode), error: null };
    }
    return { said: say.notStarted, error: state.error ?? null };
}

/**
 * Whether the lesson has the IDE's area (DECISIONS.md, entry 41): a course of no kit has none; a
 * kit with a web interface has it always; a kit with none has it only while the learner has
 * something to do there — Docker to install or reach, the image to build, its build to follow or a
 * fallen container to start again —, and not once the image is built and the container starts or
 * runs, which the tutor's commands start. While the state is not known yet, the area is there.
 */
export function hasArea(state: IDEState | null): boolean {
    if (state === null) {
        return true;
    }
    if (state.state === 'no-kit') {
        return false;
    }
    return state.interface !== undefined || !['built', 'starting', 'running'].includes(state.state);
}

/** The kit's facts of its build the card lists, in their order, by the names given: those the kit gives alone. */
export function factsOf(build: IDEState['build'], say: Text['ide']): { name: string; value: string }[] {
    const facts = [
        { name: say.facts.time, value: build?.time },
        { name: say.facts.download, value: build?.download },
        { name: say.facts.disk, value: build?.disk },
    ];
    return facts.filter(
        (fact): fact is { name: string; value: string } => fact.value !== undefined && fact.value !== '',
    );
}
