package presentation

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/prespec"
)

// formPathModeMismatch reports how a form page path fails to bind its mode
// to the runtime branch the shared form makes on route.params.id. An empty
// string means the path agrees with the mode. validateStructure is the only
// caller: the check is a structural rule, not a render-time one.
//
// edit: exactly one segment is ":id", and no other segment starts with ":".
// create: no segment starts with ":".
func formPathModeMismatch(path, mode string) string {
	var colon []string
	idN := 0
	for _, seg := range strings.Split(path, "/") {
		if seg == "" || !strings.HasPrefix(seg, ":") {
			continue
		}
		colon = append(colon, seg)
		if seg == ":id" {
			idN++
		}
	}
	listed := "none"
	if len(colon) > 0 {
		listed = strings.Join(colon, ", ")
	}
	switch mode {
	case prespec.ModeCreate:
		if len(colon) == 0 {
			return ""
		}
		return fmt.Sprintf("page path %q mode %q fails the create rule: no path segment may start with \":\" (segments %s)", path, mode, listed)
	case prespec.ModeEdit:
		if idN == 1 && len(colon) == 1 {
			return ""
		}
		return fmt.Sprintf("page path %q mode %q fails the edit rule: exactly one path segment must be \":id\" and no other segment may start with \":\" (\":id\" count %d, \":\" segments %s)", path, mode, idN, listed)
	default:
		return ""
	}
}
