import RecurrenceBudget
import SessionGraderAggregates
import SessionDuration
import SessionTokenGraders

open Lean Elab Command

-- Apply the upstream audit's axiom allowlist to the local proof endpoints.
run_cmd do
  for decl in [``SessionGraderAggregates.stepCount, ``SessionGraderAggregates.artifactCount,
      ``SessionDuration.executionDuration, ``SessionTokenGraders.workingSet,
      ``SessionTokenGraders.contextGrowth, ``SessionTokenGraders.contextGrowthWide,
      ``RecurrenceBudget.determinism, ``RecurrenceBudget.verticalLines] do
    unless ((← getEnv).find? decl).any (fun c => c matches .thmInfo _) do
      throwError "{decl} is not a theorem"
    for ax in ← collectAxioms decl do
      unless [``propext, ``Classical.choice, ``Quot.sound].contains ax do
        throwError "{decl} depends on an unexpected axiom: {ax}"
