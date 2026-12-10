// Emit a session-query for one upstream manifest entry with a fresh work budget.
// Leave the historical, dual-backend replay definitions unchanged.
import { readFileSync } from "node:fs";

const cutoffs = new Map([
  ["recurrence-determinism", 4472],
  ["recurrence-laminarity", 3162],
  ["recurrence-trapping-time", 3162],
]);
const id = process.argv[2];
if (!cutoffs.has(id) || process.argv.length !== 3) {
  throw new Error(`Specify one grader: ${[...cutoffs.keys()].join(", ")}`);
}
const base = new URL(`../server/internal/sessionarchive/testdata/graders/${id}.json`, import.meta.url);
const query = JSON.parse(readFileSync(base, "utf8"));
const reason = query["post-aggregate"].find(step => step.as === "reason");
// Preserve stricter archive qualifications, and gate value and availability
// together through their existing dependency on reason.
reason.as = "archiveReason";
query["post-aggregate"].splice(query["post-aggregate"].indexOf(reason) + 1, 0, {
  as: "reason", function: "if", args: [
    { function: "and", args: [
      { function: "equals", args: [{ field: "archiveReason" }, { value: "measured" }] },
      { function: "gt", args: [{ field: "n" }, { value: cutoffs.get(id) }] },
    ] },
    { value: "comparison-budget" }, { field: "archiveReason" },
  ],
});
console.log(JSON.stringify(query));
