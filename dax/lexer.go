package dax

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lexer turns a DAX expression into a token stream.
// It is intentionally small and allocation-light for WASM usage.
type Lexer struct {
	src string
	i   int // byte index
}

func NewLexer(src string) *Lexer { return &Lexer{src: src, i: 0} }

func (lx *Lexer) Next() Token {
	lx.skipWS()

	if lx.i >= len(lx.src) {
		return Token{Kind: TokenEOF, Pos: lx.i}
	}

	ch, size := utf8.DecodeRuneInString(lx.src[lx.i:])
	pos := lx.i

	// Punctuation
	switch ch {
	case '(':
		lx.i += size
		return Token{Kind: TokenLParen, Lexeme: "(", Pos: pos}
	case ')':
		lx.i += size
		return Token{Kind: TokenRParen, Lexeme: ")", Pos: pos}
	case ',':
		lx.i += size
		return Token{Kind: TokenComma, Lexeme: ",", Pos: pos}
	case '[':
		lx.i += size
		return Token{Kind: TokenLBracket, Lexeme: "[", Pos: pos}
	case ']':
		lx.i += size
		return Token{Kind: TokenRBracket, Lexeme: "]", Pos: pos}
	}

	// Operators (multi-char first)
	if lx.matchString("&&") {
		return Token{Kind: TokenAndAnd, Lexeme: "&&", Pos: pos}
	}
	if lx.matchString("||") {
		return Token{Kind: TokenOrOr, Lexeme: "||", Pos: pos}
	}
	if lx.matchString("<>") {
		return Token{Kind: TokenNeq, Lexeme: "<>", Pos: pos}
	}
	if lx.matchString("<=") {
		return Token{Kind: TokenLTE, Lexeme: "<=", Pos: pos}
	}
	if lx.matchString(">=") {
		return Token{Kind: TokenGTE, Lexeme: ">=", Pos: pos}
	}

	// Single-char operators
	switch ch {
	case '+':
		lx.i += size
		return Token{Kind: TokenPlus, Lexeme: "+", Pos: pos}
	case '-':
		lx.i += size
		return Token{Kind: TokenMinus, Lexeme: "-", Pos: pos}
	case '*':
		lx.i += size
		return Token{Kind: TokenStar, Lexeme: "*", Pos: pos}
	case '/':
		lx.i += size
		return Token{Kind: TokenSlash, Lexeme: "/", Pos: pos}
	case '&':
		lx.i += size
		return Token{Kind: TokenAmp, Lexeme: "&", Pos: pos}
	case '!':
		lx.i += size
		return Token{Kind: TokenBang, Lexeme: "!", Pos: pos}
	case '=':
		lx.i += size
		return Token{Kind: TokenEq, Lexeme: "=", Pos: pos}
	case '<':
		lx.i += size
		return Token{Kind: TokenLT, Lexeme: "<", Pos: pos}
	case '>':
		lx.i += size
		return Token{Kind: TokenGT, Lexeme: ">", Pos: pos}
	case '"':
		return lx.lexString()
	}

	// Number
	if isDigit(ch) || (ch == '.' && lx.peekIsDigit()) {
		return lx.lexNumber()
	}

	// Identifier / keyword
	if isIdentStart(ch) {
		return lx.lexIdent()
	}

	// Unknown
	lx.i += size
	return Token{Kind: TokenInvalid, Lexeme: string(ch), Pos: pos}
}

func (lx *Lexer) skipWS() {
	for lx.i < len(lx.src) {
		r, size := utf8.DecodeRuneInString(lx.src[lx.i:])
		if r == utf8.RuneError && size == 1 {
			return
		}
		if !unicode.IsSpace(r) {
			return
		}
		lx.i += size
	}
}

func (lx *Lexer) matchString(s string) bool {
	if strings.HasPrefix(lx.src[lx.i:], s) {
		lx.i += len(s)
		return true
	}
	return false
}

func (lx *Lexer) peekIsDigit() bool {
	j := lx.i + 1
	if j >= len(lx.src) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(lx.src[j:])
	return isDigit(r)
}

func (lx *Lexer) lexNumber() Token {
	start := lx.i
	seenDot := false

	for lx.i < len(lx.src) {
		r, size := utf8.DecodeRuneInString(lx.src[lx.i:])
		if r == '.' && !seenDot {
			seenDot = true
			lx.i += size
			continue
		}
		if !isDigit(r) {
			break
		}
		lx.i += size
	}
	return Token{Kind: TokenNumber, Lexeme: lx.src[start:lx.i], Pos: start}
}

func (lx *Lexer) lexString() Token {
	// opening "
	start := lx.i
	lx.i++ // consume "
	var b strings.Builder
	for lx.i < len(lx.src) {
		r, size := utf8.DecodeRuneInString(lx.src[lx.i:])
		if r == '"' {
			// escape "" -> "
			if strings.HasPrefix(lx.src[lx.i:], `""`) {
				b.WriteRune('"')
				lx.i += 2
				continue
			}
			lx.i += size
			return Token{Kind: TokenString, Lexeme: b.String(), Pos: start}
		}
		b.WriteRune(r)
		lx.i += size
	}
	return Token{Kind: TokenInvalid, Lexeme: lx.src[start:lx.i], Pos: start}
}

func (lx *Lexer) lexIdent() Token {
	start := lx.i
	for lx.i < len(lx.src) {
		r, size := utf8.DecodeRuneInString(lx.src[lx.i:])
		if !isIdentPart(r) {
			break
		}
		lx.i += size
	}
	lex := lx.src[start:lx.i]
	up := strings.ToUpper(lex)
	switch up {
	case "TRUE":
		return Token{Kind: TokenTrue, Lexeme: lex, Pos: start}
	case "FALSE":
		return Token{Kind: TokenFalse, Lexeme: lex, Pos: start}
	default:
		return Token{Kind: TokenIdent, Lexeme: lex, Pos: start}
	}
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
