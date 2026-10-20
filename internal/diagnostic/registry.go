package diagnostic

import (
	"fmt"
	"sort"
	"strings"
)

// registry indexes codeTable by code. It is built once at init so that
// Lookup does not scan the table.
var registry = func() map[string]CodeDef {
	m := make(map[string]CodeDef, len(codeTable))
	for _, d := range codeTable {
		if _, dup := m[d.Code]; dup {
			panic("diagnostic: duplicate code in table: " + d.Code)
		}
		m[d.Code] = d
	}
	return m
}()

// Lookup returns the definition of a registered code.
func Lookup(code string) (CodeDef, bool) {
	d, ok := registry[code]
	return d, ok
}

// AllCodes returns every registered code sorted by code.
func AllCodes() []CodeDef {
	out := make([]CodeDef, len(codeTable))
	copy(out, codeTable)
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// CodeTable renders the registry as a markdown table, grouped by namespace in
// the order of spec/06 §5.3. Used by `scc codes`.
func CodeTable() string {
	var b strings.Builder
	b.WriteString("| code | severity | namespace | status | meaning |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, ns := range namespaceOrder {
		for _, d := range AllCodes() {
			if d.Namespace != ns {
				continue
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s |\n",
				d.Code, d.Severity, d.Namespace, d.Status, d.Meaning)
		}
	}
	return b.String()
}

// namespaceOrder fixes the presentation order of the table so that output is
// deterministic and reads in the same order as spec/06 §5.3.
var namespaceOrder = []Namespace{
	NamespaceKernel,
	NamespaceExpression,
	NamespacePattern,
	NamespaceCapability,
	NamespaceAction,
	NamespaceProcessing,
	NamespacePresentation,
	NamespaceWire,
	NamespaceI18N,
}
