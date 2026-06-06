// This file implements statement-level semantic checks: if/for conditions,
// return values, break/continue context, println argument types, and the
// scope management of nested blocks.
//
// These visitors REPLACE the pass-through behavior they would have had
// (so they are NOT in type_checker_passthrough.go).
package typechecker

import (
	"github.com/minigo-compiler/minigoc/syntaxchecker/generated"
)

// =========================================================================
// return
// =========================================================================

// VisitReturnStatement validates that return statements appear inside a
// function and that the (optional) expression's type matches the function's
// declared return type.
func (tc *TypeChecker) VisitReturnStatement(ctx *generated.ReturnStatementContext) interface{} {
	if tc.currentFunc == nil {
		tc.reportError(tokenOf(ctx), "return outside function")
		return nil
	}

	expected := tc.currentFunc.ReturnType()
	expr := ctx.Expression()

	// Bare return: only valid when the function returns void.
	if expr == nil {
		if expected != nil && expected.Kind() != KindVoid {
			tc.reportError(tokenOf(ctx),
				"function %q must return %s", tc.currentFunc.Name(), expected)
		}
		return nil
	}

	actual := tc.typeOf(expr)
	if IsError(actual) {
		return nil
	}

	if expected == nil || expected.Kind() == KindVoid {
		tc.reportError(tokenOf(ctx),
			"function %q does not return a value", tc.currentFunc.Name())
		return nil
	}

	if !actual.Equals(expected) {
		tc.reportError(tokenOf(ctx),
			"return type %s does not match declared %s", actual, expected)
	}
	return nil
}

// =========================================================================
// break / continue
// =========================================================================

// VisitBreakStatement validates that break appears inside a loop.
func (tc *TypeChecker) VisitBreakStatement(ctx *generated.BreakStatementContext) interface{} {
	if tc.loopDepth == 0 {
		tc.reportError(tokenOf(ctx), "break outside loop")
	}
	return nil
}

// VisitContinueStatement validates that continue appears inside a loop.
func (tc *TypeChecker) VisitContinueStatement(ctx *generated.ContinueStatementContext) interface{} {
	if tc.loopDepth == 0 {
		tc.reportError(tokenOf(ctx), "continue outside loop")
	}
	return nil
}

// =========================================================================
// print / println
// =========================================================================

// VisitPrintStatement walks every argument and verifies it is a primitive
// (assignment-mandated restriction).
func (tc *TypeChecker) VisitPrintStatement(ctx *generated.PrintStatementContext) interface{} {
	tc.checkPrintArgs(ctx.ExpressionList(), "print")
	return nil
}

// VisitPrintlnStatement walks every argument and verifies it is a primitive.
func (tc *TypeChecker) VisitPrintlnStatement(ctx *generated.PrintlnStatementContext) interface{} {
	tc.checkPrintArgs(ctx.ExpressionList(), "println")
	return nil
}

func (tc *TypeChecker) checkPrintArgs(list generated.IExpressionListContext, name string) {
	if list == nil {
		return
	}
	for _, expr := range list.AllExpression() {
		t := tc.typeOf(expr)
		if IsError(t) {
			continue
		}
		if !IsPrimitive(t) {
			tc.reportError(tokenOf(expr),
				"%s argument must be a primitive type, got %s", name, t)
		}
	}
}

// =========================================================================
// if statements
// =========================================================================

// VisitIfOnly: if expression block
func (tc *TypeChecker) VisitIfOnly(ctx *generated.IfOnlyContext) interface{} {
	tc.checkIfCondition(ctx.Expression())
	tc.visitNestedBlock(ctx.Block())
	return nil
}

// VisitIfElseIf: if expression block else ifStatement
func (tc *TypeChecker) VisitIfElseIf(ctx *generated.IfElseIfContext) interface{} {
	tc.checkIfCondition(ctx.Expression())
	tc.visitNestedBlock(ctx.Block())
	if next := ctx.IfStatement(); next != nil {
		tc.Visit(next)
	}
	return nil
}

// VisitIfElse: if expression block else block
func (tc *TypeChecker) VisitIfElse(ctx *generated.IfElseContext) interface{} {
	tc.checkIfCondition(ctx.Expression())
	blocks := ctx.AllBlock()
	for _, b := range blocks {
		tc.visitNestedBlock(b)
	}
	return nil
}

// VisitIfInit: if simpleStatement; expression block
// The init's symbols are visible in the condition and the block,
// so they share a single scope.
func (tc *TypeChecker) VisitIfInit(ctx *generated.IfInitContext) interface{} {
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()

	if simple := ctx.SimpleStatement(); simple != nil {
		tc.Visit(simple)
	}
	tc.checkIfCondition(ctx.Expression())
	if block := ctx.Block(); block != nil {
		tc.Visit(block)
	}
	return nil
}

