package bir

import "testing"

func TestFieldTypeSpecsCoverVocabulary(t *testing.T) {
	vocab := FieldTypeVocabulary()
	for name := range vocab {
		found := false
		for _, s := range FieldTypeSpecs() {
			if s.Name == name {
				found = true
				if s.Composite != compositeFieldTypes[name] && name != "localized_string" {
					if compositeFieldTypes[name] || temporalFieldTypes[name] {
						t.Errorf("%s: composite/temporal flags mismatch", name)
					}
				}
				break
			}
		}
		if !found {
			t.Errorf("FieldTypeSpecs missing %q from vocabulary", name)
		}
	}
	for _, s := range FieldTypeSpecs() {
		if !vocab[s.Name] {
			t.Errorf("FieldTypeSpecs declares unknown type %q", s.Name)
		}
	}
}
