import Graders

open Graders

namespace SessionTokenGraders

/- One group, after selecting the agent proxy family if nonempty, otherwise
the report family. Rows are in Sequence order. The projection premise is
row-local: a promoted token is present exactly as `token` decodes it, with
the same integer value. Neither source selection nor SQL lowering is proved. -/

private def complete (xs : List Usage) (f : Usage → Option α) : Prop :=
  (xs.filter fun u => (f u).isSome).length = xs.length

private instance (xs : List Usage) (f : Usage → Option α) : Decidable (complete xs f) :=
  inferInstanceAs (Decidable (_ = xs.length))

-- A strict fold loses its result on a missing row. SQL counts valid rows
-- separately and reduces non-NULLs; their equality needs no associativity.
private theorem guardFold (xs : List Usage) (f : Usage → Option α)
    (op : β → α → β) (start : Option β) :
    xs.foldl (fun a u => a.bind fun b => (f u).bind fun v => some (op b v)) start =
      (if complete xs f then start.map (fun b => (xs.filterMap f).foldl op b) else none) := by
  induction xs generalizing start with
  | nil => cases start <;> rfl
  | cons u us ih =>
    simp only [List.foldl_cons, ih, complete, List.length_filter_eq_length_iff,
      List.mem_cons, forall_eq_or_imp]
    cases h : f u <;> cases start <;> simp [h]

private abbrev input (u : Usage) := token u.input
private abbrev inputF (u : Usage) := floatToken u.input
private abbrev outputF (u : Usage) := floatToken u.output

-- A zero seed is equivalent for the positive-peak branch, including empty
-- groups (a SQL NULL max also cannot be a positive denominator).
private def peak (xs : List Usage) :=
  (xs.filterMap inputF).foldl (fun a b => if a < b then b else a) 0

private theorem peak_eq (xs : List Usage) : peak xs = xs.foldl peakStep 0 := by
  unfold peak
  rw [List.foldl_filterMap]
  congr 1
  funext a u
  unfold inputF peakStep
  cases floatToken u.input <;> rfl

-- Exact nonnegative integer SUM; the backend must retain the full integer
-- until a single correctly rounded conversion (`natFloat`) before division.
def archiveWorkingSet (xs : List Usage) : Option Float :=
  if complete xs input ∧ 0 < peak xs then
    finite (natFloat (xs.filterMap input).sum / peak xs)
  else none

private theorem sumFrom (ns : List Nat) (a : Nat) :
    ns.foldl (· + ·) a = a + ns.sum := by
  induction ns generalizing a with
  | nil => simp
  | cons n ns ih => simp [ih, Nat.add_assoc]

theorem workingSet (xs : List Usage) :
    archiveWorkingSet xs = workingSetRebuildFactorImpl { usage := xs } := by
  rw [← workingSetRebuildFactor_equivalent]
  unfold workingSetRebuildFactorSpec workingSetValue separateTotals archiveWorkingSet
  have strict : xs.foldl (fun a u => addNat a (input u)) (some 0) =
      (if complete xs input then some ((xs.filterMap input).foldl (· + ·) 0) else none) :=
    guardFold xs input (· + ·) (some 0)
  dsimp only
  rw [strict, ← peak_eq]
  by_cases c : complete xs input <;> simp [c, sumFrom]

private def pairedCount (xs : List Usage) :=
  (xs.filter fun u => (inputF u).isSome && (outputF u).isSome).length

private theorem paired_complete (xs : List Usage) :
    pairedCount xs = xs.length ↔ complete xs inputF ∧ complete xs outputF := by
  simp only [pairedCount, complete, List.length_filter_eq_length_iff, Bool.and_eq_true]
  constructor
  · intro h
    exact ⟨fun u hu => (h u hu).1, fun u hu => (h u hu).2⟩
  · intro ⟨hi, ho⟩ u hu
    exact ⟨hi u hu, ho u hu⟩

private def orderedSum (xs : List Usage) (f : Usage → Option Float) : Float :=
  (xs.filterMap f).foldl (· + ·) 0

-- This formulation models the two SUMs as ordered binary64 additions, not
-- as associative or as an unconditional cast of a wide integer total.
-- Separating the column reducer lets the wide-SUM theorem below express
-- exactly which binary64 facts a backend has to establish.
def archiveContextWith (xs : List Usage) (s t : Float) : Option Float :=
  if pairedCount xs = xs.length then do
    let head ← xs.head?
    let i ← inputF head
    let o ← outputF head
    if s <= maxSafe && t <= maxSafe && i + o > 0 then finite ((s + t) / (i + o)) else none
  else none

