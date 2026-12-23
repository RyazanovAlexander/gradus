// What the lesson's screen makes of the state of the course's IDE (DECISIONS.md, entry 35), as the
// boards of the lesson with the IDE draw it (draft/mockup/README.md, "The lesson with the IDE"):
// which card takes the IDE's place, or the IDE itself; the step of a build, how long it has run and
// how far it is; the last lines of its output; what a failed build and a fallen container say; what is
// said of a kit gradus may not use now; and which states the screen takes from an answer of the
// server, not only from the course's stream. This file holds no look.
import type { IDEState, KitWhy, Limit } from './api';
import type { Text } from './i18n';
import { kitPath, kitsPath, ownFolder } from './paths';

/**
 * What stands in the IDE's place: Docker missing or not answering, the learner's user not in its
 * group, Podman or a rootless Docker in its place (DECISIONS.md, entry 35), Docker not able to hold the
 * container's limits (entry 44), the image not built, building, failed; the container starting — or about
 * to be, the image built —, the IDE running, the container fallen; that gradus may not use the course's kit
 * now (entry 45); nothing while the state is not known.
 */
export type View =
    | 'kit'
    | 'no-docker'
    | 'no-access'
    | 'unsupported'
    | 'no-limits'
    | 'not-built'
    | 'building'
    | 'failed'
    | 'starting'
    | 'running'
    | 'crashed'
    | 'unknown';

/**
 * The view of the state: the image built is the container about to start, which the screen asks for. A kit
 * gradus may not use takes the IDE's place, but not that of an IDE that runs from the version confirmed
 * earlier, or is about to: the learner's code is under their hands there.
 */
export function viewOf(state: IDEState | null): View {
    if (state?.why !== undefined && !lives(state)) {
        return 'kit';
    }
    switch (state?.state) {
        case 'no-docker':
        case 'no-access':
        case 'unsupported':
        case 'no-limits':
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

/** Whether the course's container starts or runs with a web interface to show. */
function lives(state: IDEState): boolean {
    return state.interface !== undefined && (state.state === 'starting' || state.state === 'running');
}

/**
 * What the lesson says of a kit gradus may not use now (DECISIONS.md, entry 45), in the words given: its
 * heading; its text, with {} where the kit is named, and that name — of a kit of the learner's own its
 * folder, since one that cannot be read or is gone has no other —; and where its action leads: to the
 * kit's page, or, of a kit that is gone, which has none, to the kits.
 */
export function kitSaid(why: KitWhy, kit: string, say: Text['ide']) {
    const folder = ownFolder(kit);
    const name = folder === null ? kit : `kits/${folder}`;
    const page = { action: say.openKit, href: kitPath(kit) };
    switch (why) {
        case 'unconfirmed':
            return { title: say.kitWaits, text: say.kitWaitsText, name, ...page };
        case 'unreadable':
            return { title: say.kitUnreadable, text: say.kitUnreadableText, name, ...page };
        case 'gone':
            return {
                title: say.kitGone,
                text: folder === null ? say.kitAbsentText : say.kitGoneText,
                name,
                action: say.openKits,
                href: kitsPath,
            };
    }
}

/**
 * What the card of a Docker gradus starts no container on says: its heading, what is the matter, what to do
 * about it, and the command that shows how it is.
 */
export type DockerSaid = { title: string; text: string; remedy: string; command: string };

/** What the card says of a Docker that is not there, or does not answer, in the words given. */
export function noDockerSaid(say: Text['ide']): DockerSaid {
    return { title: say.noDocker, text: say.noDockerText, remedy: say.noDockerDo, command: 'docker info' };
}

/**
 * What the card says of what stands in Docker's place, on which gradus starts no container: Podman, or a
 * rootless Docker, by the cause of the state, in the words given (DECISIONS.md, entry 35).
 */
export function unsupportedSaid(cause: IDEState['cause'], say: Text['ide']): DockerSaid {
    return cause === 'rootless'
        ? {
              title: say.rootless,
              text: say.rootlessText,
              remedy: say.rootlessDo,
              command: 'docker context use default',
          }
        : { title: say.podman, text: say.podmanText, remedy: say.podmanDo, command: 'docker version' };
}

/**
 * What the card says of a Docker that cannot hold the limits a course's container does not start without,
 * memory and processes, those it lacks named: in the words given (DECISIONS.md, entry 44).
 */
export function noLimitsSaid(lacks: Limit[], say: Text['ide']): DockerSaid {
    const { memory, pids, both } = say.noLimitsOf;
    const of = lacks.includes('memory') ? (lacks.includes('pids') ? both : memory) : pids;
    return {
        title: say.noLimits,
        text: `${of.text} ${say.noLimitsText}`,
        remedy: `${of.controllers} ${say.noLimitsDo}`,
        command: 'docker info',
    };
}

/**
 * Whether the state, given in the server's answer to a start or a build, is one the course's stream
 * may not give: Docker asked anew — it was missing, refused, another in its place or is back —, an image found built, or
 * none to build on this system. The stream gives a build, a start and a crash itself, each when it
 * changes, and an answer of the server may come after a later one of them: those it is left to.
 */
export function comesAlone(state: IDEState): boolean {
    return ['no-docker', 'no-access', 'unsupported', 'not-built', 'built', 'failed'].includes(state.state);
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
 * What is said of a container that did not start where gradus knows the cause and what to do about it, in the
 * words given: what is the matter, what docker said, in place of the error, which says all of it in English,
 * what to do, and the command that starts gradus so. The one such cause is a Docker that does not see gradus's
 * temporary files, as Docker's snap (DECISIONS.md, entry 44).
 */
export function causeSaid(
    state: IDEState,
    say: Text['ide'],
): { text: string; lines: string[]; remedy: string; command: string } | null {
    if (state.cause !== 'profile') {
        return null;
    }
    return {
        text: say.profileUnseen,
        lines: tailOf(state.output),
        remedy: say.profileUnseenDo,
        command: 'mkdir -p ~/gradus-tmp && TMPDIR=~/gradus-tmp gradus',
    };
}

/**
 * Whether the lesson has the IDE's area (DECISIONS.md, entry 41): a course of no kit has none; a
 * kit with a web interface has it always; a kit with none has it only while the learner has
 * something to do there — Docker to install or reach, the image to build, its build to follow or a
 * fallen container to start again —, and not once the image is built and the container starts or
 * runs, which the tutor's commands start. A course whose kit gradus may not use now has it, to say so
 * (entry 45). While the state is not known yet, the area is there.
 */
export function hasArea(state: IDEState | null): boolean {
    if (state === null || state.why !== undefined) {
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
