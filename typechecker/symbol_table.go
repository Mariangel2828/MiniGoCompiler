// This file defines the SymbolTable: a stack of scopes that maps
// identifier names to their symbols. It is the Go equivalent of
// TablaSimbolos.java from the reference project.
//
// Design notes:
//   - Each scope is a map[string]Symbol for O(1) lookup at that level.
//   - Scopes are stored in a slice; the top of the slice is the current
//     (innermost) scope.
//   - Resolve searches from the innermost scope outward — the first match
//     wins. This gives correct shadowing semantics.
//   - Define rejects duplicates only within the current scope; the same
//     name in an enclosing scope is allowed (and shadowed).
//   - The universe scope (index 0) is automatically populated with the
//     predeclared identifiers: true, false, and the primitive type names.
package typechecker

import "fmt"

// DuplicateError is returned by Define when an identifier is already
// defined in the current scope. The caller can use the embedded Symbol
// to report the original declaration position.
type DuplicateError struct {
	Existing Symbol
}

func (e *DuplicateError) Error() string {
	line, col := e.Existing.Position()
	return fmt.Sprintf("identifier %q already defined (line: %d, column: %d)",
		e.Existing.Name(), line, col)
}

// SymbolTable holds a stack of scopes. Use NewSymbolTable to create one
// with the universe scope already populated.
type SymbolTable struct {
	scopes []map[string]Symbol
}

// NewSymbolTable creates a SymbolTable initialized with the universe scope.
// The universe scope contains the predeclared identifiers: true, false,
// and the primitive type names (int, float64, bool, string, rune).
//
// This mirrors how Go's spec handles "predeclared identifiers" and lets us
// treat all identifier lookups uniformly through Resolve.
func NewSymbolTable() *SymbolTable {
	st := &SymbolTable{
		scopes: []map[string]Symbol{
			{},
		},
	}
	// Predeclared identifiers in the universe scope.
	st.scopes[0]["true"] = NewVarSymbol("true", Bool, true, 0, 0)
	st.scopes[0]["false"] = NewVarSymbol("false", Bool, true, 0, 0)
	st.scopes[0]["int"] = NewTypeSymbol("int", Int, 0, 0)
	st.scopes[0]["float64"] = NewTypeSymbol("float64", Float, 0, 0)
	st.scopes[0]["bool"] = NewTypeSymbol("bool", Bool, 0, 0)
	st.scopes[0]["string"] = NewTypeSymbol("string", String, 0, 0)
	st.scopes[0]["rune"] = NewTypeSymbol("rune", Rune, 0, 0)
	return st
}

// OpenScope pushes a new empty scope on top of the stack. Call this
// whenever entering a function body, a block, an if-then arm, etc.
func (st *SymbolTable) OpenScope() {
	st.scopes = append(st.scopes, map[string]Symbol{})
}

// CloseScope pops the current scope. After this call, every symbol
// defined in that scope is forgotten. The universe scope (level 0)
// can never be closed; attempting to do so is a no-op.
func (st *SymbolTable) CloseScope() {
	if len(st.scopes) > 1 {
		st.scopes = st.scopes[:len(st.scopes)-1]
	}
}

// CurrentLevel returns the depth of the current scope. The universe
// scope is level 0; the global scope (the first one opened by the
// type checker) is level 1; nested scopes increase from there.
func (st *SymbolTable) CurrentLevel() int {
	return len(st.scopes) - 1
}

// Define inserts sym into the current scope. It returns a DuplicateError
// if a symbol with the same name already exists in the current scope.
// Shadowing of names from enclosing scopes is allowed and produces no error.
func (st *SymbolTable) Define(sym Symbol) error {
	current := st.scopes[len(st.scopes)-1]
	if existing, found := current[sym.Name()]; found {
		return &DuplicateError{Existing: existing}
	}
	current[sym.Name()] = sym
	return nil
}

// Resolve searches for an identifier by walking the scope stack from
// the innermost scope outward. It returns the first matching symbol
// and true; if no scope contains the name, it returns nil and false.
//
// This produces the correct shadowing behavior: an inner declaration
// hides any outer declaration of the same name.
func (st *SymbolTable) Resolve(name string) (Symbol, bool) {
	for i := len(st.scopes) - 1; i >= 0; i-- {
		if sym, found := st.scopes[i][name]; found {
			return sym, true
		}
	}
	return nil, false
}

// ResolveCurrentScope searches for an identifier only within the current
// (innermost) scope, without consulting any enclosing scope. This is the
// check needed before calling Define if the caller wants to report a
// specific "redeclared in this block" error.
func (st *SymbolTable) ResolveCurrentScope(name string) (Symbol, bool) {
	current := st.scopes[len(st.scopes)-1]
	sym, found := current[name]
	return sym, found
}
