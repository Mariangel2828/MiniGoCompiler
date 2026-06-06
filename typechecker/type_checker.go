// This file implements the TypeChecker visitor, which walks the parse tree
// to perform semantic analysis. It is the Go equivalent of
// AlphaCompilerTypeChecker.java from the reference project.
//
// Step 5 (declarations) and Step 6 (expressions and function bodies) are
// implemented here. Later steps will extend this file with full statement
// and built-in handling.
package typechecker

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"

	"github.com/minigo-compiler/minigoc/syntaxchecker/generated"
)

// TypeChecker walks the parse tree and validates declarations,
// expressions, and statements. Errors are accumulated in the errors
// slice; the pipeline can decide when to abort by querying HasErrors().
//
// currentFunc holds the function currently being visited, used to
// validate return statements. It is nil at the top level and outside
// any function body.
//
// loopDepth counts how many for-loops we are currently nested inside.
// It is incremented at each loop entry and decremented at each loop
// exit; break and continue use it to verify they appear inside a loop.
type TypeChecker struct {
	*generated.BaseMiniGoVisitor
	symbolTable *SymbolTable
	errors      []string
	currentFunc *FuncSymbol
	loopDepth   int
}

// NewTypeChecker creates a TypeChecker with an empty error list and a
// fresh symbol table containing the universe scope.
func NewTypeChecker() *TypeChecker {
	return &TypeChecker{
		BaseMiniGoVisitor: &generated.BaseMiniGoVisitor{},
		symbolTable:       NewSymbolTable(),
		errors:            []string{},
	}
}

// HasErrors reports whether any semantic errors have been recorded.
func (tc *TypeChecker) HasErrors() bool { return len(tc.errors) > 0 }

// Errors returns the accumulated semantic error messages.
func (tc *TypeChecker) Errors() []string { return tc.errors }

// PrintErrors writes each error to stderr, one per line.
func (tc *TypeChecker) PrintErrors() {
	for _, e := range tc.errors {
		fmt.Fprintln(printerStderr(), e)
	}
}

// reportError adds a formatted TYPE ERROR entry to the error list.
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
// Visitor dispatch overrides
// =========================================================================
//
// In Go, methods inherited via embedding do not see the outer struct.
// If we let the embedded BaseMiniGoVisitor handle dispatch, our overrides
// would never be called. We override Visit and VisitChildren so they pass
// the *TypeChecker (not the base) to Accept.

// Visit dispatches the node's Accept to this TypeChecker instance.
func (tc *TypeChecker) Visit(tree antlr.ParseTree) interface{} {
	return tree.Accept(tc)
}

// VisitChildren walks every child and accepts each one through tc, so any
// overridden VisitX method on tc is correctly invoked.
func (tc *TypeChecker) VisitChildren(node antlr.RuleNode) interface{} {
	var result interface{}
	for i := 0; i < node.GetChildCount(); i++ {
		c := node.GetChild(i)
		if pt, ok := c.(antlr.ParseTree); ok {
			r := pt.Accept(tc)
			if r != nil {
				result = r
			}
		}
	}
	return result
}

// typeOf visits a parse-tree node and returns the Type it produces.
// If the node is not an expression (or has no visitor that returns a Type),
// the result is the Error sentinel.
func (tc *TypeChecker) typeOf(node antlr.ParseTree) Type {
	if node == nil {
		return Error
	}
	r := node.Accept(tc)
	if t, ok := r.(Type); ok {
		return t
	}
	return Error
}

// =========================================================================
// Entry point
// =========================================================================

// VisitRoot opens the global scope and walks every top-level declaration
// in two passes:
//
//	Pass 1: register every function and type declaration so that mutual
//	        and forward references resolve correctly.
//	Pass 2: visit variable declarations and function bodies in order.
func (tc *TypeChecker) VisitRoot(ctx *generated.RootContext) interface{} {
	tc.symbolTable.OpenScope()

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

	// Pass 2: full visit (variable declarations and function bodies).
	for _, child := range topList.GetChildren() {
		switch decl := child.(type) {
		case *generated.SingleVariableDeclContext:
			tc.VisitSingleVariableDecl(decl)
		case *generated.GroupedVariableDeclContext:
			tc.VisitGroupedVariableDecl(decl)
		case *generated.FuncDeclContext:
			tc.visitFuncBody(decl)
		}
	}

	tc.symbolTable.CloseScope()
	return nil
}

