package lower

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

func (l *lowering) lowerDocumentFlows(be *tir2.Backend, fe *tir2.Frontend) error {
	for i := range l.cap.Entities {
		target := &l.cap.Entities[i]
		df := target.DocumentFlow
		if df == nil {
			continue
		}
		source := l.capEntity(df.SourceEntity)
		si, ti := l.byName[df.SourceEntity], l.byName[target.Entity]
		if source == nil || si == nil || ti == nil || df.To != target.Entity {
			return fmt.Errorf("lower: document-flow %s has unresolved source or target", target.Entity)
		}
		trace := l.field(ti, df.TraceRefField)
		if trace == nil || trace.Reference == nil || trace.Reference.Target != source.Entity {
			return fmt.Errorf("lower: document-flow %s trace field %q must reference %s", target.Entity, df.TraceRefField, source.Entity)
		}
		d := tir2.DeriveAction{TargetPermissions: permissionPolicy(target.Permissions), Action: df.DeriveAction, TargetEntity: target.Entity, TargetTable: naming.TableName(target.Entity), TargetParameter: naming.ToSnake(target.Entity), TraceField: trace.Name, TraceColumn: columnFor(trace), AllowRederive: df.AllowRederive, RequireTargetCreate: target.Permissions != nil}
		if d.Action == "" {
			return fmt.Errorf("lower: document-flow %s has empty action", target.Entity)
		}
		if d.AllowRederive == "" {
			d.AllowRederive = "once"
		}
		if d.AllowRederive != "once" && d.AllowRederive != "many" {
			return fmt.Errorf("lower: document-flow %s has invalid allow_rederive %q", target.Entity, d.AllowRederive)
		}
		if lc := target.Lifecycle; lc != nil {
			d.TargetStateField, d.TargetInitialState = lc.Field, lc.Initial
		}
		for _, f := range ti.Fields {
			if f.Type == "principal" {
				d.TargetOwnerField, d.TargetOwnerColumn = f.Name, columnFor(&f)
				break
			}
		}
		if gate := df.SourceGate; gate != nil {
			if gate.Kind != "" && gate.Kind != "state" {
				return fmt.Errorf("lower: document-flow %s source_gate is not a state pin", target.Entity)
			}
			if source.Lifecycle == nil || !contains(source.Lifecycle.States, gate.Name) {
				return fmt.Errorf("lower: document-flow %s source gate %q is not a source lifecycle state", target.Entity, gate.Name)
			}
			d.SourceGateField, d.SourceGateState = source.Lifecycle.Field, gate.Name
		}
		for _, name := range df.CopyRefs {
			if sf := l.field(si, name); sf != nil {
				tf := l.field(ti, name)
				if tf == nil {
					return fmt.Errorf("lower: document-flow %s preserve field %q missing on target", target.Entity, name)
				}
				pairs, err := fieldCopies(sf, tf)
				if err != nil {
					return err
				}
				d.CopyScalarColumns = append(d.CopyScalarColumns, pairs...)
				continue
			}
			sr, tr := collection(si, name), collection(ti, name)
			if sr == nil || tr == nil {
				return fmt.Errorf("lower: document-flow %s preserve %q has no matched collection", target.Entity, name)
			}
			lines, err := l.lineCopy(si, ti, sr, tr)
			if err != nil {
				return err
			}
			d.Lines = append(d.Lines, lines)
		}
		attached := false
		for i := range be.Endpoints {
			ep := &be.Endpoints[i]
			if ep.Resource != source.Entity {
				continue
			}
			for _, old := range ep.Derives {
				if old.Action == d.Action {
					return fmt.Errorf("lower: document-flow action %s.%s is duplicated", source.Entity, d.Action)
				}
			}
			ep.Derives = append(ep.Derives, d)
			attached = true
		}
		if !attached {
			return fmt.Errorf("lower: document-flow source %s has no endpoint", source.Entity)
		}
		for i := range fe.APIs {
			if fe.APIs[i].Entity == source.Entity {
				fe.APIs[i].DeriveActions = append(fe.APIs[i].DeriveActions, d.Action)
			}
		}
		for i := range fe.Pages {
			if fe.Pages[i].Entity == source.Entity && fe.Pages[i].Kind == "form" {
				fe.Pages[i].Derives = append(fe.Pages[i].Derives, d)
			}
		}
	}
	return nil
}

