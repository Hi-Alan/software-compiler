package pattern

import (
	"math"
)

func fieldSecurityAdminOnlyWritable(ctx ExpandContext, fieldName string) bool {
	for _, ref := range ctx.Patterns {
		if ref.Name != "field-security" {
			continue
		}
		var cfg fieldSecurityConfig
		if err := decodeParams("field-security", ref.Params, &cfg); err != nil {
			continue
		}
		for _, item := range cfg.Fields {
			if item.Field != fieldName || len(item.WritableBy) == 0 {
				continue
			}
			if len(item.ReadableBy) > 0 {
				continue // readable to others — not admin-only write surface
			}
			for _, role := range item.WritableBy {
				if role != "admin" && role != "admin_only" {
					return false
				}
			}
			return true
		}
	}
	return false
}

func rangeCheckNarrowerThanFieldType(entity HostEntity, cfg rangeCheckConfig) bool {
	if cfg.Min == nil && cfg.Max == nil {
		return false
	}
	ft := hostFieldType(entity, cfg.FieldName)
	intrinsicMin, intrinsicMax, ok := numericIntrinsicRange(ft)
	if !ok {
		return false
	}
	minN, hasMin := numericBound(cfg.Min)
	maxN, hasMax := numericBound(cfg.Max)
	if !hasMin && !hasMax {
		return false
	}
	if hasMin && minN > intrinsicMin {
		return true
	}
	if hasMax && maxN < intrinsicMax {
		return true
	}
	return false
}

func numericIntrinsicRange(fieldType string) (min, max float64, ok bool) {
	switch fieldType {
	case "int", "integer", "int32", "signed_int_32":
		return -math.MaxInt32, math.MaxInt32, true
	case "int64", "big_int", "bigint", "integer_bigint":
		return -1e18, 1e18, true // pragmatic compile-time window
	case "decimal", "money", "quantity":
		return -1e18, 1e18, true
	default:
		return 0, 0, false
	}
}

func numericBound(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
