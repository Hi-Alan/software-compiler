package scc

import (
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

// The L3 request surface (S3c): the whitelists DP derived for a list action,
// applied to an incoming request. The sets are DP's ruling — this file narrows
// the transport to them and never widens them; a query parameter outside the
// whitelist is ignored, which is what makes "an undeclared parameter changes
// nothing" a property of the artifact rather than an accident.

// QuerySpec is one list endpoint's request surface: the filterable keys (as
// logical-name → physical-column pairs) and the sortable logical names.
type QuerySpec struct {
	Filters  map[string]string
	Sortable []string
}

// Values reads the declared filter keys from the request. The declared
// envelope is `filter[logical]=value` — the wire's spelling, and the one the
// PHP target reads; the flat `?logical=value` form stays readable so a client
// written against the older surface keeps working. The envelope wins when a
// request carries both. A key the request omits is absent, never empty, so
// "not sent" and "sent empty" stay the same non-filter.
func (s QuerySpec) Values(c *gin.Context) map[string]any {
	values := make(map[string]any, len(s.Filters))
	for logical := range s.Filters {
		if raw := c.Query("filter[" + logical + "]"); raw != "" {
			values[logical] = raw
			continue
		}
		if raw := c.Query(logical); raw != "" {
			values[logical] = raw
		}
	}
	return values
}

// Where composes the equality predicates the request declared. Only keys the
// whitelist carries are read, and the value binds — never interpolates.
func (s QuerySpec) Where(c *gin.Context) ([]string, []any) {
	return s.WhereValues(s.Values(c))
}

// WhereValues composes the same predicates from explicit values: the stored
// filter a saved view carries rather than a request. The whitelist decides
// membership, the loop order is normalized by sortPairs, and a non-string
// value is skipped — the read surface is equality-only, so the request face
// cannot express anything a stored value would add here.
func (s QuerySpec) WhereValues(values map[string]any) ([]string, []any) {
	var clauses []string
	var args []any
	for logical, column := range s.Filters {
		raw, ok := values[logical]
		if !ok || raw == nil {
			continue
		}
		text, ok := raw.(string)
		if !ok || text == "" {
			continue
		}
		clauses = append(clauses, column+" = ?")
		args = append(args, text)
	}
	// The order is the whitelist's own iteration order, which is not stable:
	// sort the clauses so the same values always compose the same SQL.
	if len(clauses) > 1 {
		sortPairs(&clauses, &args)
	}
	return clauses, args
}

// Order resolves the request's sort key against the whitelist. An undeclared
// key — or none at all — falls back to the stable newest-first ordering the
// list contract declares.
func (s QuerySpec) Order(c *gin.Context, columnOf func(string) string) string {
	return s.OrderKey(c.Query("sort"), c.Query("direction"), columnOf)
}

// OrderKey resolves an explicit sort key — a saved view's stored
// `{field, direction}` pair — through the same whitelist Order applies to a
// request. A stored key outside the whitelist falls back exactly as an
// undeclared request key does.
func (s QuerySpec) OrderKey(key, direction string, columnOf func(string) string) string {
	if key != "" {
		for _, allowed := range s.Sortable {
			if allowed == key {
				dir := strings.ToUpper(direction)
				if dir != "ASC" && dir != "DESC" {
					dir = "ASC"
				}
				return columnOf(key) + " " + dir
			}
		}
	}
	return "id DESC"
}

// sortPairs sorts parallel clause/argument slices by clause, keeping the two
// in step.
func sortPairs(clauses *[]string, args *[]any) {
	for i := 1; i < len(*clauses); i++ {
		for j := i; j > 0 && (*clauses)[j-1] > (*clauses)[j]; j-- {
			(*clauses)[j-1], (*clauses)[j] = (*clauses)[j], (*clauses)[j-1]
			(*args)[j-1], (*args)[j] = (*args)[j], (*args)[j-1]
		}
	}
}

// Search composes the keyword-search predicate over the declared columns: one
// LIKE per column, OR-ed. An empty search contributes nothing.
func Search(c *gin.Context, columns []string) (string, []any) {
	return SearchValue(c.Query("search"), columns)
}

// SearchValue composes the keyword predicate from an explicit term. It is the
// value face of Search, so a caller resolving a term from somewhere other than
// the request composes the identical clause.
func SearchValue(keyword string, columns []string) (string, []any) {
	if keyword == "" || len(columns) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns))
	for _, column := range columns {
		parts = append(parts, column+" LIKE ?")
		args = append(args, "%"+keyword+"%")
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}

// WhereClause renders a predicate list as a SQL fragment; empty is the
// unconstrained query.
func WhereClause(clauses []string) string {
	if len(clauses) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(clauses, " AND ")
}

// SortedKeys returns a map's keys in lexical order. A Go map's iteration
// order is deliberately randomized, and the write path composes its column
// list from one: sorting is what makes the same request produce the same
// statement on every build and every run.
func SortedKeys(values map[string]any) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// InsertSQL composes an INSERT from a column list. The values bind; nothing
// the request carried ever reaches the statement text.
func InsertSQL(table string, columns []string) string {
	return "INSERT INTO " + table + " (" + strings.Join(columns, ", ") + ") VALUES (" +
		strings.TrimRight(strings.Repeat("?, ", len(columns)), ", ") + ")"
}

// UpdateSetSQL composes the SET clause of an UPDATE from a column list, in
// the caller's order.
func UpdateSetSQL(columns []string) string {
	parts := make([]string, 0, len(columns))
	for _, column := range columns {
		parts = append(parts, column+" = ?")
	}
	return " SET " + strings.Join(parts, ", ")
}
