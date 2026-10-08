package tir2

// RequestProjection carries the L3 query contract without depending on DP.
// The lower copies these resolved facts; target spelling remains Renderer-side.
type RequestProjection struct {
	Entity     string             `yaml:"entity"`
	FilterKeys []string           `yaml:"filter_keys,omitempty"`
	QueryKeys  []string           `yaml:"query_keys,omitempty"`
	Sortable   []string           `yaml:"sortable,omitempty"`
	SearchKeys []string           `yaml:"search_keys,omitempty"`
	Pagination *RequestPagination `yaml:"pagination,omitempty"`
}

type RequestPagination struct {
	Mode          string `yaml:"mode"`
	DefaultSize   int64  `yaml:"default_size"`
	MaxSize       int64  `yaml:"max_size"`
	StableSortKey string `yaml:"stable_sort_key,omitempty"`
}
