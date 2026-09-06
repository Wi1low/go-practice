package exp

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		exp      string
		excepted []Token
		err      error
	}{
		{
			name: "case 1",
			exp:  "1+3",
			excepted: []Token{
				{Type: TokenNumber, Value: "1", Pos: 0},
				{Type: TokenPlus, Value: "+", Pos: 1},
				{Type: TokenNumber, Value: "3", Pos: 2},
				{Type: TokenEOF, Value: "", Pos: 3},
			},
			err: nil,
		},
		{
			name: "case 2",
			exp:  "5- 2* 4/5",
			excepted: []Token{
				{Type: TokenNumber, Value: "5", Pos: 0},
				{Type: TokenMinus, Value: "-", Pos: 1},
				{Type: TokenNumber, Value: "2", Pos: 3},
				{Type: TokenStar, Value: "*", Pos: 4},
				{Type: TokenNumber, Value: "4", Pos: 6},
				{Type: TokenSlash, Value: "/", Pos: 7},
				{Type: TokenNumber, Value: "5", Pos: 8},
				{Type: TokenEOF, Value: "", Pos: 9},
			},
			err: nil,
		},
		{
			name: "case 3",
			exp:  "( 2 + 7 ) / 9.0",
			excepted: []Token{
				{Type: TokenLParen, Value: "(", Pos: 0},
				{Type: TokenNumber, Value: "2", Pos: 2},
				{Type: TokenPlus, Value: "+", Pos: 4},
				{Type: TokenNumber, Value: "7", Pos: 6},
				{Type: TokenRParen, Value: ")", Pos: 8},
				{Type: TokenSlash, Value: "/", Pos: 10},
				{Type: TokenNumber, Value: "9.0", Pos: 12},
				{Type: TokenEOF, Value: "", Pos: 15},
			},
			err: nil,
		},
		{
			name: "case 4",
			exp:  "4.5 + 2.3",
			excepted: []Token{
				{Type: TokenNumber, Value: "4.5", Pos: 0},
				{Type: TokenPlus, Value: "+", Pos: 4},
				{Type: TokenNumber, Value: "2.3", Pos: 6},
				{Type: TokenEOF, Value: "", Pos: 9},
			},
			err: nil,
		},
		{
			name:     "case 5",
			exp:      "4.5 + 2.4.3",
			excepted: nil,
			err: &SyntaxError{
				Pos: 6,
				Msg: "invalid number:2.4.3",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := Tokenize(tt.exp)
			if tt.err != nil {
				assert.Error(t, err)
				var se *SyntaxError
				if errors.As(err, &se) {
					assert.Equal(t, tt.err.(*SyntaxError).Pos, se.Pos)
					assert.Equal(t, tt.err.(*SyntaxError).Msg, se.Msg)
				} else {
					t.Errorf("except error *SynaxError but got %T", err)
				}
				return
			}
			assert.NoError(t, err)
			assert.ElementsMatch(t, tt.excepted, tokens)

		})
	}
}
