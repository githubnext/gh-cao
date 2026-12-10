import Std

-- github/gh-aw f1f2e3ba, trajectory_graders.cjs: chargeTrajectoryWork.
-- n counts canonical visits, not raw states. With a fresh batch, the
-- 20M shared budget never binds before the individual 10M limit.
namespace RecurrenceBudget

private def diagonal (n : Nat) := n * (n - 1) / 2
private def vertical (n : Nat) := n * n

private theorem cutoff (cost : Nat → Nat)
    (mono : ∀ {a b}, a ≤ b → cost a ≤ cost b) (k : Nat)
    (last : cost k ≤ 10000000) (next : 10000000 < cost (k+1)) (n : Nat) :
    cost n ≤ 10000000 ↔ n ≤ k := by
  constructor
  · intro fits
    by_cases h : n ≤ k
    · exact h
    · have bound := mono (show k+1 ≤ n by omega)
      omega
  · intro h
    exact Nat.le_trans (mono h) last

theorem determinism (n : Nat) : diagonal n ≤ 10000000 ↔ n ≤ 4472 := by
  apply cutoff diagonal _ 4472 (by decide) (by decide)
  intro a b h
  exact Nat.div_le_div_right (Nat.mul_le_mul h (Nat.sub_le_sub_right h 1))

theorem verticalLines (n : Nat) : vertical n ≤ 10000000 ↔ n ≤ 3162 := by
  apply cutoff vertical _ 3162 (by decide) (by decide)
  intro a b h
  exact Nat.mul_le_mul h h

end RecurrenceBudget
