import Graders

open Graders

namespace SessionDuration

-- One archive group, after agent-phase filtering and Sequence ordering.
-- The projection represents rejected numeric fields as NULL, not as zero.
private def durations (rows : List Usage) : List (Option Float) :=
  rows.map fun row => nonnegative row.duration

private def present (fields : List (Option Float)) := fields.filterMap id

private def orderedSum (values : List Float) : Option Float :=
  if values.isEmpty then none else some (values.foldl (· + ·) 0)

private def countedSum (fields : List (Option Float)) : Option Float :=
  if fields.length = (present fields).length then orderedSum (present fields) else none

private theorem noneFold (fields : List (Option Float)) :
    fields.foldl addFloat none = none := by
  induction fields with
  | nil => rfl
  | cons _ _ ih => exact ih

-- COUNT(*) = COUNT(DurationMs) precisely recovers the null-propagating
-- upstream fold. No reordering, associativity, or exact addition is assumed.
private theorem strictFold (fields : List (Option Float)) (a : Float) :
    fields.foldl addFloat (some a) =
      if fields.length = (present fields).length then
        some ((present fields).foldl (· + ·) a) else none := by
  induction fields generalizing a with
  | nil => rfl
  | cons x xs ih =>
    cases x with
    | none =>
      have h := List.length_filterMap_le (f := @id (Option Float)) (l := xs)
      simp [present, addFloat, noneFold, show xs.length + 1 ≠ (xs.filterMap id).length by omega]
    | some x => simpa [present, addFloat] using ih (a + x)

private theorem counted_eq (rows : List Usage) :
    countedSum (durations rows) =
      if rows.isEmpty then none else (separateTotals rows).duration := by
  cases rows with
  | nil => rfl
  | cons u us =>
    let fields := durations (u :: us)
    have mapped (rows : List Usage) : (durations rows).foldl addFloat (some 0) =
        (separateTotals rows).duration := by
      simp [durations, List.foldl_map, separateTotals]
    rw [← mapped]
    change countedSum fields = fields.foldl addFloat (some 0)
    rw [strictFold]
    unfold countedSum
    split
    · rename_i h
      have hn : (present fields).isEmpty = false := by
        cases he : present fields with
        | nil => rw [he] at h; simp [fields, durations] at h
        | cons => rfl
      simp [orderedSum, hn]
    · rfl

-- SQL's first valid execution.result is upstream's first successful lookup,
-- including when earlier results are unusable or no usable result exists.
private theorem firstFallback (rows : List (Option Float)) :
    (rows.filterMap nonnegative).head? = rows.findSome? nonnegative := by
  induction rows with
  | nil => rfl
  | cons x xs ih => cases h : nonnegative x <;> simp [h, ih, List.findSome?]

private def archiveValue (proxy report : List Usage) (results : List (Option Float)) :=
  let total := if proxy.length > 0 then countedSum (durations proxy)
    else countedSum (durations report)
  let usage := total.bind fun n => if n ≤ maxSafe then some n else none
  usage.orElse fun _ => (results.filterMap nonnegative).head?

-- Float operations in Lean are opaque. Qualify only the numerical domain:
-- a nonfinite selected sum must not pass the SQL upper bound (positive
-- overflow is rejected). No agreement of grader outputs is a hypothesis.
theorem executionDuration (proxy report : List Usage) (results : List (Option Float))
    (qualified : ∀ n, (separateTotals (if proxy.isEmpty then report else proxy)).duration = some n →
      n ≤ maxSafe → n.isFinite = true) :
    archiveValue proxy report results = executionDurationImpl
      { usage := if proxy.isEmpty then report else proxy, fallbackDurations := results } := by
  rw [← executionDuration_equivalent]
  let rows := if proxy.isEmpty then report else proxy
  have chosen : (if proxy.length > 0 then countedSum (durations proxy)
      else countedSum (durations report)) = countedSum (durations rows) := by
    cases proxy <;> simp [rows]
  unfold archiveValue
  rw [chosen, counted_eq, firstFallback]
  change _ = durationValue rows (separateTotals rows).duration results
  unfold durationValue
  cases rows.isEmpty <;> simp only [Bool.false_eq_true, if_false, if_true]
  · cases h : (separateTotals rows).duration with
    | none => rfl
    | some n =>
      by_cases hl : n ≤ maxSafe
      · simp [hl, qualified n h hl]
      · simp [hl]
  · rfl

end SessionDuration
