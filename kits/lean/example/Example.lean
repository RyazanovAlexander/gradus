module

import Mathlib.Tactic

/-! A lesson's file: a definition, and theorems about it proved by tactics, with Mathlib. -/

/-- The sum of the first `n` odd numbers. -/
def oddSum : ℕ → ℕ
  | 0 => 0
  | n + 1 => oddSum n + (2 * n + 1)

theorem oddSum_eq_sq (n : ℕ) : oddSum n = n ^ 2 := by
  induction n with
  | zero => rfl
  | succ n ih => rw [oddSum, ih]; ring

theorem oddSum_le (n : ℕ) : n ≤ oddSum n := by
  rw [oddSum_eq_sq]
  nlinarith
