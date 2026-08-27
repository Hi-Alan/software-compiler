package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// PaginationPattern provides list-pagination capabilities for crud entities.
type PaginationPattern struct{}

func (PaginationPattern) Name() string { return "pagination" }

// Requires gates pagination behind crud: you cannot paginate an entity that is
// not itself a CRUD entity.
func (PaginationPattern) Requires() []string { return []string{"crud"} }

type paginationConfig struct {
	Mode                   string            `json:"mode"`
	StableSortColumn       string            `json:"stable_sort_column"`
	DefaultPageSize        *int64            `json:"default_page_size"`
	MaxPageSize            *int64            `json:"max_page_size"`
	PerContextOverrides    map[string]string `json:"per_context_overrides"`
}

const (
	paginationModeCursor = "cursor"
	paginationModeOffset = "offset"
)

func defaultInt64(v, def int64) *int64 {
	if v == 0 {
		v = def
	}
	return &v
}

func (PaginationPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg paginationConfig
	if err := decodeParams("pagination", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	e := ctx.Entity.Name

	// --- mode validation ---
	mode := cfg.Mode
	switch mode {
	case "", paginationModeCursor, paginationModeOffset:
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("pagination", e, "PAT-PAG-000",
			fmt.Sprintf("pagination mode %q is not one of cursor|offset", cfg.Mode))
	}

	if mode == "" {
		mode = paginationModeOffset
	}

	// --- cursor mode requires stable_sort_column ---
	stableSortColumn := cfg.StableSortColumn
	if mode == paginationModeCursor && stableSortColumn == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("pagination", e, "PAT-PAG-001",
			"cursor mode requires stable_sort_column")
	}

	defaultPageSize := int64(100)
	maxPageSize := int64(1000)
	if cfg.DefaultPageSize != nil {
		defaultPageSize = *cfg.DefaultPageSize
	}
	if cfg.MaxPageSize != nil {
		maxPageSize = *cfg.MaxPageSize
	}

	cursorSupport := mode == paginationModeCursor

	return capir.EntityCapabilities{
		Entity:               e,
		Patterns:             []string{"pagination"},
		Paginated:            true,
		CursorSupport:        cursorSupport,
		StableSortColumn:     stableSortColumn,
		DefaultPageSize:      defaultPageSize,
		MaxPageSize:          maxPageSize,
		PerContextPageSizeOverrides: cfg.PerContextOverrides,
	}, nil
}
