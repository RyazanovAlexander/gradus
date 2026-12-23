// The tokens of Lean by gradus's own definition (lean.ts), through the highlighter that loads it.
import { describe, expect, it } from 'vitest';

import { loadHighlighter, tokensOf } from './highlight';

describe('lean', async () => {
    const highlighter = await loadHighlighter();
    /** The pieces of the code that have a class, each as the class and its text; the pieces are the code whole. */
    const marked = (code: string) => {
        const tokens = tokensOf(highlighter, 'lean', code) ?? [];
        expect(tokens.map((token) => token.value).join('')).toBe(code);
        return tokens
            .filter((token) => token.className !== undefined)
            .map((token) => `${token.className} ${token.value}`);
    };

    it('marks a definition and a proof, with the symbols of mathematics left as they are', () => {
        expect(
            marked(`import Mathlib.Tactic

/-- The sum of the first \`n\` odd numbers. -/
def oddSum : ℕ → ℕ
  | 0 => 0
  | n + 1 => oddSum n + (2 * n + 1)

@[simp] theorem oddSum_eq_sq (n : ℕ) : oddSum n = n ^ 2 := by
  induction n with
  | zero => rfl
  | succ n ih => rw [oddSum, ih]; ring -- по индукции`),
        ).toEqual([
            'keyword import',
            'comment /-- The sum of the first `n` odd numbers. -/',
            'keyword def',
            'function oddSum',
            'number 0',
            'number 0',
            'number 1',
            'number 2',
            'number 1',
            'meta @[simp]',
            'keyword theorem',
            'function oddSum_eq_sq',
            'number 2',
            'keyword by',
            'keyword induction',
            'keyword with',
            'keyword rfl',
            'keyword rw',
            'keyword ring',
            'comment -- по индукции',
        ]);
    });

    it('marks a comment with the comments within it, and one the model has not ended yet', () => {
        expect(marked('/- a /- b -/ c -/ def x := 1')).toEqual([
            'comment /- a /- b -/ c -/',
            'keyword def',
            'function x',
            'number 1',
        ]);
        expect(marked('/-! a /- b -/\ndef x')).toEqual(['comment /-! a /- b -/\ndef x']);
    });

    it('marks strings and characters, and does not take the prime of a name for one', () => {
        expect(marked(String.raw`#eval s!"{x} \" -- ∀" ++ r#"a "b" \"# ++ "--"`)).toEqual([
            'keyword #eval',
            String.raw`string s!"{x} \" -- ∀"`,
            String.raw`string r#"a "b" \"#`,
            'string "--"',
        ]);
        expect(marked(String.raw`['a', '\n', '\'', 'λ', h', h'']`)).toEqual([
            "string 'a'",
            String.raw`string '\n'`,
            String.raw`string '\''`,
            "string 'λ'",
        ]);
        expect(marked("f '' s ∩ g ⁻¹' t")).toEqual([]);
        expect(marked('#eval "not ended\ndef')).toEqual(['keyword #eval', 'string "not ended\ndef']);
    });

    it('marks a tactic where one may begin, and leaves a name of the same letters', () => {
        expect(marked('  constructor <;> simp only [h, foo.simp] at h₁ ⊢\n  · exact ⟨left, h.right⟩')).toEqual([
            'keyword constructor',
            'keyword simp',
            'keyword only',
            'keyword at',
            'keyword exact',
        ]);
        expect(marked('  try simp?; (norm_num) ')).toEqual(['keyword try', 'keyword simp?', 'keyword norm_num']);
        expect(marked('  left : a\n  right := b')).toEqual([]);
        expect(marked('| intro x hx => use x')).toEqual(['keyword use']);
    });

    it('marks a word of the language alone, not a part of a name', () => {
        expect(marked('fun x ↦ x.fun + Foo.end + defx + «def»')).toEqual(['keyword fun']);
        expect(marked('λ x => p.1 + (p).2 + x₁ + 2n + 0x1F + 1.5e3 + #v[1]')).toEqual([
            'keyword λ',
            'number 0x1F',
            'number 1.5e3',
            'number 1',
        ]);
        expect(marked('instance : Add ℤ√2 := sorry')).toEqual(['keyword instance', 'number 2', 'keyword sorry']);
        expect(marked('class inductive Nat.Odd'.concat(' : ℕ → Prop'))).toEqual([
            'keyword class',
            'keyword inductive',
            'function Nat.Odd',
            'keyword Prop',
        ]);
        expect(marked('if b then true else false')).toEqual([
            'keyword if',
            'keyword then',
            'literal true',
            'keyword else',
            'literal false',
        ]);
    });
});
