// Package exp(expression calculator)
package exp

import "fmt"

type EvalError struct {
	Msg string
}

func (e *EvalError) Error() string {
	if e.Msg == "" {
		e.Msg = "eval error"
	}
	return fmt.Sprintf("[EvalError] Msg: %s", e.Msg)
}

// Evaluate full step: tokenize -> parse -> eval
func Evaluate(input string) (float64, error) {
	// tokenize
	tokens, err := Tokenize(input)
	if err != nil {
		return 0, err
	}

	// parse
	parser := NewParser(tokens)
	_, err = parser.Parse()
	// ast, err := parser.Parse()
	if err != nil {
		return 0, err
	}
	// eval
	// TODO
	return 0, nil
}
