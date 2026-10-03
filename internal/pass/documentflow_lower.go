package pass

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

func attachDocumentFlowDerives(
	backend *tir.BackendIR,
	capDoc *capir.Document,
	enr *Enrichment,
	entityByName map[string]bir.Entity,
) {
	type flowHost struct {
		host bir.Entity
		df   *capir.DocumentFlowCapabilities
	}
	var flows []flowHost
	for _, ec := range capDoc.Entities {
		if ec.DocumentFlow == nil {
			continue
		}
		host, ok := entityByName[ec.Entity]
		if !ok {
			continue
		}
		flows = append(flows, flowHost{host: host, df: ec.DocumentFlow})
	}

	for _, fh := range flows {
		source, ok := entityByName[fh.df.SourceEntity]
		if !ok {
			continue
		}
		derive, err := buildDeriveAction(source, fh.host, fh.df, enr, entityByName)
		if err != nil {
			continue
		}
		for i := range backend.Endpoints {
			if backend.Endpoints[i].Resource != source.Name {
				continue
			}
			backend.Endpoints[i].Derives = append(backend.Endpoints[i].Derives, derive)
		}
	}
}

func buildDeriveAction(
	source, target bir.Entity,
	df *capir.DocumentFlowCapabilities,
	enr *Enrichment,
	entityByName map[string]bir.Entity,
) (tir.DeriveAction, error) {
	out := tir.DeriveAction{
		Action:             df.DeriveAction,
		TargetEntity:       target.Name,
		TargetModel:        target.Name,
		TargetParameter:    routeParam(target.Name),
		TraceField:         df.TraceRefField,
		TraceColumn:        enr.ColumnFor(target.Name, df.TraceRefField),
		CopyRefs:           append([]string(nil), df.CopyRefs...),
		AllowRederive:      df.AllowRederive,
		Source:             trace.EntityElement(target.Name),
		TargetInitialState: lifecycleInitial(target),
		TargetOwnerField:   principalField(target),
	}
	if df.SourceGate != nil && df.SourceGate.Name != "" {
		if lc := lifecycleField(source); lc != "" {
			out.SourceGateField = lc
			out.SourceGateState = df.SourceGate.Name
		}
	}
	for _, refName := range df.CopyRefs {
		if !entityHasRelation(&source, refName) {
			continue
		}
		srcLine := relationTarget(&source, refName)
		if srcLine == "" || !entityHasRelation(&target, refName) {
			continue
		}
		tgtLine := relationTarget(&target, refName)
		if tgtLine == "" {
			continue
		}
		out.SourceLineEntity = srcLine
		out.TargetLineEntity = tgtLine
		parentField := parentFieldForLine(entityByName[tgtLine], target.Name)
		out.LineParentFK = enr.ColumnFor(tgtLine, parentField)
		out.SourceLineFKColumn = enr.ColumnFor(srcLine, parentFieldForLine(entityByName[srcLine], source.Name))
		fieldMap := lineFieldMap(entityByName[srcLine], entityByName[tgtLine])
		out.LineFieldMap = fieldMap
		// Iterate the map's source-field names in sorted order: ranging over
		// fieldMap directly would leak Go's randomized map iteration order into
		// LineFieldColumns, and that slice reaches both the emitted IR and the
		// laravel-cap controller template, so the artifact would differ between
		// otherwise identical compiles. Map keys are unique by construction, so
		// sorting them yields a total order with no tie-break needed.
		srcFields := make([]string, 0, len(fieldMap))
		for src := range fieldMap {
			srcFields = append(srcFields, src)
		}
		sort.Strings(srcFields)
		for _, src := range srcFields {
			out.LineFieldColumns = append(out.LineFieldColumns, tir.LineFieldCopy{
				SourceColumn: enr.ColumnFor(srcLine, src),
				TargetColumn: enr.ColumnFor(tgtLine, fieldMap[src]),
			})
		}
	}
	for _, refName := range df.CopyRefs {
		if refName == "lines" || findField(source, refName) == nil {
			continue
		}
		col := enr.ColumnFor(source.Name, refName)
		out.CopyScalarColumns = append(out.CopyScalarColumns, tir.ScalarCopy{
			Field: refName, SourceColumn: col, TargetColumn: enr.ColumnFor(target.Name, refName),
		})
	}
	return out, nil
}

