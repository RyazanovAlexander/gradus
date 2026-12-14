// What inline code of the tutor's text is a path of the lesson (DECISIONS.md, entry 35, the paths
// of the lesson's files): its whole text, a slash at its end let go, names a path the course's
// environment shows — of the lesson's folder first, then of the course's workspace —, as the server
// lists them. Nothing is guessed from how the text looks: `wordfreq`, a package, is no file, and a
// command that names one, `go tool pprof cpu.out`, is no path. A path that climbs out, an absolute
// one, or one with a backslash or a space is none either.

/** The text with the slashes at its end let go: a loop, where an expression would go back over a long run of them. */
function withoutTrailingSlashes(text: string): string {
    let end = text.length;
    while (end > 0 && text[end - 1] === '/') {
        end--;
    }
    return text.slice(0, end);
}

/** The path of the workspace the code's text names, counted from it, or null for none. */
export function pathOf(text: string, dir: string | null, known: ReadonlySet<string>): string | null {
    const name = withoutTrailingSlashes(text.trim());
    if (
        name === '' ||
        name.startsWith('/') ||
        /[\\\s]/.test(name) ||
        name.split('/').some((part) => part === '..' || part === '.' || part === '')
    ) {
        return null;
    }
    const inLesson = dir === null || dir === '' ? null : `${withoutTrailingSlashes(dir)}/${name}`;
    if (inLesson !== null && known.has(inLesson)) {
        return inLesson;
    }
    return known.has(name) ? name : null;
}