// =========================================================================
// Pass 1: signature registration
// =========================================================================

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

func (tc *TypeChecker) registerSingleTypeDecl(ctx *generated.SingleTypeDeclarationContext) {
	single := ctx.SingleTypeDecl()
	if single == nil {
		return
	}
	tc.defineSingleType(single)
}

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

	if st, ok := resolved.(*StructType); ok && st.Name == "" {
		st.Name = name
	}

	sym := NewTypeSymbol(name, resolved, nameTok.GetLine(), nameTok.GetColumn())
	if err := tc.symbolTable.Define(sym); err != nil {
		tc.reportError(nameTok, "%s", err.Error())
	}
}

// =========================================================================
// Function bodies
// =========================================================================

// visitFuncBody opens a new scope for the function body, defines every
// parameter as a local variable, and walks the block. Before walking,
// it sets tc.currentFunc so that any nested return statement can
// validate its expression type against the declared return type.
func (tc *TypeChecker) visitFuncBody(ctx *generated.FuncDeclContext) {
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()

	front := ctx.FuncFrontDecl()
	if front == nil {
		return
	}

	// Look up the function symbol we registered in pass 1, so we can set
	// it as the current function for return-statement validation.
	name := front.IDENTIFIER().GetSymbol().GetText()
	if sym, found := tc.symbolTable.Resolve(name); found {
		if fs, ok := sym.(*FuncSymbol); ok {
			savedFunc := tc.currentFunc
			tc.currentFunc = fs
			defer func() { tc.currentFunc = savedFunc }()
		}
	}

	tc.defineParams(front.FuncArgDecls())

	if block := ctx.Block(); block != nil {
		tc.Visit(block)
	}
}

func (tc *TypeChecker) defineParams(ctx generated.IFuncArgDeclsContext) {
	if ctx == nil {
		return
	}
	for _, child := range ctx.GetChildren() {
		single, ok := child.(generated.ISingleVarDeclNoExpsContext)
		if !ok {
			continue
		}
		paramType := tc.resolveDeclType(single.DeclType())
		for _, idNode := range single.IdentifierList().AllIDENTIFIER() {
			tok := idNode.GetSymbol()
			sym := NewVarSymbol(tok.GetText(), paramType, false, tok.GetLine(), tok.GetColumn())
			if err := tc.symbolTable.Define(sym); err != nil {
				tc.reportError(tok, "%s", err.Error())
			}
		}
	}
}

// =========================================================================
// Variable declarations (Pass 2 / inside function bodies)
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

