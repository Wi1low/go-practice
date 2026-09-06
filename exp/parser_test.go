package exp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser(t *testing.T) {
	tests := []struct {
		name string
		expr string
		want float64
	}{
		{name: "precedence", expr: "1 + 2 * 3", want: 7},
		{name: "paren", expr: "(1 + 2) * 3", want: 9},
		{name: "unary minus", expr: "-3 + 5", want: 2},
		{name: "left assoc", expr: "10 - 3 - 2", want: 5},
		{name: "mod", expr: "7 % 3", want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := Tokenize(tt.expr)
			require.NoError(t, err)

			ast, err := NewParser(tokens).Parse()
			require.NoError(t, err)

			got, err := ast.eval()
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBad(t *testing.T) {
	tests := []struct {
		name string
		expr string
		want error
	}{
		{name: "case1", expr: "1 +", want: ErrUnsupportedBNF},
		{name: "case2", expr: "1 2", want: ErrUnsupportedBNF},
		{name: "case3", expr: "(3 + 5", want: ErrUnsupportedBNF},
		{name: "case4", expr: "10 - 3 - 2)", want: ErrUnsupportedBNF},
		// {name: "case5", expr: "7 % -3", want: ErrUnsupportedBNF},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := Tokenize(tt.expr)
			require.NoError(t, err)

			_, err = NewParser(tokens).Parse()
			require.Error(t, err)
		})
	}
}
