package typechecker

import "testing"

func TestUniverseScope(t *testing.T) {
	st := NewSymbolTable()

	// Predeclared identifiers must be visible from the start.
	predeclared := []string{"true", "false", "int", "float64", "bool", "string", "rune"}
	for _, name := range predeclared {
		if _, found := st.Resolve(name); !found {
			t.Errorf("predeclared identifier %q should be visible", name)
		}
	}

	// Universe scope is level 0.
	if got := st.CurrentLevel(); got != 0 {
		t.Errorf("CurrentLevel at start = %d, want 0", got)
	}
}

func TestOpenCloseScope(t *testing.T) {
	st := NewSymbolTable()

	st.OpenScope()
	if got := st.CurrentLevel(); got != 1 {
		t.Errorf("CurrentLevel after OpenScope = %d, want 1", got)
	}

	st.OpenScope()
	if got := st.CurrentLevel(); got != 2 {
		t.Errorf("CurrentLevel after 2 OpenScope = %d, want 2", got)
	}

	st.CloseScope()
	if got := st.CurrentLevel(); got != 1 {
		t.Errorf("CurrentLevel after CloseScope = %d, want 1", got)
	}

	st.CloseScope()
	if got := st.CurrentLevel(); got != 0 {
		t.Errorf("CurrentLevel after 2 CloseScope = %d, want 0", got)
	}

	// Universe scope cannot be closed.
	st.CloseScope()
	if got := st.CurrentLevel(); got != 0 {
		t.Errorf("CurrentLevel after extra CloseScope = %d, want 0 (universe cannot be popped)", got)
	}
}

func TestDefineAndResolve(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope() // global scope

	x := NewVarSymbol("x", Int, false, 1, 5)
	if err := st.Define(x); err != nil {
		t.Fatalf("Define x: %v", err)
	}

	got, found := st.Resolve("x")
	if !found {
		t.Fatal("Resolve(\"x\") not found")
	}
	if got != x {
		t.Errorf("Resolve(\"x\") returned %v, want %v", got, x)
	}
	if got.Type() != Int {
		t.Errorf("x.Type() = %v, want Int", got.Type())
	}
}

func TestDefineDuplicate(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope()

	x1 := NewVarSymbol("x", Int, false, 1, 0)
	if err := st.Define(x1); err != nil {
		t.Fatalf("first Define x: %v", err)
	}

	x2 := NewVarSymbol("x", Bool, false, 2, 0)
	err := st.Define(x2)
	if err == nil {
		t.Fatal("second Define x should fail with DuplicateError")
	}
	dupErr, ok := err.(*DuplicateError)
	if !ok {
		t.Fatalf("expected *DuplicateError, got %T", err)
	}
	if dupErr.Existing != x1 {
		t.Errorf("DuplicateError.Existing = %v, want x1", dupErr.Existing)
	}
}

func TestShadowing(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope() // global

	outer := NewVarSymbol("x", Int, false, 1, 0)
	if err := st.Define(outer); err != nil {
		t.Fatalf("Define outer x: %v", err)
	}

	// Open inner scope and shadow x with a different type.
	st.OpenScope()
	inner := NewVarSymbol("x", Bool, false, 5, 0)
	if err := st.Define(inner); err != nil {
		t.Fatalf("Define inner x: shadowing should be allowed, got %v", err)
	}

	// From inner scope, x resolves to the inner declaration.
	got, _ := st.Resolve("x")
	if got != inner {
		t.Errorf("Resolve from inner scope returned %v, want inner", got)
	}
	if got.Type() != Bool {
		t.Errorf("x type from inner scope = %v, want Bool", got.Type())
	}

	// Close inner scope; x must resolve back to the outer declaration.
	st.CloseScope()
	got, _ = st.Resolve("x")
	if got != outer {
		t.Errorf("Resolve after closing inner scope returned %v, want outer", got)
	}
	if got.Type() != Int {
		t.Errorf("x type after closing inner = %v, want Int", got.Type())
	}
}

