// This file implements the TypeChecker visitor, which walks the parse tree
// to perform semantic analysis. It is the Go equivalent of
// AlphaCompilerTypeChecker.java from the reference project.
//
// This is PART 1: declarations only.
// It handles var, const, type, and func declarations, populating the
// symbol table and detecting:
//   - Duplicate identifiers in the same scope
//   - References to undefined types in declarations
//   - Misuse of type inference (allowed only for primitives)
//
// Expressions, statements, and control flow are validated in later parts.
package typechecker

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"

	"github.com/minigo-compiler/minigoc/syntaxchecker/generated"
)

// TypeChecker walks the parse tree and validates declarations.
// Errors are accumulated in the errors slice; the pipeline can decide
// when to abort by querying HasErrors().
type TypeChecker struct {
	*generated.BaseMiniGoVisitor
	symbolTable *SymbolTable
	errors      []string
}

// NewTypeChecker creates a TypeChecker with an empty error list and a
// fresh symbol table containing the universe scope.
func NewTypeChecker() *TypeChecker {
	return &TypeChecker{
		BaseMiniGoVisitor: &generated.BaseMiniGoVisitor{},
		symbolTable:             NewSymbolTable(),
		errors:                  []string{},
	}
}

// HasErrors reports whether any semantic errors have been recorded.
func (tc *TypeChecker) HasErrors() bool {
	return len(tc.errors) > 0
}

// Errors returns the accumulated semantic error messages.
func (tc *TypeChecker) Errors() []string {
	return tc.errors
}

// PrintErrors writes each error to stderr, one per line.
func (tc *TypeChecker) PrintErrors() {
	for _, e := range tc.errors {
		fmt.Fprintln(printerStderr(), e)
	}
}

// reportError adds a formatted TYPE ERROR entry to the error list.
// The token is the location to report (typically the offending identifier).
func (tc *TypeChecker) reportError(token antlr.Token, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	line := 0
	col := 0
	if token != nil {
		line = token.GetLine()
		col = token.GetColumn()
	}
	tc.errors = append(tc.errors,
		fmt.Sprintf("TYPE ERROR: %s (line: %d, column: %d)", msg, line, col))
}

// =========================================================================
// Entry point
// =========================================================================

// VisitRoot opens the global scope and walks every top-level declaration
// in two passes:
//
//	Pass 1: register every function and type declaration so that mutual
//	        and forward references resolve correctly.
//	Pass 2: visit variable declarations and (later) function bodies in
//	        source order.
//
// Variable declarations are not registered in pass 1 because Go-style
// var declarations at the top level can refer to functions/types but
// not to each other in arbitrary order.
func (tc *TypeChecker) VisitRoot(ctx *generated.RootContext) interface{} {
	tc.symbolTable.OpenScope() // global scope

	topList := ctx.TopDeclarationList()
	if topList == nil {
		return nil
	}

	// Pass 1: register signatures for funcs and types.
	for _, child := range topList.GetChildren() {
		switch decl := child.(type) {
		case *generated.FuncDeclContext:
			tc.registerFuncSignature(decl)
		case *generated.SingleTypeDeclarationContext:
			tc.registerSingleTypeDecl(decl)
		case *generated.GroupedTypeDeclarationContext:
			tc.registerGroupedTypeDecl(decl)
		}
	}

	// Pass 2: full visit (declarations in order; bodies will be added later).
	for _, child := range topList.GetChildren() {
		switch decl := child.(type) {
		case *generated.SingleVariableDeclContext:
			tc.VisitSingleVariableDecl(decl)
		case *generated.GroupedVariableDeclContext:
			tc.VisitGroupedVariableDecl(decl)
		// Func and type declarations are already registered. Their bodies
		// will be visited in a later sub-step (statements / expressions).
		case *generated.FuncDeclContext:
			_ = decl // body visit deferred
		}
	}

	tc.symbolTable.CloseScope()
	return nil
}

// =========================================================================
// Pass 1: signature registration
// =========================================================================

