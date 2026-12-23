// The language Lean of the highlighting (highlight.ts), which TanStack Highlight has not: one definition by
// the library's own means, loaded with its languages, until the library brings one (DECISIONS.md, entry 24).
// It marks what the IDE of the Lean kit marks — comments, strings, numbers, the words of the language, the
// name a definition gives —, and the tactics, which the IDE marks by Lean's server, where a tactic may
// begin, since most of their words are names elsewhere. The rest, the symbols of mathematics among it, is
// left the colour of the text.
import { defineLanguage, type HighlightTokenClass, type TokenRange } from '@tanstack/highlight/core';

const words = (text: string) => new Set(text.trim().split(/\s+/));

/** The words of the language, wherever they stand. */
const KEYWORDS = words(`
    abbrev at attribute axiom break by calc catch class coinductive continue decreasing_by def deriving do elab
    elab_rules else end example export extends finally for forall from fun have haveI hiding if import in
    inductive infix infixl infixr initialize instance lemma let letI local macro macro_rules match module mut
    mutual namespace nofun nomatch noncomputable nonrec notation only opaque open partial postfix prefix private
    protected public renaming repeat return scoped section set_option show structure suffices syntax
    termination_by then theorem try universe unless unsafe using variable where while with λ
    Prop Sort Type admit sorry
`);

const LITERALS = words('true false');

/** The words a name follows that is then defined. */
const DEFINING = words('abbrev axiom class coinductive def inductive instance lemma opaque structure theorem');

/** The words of tactics, of Lean's own and of Mathlib's, marked where a tactic may begin. */
const TACTICS = words(`
    abel aesop all_goals any_goals apply assumption bv_decide by_cases by_contra calc case cases change choose
    congr constructor contradiction contrapose conv convert decide delta dsimp erw exact exfalso exists ext
    field_simp fin_cases first focus funext gcongr generalize grind group induction infer_instance injection
    interval_cases intro intros left linarith linear_combination native_decide next nlinarith noncomm_ring
    norm_cast norm_num nth_rewrite obtain omega polyrith positivity push_cast push_neg rcases refine rename_i
    replace rfl right ring ring_nf rintro rw rwa set simp simp_all simp_arith simp_rw simpa skip specialize
    split subst swap symm tauto trans trivial unfold use
`);

/** The words and the signs after which a tactic may begin, on the line they are on; it may at the head of any. */
const BEFORE_TACTIC = words('by then else try repeat first focus all_goals any_goals => ; <;> · (');

/** One part of a name between its dots: `h₁'`, `simp?`, `α`, `ℕ`, or any text in «»; λ is a word of its own. */
const PART = String.raw`(?:«[^»\n]*»|(?!λ)[\p{L}_](?:[\p{L}\p{Nd}_'₀-₉]|[!?](?![\p{L}"]))*)`;

/** The classes of the pieces below that are of one class wherever they stand, by the names of their groups. */
const CLASSES = ['comment', 'string', 'meta', 'keyword', 'number'] as const;

/**
 * The pieces of Lean's text, in the order they are tried: the beginning of a comment in a block, which may
 * hold others; a comment to the end of its line; a string, raw or not, one the model has not ended yet too,
 * or a character; an attribute; a command that begins with #; a number; a name, whole with its dots; the head
 * of a line; and any other sign.
 */
const PIECE = new RegExp(
    [
        '(?<block>/-)',
        String.raw`(?<comment>--[^\n]*)`,
        String.raw`(?<string>r(?<hashes>#*)"[\s\S]*?(?:"\k<hashes>|$)|(?:[a-z]!)?"(?:\\[\s\S]|[^"\\])*(?:"|$)|'(?:\\(?:x[\da-fA-F]{2}|u[\da-fA-F]{4}|[^\n])|[^'\\\n])')`,
        String.raw`(?<meta>@\[[^\]\n]*\]?)`,
        '(?<keyword>#[a-z_]+!?(?![a-z_[]))',
        String.raw`(?<number>(?:0[xX][\da-fA-F]+|0[bB][01]+|0[oO][0-7]+|\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)(?![\p{L}\p{Nd}_]))`,
        String.raw`(?<name>λ|\.?${PART}(?:\.(?:${PART}|\d+))*)`,
        String.raw`(?<head>\n[^\S\n]*)`,
        String.raw`(?<space>[^\S\n]+)`,
        // The field of a pair by its number, `(p).1`, which is no number, and any other sign.
        String.raw`\.\d+|<;>|=>|[\s\S]`,
    ].join('|'),
    'uy',
);

const COLON = /[^\S\n]*:/y;

const DELIMITER = /\/-|-\//g;

/** Where the comment in a block that begins at `start` ends, with the comments within it; at the end of the code if it is not ended. */
function commentEnd(code: string, start: number): number {
    let depth = 0;
    DELIMITER.lastIndex = start;
    for (let found = DELIMITER.exec(code); found !== null; found = DELIMITER.exec(code)) {
        depth += found[0] === '/-' ? 1 : -1;
        if (depth === 0) {
            return DELIMITER.lastIndex;
        }
    }
    return code.length;
}

/** Whether a colon follows on the line: the word before it names a field, `left : α` or `left := h`, not a tactic. */
function colonFollows(code: string, end: number): boolean {
    COLON.lastIndex = end;
    return COLON.test(code);
}

function tokenize(code: string): TokenRange[] {
    const ranges: TokenRange[] = [];
    // Whether a tactic may begin at the piece, and whether a name there is one a definition gives.
    let tactic = true;
    let defines = false;
    const classOf = (name: string, end: number): HighlightTokenClass | undefined => {
        if (KEYWORDS.has(name)) {
            return 'keyword';
        }
        if (defines) {
            return 'function';
        }
        if (LITERALS.has(name)) {
            return 'literal';
        }
        return tactic && TACTICS.has(name.replace(/[!?]$/, '')) && !colonFollows(code, end) ? 'keyword' : undefined;
    };
    PIECE.lastIndex = 0;
    for (let found = PIECE.exec(code); found !== null; found = PIECE.exec(code)) {
        const piece = found[0];
        const { block, name, head, space, ...rest } = found.groups ?? {};
        const start = found.index;
        const end = block === undefined ? start + piece.length : commentEnd(code, start);
        PIECE.lastIndex = end;
        let className: HighlightTokenClass | undefined = CLASSES.find((group) => rest[group] !== undefined);
        if (block !== undefined) {
            className = 'comment';
        } else if (name !== undefined) {
            className = classOf(name, end);
        }
        if (className !== undefined) {
            ranges.push({ start, end, className });
        }
        if (head !== undefined) {
            tactic = true;
        } else if (space === undefined && className !== 'comment') {
            defines = DEFINING.has(piece);
            tactic = BEFORE_TACTIC.has(piece);
        }
    }
    return ranges;
}

/** The language Lean 4, by the names a block may give it. */
export const lean = defineLanguage({ name: 'lean', aliases: ['lean4'], tokenize });
