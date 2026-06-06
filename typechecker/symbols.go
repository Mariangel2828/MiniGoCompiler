// This file defines the kinds of entities that live in the symbol table.
// Every named declaration in a Mini-GO program (a variable, a constant,
// a function, a struct type) is recorded as a Symbol.
//
// All symbols share a common interface (Name, Type, Position) but carry
// distinct payloads in their concrete structs. Code that needs to discriminate
// uses a type switch, mirroring the instanceof checks in the reference project.
package typechecker

// Symbol is the common interface for every entry in the symbol table.
type Symbol interface {
	Name() string
	Type() Type
	Position() (line, column int)
}

// =========================================================================
// VarSymbol — variables and constants
// =========================================================================

// VarSymbol represents a variable or a constant. The Constant flag
// distinguishes between var declarations and const declarations
// (constants are not reassignable).
type VarSymbol struct {
	name     string
	typ      Type
	constant bool
	line     int
	column   int
}

// NewVarSymbol creates a new variable or constant symbol.
func NewVarSymbol(name string, typ Type, constant bool, line, column int) *VarSymbol {
	return &VarSymbol{
		name:     name,
		typ:      typ,
		constant: constant,
		line:     line,
		column:   column,
	}
}

func (v *VarSymbol) Name() string             { return v.name }
func (v *VarSymbol) Type() Type               { return v.typ }
func (v *VarSymbol) Position() (int, int)     { return v.line, v.column }
func (v *VarSymbol) IsConstant() bool         { return v.constant }

// =========================================================================
// FuncSymbol — functions and procedures
// =========================================================================

// FuncSymbol represents a function or procedure. A procedure has Return = Void.
// The Type() method returns a FuncType built from the parameters and return.
type FuncSymbol struct {
	name     string
	funcType *FuncType
	line     int
	column   int
}

// NewFuncSymbol creates a new function symbol.
func NewFuncSymbol(name string, params []Type, returnType Type, line, column int) *FuncSymbol {
	return &FuncSymbol{
		name: name,
		funcType: &FuncType{
			Params: params,
			Return: returnType,
		},
		line:   line,
		column: column,
	}
}

func (f *FuncSymbol) Name() string         { return f.name }
func (f *FuncSymbol) Type() Type           { return f.funcType }
func (f *FuncSymbol) Position() (int, int) { return f.line, f.column }
func (f *FuncSymbol) Signature() *FuncType { return f.funcType }
func (f *FuncSymbol) Params() []Type       { return f.funcType.Params }
func (f *FuncSymbol) ReturnType() Type     { return f.funcType.Return }

// =========================================================================
// TypeSymbol — user-defined types (mainly structs)
// =========================================================================

// TypeSymbol represents a named type introduced by a "type" declaration.
// The Type() method returns the underlying type (e.g. a StructType).
type TypeSymbol struct {
	name string
	typ  Type
	line int
	column int
}

// NewTypeSymbol creates a new type symbol.
func NewTypeSymbol(name string, typ Type, line, column int) *TypeSymbol {
	return &TypeSymbol{
		name:   name,
		typ:    typ,
		line:   line,
		column: column,
	}
}

func (t *TypeSymbol) Name() string         { return t.name }
func (t *TypeSymbol) Type() Type           { return t.typ }
func (t *TypeSymbol) Position() (int, int) { return t.line, t.column }
