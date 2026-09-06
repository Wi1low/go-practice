package exp

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBinaryOpNode(t *testing.T) {
	tests := []struct {
		name     string
		actual   BinaryOpNode
		excepted float64
		err      error
	}{
		{
			name: "test plus",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.0,
				},
				Op: TokenPlus,
				Right: NumberNode{
					Value: 2.0,
				},
			},
			excepted: 5.0,
			err:      nil,
		},
		{
			name: "test minus",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.0,
				},
				Op: TokenMinus,
				Right: NumberNode{
					Value: 2.0,
				},
			},
			excepted: 1.0,
			err:      nil,
		},
		{
			name: "test div",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.0,
				},
				Op: TokenSlash,
				Right: NumberNode{
					Value: 2.0,
				},
			},
			excepted: 1.5,
			err:      nil,
		},
		{
			name: "test div by zero",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.0,
				},
				Op: TokenSlash,
				Right: NumberNode{
					Value: 0.0,
				},
			},
			excepted: 0,
			err:      &EvalError{Msg: "division by zero"},
		},
		{
			name: "test mod",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.0,
				},
				Op: TokenPercent,
				Right: NumberNode{
					Value: 2.0,
				},
			},
			excepted: 1.0,
			err:      nil,
		},
		{
			name: "test mod one float",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.0,
				},
				Op: TokenPercent,
				Right: NumberNode{
					Value: 2.2,
				},
			},
			excepted: 0,
			err:      &EvalError{Msg: "modulo requires integer operands"},
		},
		{
			name: "test mod by all float",
			actual: BinaryOpNode{
				Left: NumberNode{
					Value: 3.5,
				},
				Op: TokenPercent,
				Right: NumberNode{
					Value: 2.78,
				},
			},
			excepted: 0,
			err:      &EvalError{Msg: "modulo requires integer operands"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.actual.eval()
			if tt.err != nil {
				var ee *EvalError
				if errors.As(err, &ee) {
					assert.Equal(t, tt.err.(*EvalError).Msg, ee.Msg)
				} else {
					t.Errorf("except error *EvalError but got %T", err)
				}
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.excepted, result)
		})
	}
}
