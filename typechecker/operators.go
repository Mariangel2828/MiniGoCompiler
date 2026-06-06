// This file centralizes the type rules for every binary and unary operator
// supported by Mini-GO. Keeping these rules in a single place mirrors the
// compatibleTypes() function of the reference project.
//
// The functions below return ErrorType (the sentinel) when the operator is
// not defined for the given operand types; the caller is responsible for
// turning that into a TYPE ERROR with the appropriate source location.
package typechecker

// binaryResultType returns the type produced by applying op to operands of
// types l and r, or Error if the combination is not valid.
//
// Operator categories:
//   - Arithmetic: + - * / %   require numeric (int or float64) operands
//   - Bitwise shift/logic: << >> & | ^ &^   require int operands
//   - Comparison: < <= > >=   require numeric operands; result is bool
//   - Equality: == !=   require operands of the same primitive type; result is bool
//   - Logical: && ||   require bool operands; result is bool
//   - String concat (+) is allowed for string + string
func binaryResultType(op string, l, r Type) Type {
	// Propagate the error sentinel silently.
	if IsError(l) || IsError(r) {
		return Error
	}

	switch op {
	case "+":
		if l.Equals(r) {
			if IsNumeric(l) {
				return l
			}
			if l.Kind() == KindString {
				return String
			}
		}
		return Error

	case "-", "*", "/", "%":
		if l.Equals(r) && IsNumeric(l) {
			return l
		}
		return Error

	case "<<", ">>", "&", "|", "^", "&^":
		if IsInteger(l) && IsInteger(r) {
			return Int
		}
		return Error

	case "<", "<=", ">", ">=":
		if l.Equals(r) && IsNumeric(l) {
			return Bool
		}
		return Error

	case "==", "!=":
		if l.Equals(r) && IsPrimitive(l) {
			return Bool
		}
		return Error

	case "&&", "||":
		if IsBool(l) && IsBool(r) {
			return Bool
		}
		return Error
	}
	return Error
}

// unaryResultType returns the type produced by applying the unary operator
// op to an operand of type t, or Error if the combination is not valid.
//
//   - + and -   require numeric operand, result is same type
//   - !         requires bool operand, result is bool
//   - ^         requires int operand (bitwise NOT), result is int
func unaryResultType(op string, t Type) Type {
	if IsError(t) {
		return Error
	}
	switch op {
	case "+", "-":
		if IsNumeric(t) {
			return t
		}
	case "!":
		if IsBool(t) {
			return Bool
		}
	case "^":
		if IsInteger(t) {
			return Int
		}
	}
	return Error
}
