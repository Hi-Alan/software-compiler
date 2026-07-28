package expression

import "testing"

func TestCompilePortableSubset(t *testing.T) {
	fields := map[string]Type{"qty": TypeInt, "unit_price": TypeInt}
	got, err := Compile("qty * unit_price", fields, TypeInt)
	if err != nil {
		t.Fatal(err)
	}
	if got != "(($values[\"qty\"]) * ($values[\"unit_price\"]))" {
		t.Fatalf("php = %q", got)
	}
}

func TestCompileRejectsUnknownAndCalls(t *testing.T) {
	fields := map[string]Type{"qty": TypeInt}
	if _, err := Compile("missing > 0", fields, TypeBool); err == nil {
		t.Fatal("unknown field passed")
	}
	if _, err := Compile("size('x') > 0", fields, TypeBool); err == nil {
		t.Fatal("function call passed")
	}
}

func TestCompileEscapesPHPStringLiteral(t *testing.T) {
	got, err := Compile(`name == "a\\b's"`, map[string]Type{"name": TypeString}, TypeBool)
	if err != nil {
		t.Fatal(err)
	}
	if got != `(($values["name"]) === ('a\\b\'s'))` {
		t.Fatalf("php = %q", got)
	}
}
