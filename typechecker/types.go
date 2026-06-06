// Package typechecker contains the semantic analysis logic of the compiler.
// This file defines the type system: a structured representation of every
// Mini-GO type (primitives, arrays, slices, structs, functions).
//
// Design notes:
//   - All types implement the Type interface.
//   - Primitive types are exposed as predefined singletons (Int, Bool, etc.)
//     so that two references to "int" compare equal with == as well as Equals.
//   - The ErrorType sentinel allows silent propagation of failed checks
//     without polluting the error log with cascade errors.
package typechecker

import (
	"fmt"
	"strings"
)

// TypeKind enumerates every kind of type in Mini-GO.
type TypeKind int

const (
	KindError  TypeKind = iota // sentinel propagated when a check fails
	KindVoid                   // function return type when nothing is returned
	KindInt
	KindFloat
	KindBool
	KindString
	KindRune
	KindArray
	KindSlice
	KindStruct
	KindFunc
)

// Type is the common interface implemented by every type in Mini-GO.
// Concrete implementations are immutable: a Type can be safely shared
// across the symbol table and the parse-tree decorations.
type Type interface {
	Kind() TypeKind
	String() string
	Equals(other Type) bool
}

// =========================================================================
// Primitive types
// =========================================================================

// PrimitiveType represents int, float64, bool, string, rune, void, or error.
// Instances are created only as the predefined singletons below; user code
// must reference those, not allocate new ones.
type PrimitiveType struct {
	kind TypeKind
	name string
}

func (p *PrimitiveType) Kind() TypeKind { return p.kind }
func (p *PrimitiveType) String() string { return p.name }
func (p *PrimitiveType) Equals(other Type) bool {
	op, ok := other.(*PrimitiveType)
	return ok && op.kind == p.kind
}

// Predefined primitive singletons. Use these directly throughout the checker.
var (
	Error  = &PrimitiveType{kind: KindError, name: "<error>"}
	Void   = &PrimitiveType{kind: KindVoid, name: "void"}
	Int    = &PrimitiveType{kind: KindInt, name: "int"}
	Float  = &PrimitiveType{kind: KindFloat, name: "float64"}
	Bool   = &PrimitiveType{kind: KindBool, name: "bool"}
	String = &PrimitiveType{kind: KindString, name: "string"}
	Rune   = &PrimitiveType{kind: KindRune, name: "rune"}
)

// =========================================================================
// Compound types
// =========================================================================

// ArrayType is a fixed-length sequence of elements of a single type.
// Example: [5]int has Element=Int and Length=5.
type ArrayType struct {
	Element Type
	Length  int
}

func (a *ArrayType) Kind() TypeKind { return KindArray }
func (a *ArrayType) String() string {
	return fmt.Sprintf("[%d]%s", a.Length, a.Element.String())
}
func (a *ArrayType) Equals(other Type) bool {
	oa, ok := other.(*ArrayType)
	return ok && oa.Length == a.Length && oa.Element.Equals(a.Element)
}

// SliceType is a variable-length sequence of elements of a single type.
// Example: []int has Element=Int.
type SliceType struct {
	Element Type
}

func (s *SliceType) Kind() TypeKind { return KindSlice }
func (s *SliceType) String() string {
	return fmt.Sprintf("[]%s", s.Element.String())
}
func (s *SliceType) Equals(other Type) bool {
	os, ok := other.(*SliceType)
	return ok && os.Element.Equals(s.Element)
}

// StructField is a single member of a struct type.
type StructField struct {
	Name string
	Type Type
}

// StructType is a record of named fields. Name is empty for anonymous
// (inline) structs and set for those declared via the type keyword.
type StructType struct {
	Name   string
	Fields []StructField
}

func (s *StructType) Kind() TypeKind { return KindStruct }
func (s *StructType) String() string {
	if s.Name != "" {
		return s.Name
	}
	var sb strings.Builder
	sb.WriteString("struct { ")
	for i, f := range s.Fields {
		if i > 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(fmt.Sprintf("%s %s", f.Name, f.Type.String()))
	}
	sb.WriteString(" }")
	return sb.String()
}
func (s *StructType) Equals(other Type) bool {
	os, ok := other.(*StructType)
	if !ok {
		return false
	}
	// Named structs use nominal equality (same name => same type).
	if s.Name != "" && os.Name != "" {
		return s.Name == os.Name
	}
	// Anonymous structs use structural equality (same fields in same order).
	if len(s.Fields) != len(os.Fields) {
		return false
	}
	for i, f := range s.Fields {
		if f.Name != os.Fields[i].Name || !f.Type.Equals(os.Fields[i].Type) {
			return false
		}
	}
	return true
}

// FieldType returns the type of the named field, or nil if the field
// does not exist in this struct.
func (s *StructType) FieldType(name string) Type {
	for _, f := range s.Fields {
		if f.Name == name {
			return f.Type
		}
	}
	return nil
}

// FuncType represents the signature of a function or procedure.
// A procedure (no return value) has Return = Void.
type FuncType struct {
	Params []Type
	Return Type
}

func (f *FuncType) Kind() TypeKind { return KindFunc }
func (f *FuncType) String() string {
	var sb strings.Builder
	sb.WriteString("func(")
	for i, p := range f.Params {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.String())
	}
	sb.WriteString(")")
	if f.Return != nil && f.Return.Kind() != KindVoid {
		sb.WriteString(" ")
		sb.WriteString(f.Return.String())
	}
	return sb.String()
}
func (f *FuncType) Equals(other Type) bool {
	of, ok := other.(*FuncType)
	if !ok {
		return false
	}
	if len(f.Params) != len(of.Params) {
		return false
	}
	for i, p := range f.Params {
		if !p.Equals(of.Params[i]) {
			return false
		}
	}
	return f.Return.Equals(of.Return)
}

// =========================================================================
// Helpers
// =========================================================================

// IsError reports whether t is the error sentinel. Used to short-circuit
// further checks when an earlier sub-expression already failed.
func IsError(t Type) bool {
	return t != nil && t.Kind() == KindError
}

// IsNumeric reports whether t is suitable for arithmetic operations
// (currently int or float64).
func IsNumeric(t Type) bool {
	if t == nil {
		return false
	}
	k := t.Kind()
	return k == KindInt || k == KindFloat
}

// IsInteger reports whether t is the int type (e.g. for array indices,
// shift counts, etc.).
func IsInteger(t Type) bool {
	return t != nil && t.Kind() == KindInt
}

// IsBool reports whether t is the bool type (e.g. for if/for conditions).
func IsBool(t Type) bool {
	return t != nil && t.Kind() == KindBool
}

// IsPrimitive reports whether t is one of the primitive types eligible
// for type inference (per the assignment, inference is allowed only on
// primitive types).
func IsPrimitive(t Type) bool {
	if t == nil {
		return false
	}
	switch t.Kind() {
	case KindInt, KindFloat, KindBool, KindString, KindRune:
		return true
	}
	return false
}

// LookupPrimitive returns the primitive Type that matches the given
// identifier name, or nil if the name does not correspond to a primitive.
// This resolves bare type references like int, bool, etc. in declarations.
func LookupPrimitive(name string) Type {
	switch name {
	case "int":
		return Int
	case "float64":
		return Float
	case "bool":
		return Bool
	case "string":
		return String
	case "rune":
		return Rune
	}
	return nil
}