func collection(in *capir.EntityInput, name string) *capir.InputRelation {
	for i := range in.Relations {
		if in.Relations[i].Name == name && in.Relations[i].Kind == "collection" {
			return &in.Relations[i]
		}
	}
	return nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func parentReference(in *capir.EntityInput, parent string) (*capir.InputField, error) {
	var found *capir.InputField
	for i := range in.Fields {
		f := &in.Fields[i]
		if f.Reference != nil && f.Reference.Target == parent {
			if found != nil {
				return nil, fmt.Errorf("lower: line %s has ambiguous parent references to %s", in.Entity, parent)
			}
			found = f
		}
	}
	if found == nil {
		return nil, fmt.Errorf("lower: line %s has no parent reference to %s", in.Entity, parent)
	}
	return found, nil
}

func (l *lowering) lineCopy(source, target *capir.EntityInput, sr, tr *capir.InputRelation) (tir2.LineCopy, error) {
	si, ti := l.byName[sr.Target], l.byName[tr.Target]
	if si == nil || ti == nil {
		return tir2.LineCopy{}, fmt.Errorf("lower: document-flow line contract missing")
	}
	sp, err := parentReference(si, source.Entity)
	if err != nil {
		return tir2.LineCopy{}, err
	}
	tp, err := parentReference(ti, target.Entity)
	if err != nil {
		return tir2.LineCopy{}, err
	}
	out := tir2.LineCopy{Relation: sr.Name, SourceEntity: si.Entity, TargetEntity: ti.Entity, SourceTable: naming.TableName(si.Entity), TargetTable: naming.TableName(ti.Entity), SourceParentColumn: columnFor(sp), TargetParentColumn: columnFor(tp)}
	var mappings []capir.DeriveFieldMapping
	for _, m := range l.cap.InputContract.DeriveMappings {
		if m.SourceEntity == si.Entity && m.TargetEntity == ti.Entity {
			mappings = m.Fields
			break
		}
	}
	if len(mappings) == 0 {
		return out, fmt.Errorf("lower: document-flow line mapping %s -> %s missing from input contract", si.Entity, ti.Entity)
	}
	for _, m := range mappings {
		sf, tf := l.field(si, m.SourceField), l.field(ti, m.TargetField)
		if sf == nil || tf == nil || sf.Computed != "" || tf.Computed != "" {
			return out, fmt.Errorf("lower: invalid document-flow line mapping %s -> %s", m.SourceField, m.TargetField)
		}
		if tf.Name == tp.Name {
			continue
		}
		pairs, err := fieldCopies(sf, tf)
		if err != nil {
			return out, err
		}
		out.Fields = append(out.Fields, pairs...)
	}
	sort.Slice(out.Fields, func(i, j int) bool { return out.Fields[i].SourceColumn < out.Fields[j].SourceColumn })
	return out, nil
}

func fieldCopies(sf, tf *capir.InputField) ([]tir2.FieldCopy, error) {
	if sf.Type != tf.Type {
		return nil, fmt.Errorf("lower: document-flow copy types differ for %s -> %s", sf.Name, tf.Name)
	}
	if sf.StorageType != tf.StorageType || !reflect.DeepEqual(sf.Scale, tf.Scale) || !reflect.DeepEqual(sf.Numeric, tf.Numeric) || sf.Currency != tf.Currency || sf.Unit != tf.Unit {
		return nil, fmt.Errorf("lower: document-flow copy numeric/unit contract differs for %s -> %s; explicit conversion required", sf.Name, tf.Name)
	}
	if (sf.Reference == nil) != (tf.Reference == nil) || (sf.Reference != nil && sf.Reference.Target != tf.Reference.Target) {
		return nil, fmt.Errorf("lower: document-flow reference targets differ for %s -> %s", sf.Name, tf.Name)
	}
	sk, tk := responseKeys(sf), responseKeys(tf)
	if len(sk) != len(tk) {
		return nil, fmt.Errorf("lower: document-flow copy shape differs for %s -> %s", sf.Name, tf.Name)
	}
	out := make([]tir2.FieldCopy, 0, len(sk))
	for i := range sk {
		if tk[i].ConstValue != "" {
			continue
		} // target model owns its declared satellite constant
		out = append(out, tir2.FieldCopy{SourceField: sf.Name, TargetField: tf.Name, SourceColumn: sk[i].Column, TargetColumn: tk[i].Column})
	}
	return out, nil
}