theorem contextGrowth (xs : List Usage) :
    archiveContextWith xs (orderedSum xs inputF) (orderedSum xs outputF) =
      contextGrowthImpl { usage := xs } := by
  rw [← contextGrowth_equivalent]
  unfold contextGrowthSpec contextValue separateTotals archiveContextWith
  dsimp only
  -- Rewrite strict additions without changing either column's addition order.
  have strict (f : Usage → Option Float) :
      xs.foldl (fun a u => addFloat a (f u)) (some 0) =
        (if complete xs f then some (orderedSum xs f) else none) := guardFold xs f (· + ·) (some 0)
  rw [strict inputF, strict outputF]
  simp only [paired_complete]
  by_cases ci : complete xs inputF <;> by_cases co : complete xs outputF <;>
    simp [ci, co] <;> cases xs.head? <;> simp <;>
    rename_i u <;> cases floatToken u.input <;> cases floatToken u.output <;> rfl

-- Unsafe columns need not round to the same value: only the rejection must
-- agree. Accepted columns must agree as binary64 values, not approximately.
def agreesWhenSafe (wide ordered : Float) : Prop :=
  (wide ≤ maxSafe ↔ ordered ≤ maxSafe) ∧ (wide ≤ maxSafe → wide = ordered)

-- Local rounding obligations, not hypotheses about the final aggregates.
-- `step` only needs to hold for integer tokens actually present. It accounts
-- for exact addition in the safe range and staying above the cap afterward.
theorem wideColumn (ns : List Nat)
    (zero : agreesWhenSafe (natFloat 0) 0)
    (step : ∀ k ∈ ns, ∀ n a, agreesWhenSafe (natFloat n) a →
      agreesWhenSafe (natFloat (n + k)) (a + natFloat k)) :
    agreesWhenSafe (natFloat ns.sum) ((ns.map natFloat).foldl (· + ·) 0) := by
  suffices advance : ∀ n a, agreesWhenSafe (natFloat n) a →
      agreesWhenSafe (natFloat (n + ns.sum)) ((ns.map natFloat).foldl (· + ·) a) by
    simpa using advance 0 0 zero
  induction ns with
  | nil => simp
  | cons k ks ih =>
    intro n a h
    simpa [Nat.add_assoc] using ih (fun j hj => step j (by simp [hj]))
      (n + k) (a + natFloat k) (step k (by simp) n a h)

private theorem projectedSum (xs : List Usage) (col : Usage → Option Float) :
    orderedSum xs (fun u => floatToken (col u)) =
      (((xs.filterMap fun u => token (col u)).map natFloat).foldl (· + ·) 0) := by
  simp [orderedSum, floatToken, List.map_filterMap]

theorem contextGrowthWide (xs : List Usage)
    (zero : agreesWhenSafe (natFloat 0) 0)
    (step : ∀ u ∈ xs, ∀ k, token u.input = some k ∨ token u.output = some k →
      ∀ n a, agreesWhenSafe (natFloat n) a →
        agreesWhenSafe (natFloat (n + k)) (a + natFloat k)) :
    archiveContextWith xs (natFloat (xs.filterMap input).sum)
      (natFloat (xs.filterMap fun u => token u.output).sum) =
      contextGrowthImpl { usage := xs } := by
  rw [← contextGrowth]
  have column (col : Usage → Option Float) (side : col = Usage.input ∨ col = Usage.output) :
      agreesWhenSafe (natFloat (xs.filterMap fun u => token (col u)).sum)
        (orderedSum xs fun u => floatToken (col u)) := by
    rw [projectedSum]
    apply wideColumn _ zero
    intro k hk
    obtain ⟨u, hu, eq⟩ := List.mem_filterMap.mp hk
    apply step u hu k
    rcases side with rfl | rfl
    · exact Or.inl eq
    · exact Or.inr eq
  obtain ⟨hi, ei⟩ := column Usage.input (Or.inl rfl)
  obtain ⟨ho, eo⟩ := column Usage.output (Or.inr rfl)
  by_cases i : natFloat (xs.filterMap input).sum ≤ maxSafe
  · by_cases o : natFloat (xs.filterMap fun u => token u.output).sum ≤ maxSafe
    · rw [ei i, eo o]
    · have h := mt ho.mpr o
      simp [archiveContextWith, o, h, outputF]
  · have h := mt hi.mpr i
    simp [archiveContextWith, i, h, inputF]

end SessionTokenGraders
