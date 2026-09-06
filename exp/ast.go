package exp

import (
	"strconv"
	"strings"
)

type AST interface {
	eval() (float64, error)
}

type NumberNode struct {
	Value float64
}

func (n NumberNode) eval() (float64, error) {
	return n.Value, nil
}

type BinaryOpNode struct {
	Left  AST
	Op    TokenType
	Right AST
}

func (bn BinaryOpNode) eval() (float64, error) {
	l, err := bn.Left.eval()
	if err != nil {
		return 0, err
	}

	r, err := bn.Right.eval()
	if err != nil {
		return 0, err
	}

	switch bn.Op {
	case TokenPlus:
		return l + r, nil
	case TokenMinus:
		return l - r, nil
	case TokenStar:
		return l * r, nil
	case TokenSlash:
		if r == 0 {
			return 0, &EvalError{Msg: "division by zero"}
		}
		return l / r, nil
	case TokenPercent:
		fl := strconv.FormatFloat(l, 'f', 2, 64)
		fr := strconv.FormatFloat(r, 'f', 2, 64)

		fls := strings.Split(fl, ".")
		frs := strings.Split(fr, ".")
		if fls[1] != "00" || frs[1] != "00" {
			return 0, &EvalError{Msg: "modulo requires integer operands"}
		}
		fli, err := strconv.Atoi(fls[0])
		if err != nil {
			return 0, err
		}
		fri, err := strconv.Atoi(frs[0])
		if err != nil {
			return 0, err
		}

		return float64(fli % fri), nil
	default:
		return 0, &EvalError{Msg: "unsupported operation"}
	}
}

type UnaryNode struct {
	Op      TokenType
	Operand AST
}

func (un UnaryNode) eval() (float64, error) {
	switch un.Op {
	case TokenMinus:
		val, err := un.Operand.eval()
		return -val, err
	case TokenPlus:
		return un.Operand.eval()
	default:
		return 0, &EvalError{Msg: "unsupport type of unary node"}
	}
}