func (tc *TypeChecker) visitSingleVarDecl(ctx generated.ISingleVarDeclContext) {
	if ctx == nil {
		return
	}
	switch d := ctx.(type) {
	case *generated.TypedValueVarDeclContext:
		// var x int = expr;
		declared := tc.resolveDeclType(d.DeclType())
		exprList := d.ExpressionList()
		ids := d.IdentifierList().AllIDENTIFIER()
		if exprList != nil {
			exprs := exprList.AllExpression()
			for i, idNode := range ids {
				if i < len(exprs) {
					exprType := tc.typeOf(exprs[i])
					if !IsError(exprType) && !IsError(declared) && !exprType.Equals(declared) {
						tc.reportError(idNode.GetSymbol(),
							"cannot assign %s to %s", exprType, declared)
					}
				}
			}
		}
		tc.defineIdentifierList(d.IdentifierList(), declared, false)

	case *generated.InferredVarDeclContext:
		// var x = expr;
		exprList := d.ExpressionList()
		ids := d.IdentifierList().AllIDENTIFIER()
		if exprList == nil {
			return
		}
		exprs := exprList.AllExpression()
		for i, idNode := range ids {
			tok := idNode.GetSymbol()
			var inferred Type = Error
			if i < len(exprs) {
				et := tc.typeOf(exprs[i])
				if IsError(et) {
					inferred = Error
				} else if !IsPrimitive(et) {
					tc.reportError(tok, "cannot infer non-primitive type %s", et)
					inferred = Error
				} else {
					inferred = et
				}
			}
			sym := NewVarSymbol(tok.GetText(), inferred, false, tok.GetLine(), tok.GetColumn())
			if err := tc.symbolTable.Define(sym); err != nil {
				tc.reportError(tok, "%s", err.Error())
			}
		}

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
// Expression visitors
// =========================================================================

// Helper that grabs the operator token from a binary expression context
// where the layout is [left] [op] [right].
func binaryOpText(ctx antlr.RuleContext) string {
	if ctx.GetChildCount() < 3 {
		return ""
	}
	if tn, ok := ctx.GetChild(1).(antlr.TerminalNode); ok {
		return tn.GetText()
	}
	return ""
}

// Helper that grabs the operator token from a unary expression context
// where the layout is [op] [operand].
func unaryOpText(ctx antlr.RuleContext) string {
	if ctx.GetChildCount() < 1 {
		return ""
	}
	if tn, ok := ctx.GetChild(0).(antlr.TerminalNode); ok {
		return tn.GetText()
	}
	return ""
}

func (tc *TypeChecker) visitBinary(ctx antlr.RuleContext) Type {
	if ctx.GetChildCount() < 3 {
		return Error
	}
	left := tc.typeOf(ctx.GetChild(0).(antlr.ParseTree))
	right := tc.typeOf(ctx.GetChild(2).(antlr.ParseTree))
	op := binaryOpText(ctx)
	result := binaryResultType(op, left, right)
	if IsError(result) && !IsError(left) && !IsError(right) {
		// Find a representative token for the error position.
		startTok := tokenOf(ctx)
		tc.reportError(startTok,
			"operator %q not defined for types %s and %s", op, left, right)
	}
	return result
}

func (tc *TypeChecker) VisitUnaryExpression(ctx *generated.UnaryExpressionContext) interface{} {
	if ctx.GetChildCount() < 2 {
		return Error
	}
	operand := tc.typeOf(ctx.GetChild(1).(antlr.ParseTree))
	op := unaryOpText(ctx)
	result := unaryResultType(op, operand)
	if IsError(result) && !IsError(operand) {
		tc.reportError(tokenOf(ctx),
			"unary operator %q not defined for type %s", op, operand)
	}
	return result
}

func (tc *TypeChecker) VisitMulExpression(ctx *generated.MulExpressionContext) interface{} {
	return tc.visitBinary(ctx)
}
func (tc *TypeChecker) VisitAddExpression(ctx *generated.AddExpressionContext) interface{} {
	return tc.visitBinary(ctx)
}
func (tc *TypeChecker) VisitCompareExpression(ctx *generated.CompareExpressionContext) interface{} {
	return tc.visitBinary(ctx)
}
func (tc *TypeChecker) VisitAndExpression(ctx *generated.AndExpressionContext) interface{} {
	return tc.visitBinary(ctx)
}
func (tc *TypeChecker) VisitOrExpression(ctx *generated.OrExpressionContext) interface{} {
	return tc.visitBinary(ctx)
}

// PrimaryExpr is a simple wrapper around primaryExpression — delegate.
func (tc *TypeChecker) VisitPrimaryExpr(ctx *generated.PrimaryExprContext) interface{} {
	if ctx.GetChildCount() == 0 {
		return Error
	}
	return ctx.GetChild(0).(antlr.ParseTree).Accept(tc)
}

// =========================================================================
// Primary expression visitors
// =========================================================================

func (tc *TypeChecker) VisitOperandPrimary(ctx *generated.OperandPrimaryContext) interface{} {
	if ctx.GetChildCount() == 0 {
		return Error
	}
	return ctx.GetChild(0).(antlr.ParseTree).Accept(tc)
}

func (tc *TypeChecker) VisitCallPrimary(ctx *generated.CallPrimaryContext) interface{} {
	calleeType := tc.typeOf(ctx.PrimaryExpression())

	args := tc.collectArgTypes(ctx.Arguments())

	if IsError(calleeType) {
		return Error
	}
	fn, ok := calleeType.(*FuncType)
	if !ok {
		tc.reportError(tokenOf(ctx), "cannot call non-function value of type %s", calleeType)
		return Error
	}
	if len(args) != len(fn.Params) {
		tc.reportError(tokenOf(ctx),
			"function expects %d argument(s), got %d", len(fn.Params), len(args))
		return fn.Return
	}
	for i, argType := range args {
		if IsError(argType) {
			continue
		}
		if !argType.Equals(fn.Params[i]) {
			tc.reportError(tokenOf(ctx),
				"argument %d: expected %s, got %s", i+1, fn.Params[i], argType)
		}
	}
	return fn.Return
}

func (tc *TypeChecker) collectArgTypes(ctx generated.IArgumentsContext) []Type {
	var out []Type
	if ctx == nil {
		return out
	}
	exprList := ctx.ExpressionList()
	if exprList == nil {
		return out
	}
	for _, e := range exprList.AllExpression() {
		out = append(out, tc.typeOf(e))
	}
	return out
}

func (tc *TypeChecker) VisitIndexPrimary(ctx *generated.IndexPrimaryContext) interface{} {
	base := tc.typeOf(ctx.PrimaryExpression())
	idxExpr := ctx.Index().Expression()
	idx := tc.typeOf(idxExpr)
	if !IsError(idx) && !IsInteger(idx) {
		tc.reportError(tokenOf(ctx), "array index must be int, got %s", idx)
	}
	switch t := base.(type) {
	case *ArrayType:
		return t.Element
	case *SliceType:
		return t.Element
	}
	if !IsError(base) {
		tc.reportError(tokenOf(ctx), "cannot index value of type %s", base)
	}
	return Error
}

func (tc *TypeChecker) VisitSelectorPrimary(ctx *generated.SelectorPrimaryContext) interface{} {
	base := tc.typeOf(ctx.PrimaryExpression())
	fieldTok := ctx.Selector().IDENTIFIER().GetSymbol()
	fieldName := fieldTok.GetText()
	st, ok := base.(*StructType)
	if !ok {
		if !IsError(base) {
			tc.reportError(fieldTok, "cannot access field on non-struct type %s", base)
		}
		return Error
	}
	ft := st.FieldType(fieldName)
	if ft == nil {
		tc.reportError(fieldTok, "type %s has no field %q", st, fieldName)
		return Error
	}
	return ft
}

func (tc *TypeChecker) VisitAppendPrimary(ctx *generated.AppendPrimaryContext) interface{} {
	app := ctx.AppendExpression()
	exprs := app.AllExpression()
	if len(exprs) != 2 {
		return Error
	}
	sliceType := tc.typeOf(exprs[0])
	elemType := tc.typeOf(exprs[1])
	if IsError(sliceType) || IsError(elemType) {
		return Error
	}
	st, ok := sliceType.(*SliceType)
	if !ok {
		tc.reportError(tokenOf(ctx), "first argument to append must be a slice, got %s", sliceType)
		return Error
	}
	if !elemType.Equals(st.Element) {
		tc.reportError(tokenOf(ctx),
			"cannot append %s to []%s", elemType, st.Element)
	}
	return st
}

func (tc *TypeChecker) VisitLengthPrimary(ctx *generated.LengthPrimaryContext) interface{} {
	arg := tc.typeOf(ctx.LengthExpression().Expression())
	if IsError(arg) {
		return Int
	}
	switch arg.(type) {
	case *ArrayType, *SliceType:
		// OK
	default:
		if arg.Kind() == KindString {
			// len of a string is allowed
		} else {
			tc.reportError(tokenOf(ctx), "len expects array, slice or string, got %s", arg)
		}
	}
	return Int
}

func (tc *TypeChecker) VisitCapPrimary(ctx *generated.CapPrimaryContext) interface{} {
	arg := tc.typeOf(ctx.CapExpression().Expression())
	if IsError(arg) {
		return Int
	}
	switch arg.(type) {
	case *ArrayType, *SliceType:
		// OK
	default:
		tc.reportError(tokenOf(ctx), "cap expects array or slice, got %s", arg)
	}
	return Int
}

// =========================================================================
// Operand visitors
// =========================================================================

func (tc *TypeChecker) VisitLiteralOperand(ctx *generated.LiteralOperandContext) interface{} {
	if ctx.GetChildCount() == 0 {
		return Error
	}
	return ctx.GetChild(0).(antlr.ParseTree).Accept(tc)
}

func (tc *TypeChecker) VisitIdOperand(ctx *generated.IdOperandContext) interface{} {
	tok := ctx.IDENTIFIER().GetSymbol()
	name := tok.GetText()
	sym, found := tc.symbolTable.Resolve(name)
	if !found {
		tc.reportError(tok, "undefined identifier %q", name)
		return Error
	}
	if _, isType := sym.(*TypeSymbol); isType {
		tc.reportError(tok, "type %q used as value", name)
		return Error
	}
	return sym.Type()
}

func (tc *TypeChecker) VisitParenOperand(ctx *generated.ParenOperandContext) interface{} {
	return tc.typeOf(ctx.Expression())
}

// =========================================================================
// Literal visitors
// =========================================================================

func (tc *TypeChecker) VisitIntLiteral(ctx *generated.IntLiteralContext) interface{} {
	return Int
}
func (tc *TypeChecker) VisitFloatLiteral(ctx *generated.FloatLiteralContext) interface{} {
	return Float
}
func (tc *TypeChecker) VisitRuneLiteral(ctx *generated.RuneLiteralContext) interface{} {
	return Rune
}
func (tc *TypeChecker) VisitRawStringLiteral(ctx *generated.RawStringLiteralContext) interface{} {
	return String
}
func (tc *TypeChecker) VisitInterpretedStringLiteral(ctx *generated.InterpretedStringLiteralContext) interface{} {
	return String
}

// =========================================================================
// Simple statement visitors (assignments handled here; other statements
// will be added in Step 7).
// =========================================================================

func (tc *TypeChecker) VisitPlainAssign(ctx *generated.PlainAssignContext) interface{} {
	exprLists := ctx.AllExpressionList()
	if len(exprLists) != 2 {
		return nil
	}
	lhs := exprLists[0].AllExpression()
	rhs := exprLists[1].AllExpression()
	if len(lhs) != len(rhs) {
		tc.reportError(tokenOf(ctx),
			"assignment count mismatch: %d target(s) vs %d value(s)", len(lhs), len(rhs))
		return nil
	}
	for i := range lhs {
		l := tc.typeOf(lhs[i])
		r := tc.typeOf(rhs[i])
		if IsError(l) || IsError(r) {
			continue
		}
		if !r.Equals(l) {
			tc.reportError(tokenOf(ctx), "cannot assign %s to %s", r, l)
		}
	}
	return nil
}

// =========================================================================
// Type-expression resolution
// =========================================================================

func (tc *TypeChecker) resolveDeclType(ctx generated.IDeclTypeContext) Type {
	if ctx == nil {
		return Error
	}
	switch t := ctx.(type) {
	case *generated.ParenDeclTypeContext:
		return tc.resolveDeclType(t.DeclType())

	case *generated.IdDeclTypeContext:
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
			tc.reportError(a.INTLITERAL().GetSymbol(),
				"invalid array length: %s", a.INTLITERAL().GetText())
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
		for range single.IdentifierList().AllIDENTIFIER() {
			out = append(out, t)
		}
	}
	return out
}

// tokenOf returns a representative token (the first one) for the given
// rule context, used to anchor error messages to a line/column.
func tokenOf(ctx antlr.RuleContext) antlr.Token {
	if prc, ok := ctx.(antlr.ParserRuleContext); ok {
		return prc.GetStart()
	}
	return nil
}
