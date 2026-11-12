package yamledit

import "testing"

func TestParseLocationIndexedSegments(t *testing.T) {
	steps, err := ParseLocation("entities[0].fields[0].type")
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("steps: %+v", steps)
	}
	if steps[0].Key != "entities" || steps[0].Index != 0 {
		t.Fatalf("entities: %+v", steps[0])
	}
	if steps[1].Key != "fields" || steps[1].Index != 0 {
		t.Fatalf("fields: %+v", steps[1])
	}
	if steps[2].Key != "type" || steps[2].Index != -1 {
		t.Fatalf("type: %+v", steps[2])
	}
}