func TestResolveOuterFromInner(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope() // global

	g := NewVarSymbol("globalVar", Int, false, 1, 0)
	if err := st.Define(g); err != nil {
		t.Fatalf("Define globalVar: %v", err)
	}

	// Open nested scopes and ensure globalVar is still visible.
	st.OpenScope()
	st.OpenScope()
	st.OpenScope()

	got, found := st.Resolve("globalVar")
	if !found {
		t.Fatal("globalVar should be visible from nested scope")
	}
	if got != g {
		t.Errorf("Resolve(globalVar) from nested = %v, want g", got)
	}
}

func TestResolveCurrentScope(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope() // global

	x := NewVarSymbol("x", Int, false, 1, 0)
	st.Define(x)

	// Now open inner scope. ResolveCurrentScope must NOT find x.
	st.OpenScope()
	if _, found := st.ResolveCurrentScope("x"); found {
		t.Error("ResolveCurrentScope should not find x from enclosing scope")
	}

	// But Resolve should still find it (walking outward).
	if _, found := st.Resolve("x"); !found {
		t.Error("Resolve should find x from enclosing scope")
	}

	// After defining x inside, ResolveCurrentScope finds it.
	y := NewVarSymbol("x", Bool, false, 2, 0)
	st.Define(y)
	got, found := st.ResolveCurrentScope("x")
	if !found {
		t.Fatal("ResolveCurrentScope should now find x")
	}
	if got != y {
		t.Errorf("ResolveCurrentScope returned %v, want y", got)
	}
}

func TestUndefinedIdentifier(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope()

	if _, found := st.Resolve("doesNotExist"); found {
		t.Error("Resolve of undefined identifier should return false")
	}
}

func TestFuncSymbol(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope()

	add := NewFuncSymbol("add", []Type{Int, Int}, Int, 3, 0)
	if err := st.Define(add); err != nil {
		t.Fatalf("Define add: %v", err)
	}

	got, found := st.Resolve("add")
	if !found {
		t.Fatal("Resolve(add) not found")
	}

	fs, ok := got.(*FuncSymbol)
	if !ok {
		t.Fatalf("Resolve(add) returned %T, want *FuncSymbol", got)
	}
	if fs.ReturnType() != Int {
		t.Errorf("add.ReturnType() = %v, want Int", fs.ReturnType())
	}
	if len(fs.Params()) != 2 {
		t.Errorf("add.Params() has %d entries, want 2", len(fs.Params()))
	}
}

func TestTypeSymbol(t *testing.T) {
	st := NewSymbolTable()
	st.OpenScope()

	pointType := &StructType{
		Name: "Point",
		Fields: []StructField{
			{Name: "x", Type: Int},
			{Name: "y", Type: Int},
		},
	}
	pointSym := NewTypeSymbol("Point", pointType, 1, 0)

	if err := st.Define(pointSym); err != nil {
		t.Fatalf("Define Point: %v", err)
	}

	got, found := st.Resolve("Point")
	if !found {
		t.Fatal("Resolve(Point) not found")
	}

	ts, ok := got.(*TypeSymbol)
	if !ok {
		t.Fatalf("Resolve(Point) returned %T, want *TypeSymbol", got)
	}
	if !ts.Type().Equals(pointType) {
		t.Errorf("Point type mismatch")
	}
}

func TestRedeclarePredeclaredAllowed(t *testing.T) {
	// In Go, you can shadow predeclared identifiers (e.g. declare "var int int").
	// We allow the same.
	st := NewSymbolTable()
	st.OpenScope()

	// Redefining "int" in a user scope must succeed (shadowing the universe scope).
	if err := st.Define(NewVarSymbol("int", String, false, 1, 0)); err != nil {
		t.Errorf("Shadowing universe identifier should succeed, got %v", err)
	}

	// Now Resolve("int") should give us the shadowing VarSymbol.
	got, _ := st.Resolve("int")
	if _, ok := got.(*VarSymbol); !ok {
		t.Errorf("After shadowing, Resolve(\"int\") = %T, want *VarSymbol", got)
	}

	// Closing the user scope brings back the original TypeSymbol.
	st.CloseScope()
	got, _ = st.Resolve("int")
	if _, ok := got.(*TypeSymbol); !ok {
		t.Errorf("After closing scope, Resolve(\"int\") = %T, want *TypeSymbol", got)
	}
}
