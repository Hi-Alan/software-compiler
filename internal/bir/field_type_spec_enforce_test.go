package bir

import "testing"

// fieldTypesWithParamValidation lists types whose ParamKeys are enforced in validateFieldTypeParams.
var fieldTypesWithParamValidation = map[string]bool{
	"decimal": true, "money": true, "quantity": true, "address": true,
	"date": true, "datetime": true, "localized_string": true,
}

func TestFieldTypeSpecsEnforceHooksExist(t *testing.T) {
	for _, s := range FieldTypeSpecs() {
		if len(s.ParamKeys) == 0 && !s.Composite && !s.Temporal && !s.Localized {
			continue
		}
		if !fieldTypesWithParamValidation[s.Name] {
			t.Errorf("FieldTypeSpec %q needs validateFieldTypeParams coverage or exempt", s.Name)
		}
	}
}
