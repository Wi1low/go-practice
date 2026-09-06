package exp

import (
	"fmt"
	"strconv"
)

type SyntaxError struct {
	Pos int
	Msg string
}

func (s *SyntaxError) Error() string {
	return fmt.Sprintf("[SyntaxError] Pos: %c, Msg:%s", s.Pos, s.Msg)
}

type Token struct {
	Type  TokenType
	Value string
	Pos   int // character position, to output error info
}

// Tokenize transform string to Token List
func Tokenize(input string) ([]Token, error) {
	tokens := make([]Token, 0, 64)
	i := 0
	for i < len(input) {
		ch := input[i]
		var token Token
		token.Value = string(ch)
		token.Pos = i

		switch {
		case ch == '+':
			token.Type = TokenPlus
			i++
		case ch == '-':
			token.Type = TokenMinus
			i++
		case ch == '*':
			token.Type = TokenStar
			i++
		case ch == '/':
			token.Type = TokenSlash
			i++
		case ch == '%':
			token.Type = TokenPercent
			i++
		case ch == '(':
			token.Type = TokenLParen
			i++
		case ch == ')':
			token.Type = TokenRParen
			i++
		// skip space
		case ch == ' ' || ch == '\t' || ch == '\n':
			i++
			continue
		case ch >= '0' && ch <= '9' || ch == '.':
			start := i
			for i < len(input) && (input[i] >= '0' && input[i] <= '9' || input[i] == '.') {
				i++
			}
			num := input[start:i]
			if _, err := strconv.ParseFloat(num, 64); err != nil {
				return nil, &SyntaxError{Pos: start, Msg: fmt.Sprintf("invalid number:%s", num)}
			}
			token.Value = num
			token.Type = TokenNumber
			token.Pos = start
		// the default case only supports the point and digit
		default:
			return nil, &SyntaxError{Pos: i, Msg: fmt.Sprintf("unexpected character: %c", ch)}
		}

		tokens = append(tokens, token)

	}
	tokens = append(tokens, Token{Type: TokenEOF, Value: "", Pos: i})
	return tokens, nil
}
