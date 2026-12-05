package query

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/githubnext/gh-cao/server/internal/sqlbuilder"
)

// OutputStatement returns typed values and presence flags for bounded wire
// serialization. It does not construct a JSON document for every source row.
func (plan SQLPlan) OutputStatement(name string, offset, limit int) (string, []any, []string, error) {
	relation, exists := plan.Outputs[name]
	if !exists || relation.SQL == "" {
		return "", nil, nil, errors.New("SQL output is not declared")
	}
	if offset < 0 || limit <= 0 || limit > MaxOutputRows {
		return "", nil, nil, errors.New("invalid SQL output page")
	}
	fields := sortedSQLFields(relation.Columns)
	projection := make([]string, 0, max(1, len(fields)*2))
	for index, field := range fields {
		column := relation.Columns[field]
		projection = append(projection, column.Expression+" AS "+SQLIdentifier(field),
			"("+column.Presence+") IS TRUE AS "+SQLIdentifier(fmt.Sprintf("__present_%d", index)))
	}
	if len(projection) == 0 {
		projection = append(projection, "TRUE AS __empty_projection")
	}
	scoped, scopedArgs, rewritten := plan.Scoped(strings.Join(projection, ","), relation.SQL, relation.Order)
	builder := sqlbuilder.New(scopedArgs...)
	builder.Write("{}\nSELECT {} FROM {} ORDER BY {} LIMIT {} OFFSET {}",
		sqlbuilder.Fragment(scoped), sqlbuilder.Fragment(rewritten[0]),
		sqlbuilder.Fragment(rewritten[1]), sqlbuilder.Fragment(rewritten[2]), limit, offset)
	statement, args, err := builder.Statement()
	return statement, args, fields, err
}

// StatisticsStatement performs cardinality, byte accounting and join-key
// validation in one Postgres execution, sharing the materialized relations.
func (plan SQLPlan) StatisticsStatement() (string, []any, error) {
	seen := map[string]bool{}
	var branches []string
	builder := sqlbuilder.New(plan.Args...)
	for _, step := range plan.Steps {
		if seen[step.Relation] {
			continue
		}
		seen[step.Relation] = true
		bound := builder.Bind(step.Relation)
		branches = append(branches, fmt.Sprintf("SELECT %s::text AS relation, count(*) AS rows, coalesce(sum(pg_column_size(r)),0) AS bytes FROM %s AS r",
			bound, SQLIdentifier(step.Relation)))
	}
	// Every relation is counted here, so each is evaluated once rather than
	// inlined into each of its consumers, including join-key checks.
	counted := strings.ReplaceAll(plan.CTEs, " AS NOT MATERIALIZED (", " AS MATERIALIZED (")
	duplicateJoin := "FALSE"
	if len(plan.JoinKeys) != 0 {
		duplicateJoin = "EXISTS ((" + strings.Join(plan.JoinKeys, ") UNION ALL (") + "))"
	}
	builder.Write("{}\nSELECT s.*, {} AS duplicate_join FROM ({}) AS s",
		sqlbuilder.Fragment(counted), sqlbuilder.Fragment(duplicateJoin),
		sqlbuilder.Fragment(strings.Join(branches, " UNION ALL ")))
	return builder.Statement()
}

// maxInlinedRelationDepth bounds how many compiled relations PostgreSQL may
// inline into one query block before a relation is materialized instead.
const maxInlinedRelationDepth = 6

var (
	sqlRelationName = regexp.MustCompile(`"q[0-9]+"`)
	sqlParameter    = regexp.MustCompile(`\$([0-9]+)`)
)

// neededCTEs computes, for each CTE in cteList, whether it is transitively
// reachable from the starting fragments by relation reference. It is a pure
// function extracted from Scoped's inline closure so the reachability
// closure over a CTE dependency graph is independently testable against
// plain relation-name strings, without constructing a SQLPlan.
func neededCTEs(cteList []string, fragments []string) []bool {
	index := make(map[string]int, len(cteList))
	for position, text := range cteList {
		index[sqlRelationName.FindString(text)] = position
	}
	needed := make([]bool, len(cteList))
	var visit func(text string, own string)
	visit = func(text string, own string) {
		for _, name := range sqlRelationName.FindAllString(text, -1) {
			position, exists := index[name]
			if !exists || name == own || needed[position] {
				continue
			}
			needed[position] = true
			visit(cteList[position], name)
		}
	}
	for _, fragment := range fragments {
		visit(fragment, "")
	}
	return needed
}

// Scoped returns only the CTEs that the compiler fragments transitively
// reference, so Postgres does not plan unrelated relations, together with the
// compact bound arguments they use. The returned fragments are renumbered to
// match and are not otherwise changed.
func (plan SQLPlan) Scoped(fragments ...string) (string, []any, []string) {
	if len(plan.CTEList) == 0 {
		return plan.CTEs, plan.Args, fragments
	}
	// Postgres inlines a relation with one consumer and evaluates a shared
	// relation once; forcing inlining would re-evaluate shared upstream
	// relations for every consumer.
	const forcedInline = " AS NOT MATERIALIZED ("
	needed := neededCTEs(plan.CTEList, fragments)
	included := make([]string, 0, len(plan.CTEList))
	for position, text := range plan.CTEList {
		if needed[position] {
			included = append(included, text)
		}
	}
	queryLog.Printf("sql plan scoped total_ctes=%d included_ctes=%d", len(plan.CTEList), len(included))
	numbers := map[string]int{}
	var args []any
	renumber := func(text string) string {
		return sqlParameter.ReplaceAllStringFunc(text, func(match string) string {
			number, ok := numbers[match]
			if !ok {
				old, _ := strconv.Atoi(match[1:])
				args = append(args, plan.Args[old-1])
				number = len(args)
				numbers[match] = number
			}
			return "$" + strconv.Itoa(number)
		})
	}
	statements := make([]string, len(included))
	depths := make(map[string]int, len(included))
	for position, text := range included {
		name := sqlRelationName.FindString(text)
		depth := 1
		for _, reference := range sqlRelationName.FindAllString(text, -1) {
			if inherited, exists := depths[reference]; exists && reference != name {
				depth = max(depth, inherited+1)
			}
		}
		// Inlining an unbounded chain makes planning cost grow far faster than
		// execution cost: a wide Value dashboard compiles to ~120 nested
		// relations that took seconds to plan and milliseconds to run. Cut the
		// chain at a bounded depth so each planned query block stays small.
		replacement := " AS ("
		if depth > maxInlinedRelationDepth {
			replacement = " AS MATERIALIZED ("
			depth = 0
		}
		depths[name] = depth
		statements[position] = strings.Replace(renumber(text), forcedInline, replacement, 1)
	}
	rewritten := make([]string, len(fragments))
	for position, fragment := range fragments {
		rewritten[position] = renumber(fragment)
	}
	if len(statements) == 0 {
		return "", args, rewritten
	}
	return "WITH " + strings.Join(statements, ",\n"), args, rewritten
}
