package exp

import (
	"errors"
	"strconv"
)

var ErrUnsupportedBNF = errors.New("unsupported BNF")

// BNF
// lowest priority
// expr term (('+'|'-') term)*

// medium priority
// term factor (('*'|'/'|'%') factor)*

// highest priority
// factor number | '(' expr ')' | '-' factor
type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{
		tokens: tokens,
	}
}

func (p *Parser) advance() Token {
	token := p.tokens[p.pos]
	p.pos++
	return token
}

func (p *Parser) peek() Token {
	// return p.tokens[p.pos+1]
	// modify
	return p.tokens[p.pos]
}

func (p *Parser) Parse() (AST, error) {
	ast, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().Type != TokenEOF {
		return nil, errors.New("unexpected token after expression")
	}
	return ast, nil

}
func (p *Parser) parseExpr() (AST, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenPlus || p.peek().Type == TokenMinus {
		op := p.advance()
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = BinaryOpNode{
			Left:  left,
			Op:    op.Type,
			Right: right,
		}
	}

	return left, nil
}
func (p *Parser) parseTerm() (AST, error) {
	left, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenStar ||
		p.peek().Type == TokenSlash ||
		p.peek().Type == TokenPercent {

		op := p.advance()
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}

		left = BinaryOpNode{
			Left:  left,
			Op:    op.Type,
			Right: right,
		}
	}
	return left, nil
}
func (p *Parser) parseFactor() (AST, error) {
	token := p.advance()
	switch token.Type {
	case TokenNumber:
		n, err := strconv.ParseFloat(token.Value, 64)
		// p.advance()
		return NumberNode{
			Value: n,
		}, err
	case TokenLParen:
		// p.advance()
		ast, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		token := p.peek()
		// MODIFY
		if token.Type != TokenRParen {
			return nil, errors.New("match right paren has wrong")
		}
		p.advance()
		return ast, nil
	case TokenMinus:
		// p.advance()
		ast, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return UnaryNode{
			Op:      TokenMinus,
			Operand: ast,
		}, nil
	// case TokenEOF:
	// 	return nil, nil
	default:
		return nil, ErrUnsupportedBNF
	}
}