// registerFuncSignature creates a FuncSymbol from the front matter of a
// function declaration and inserts it into the current scope. The body
// is not visited here.
func (tc *TypeChecker) registerFuncSignature(ctx *generated.FuncDeclContext) {
	front := ctx.FuncFrontDecl()
	if front == nil {
		return
	}
	nameTok := front.IDENTIFIER().GetSymbol()
	name := nameTok.GetText()

	params := tc.resolveParamTypes(front.FuncArgDecls())
	retType := Type(Void)
	if rt := front.DeclType(); rt != nil {
		retType = tc.resolveDeclType(rt)
	}

	sym := NewFuncSymbol(name, params, retType, nameTok.GetLine(), nameTok.GetColumn())
	if err := tc.symbolTable.Define(sym); err != nil {
		tc.reportError(nameTok, "%s", err.Error())
	}
}

// registerSingleTypeDecl handles a single `type Name <typeExpr>;` declaration.
func (tc *TypeChecker) registerSingleTypeDecl(ctx *generated.SingleTypeDeclarationContext) {
	single := ctx.SingleTypeDecl()
	if single == nil {
		return
	}
	tc.defineSingleType(single)
}

// registerGroupedTypeDecl handles `type ( Name1 ...; Name2 ...; );`.
func (tc *TypeChecker) registerGroupedTypeDecl(ctx *generated.GroupedTypeDeclarationContext) {
	inner := ctx.InnerTypeDecls()
	if inner == nil {
		return
	}
	for _, child := range inner.GetChildren() {
		if single, ok := child.(*generated.SingleTypeDeclContext); ok {
			tc.defineSingleType(single)
		}
	}
}

func (tc *TypeChecker) defineSingleType(ctx generated.ISingleTypeDeclContext) {
	nameTok := ctx.IDENTIFIER().GetSymbol()
	name := nameTok.GetText()

	resolved := tc.resolveDeclType(ctx.DeclType())

	// If the underlying type is a StructType, propagate the user-given name.
	if st, ok := resolved.(*StructType); ok && st.Name == "" {
		st.Name = name
	}

	sym := NewTypeSymbol(name, resolved, nameTok.GetLine(), nameTok.GetColumn())
	if err := tc.symbolTable.Define(sym); err != nil {
		tc.reportError(nameTok, "%s", err.Error())
	}
}

// =========================================================================
// Variable declarations (Pass 2)
// =========================================================================

// VisitSingleVariableDecl visits `var <singleVarDecl>;`.
func (tc *TypeChecker) VisitSingleVariableDecl(ctx *generated.SingleVariableDeclContext) interface{} {
	tc.visitSingleVarDecl(ctx.SingleVarDecl())
	return nil
}

// VisitGroupedVariableDecl visits `var ( <innerVarDecls> );`.
func (tc *TypeChecker) VisitGroupedVariableDecl(ctx *generated.GroupedVariableDeclContext) interface{} {
	inner := ctx.InnerVarDecls()
	if inner == nil {
		return nil
	}
	for _, child := range inner.GetChildren() {
		if single, ok := child.(generated.ISingleVarDeclContext); ok {
			tc.visitSingleVarDecl(single)
		}
	}
	return nil
}

// visitSingleVarDecl handles one var declaration in any of its three forms.
func (tc *TypeChecker) visitSingleVarDecl(ctx generated.ISingleVarDeclContext) {
	if ctx == nil {
		return
	}
	switch d := ctx.(type) {
	case *generated.TypedValueVarDeclContext:
		// var x int = expr;
		declared := tc.resolveDeclType(d.DeclType())
		tc.defineIdentifierList(d.IdentifierList(), declared, false)

	case *generated.InferredVarDeclContext:
		// var x = expr;
		// Inference is allowed only for primitives. Since expression typing
		// is implemented later, we record the variables with type Error for
		// now; the dedicated expression pass will refine them.
		// The IdentifierList symbols still need a placeholder type so that
		// later references resolve to something (avoiding "undefined" errors).
		tc.defineIdentifierList(d.IdentifierList(), Error, false)
		// TODO Part 2 (expressions): infer real type from d.ExpressionList()
		//   and verify IsPrimitive on the result. If not primitive, report
		//   "cannot infer non-primitive type".

	case *generated.TypedNoValueVarDeclContext:
		// var x int;
		noExps := d.SingleVarDeclNoExps()
		if noExps == nil {
			return
		}
		declared := tc.resolveDeclType(noExps.DeclType())
		tc.defineIdentifierList(noExps.IdentifierList(), declared, false)
	}
}