// VisitIfInitElseIf: if simpleStatement; expression block else ifStatement
func (tc *TypeChecker) VisitIfInitElseIf(ctx *generated.IfInitElseIfContext) interface{} {
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()

	if simple := ctx.SimpleStatement(); simple != nil {
		tc.Visit(simple)
	}
	tc.checkIfCondition(ctx.Expression())
	if block := ctx.Block(); block != nil {
		tc.Visit(block)
	}
	if next := ctx.IfStatement(); next != nil {
		tc.Visit(next)
	}
	return nil
}

// VisitIfInitElse: if simpleStatement; expression block else block
func (tc *TypeChecker) VisitIfInitElse(ctx *generated.IfInitElseContext) interface{} {
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()

	if simple := ctx.SimpleStatement(); simple != nil {
		tc.Visit(simple)
	}
	tc.checkIfCondition(ctx.Expression())
	blocks := ctx.AllBlock()
	for i, b := range blocks {
		if i == 0 {
			tc.Visit(b) // same scope as init
		} else {
			tc.visitNestedBlock(b)
		}
	}
	return nil
}

// checkIfCondition reports an error if the condition is not bool.
// An ErrorType (silent propagation) is not reported again.
func (tc *TypeChecker) checkIfCondition(expr generated.IExpressionContext) {
	if expr == nil {
		return
	}
	t := tc.typeOf(expr)
	if !IsError(t) && !IsBool(t) {
		tc.reportError(tokenOf(expr), "if condition must be bool, got %s", t)
	}
}

// visitNestedBlock opens a fresh scope and visits the block inside it.
func (tc *TypeChecker) visitNestedBlock(block generated.IBlockContext) {
	if block == nil {
		return
	}
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()
	tc.Visit(block)
}

// =========================================================================
// for loops
// =========================================================================

// VisitInfiniteLoop: for block
func (tc *TypeChecker) VisitInfiniteLoop(ctx *generated.InfiniteLoopContext) interface{} {
	tc.enterLoop()
	defer tc.leaveLoop()
	tc.visitNestedBlock(ctx.Block())
	return nil
}

// VisitWhileLoop: for expression block
func (tc *TypeChecker) VisitWhileLoop(ctx *generated.WhileLoopContext) interface{} {
	if expr := ctx.Expression(); expr != nil {
		t := tc.typeOf(expr)
		if !IsError(t) && !IsBool(t) {
			tc.reportError(tokenOf(expr), "for condition must be bool, got %s", t)
		}
	}
	tc.enterLoop()
	defer tc.leaveLoop()
	tc.visitNestedBlock(ctx.Block())
	return nil
}

// VisitCStyleLoop: for simpleStatement; expression; simpleStatement block
// All three pieces share a single scope with the block.
func (tc *TypeChecker) VisitCStyleLoop(ctx *generated.CStyleLoopContext) interface{} {
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()

	simples := ctx.AllSimpleStatement()
	if len(simples) >= 1 {
		tc.Visit(simples[0]) // init
	}

	if expr := ctx.Expression(); expr != nil {
		t := tc.typeOf(expr)
		if !IsError(t) && !IsBool(t) {
			tc.reportError(tokenOf(expr), "for condition must be bool, got %s", t)
		}
	}

	if len(simples) >= 2 {
		tc.Visit(simples[1]) // post
	}

	tc.enterLoop()
	defer tc.leaveLoop()
	if block := ctx.Block(); block != nil {
		tc.Visit(block)
	}
	return nil
}

// VisitCStyleLoopNoCond: for simpleStatement;; simpleStatement block
func (tc *TypeChecker) VisitCStyleLoopNoCond(ctx *generated.CStyleLoopNoCondContext) interface{} {
	tc.symbolTable.OpenScope()
	defer tc.symbolTable.CloseScope()

	simples := ctx.AllSimpleStatement()
	if len(simples) >= 1 {
		tc.Visit(simples[0])
	}
	if len(simples) >= 2 {
		tc.Visit(simples[1])
	}

	tc.enterLoop()
	defer tc.leaveLoop()
	if block := ctx.Block(); block != nil {
		tc.Visit(block)
	}
	return nil
}

// enterLoop / leaveLoop maintain the loopDepth counter used by break/continue.
func (tc *TypeChecker) enterLoop() { tc.loopDepth++ }
func (tc *TypeChecker) leaveLoop() { tc.loopDepth-- }
