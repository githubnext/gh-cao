package sessionarchive

import "context"

const compactionSource = "archive-compaction-receipts"

var compactionColumns = []Column{
	{"Namespace", "string"}, {"Repository", "string"}, {"RunId", "string"}, {"RunAttempt", "integer"},
	{"TraceId", "string"}, {"ProjectionId", "string"}, {"PolicyDigest", "string"}, {"EvidenceVersion", "string"},
	{"Sequence", "integer"}, {"ReceiptKey", "integer"}, {"DataVariant", "integer"}, {"Status", "string"},
	{"SourceKind", "string"}, {"EvidenceHeld", "boolean"},
}

// compactionSQL preserves one row per original event. A scoped identity and
// an equal data object are represented by their first sequence, never by an
// identity, payload or cross-trace fingerprint. The definition, not the
// source, decides which groups, statuses and source receipts to count.
func (s *Snapshot) compactionSQL(ctx context.Context) (string, error) {
	events, err := s.sourceSQL(ctx, []string{
		"Namespace", "Repository", "RunId", "RunAttempt", "TraceId", "ProjectionId", "PolicyDigest", "EvidenceVersion",
		"Sequence", "Type", "Component", "Phase", "ProvenancePath", "Status", "PresentFields", "NullFields",
		"OmissionReasons", "PayloadJSON", "Gaps",
	})
	if err != nil {
		return "", err
	}
	// Pinned hasIdentity uses ECMAScript trim and a non-Unicode /i loss
	// marker. Spell the case pairs explicitly rather than Unicode folding.
	identity := func(key string) string {
		path := literal("$." + key)
		text := "json_extract_string(body," + path + ")"
		return "CASE WHEN json_type(body," + path + ")='VARCHAR' AND " + text + "<>'' AND NOT regexp_matches(" + text + "," +
			literal(TrimPattern()) + ") AND NOT regexp_matches(" + text + "," +
			literal(`\*{3}|\[(?:[rR][eE][dD][aA][cC][tT][eE][dD]|[tT][rR][uU][nN][cC][aA][tT][eE][dD]\b[^\]]*)\]|<[rR][eE][dD][aA][cC][tT][eE][dD]>|\([tT][rR][uU][nN][cC][aA][tT][eE][dD]\)`) +
			") THEN " + text + " END"
	}
	// Project marshals approved maps in sorted key order. JSON text equality
	// then agrees with stableStringify for nested strings, booleans, nulls
	// and safe integer tokens. Do not decide a duplicate's equality using
	// DuckDB's decimal serialization in place of JavaScript Number semantics.
	return `WITH events AS (` + events + `),
receipts AS (SELECT *,CASE
 WHEN Type='session.compaction_end' AND Component='agent' AND Phase='agent' THEN 'end'
 WHEN Type='session.collection_warning' THEN 'warning'
 WHEN Type='context.coverage' AND Component='agent' AND Phase='agent'
  AND ProvenancePath IN ('agent-session.jsonl','pi-streaming.jsonl','sandbox/agent/logs/pi-streaming.jsonl') THEN 'canonical-coverage'
 WHEN Type='session.collection' AND Component='collector' AND Phase='conclusion'
  AND ProvenancePath='usage/aw_session.jsonl' THEN 'collector-inventory'
 ELSE '' END AS SourceKind FROM events),
bodies AS (SELECT *,CASE WHEN SourceKind='end' THEN json_extract(PayloadJSON,'$.data') END AS body FROM receipts),
identities AS (SELECT *,` + identity("agentId") + ` AS agent,` + identity("conversationId") + ` AS conversation,` +
		identity("compactionId") + ` AS receipt FROM bodies),
scoped AS (SELECT *,CASE WHEN agent IS NOT NULL AND conversation IS NOT NULL AND receipt IS NOT NULL
 THEN min(Sequence) OVER w END AS ReceiptKey,count(*) OVER w AS copies FROM identities
 WINDOW w AS (PARTITION BY ` + activeColumns + `,agent,conversation,receipt)),
duplicates AS (SELECT *,CASE WHEN ReceiptKey IS NOT NULL AND copies>1 THEN body END AS duplicateBody FROM scoped)
SELECT ` + activeColumns + `,PolicyDigest,EvidenceVersion,Sequence,SourceKind,ReceiptKey,Gaps,
 CASE WHEN ReceiptKey IS NOT NULL THEN min(Sequence) OVER (PARTITION BY ` + activeColumns + `,ReceiptKey,duplicateBody::VARCHAR) END AS DataVariant,
 CASE WHEN SourceKind='end' AND Status IN ('success','failed') THEN Status ELSE '' END AS Status,
 (NOT list_contains(PresentFields,'Provenance') OR list_contains(NullFields,'Provenance')
 OR list_contains(Gaps,'redacted')
 OR (SourceKind='end' AND (
  contains(PayloadJSON,chr(65533)) OR list_contains(OmissionReasons,'data.status:excluded')
  OR (list_contains(Gaps,'unapproved-data-field') AND (ReceiptKey IS NULL OR copies>1))
  OR EXISTS (SELECT 1 FROM json_tree(duplicateBody) j WHERE j.type='DOUBLE'
   OR (j.type IN ('BIGINT','UBIGINT') AND abs(j.atom::HUGEINT)>9007199254740991))
 ))) AS EvidenceHeld
FROM duplicates`, nil
}
