// The highlighting of a block of code of the tutor's text, as DECISIONS.md, entry 24, decided on
// 2026-12-14: TanStack Highlight splits the code into tokens, and Code.tsx draws them into elements
// of React — the library's HTML of a string is never taken. Two languages, Go and the shell; a block
// in any other is drawn as it is. The block's language is its own, as the teacher's prompt tells the
// model, with this guess; a block with none, as every block of the courses begun, is guessed: Go by its
// keywords at the head of a line or its :=, else the shell by a known command at the head of its
// first line, else none, for the output of a command is not highlighted: neither is a transcript of
// commands with their output, a block of prompts or of a console, which the tokens of the shell
// would draw as commands line by line.
import { createHighlighter, type HighlightToken } from '@tanstack/highlight/core';
import { go } from '@tanstack/highlight/languages/go';
import { shell } from '@tanstack/highlight/languages/shell';

/** A language gradus highlights, or none. */
export type Language = 'go' | 'shell' | null;

const highlighter = createHighlighter({ languages: [go, shell] });

/** The names of a block's language that mean one gradus highlights: a map, which has no name of Object's. */
const NAMES = new Map<string, Language>([
    ['go', 'go'],
    ['golang', 'go'],
    ['sh', 'shell'],
    ['shell', 'shell'],
    ['bash', 'shell'],
    ['zsh', 'shell'],
]);

/** What TanStack Markdown calls the language of a block that names none. */
const NONE = 'plaintext';

/**
 * Go: a declaration at the head of a line, or a short one, a name, a space and :=. Two expressions,
 * neither of whose runs of blanks crosses a line, so that each takes a time in line with the text.
 */
const GO_DECLARATION =
    /^[ \t]*(?:package[ \t]+\w|import[ \t]*[("]|func[ \t(]|(?:type|var|const)[ \t]*(?:\(|\w+[ \t]+[\w*[(=]))/m;
const GO_SHORT = /\w[ \t]+:=[ \t\n]/;
const COMMAND = /^(?:go|git|cd|ls|cat|curl|docker|make|export|echo|mkdir|rm|cp|mv)(?:\s|$)/;

/** The language the block of `code` is highlighted in, from the name its fence gave, `lang`. */
export function languageOf(lang: string, code: string): Language {
    const named = lang.toLowerCase();
    if (named !== NONE) {
        return NAMES.get(named) ?? null;
    }
    if (GO_DECLARATION.test(code) || GO_SHORT.test(code)) {
        return 'go';
    }
    const first = code.split('\n').find((line) => line.trim() !== '');
    return first !== undefined && COMMAND.test(first.trimStart()) ? 'shell' : null;
}

/** The tokens of `code` in `language`: the code whole, each piece with the class of its token or none. */
export function tokensOf(code: string, language: Exclude<Language, null>): HighlightToken[] {
    return highlighter.tokenize(code, { lang: language }).tokens;
}
