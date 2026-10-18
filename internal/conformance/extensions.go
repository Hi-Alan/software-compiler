package conformance

// ExtensionIDs is the closed set of values accepted for Options.Extensions
// by Run. Keep cmd/scc usage text in lockstep (see TestExtensionIDsClosedSet).
var ExtensionIDs = []string{
	"presentation.x6",
	"wire.x6",
	"targets.x6",
	"reporting.x6",
	"service.x6",
	"actions.x6",
	"analytics.x6",
	"interact.x6",
	"layout.x6",
}

// KnownExtension reports whether id is in ExtensionIDs.
func KnownExtension(id string) bool {
	for _, ext := range ExtensionIDs {
		if ext == id {
			return true
		}
	}
	return false
}