func attachReceiptTransitionHooks(
	backend *tir.BackendIR,
	entityByName map[string]bir.Entity,
	enr *Enrichment,
) {
	receipt, ok := entityByName["Receipt"]
	if !ok {
		return
	}
	order, ok := entityByName["SalesOrder"]
	if !ok {
		return
	}
	if findField(order, "received_cents") == nil {
		return
	}
	if findField(receipt, "sales_order") == nil || findField(receipt, "amount_cents") == nil {
		return
	}
	if !entityHasCompleteTransition(&receipt) {
		return
	}
	hook := tir.TransitionHook{
		Action:       "complete",
		Kind:         "increment_reference",
		RefField:     "sales_order",
		RefColumn:    enr.ColumnFor("Receipt", "sales_order"),
		TargetEntity: "SalesOrder",
		TargetField:  "received_cents",
		AmountField:  "amount_cents",
		AmountColumn: enr.ColumnFor("Receipt", "amount_cents"),
		Source:       trace.EntityElement("Receipt"),
	}
	for i := range backend.Endpoints {
		if backend.Endpoints[i].Resource == "Receipt" {
			backend.Endpoints[i].TransitionHooks = append(backend.Endpoints[i].TransitionHooks, hook)
		}
	}
}

func attachFrontendDerives(frontend *tir.FrontendIR, backend *tir.BackendIR) {
	derivesBySource := map[string][]string{}
	for _, ep := range backend.Endpoints {
		for _, d := range ep.Derives {
			derivesBySource[ep.Resource] = append(derivesBySource[ep.Resource], d.Action)
		}
	}
	for i := range frontend.Apis {
		actions := derivesBySource[frontend.Apis[i].Entity]
		if len(actions) == 0 {
			continue
		}
		frontend.Apis[i].HasDerive = true
		frontend.Apis[i].DeriveActions = append([]string(nil), actions...)
	}
	for i := range frontend.Pages {
		if frontend.Pages[i].Kind != "form" {
			continue
		}
		if actions, ok := derivesBySource[frontend.Pages[i].Entity]; ok && len(actions) > 0 {
			frontend.Pages[i].Derives = make([]tir.DeriveAction, 0, len(actions))
			for _, ep := range backend.Endpoints {
				if ep.Resource != frontend.Pages[i].Entity {
					continue
				}
				frontend.Pages[i].Derives = append(frontend.Pages[i].Derives, ep.Derives...)
			}
			_ = actions
		}
	}
}

func entityHasRelation(e *bir.Entity, name string) bool {
	for _, r := range e.Relations {
		if r.Name == name && r.Type == "collection" {
			return true
		}
	}
	return false
}

func relationTarget(e *bir.Entity, name string) string {
	for _, r := range e.Relations {
		if r.Name == name {
			return r.Target
		}
	}
	return ""
}

func lifecycleField(e bir.Entity) string {
	for _, ref := range e.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		if field, ok := ref.Params["field"].(string); ok {
			return field
		}
	}
	return ""
}

func lifecycleInitial(e bir.Entity) string {
	for _, ref := range e.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		if initial, ok := ref.Params["initial"].(string); ok {
			return initial
		}
	}
	return ""
}

func principalField(e bir.Entity) string {
	for _, f := range e.Fields {
		if f.Type == "principal" {
			return f.Name
		}
	}
	return ""
}

func parentFieldForLine(line bir.Entity, parentName string) string {
	for _, f := range line.Fields {
		if f.Type == "reference" && f.Target == parentName {
			return f.Name
		}
	}
	return ToSnake(parentName) + "_id"
}

func lineFieldMap(sourceLine, targetLine bir.Entity) map[string]string {
	out := map[string]string{}
	targetByName := map[string]bool{}
	for _, f := range targetLine.Fields {
		if f.Computed != "" {
			continue
		}
		targetByName[f.Name] = true
	}
	for _, sf := range sourceLine.Fields {
		if sf.Computed != "" {
			continue
		}
		if targetByName[sf.Name] {
			out[sf.Name] = sf.Name
		}
	}
	if _, ok := out["qty"]; !ok {
		if targetByName["shipped_qty"] {
			out["qty"] = "shipped_qty"
		}
	}
	if len(out) == 0 {
		return map[string]string{"product": "product", "qty": "shipped_qty"}
	}
	return out
}

func entityHasCompleteTransition(e *bir.Entity) bool {
	for _, ref := range e.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		transitions, _ := ref.Params["transitions"].([]any)
		for _, tr := range transitions {
			m, _ := tr.(map[string]any)
			if m["action"] == "complete" {
				return true
			}
		}
	}
	return false
}

func routeParam(entityName string) string {
	return ToSnake(entityName)
}
