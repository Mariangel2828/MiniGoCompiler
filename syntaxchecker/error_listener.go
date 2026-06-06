// Package syntaxchecker contains the lexical and syntactic analysis logic.
// This file mirrors AlphaErrorListener.java from the reference project,
// adapted to the antlr4-go/antlr/v4 runtime.
package syntaxchecker

import (
	"fmt"
	"os"

	"github.com/antlr4-go/antlr/v4"
)

// ErrorListener captures errors from the lexer and parser uniformly,
// formatting them with a phase prefix (SCANNER ERROR or PARSER ERROR)
// and the line and column where the offending token was found.
//
// The listener is intentionally shared between the lexer and the parser:
// the phase prefix is derived from the recognizer type at the moment of
// the error, so a single instance handles both phases.
type ErrorListener struct {
	*antlr.DefaultErrorListener
	errors []string
}

// NewErrorListener returns an empty ErrorListener ready to be attached
// to a lexer or a parser via AddErrorListener.
func NewErrorListener() *ErrorListener {
	return &ErrorListener{
		DefaultErrorListener: antlr.NewDefaultErrorListener(),
		errors:               []string{},
	}
}

// SyntaxError is invoked by ANTLR4 every time the lexer or parser
// encounters an error. We classify the source by inspecting the
// recognizer type: a Lexer triggers SCANNER ERROR, anything else
// (i.e., a parser) triggers PARSER ERROR. The message itself is
// the one produced by ANTLR4's default error strategy.
func (l *ErrorListener) SyntaxError(
	recognizer antlr.Recognizer,
	offendingSymbol interface{},
	line, column int,
	msg string,
	e antlr.RecognitionException,
) {
	phase := "PARSER"
	if _, isLexer := recognizer.(antlr.Lexer); isLexer {
		phase = "SCANNER"
	}
	formatted := fmt.Sprintf("%s ERROR: %s (line: %d, column: %d)", phase, msg, line, column)
	l.errors = append(l.errors, formatted)
}

// HasErrors reports whether any errors have been recorded so far.
func (l *ErrorListener) HasErrors() bool {
	return len(l.errors) > 0
}

// Errors returns the accumulated error messages in the order they were
// reported by ANTLR4.
func (l *ErrorListener) Errors() []string {
	return l.errors
}

// PrintErrors writes every accumulated error to stderr, one per line.
func (l *ErrorListener) PrintErrors() {
	for _, err := range l.errors {
		fmt.Fprintln(os.Stderr, err)
	}
}
