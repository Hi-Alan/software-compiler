package prespec

// EffectiveFormFields resolves the portable form order.
func EffectiveFormFields(view View) []string {
	if len(view.Groups) > 0 {
		var fields []string
		for _, g := range view.Groups {
			fields = append(fields, g.Fields...)
		}
		return fields
	}
	if len(view.Blocks) > 0 {
		var fields []string
		for _, b := range view.Blocks {
			fields = append(fields, b.Fields...)
		}
		return fields
	}
	return append([]string(nil), view.Fields...)
}

// MaterializeBlocks turns group syntax into the portable block representation.
func MaterializeBlocks(view View) []BlockSpec {
	if len(view.Blocks) > 0 {
		return append([]BlockSpec(nil), view.Blocks...)
	}
	out := make([]BlockSpec, 0, len(view.Groups))
	for _, g := range view.Groups {
		out = append(out, BlockSpec{ID: g.ID, Type: "field-group", Title: g.Title, Fields: append([]string(nil), g.Fields...)})
	}
	return out
}
