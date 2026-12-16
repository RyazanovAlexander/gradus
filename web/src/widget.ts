// The widgets of the chat as the screen reads them from the journal (DECISIONS.md, entries 29 and
// 32): the input of each tool, checked against the shape of its schema in internal/widget/schemas/
// or, for the lesson's start_lesson, in internal/lesson/, for the proposal of the finish,
// propose_finish, in internal/finish/ (entry 34), and for the page of a lesson, show_page, in
// internal/pages/ (entry 24), and the learner's answer to a scale, a choice or a free text. A
// widget whose input is not of its shape is not drawn: gradus's server does not show it either,
// and refuses an answer to it.
//
// The shapes are those of the schemas, bound for bound: an object of the properties named and no
// other, each string not blank and not longer than its bound, each list of its count, its items
// unique. Nothing here says what a widget asks.

export type ScaleInput = { title: string; steps: string[]; topics: string[] };
export type ChoiceInput = { title: string; options: string[]; multiple: boolean };
export type TextInput = { title: string };
export type RepliesInput = { replies: string[] };
/** A draft of the goal; its kit, by its id (DECISIONS.md, entry 41), absent from a draft written before the kits. */
export type GoalInput = { subject: string; why: string; term: string; finish: string[]; kit?: string };
export type LessonInput = { node: string; title: string; dir: string; theory: string; task: string; steps?: string[] };
export type FinishInput = { summary: string };
/** The page of a lesson, show_page (DECISIONS.md, entry 24): its title; its HTML is gradus's to serve, not the page's to keep. */
export type PageInput = { title: string };

/** A widget: the name of its tool and its input. */
export type Widget =
    | { name: 'ask_scale'; input: ScaleInput }
    | { name: 'ask_choice'; input: ChoiceInput }
    | { name: 'ask_text'; input: TextInput }
    | { name: 'offer_replies'; input: RepliesInput }
    | { name: 'draft_goal'; input: GoalInput }
    | { name: 'start_lesson'; input: LessonInput }
    | { name: 'propose_finish'; input: FinishInput }
    | { name: 'show_page'; input: PageInput };

/** An answer to a scale, a choice or a free text, as gradus keeps it: the steps from 0, the options chosen from 0, the text. */
export type ScaleAnswer = { steps: number[] };
export type ChoiceAnswer = { chosen: number[] };
export type TextAnswer = { text: string };
export type Answer = ScaleAnswer | ChoiceAnswer | TextAnswer;

/** The longest free text, in bytes, as internal/widget's MaxText: as long as a message may be. */
export const MAX_TEXT = 16 << 10;

/** The largest page of a lesson, in bytes, as internal/pages's MaxHTML. */
export const MAX_PAGE = 64 << 10;

type Fields = Record<string, unknown>;

const isObject = (value: unknown): value is Fields =>
    typeof value === 'object' && value !== null && !Array.isArray(value);

/** Only the keys named, the required among them. */
function keys(value: Fields, required: string[], optional: string[] = []): boolean {
    const named = [...required, ...optional];
    return Object.keys(value).every((key) => named.includes(key)) && required.every((key) => key in value);
}

/**
 * Whether a text has a character that is no space, as gradus checks the schemas' "\\S" and an
 * answer's text (internal/schema, blank; internal/widget, TrimSpace): the spaces of ECMAScript's \s
 * and U+0085, which Go's unicode.IsSpace counts and ECMAScript does not. A widget gradus refused is
 * not shown, so the page must not take it for one it would draw.
 */
export function notBlank(text: string): boolean {
    return /[^\s\u0085]/u.test(text);
}

/** Not blank, as gradus checks the schemas' "\\S", and not longer than max code points. */
function isText(value: unknown, max: number): value is string {
    return typeof value === 'string' && notBlank(value) && [...value].length <= max;
}

function isTexts(value: unknown, min: number, most: number, max: number): value is string[] {
    return (
        Array.isArray(value) &&
        value.length >= min &&
        value.length <= most &&
        value.every((item) => isText(item, max)) &&
        new Set(value).size === value.length
    );
}

