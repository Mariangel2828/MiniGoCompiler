package typechecker

import (
	"io"
	"os"
	"strconv"
)

// printerStderr returns the writer used for reporting errors. It is
// indirected through a function so tests can override it if needed.
func printerStderr() io.Writer { return os.Stderr }

// parseInt parses a decimal integer literal.
func parseInt(s string) (int, error) {
	return strconv.Atoi(s)
}
