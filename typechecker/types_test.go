package typechecker

import "testing"

func TestPrimitiveEquality(t *testing.T) {
	if !Int.Equals(Int) {
		t.Error("Int should equal itself")
	}
	if Int.Equals(Bool) {
		t.Error("Int should not equal Bool")
	}
	if !Bool.Equals(Bool) {
		t.Error("Bool should equal itself")
	}
	if Int.Equals(Float) {
		t.Error("Int should not equal Float")
	}
}

func TestPrimitiveString(t *testing.T) {
	cases := map[Type]string{
		Int:    "int",
		Float:  "float64",
		Bool:   "bool",
		String: "string",
		Rune:   "rune",
		Void:   "void",
	}
	for typ, want := range cases {
		if got := typ.String(); got != want {
			t.Errorf("%v.String() = %q, want %q", typ, got, want)
		}
	}
}

func TestArrayType(t *testing.T) {
	a1 := &ArrayType{Element: Int, Length: 5}
	a2 := &ArrayType{Element: Int, Length: 5}
	a3 := &ArrayType{Element: Int, Length: 10}
	a4 := &ArrayType{Element: Bool, Length: 5}

	if !a1.Equals(a2) {
		t.Error("[5]int should equal [5]int")
	}
	if a1.Equals(a3) {
		t.Error("[5]int should not equal [10]int")
	}
	if a1.Equals(a4) {
		t.Error("[5]int should not equal [5]bool")
	}
	if got := a1.String(); got != "[5]int" {
		t.Errorf("ArrayType.String() = %q, want [5]int", got)
	}
}

func TestSliceType(t *testing.T) {
	s1 := &SliceType{Element: Int}
	s2 := &SliceType{Element: Int}
	s3 := &SliceType{Element: Bool}
	a1 := &ArrayType{Element: Int, Length: 5}

	if !s1.Equals(s2) {
		t.Error("[]int should equal []int")
	}
	if s1.Equals(s3) {
		t.Error("[]int should not equal []bool")
	}
	if s1.Equals(a1) {
		t.Error("[]int should not equal [5]int")
	}
	if got := s1.String(); got != "[]int" {
		t.Errorf("SliceType.String() = %q, want []int", got)
	}
}

func TestStructType(t *testing.T) {
	point := &StructType{
		Name: "Point",
		Fields: []StructField{
			{Name: "x", Type: Int},
			{Name: "y", Type: Int},
		},
	}

	if got := point.FieldType("x"); got != Int {
		t.Errorf("Point.x type = %v, want Int", got)
	}
	if got := point.FieldType("y"); got != Int {
		t.Errorf("Point.y type = %v, want Int", got)
	}
	if got := point.FieldType("z"); got != nil {
		t.Errorf("Point.z type = %v, want nil (does not exist)", got)
	}

	// Nominal equality on named structs
	point2 := &StructType{Name: "Point", Fields: nil}
	if !point.Equals(point2) {
		t.Error("Two structs with the same Name should be equal (nominal)")
	}

	// String representation uses the name for named structs
	if got := point.String(); got != "Point" {
		t.Errorf("Named struct String() = %q, want Point", got)
	}

	// Anonymous structs use structural equality
	anon1 := &StructType{Fields: []StructField{{Name: "a", Type: Int}}}
	anon2 := &StructType{Fields: []StructField{{Name: "a", Type: Int}}}
	anon3 := &StructType{Fields: []StructField{{Name: "a", Type: Bool}}}
	if !anon1.Equals(anon2) {
		t.Error("Two anonymous structs with identical fields should be equal")
	}
	if anon1.Equals(anon3) {
		t.Error("Anonymous structs with different field types should not be equal")
	}
}

func TestFuncType(t *testing.T) {
	addSig := &FuncType{Params: []Type{Int, Int}, Return: Int}
	addSig2 := &FuncType{Params: []Type{Int, Int}, Return: Int}
	oneArg := &FuncType{Params: []Type{Int}, Return: Int}
	voidRet := &FuncType{Params: []Type{Int, Int}, Return: Void}

	if !addSig.Equals(addSig2) {
		t.Error("Identical function signatures should be equal")
	}
	if addSig.Equals(oneArg) {
		t.Error("Different parameter counts should not be equal")
	}
	if addSig.Equals(voidRet) {
		t.Error("Different return types should not be equal")
	}

	if got := addSig.String(); got != "func(int, int) int" {
		t.Errorf("FuncType.String() = %q, want %q", got, "func(int, int) int")
	}

	// Void-returning function omits the return type
	noReturn := &FuncType{Params: []Type{Int}, Return: Void}
	if got := noReturn.String(); got != "func(int)" {
		t.Errorf("Void-return FuncType.String() = %q, want %q", got, "func(int)")
	}
}

func TestHelpers(t *testing.T) {
	// IsNumeric
	if !IsNumeric(Int) {
		t.Error("Int should be numeric")
	}
	if !IsNumeric(Float) {
		t.Error("Float should be numeric")
	}
	if IsNumeric(Bool) {
		t.Error("Bool should not be numeric")
	}
	if IsNumeric(String) {
		t.Error("String should not be numeric")
	}

	// IsInteger
	if !IsInteger(Int) {
		t.Error("Int should be an integer")
	}
	if IsInteger(Float) {
		t.Error("Float should not be an integer")
	}

	// IsBool
	if !IsBool(Bool) {
		t.Error("Bool should be bool")
	}
	if IsBool(Int) {
		t.Error("Int should not be bool")
	}

	// IsPrimitive
	primitives := []Type{Int, Float, Bool, String, Rune}
	for _, p := range primitives {
		if !IsPrimitive(p) {
			t.Errorf("%v should be primitive", p)
		}
	}
	nonPrimitives := []Type{
		&ArrayType{Element: Int, Length: 3},
		&SliceType{Element: Int},
		&StructType{Name: "S"},
		Void,
	}
	for _, np := range nonPrimitives {
		if IsPrimitive(np) {
			t.Errorf("%v should not be primitive", np)
		}
	}

	// IsError
	if !IsError(Error) {
		t.Error("Error sentinel should be detected by IsError")
	}
	if IsError(Int) {
		t.Error("Int should not be the error sentinel")
	}
}

func TestLookupPrimitive(t *testing.T) {
	cases := map[string]Type{
		"int":     Int,
		"float64": Float,
		"bool":    Bool,
		"string":  String,
		"rune":    Rune,
		"foo":     nil,
		"":        nil,
		"INT":     nil, // case-sensitive
	}
	for name, want := range cases {
		got := LookupPrimitive(name)
		if got != want {
			t.Errorf("LookupPrimitive(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestNestedTypes(t *testing.T) {
	// [3][]int — an array of slices
	nested := &ArrayType{
		Element: &SliceType{Element: Int},
		Length:  3,
	}
	if got := nested.String(); got != "[3][]int" {
		t.Errorf("Nested type String() = %q, want [3][]int", got)
	}

	// func(int, []bool) [5]int
	complex := &FuncType{
		Params: []Type{Int, &SliceType{Element: Bool}},
		Return: &ArrayType{Element: Int, Length: 5},
	}
	want := "func(int, []bool) [5]int"
	if got := complex.String(); got != want {
		t.Errorf("Complex func String() = %q, want %q", got, want)
	}
}
