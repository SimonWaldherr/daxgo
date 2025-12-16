package dax

import (
	"strconv"
	"strings"
)

type Parser struct {
	src  string
	lx   *Lexer
	tok  Token
	peek Token
}

func Parse(src string) (Expr, error) {
	p := &Parser{src: src, lx: NewLexer(src)}
	p.tok = p.lx.Next()
	p.peek = p.lx.Next()

	ex, err := p.parseExpr(0)
	if err != nil {
		return nil, err
	}
	if p.tok.Kind != TokenEOF {
		return nil, &ParseError{Pos: p.tok.Pos, Msg: "unexpected token: " + p.tok.Lexeme}
	}
	return ex, nil
}

func (p *Parser) advance() {
	p.tok = p.peek
	p.peek = p.lx.Next()
}

func (p *Parser) expect(k TokenKind) error {
	if p.tok.Kind != k {
		return &ParseError{Pos: p.tok.Pos, Msg: "expected token"}
	}
	p.advance()
	return nil
}

func (p *Parser) parseExpr(minPrec int) (Expr, error) {
	left, err := p.parsePrefix()
	if err != nil {
		return nil, err
	}

	for {
		op := p.tok.Kind
		prec := infixPrec(op)
		if prec < minPrec {
			break
		}

		// consume operator
		p.advance()

		// left-associative: next minPrec = prec+1
		right, err := p.parseExpr(prec + 1)
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Op: op, L: left, R: right}
	}
	return left, nil
}

func (p *Parser) parsePrefix() (Expr, error) {
	switch p.tok.Kind {
	case TokenNumber:
		f, err := strconv.ParseFloat(p.tok.Lexeme, 64)
		if err != nil {
			return nil, &ParseError{Pos: p.tok.Pos, Msg: "invalid number"}
		}
		p.advance()
		return &NumberLit{V: f}, nil
	case TokenString:
		s := p.tok.Lexeme
		p.advance()
		return &StringLit{V: s}, nil
	case TokenTrue:
		p.advance()
		return &BoolLit{V: true}, nil
	case TokenFalse:
		p.advance()
		return &BoolLit{V: false}, nil
	case TokenMinus, TokenBang:
		op := p.tok.Kind
		p.advance()
		x, err := p.parseExpr(prefixPrec())
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: op, X: x}, nil
	case TokenLParen:
		p.advance()
		ex, err := p.parseExpr(0)
		if err != nil {
			return nil, err
		}
		if p.tok.Kind != TokenRParen {
			return nil, &ParseError{Pos: p.tok.Pos, Msg: "expected ')'"}
		}
		p.advance()
		return ex, nil
	case TokenLBracket:
		// measure reference: [Measure]
		pos := p.tok.Pos
		p.advance()
		if p.tok.Kind != TokenIdent {
			return nil, &ParseError{Pos: pos, Msg: "expected measure name (identifier) after '['"}
		}
		name := p.tok.Lexeme
		p.advance()
		if p.tok.Kind != TokenRBracket {
			return nil, &ParseError{Pos: p.tok.Pos, Msg: "expected ']'"}
		}
		p.advance()
		return &MeasureRef{Name: name}, nil
	case TokenIdent:
		ident := p.tok.Lexeme
		p.advance()

		// function call?
		if p.tok.Kind == TokenLParen {
			return p.parseCall(ident)
		}

		// column reference?
		if p.tok.Kind == TokenLBracket {
			p.advance()
			if p.tok.Kind != TokenIdent {
				return nil, &ParseError{Pos: p.tok.Pos, Msg: "expected column name inside brackets"}
			}
			col := p.tok.Lexeme
			p.advance()
			if p.tok.Kind != TokenRBracket {
				return nil, &ParseError{Pos: p.tok.Pos, Msg: "expected ']'"}
			}
			p.advance()
			return &ColumnRef{Table: ident, Column: col}, nil
		}

		// bare identifier defaults to table reference
		return &TableRef{Name: ident}, nil
	default:
		return nil, &ParseError{Pos: p.tok.Pos, Msg: "unexpected token: " + p.tok.Lexeme}
	}
}

func (p *Parser) parseCall(name string) (Expr, error) {
	// current token is '('
	if err := p.expect(TokenLParen); err != nil {
		return nil, err
	}
	args := make([]Expr, 0, 4)
	if p.tok.Kind != TokenRParen {
		for {
			ex, err := p.parseExpr(0)
			if err != nil {
				return nil, err
			}
			args = append(args, ex)
			if p.tok.Kind == TokenComma {
				p.advance()
				continue
			}
			break
		}
	}
	if p.tok.Kind != TokenRParen {
		return nil, &ParseError{Pos: p.tok.Pos, Msg: "expected ')'"}
	}
	p.advance()
	return &CallExpr{Name: strings.ToUpper(name), Args: args}, nil
}

func prefixPrec() int { return 70 }

func infixPrec(k TokenKind) int {
	switch k {
	case TokenOrOr:
		return 10
	case TokenAndAnd:
		return 20
	case TokenEq, TokenNeq, TokenLT, TokenLTE, TokenGT, TokenGTE:
		return 30
	case TokenAmp:
		return 40
	case TokenPlus, TokenMinus:
		return 50
	case TokenStar, TokenSlash:
		return 60
	default:
		return -1
	}
}
