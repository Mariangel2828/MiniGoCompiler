// This file holds pass-through visitor methods for nodes that have no
// statement-specific semantics — they only need their children walked.
//
// Why this file exists:
//   In Go, methods inherited via struct embedding do not see the outer
//   struct. The default Visit* methods on BaseMiniGoVisitor call
//   v.VisitChildren on the BASE receiver, whose default returns nil
//   without traversing. Each override below restores the expected
//   traversal by forwarding to tc.VisitChildren.
//
// Statement-specific nodes (if, for, return, print, break, continue)
// are NOT here — they have real semantics and live in
// type_checker_statements.go.
package typechecker

import (
	"github.com/minigo-compiler/minigoc/syntaxchecker/generated"
)

// --- Block and lists ---

func (tc *TypeChecker) VisitBlock(ctx *generated.BlockContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitStatementList(ctx *generated.StatementListContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitExpressionList(ctx *generated.ExpressionListContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitArguments(ctx *generated.ArgumentsContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitIndex(ctx *generated.IndexContext) interface{} {
	return tc.VisitChildren(ctx)
}

// --- Generic statement-shape wrappers ---

func (tc *TypeChecker) VisitSimpleStmtWrap(ctx *generated.SimpleStmtWrapContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitBlockStatement(ctx *generated.BlockStatementContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitIfStmt(ctx *generated.IfStmtContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitLoopStmt(ctx *generated.LoopStmtContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitVarDeclStmt(ctx *generated.VarDeclStmtContext) interface{} {
	return tc.VisitChildren(ctx)
}

// --- simpleStatement labels ---

func (tc *TypeChecker) VisitExprSimpleStmt(ctx *generated.ExprSimpleStmtContext) interface{} {
	return tc.VisitChildren(ctx)
}

func (tc *TypeChecker) VisitAssignSimpleStmt(ctx *generated.AssignSimpleStmtContext) interface{} {
	return tc.VisitChildren(ctx)
}
