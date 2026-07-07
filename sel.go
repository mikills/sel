package sel

import "fmt"

// SEL (Scenario Expression Language) is a statement expression evaluator that supports variables, numbers, strings, and logical operators.
// An example of valid sel is:
// 		`IF age > 18 AND age < 60 THEN "Adult" ELSE "Child"`
//
// The above can be broken down into tokens as follows:
// 		1. TokenIf ('IF')
// 		2. TokenVariable ('age')
// 		3. TokenGreaterThan ('>')
// 		4. TokenNumber ('18')
// 		5. TokenAnd ('AND')
// 		6. TokenVariable ('age')
// 		7. TokenLessThan ('<')
// 		8. TokenNumber ('60')
// 		9. TokenThen ('THEN')
// 		10. TokenString ('Adult')
// 		11. TokenElse ('ELSE')
// 		12. TokenString ('Child')
// 		13. TokenEOF ('')

const (
	ErrSyntaxError = "Syntax Error"

	CodeSyntaxError      = "SYNTAX_ERROR"
	CodeUnknownVariable  = "UNKNOWN_VARIABLE"
	CodeUnknownFunction  = "UNKNOWN_FUNCTION"
	CodeTypeMismatch     = "TYPE_MISMATCH"
	CodeInvalidArgument  = "INVALID_ARGUMENT"
	CodeNumericOverflow  = "NUMERIC_OVERFLOW"
	CodeInvalidFunction  = "INVALID_FUNCTION"
	CodeLimitExceeded    = "LIMIT_EXCEEDED"
	CodeCurrencyMismatch = "CURRENCY_MISMATCH"
	CodeCancelled        = "CANCELLED"
)

type (
	EvaluationResult struct {
		Type  string
		Value any
	}

	ExpressionError struct {
		Type       string
		Message    string
		Pos        int // position in relation to input where error occurred
		Line       int
		Column     int
		Unexpected string
		Expected   string
	}
)

func (e *ExpressionError) Error() string {
	return fmt.Sprintf("%s: %s at position [%d]", e.Type, e.Message, e.Pos)
}

type DiagnosticError struct {
	Code       string
	Message    string
	Path       string
	Pos        int
	Line       int
	Column     int
	Unexpected string
	Expected   string
}

func (e DiagnosticError) Error() string {
	detail := e.Message
	if e.Path != "" {
		detail = fmt.Sprintf("%s (%s)", detail, e.Path)
	}
	if e.Expected != "" {
		detail = fmt.Sprintf("%s; expected %s", detail, e.Expected)
	}
	if e.Unexpected != "" {
		detail = fmt.Sprintf("%s; unexpected %s", detail, e.Unexpected)
	}
	if e.Line > 0 || e.Column > 0 {
		return fmt.Sprintf("%s: %s at line %d, column %d", e.Code, detail, e.Line, e.Column)
	}
	return fmt.Sprintf("%s: %s at position %d", e.Code, detail, e.Pos)
}

func diagnosticError(code, message string) error {
	return DiagnosticError{Code: code, Message: message}
}

func diagnosticPathError(code, message, path string, pos int) error {
	return DiagnosticError{Code: code, Message: message, Path: path, Pos: pos}
}

func lineColumnAt(source string, pos int) (int, int) {
	if pos < 0 {
		pos = 0
	}
	if pos > len(source) {
		pos = len(source)
	}
	line := 1
	column := 1
	for offset, r := range source {
		if offset >= pos {
			break
		}
		if r == '\n' {
			line++
			column = 1
			continue
		}
		column++
	}
	return line, column
}