// defineIdentifierList registers every name in the list as a VarSymbol
// of the given type in the current scope. Constant marks the symbol as
// non-reassignable.
func (tc *TypeChecker) defineIdentifierList(list generated.IIdentifierListContext, typ Type, constant bool) {
	if list == nil {
		return
	}
	for _, idNode := range list.AllIDENTIFIER() {
		tok := idNode.GetSymbol()
		sym := NewVarSymbol(tok.GetText(), typ, constant, tok.GetLine(), tok.GetColumn())
		if err := tc.symbolTable.Define(sym); err != nil {
			tc.reportError(tok, "%s", err.Error())
		}
	}
}

// =========================================================================
// Type-expression resolution
// =========================================================================

// resolveDeclType converts a declType parse-tree node into a Type from
// our type system. Unknown identifiers, missing struct fields, etc.,
// are reported as TYPE ERRORs and Error is returned to keep the walk going.
func (tc *TypeChecker) resolveDeclType(ctx generated.IDeclTypeContext) Type {
	if ctx == nil {
		return Error
	}

	switch t := ctx.(type) {
	case *generated.ParenDeclTypeContext:
		return tc.resolveDeclType(t.DeclType())

	case *generated.IdDeclTypeContext:
		// IDENTIFIER references a previously declared type, or a primitive
		// already present in the universe scope.
		tok := t.IDENTIFIER().GetSymbol()
		name := tok.GetText()
		if sym, found := tc.symbolTable.Resolve(name); found {
			if ts, ok := sym.(*TypeSymbol); ok {
				return ts.Type()
			}
			tc.reportError(tok, "identifier %q is not a type", name)
			return Error
		}
		tc.reportError(tok, "undefined type %q", name)
		return Error

	case *generated.SliceDeclTypeWrapContext:
		s := t.SliceDeclType()
		return &SliceType{Element: tc.resolveDeclType(s.DeclType())}

	case *generated.ArrayDeclTypeWrapContext:
		a := t.ArrayDeclType()
		length, err := parseInt(a.INTLITERAL().GetText())
		if err != nil {
			tc.reportError(a.INTLITERAL().GetSymbol(), "invalid array length: %s", a.INTLITERAL().GetText())
			length = 0
		}
		return &ArrayType{Element: tc.resolveDeclType(a.DeclType()), Length: length}

	case *generated.StructDeclTypeWrapContext:
		st := t.StructDeclType()
		fields := tc.resolveStructFields(st)
		return &StructType{Name: "", Fields: fields}
	}

	return Error
}

// resolveStructFields walks a structDeclType and produces the field list.
func (tc *TypeChecker) resolveStructFields(ctx generated.IStructDeclTypeContext) []StructField {
	var fields []StructField
	mems := ctx.StructMemDecls()
	if mems == nil {
		return fields
	}
	seen := map[string]bool{}
	for _, child := range mems.GetChildren() {
		single, ok := child.(generated.ISingleVarDeclNoExpsContext)
		if !ok {
			continue
		}
		fieldType := tc.resolveDeclType(single.DeclType())
		for _, idNode := range single.IdentifierList().AllIDENTIFIER() {
			tok := idNode.GetSymbol()
			name := tok.GetText()
			if seen[name] {
				tc.reportError(tok, "duplicate field %q in struct", name)
				continue
			}
			seen[name] = true
			fields = append(fields, StructField{Name: name, Type: fieldType})
		}
	}
	return fields
}

// resolveParamTypes flattens a funcArgDecls node into the corresponding
// slice of Types. Each parameter group `a, b int` contributes one type
// per name. This is also where parameter names will later be defined in
// the function-body scope (deferred to the statements sub-step).
func (tc *TypeChecker) resolveParamTypes(ctx generated.IFuncArgDeclsContext) []Type {
	var out []Type
	if ctx == nil {
		return out
	}
	for _, child := range ctx.GetChildren() {
		single, ok := child.(generated.ISingleVarDeclNoExpsContext)
		if !ok {
			continue
		}
		t := tc.resolveDeclType(single.DeclType())
		// Each identifier in the group gets one slot.
		for range single.IdentifierList().AllIDENTIFIER() {
			out = append(out, t)
		}
	}
	return out
}
