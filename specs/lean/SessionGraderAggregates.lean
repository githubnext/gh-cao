import Graders

open Graders

namespace SessionGraderAggregates

-- Count both agent-phase families before choosing; upstream chooses the list
-- before counting. The archive's zero-to-null branch is Graders.stepValue.
theorem stepCount (proxy report : List Usage) :
    stepValue (if proxy.length > 0 then proxy.length else report.length) =
      executionStepCountImpl { usage := if proxy.isEmpty then report else proxy } := by
  rw [← executionStepCount_equivalent]
  cases proxy <;> simp [executionStepCountSpec]

-- Each DataType group has already applied authoritative receipt suppression.
-- The outer archive SUM must preserve every eligible receipt across groups.
private theorem sumEligible (groups : List (List Bool)) :
    (groups.map (fun g => (g.filter id).length)).sum =
      (groups.flatten.filter id).length := by
  induction groups with
  | nil => rfl
  | cons g gs ih => simp [List.filter_append, ih]

theorem artifactCount (groups : List (List Bool)) :
    finite (natFloat ((groups.map (fun g => (g.filter id).length)).sum)) =
      artifactProductionImpl { artifacts := groups.flatten } := by
  rw [sumEligible, ← artifactProduction_equivalent]
  rfl

end SessionGraderAggregates