/** The widget of a call of a tool, or null for a tool that is none, or an input not of its shape. */
export function widgetOf(name: unknown, input: unknown): Widget | null {
    if (!isObject(input)) {
        return null;
    }
    switch (name) {
        case 'ask_scale':
            return keys(input, ['title', 'steps', 'topics']) &&
                isText(input.title, 200) &&
                isTexts(input.steps, 2, 7, 60) &&
                isTexts(input.topics, 1, 12, 120)
                ? { name, input: { title: input.title, steps: input.steps, topics: input.topics } }
                : null;
        case 'ask_choice':
            return keys(input, ['title', 'options'], ['multiple']) &&
                isText(input.title, 200) &&
                isTexts(input.options, 2, 10, 200) &&
                (input.multiple === undefined || typeof input.multiple === 'boolean')
                ? { name, input: { title: input.title, options: input.options, multiple: input.multiple === true } }
                : null;
        case 'ask_text':
            return keys(input, ['title']) && isText(input.title, 200) ? { name, input: { title: input.title } } : null;
        case 'offer_replies':
            return keys(input, ['replies']) && isTexts(input.replies, 1, 4, 120)
                ? { name, input: { replies: input.replies } }
                : null;
        case 'draft_goal':
            return keys(input, ['subject', 'why', 'term', 'finish'], ['kit']) &&
                isText(input.subject, 200) &&
                isText(input.why, 500) &&
                isText(input.term, 300) &&
                isTexts(input.finish, 1, 7, 300) &&
                (input.kit === undefined || isText(input.kit, 64))
                ? {
                      name,
                      input: {
                          subject: input.subject,
                          why: input.why,
                          term: input.term,
                          finish: input.finish,
                          ...(input.kit === undefined ? {} : { kit: input.kit }),
                      },
                  }
                : null;
        case 'start_lesson':
            return keys(input, ['node', 'title', 'dir', 'theory', 'task'], ['steps']) &&
                isText(input.node, 40) &&
                isText(input.title, 120) &&
                isText(input.dir, 200) &&
                isText(input.theory, 32768) &&
                isText(input.task, 16384) &&
                (input.steps === undefined || isEach(input.steps, 12, 8000, 1))
                ? {
                      name,
                      input: {
                          node: input.node,
                          title: input.title,
                          dir: input.dir,
                          theory: input.theory,
                          task: input.task,
                          ...(input.steps === undefined ? {} : { steps: input.steps }),
                      },
                  }
                : null;
        case 'propose_finish':
            return keys(input, ['summary']) && isText(input.summary, 16384)
                ? { name, input: { summary: input.summary } }
                : null;
        case 'show_page':
            return keys(input, ['title', 'html']) &&
                isText(input.title, 120) &&
                isText(input.html, 65536) &&
                new TextEncoder().encode(input.html).length <= MAX_PAGE
                ? { name, input: { title: input.title } }
                : null;
    }
    return null;
}

const isIndex = (value: unknown, count: number): value is number =>
    typeof value === 'number' && Number.isInteger(value) && value >= 0 && value < count;

/**
 * The answer to the widget as the journal keeps it, or null for one that does not fit the widget —
 * kept by a gradus whose schemas were other —, which the card then does not show.
 */
export function answerOf(widget: Widget, answer: unknown): Answer | null {
    if (!isObject(answer)) {
        return null;
    }
    switch (widget.name) {
        case 'ask_scale': {
            const { steps } = answer;
            return keys(answer, ['steps']) &&
                Array.isArray(steps) &&
                steps.length === widget.input.topics.length &&
                steps.every((step) => isIndex(step, widget.input.steps.length))
                ? { steps: steps as number[] }
                : null;
        }
        case 'ask_choice': {
            const { chosen } = answer;
            return keys(answer, ['chosen']) &&
                Array.isArray(chosen) &&
                chosen.length > 0 &&
                (widget.input.multiple || chosen.length === 1) &&
                chosen.every((option) => isIndex(option, widget.input.options.length)) &&
                new Set(chosen).size === chosen.length
                ? { chosen: chosen as number[] }
                : null;
        }
        case 'ask_text':
            return keys(answer, ['text']) && typeof answer.text === 'string' && notBlank(answer.text)
                ? { text: answer.text }
                : null;
    }
    return null;
}

/** Whether a widget is one the learner answers: a scale, a choice or a free text. */
export function isAnswered(
    widget: Widget,
): widget is Extract<Widget, { name: 'ask_scale' } | { name: 'ask_choice' } | { name: 'ask_text' }> {
    return widget.name === 'ask_scale' || widget.name === 'ask_choice' || widget.name === 'ask_text';
}

/** The input of a run of the check, `run`, as internal/workspace/run.json shapes it: the command's arguments and its folder. */
export type RunInput = { command: string[]; dir: string };

/**
 * The input of a verdict, `give_verdict`, as internal/lesson/give_verdict.json shapes it: with the
 * marks of the steps of the lesson's task, one each, when it gives them.
 */
export type VerdictInput = { passed: boolean; runs: string[]; steps?: boolean[] };

/** Not blank, and not longer than max code points, with no bound on whether two are the same. */
const isEach = (value: unknown, most: number, max: number, min = 0): value is string[] =>
    Array.isArray(value) && value.length >= min && value.length <= most && value.every((item) => isText(item, max));

/** The marks of the steps of a lesson's task, one to twelve. */
const isMarks = (value: unknown): value is boolean[] =>
    Array.isArray(value) && value.length >= 1 && value.length <= 12 && value.every((mark) => typeof mark === 'boolean');

/** The input of a call of run, or null for one not of its shape, which gradus refuses and does not run. */
export function runOf(input: unknown): RunInput | null {
    return isObject(input) &&
        keys(input, ['command', 'dir']) &&
        isEach(input.command, 40, 400, 1) &&
        isText(input.dir, 400)
        ? { command: input.command, dir: input.dir }
        : null;
}

/** The input of a call of give_verdict, or null for one not of its shape, which gradus refuses. */
export function verdictOf(input: unknown): VerdictInput | null {
    return isObject(input) &&
        keys(input, ['passed', 'runs'], ['steps']) &&
        typeof input.passed === 'boolean' &&
        isEach(input.runs, 20, 40) &&
        (input.steps === undefined || isMarks(input.steps))
        ? { passed: input.passed, runs: input.runs, ...(input.steps === undefined ? {} : { steps: input.steps }) }
        : null;
}
