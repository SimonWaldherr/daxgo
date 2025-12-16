package dax

import "testing"

func TestLexerBasics(t *testing.T) {
    src := `123 45.6 "he""llo" TRUE FALSE foo && || <> <= >= + - * / & ! = < > ( ) , [ ]`
    lx := NewLexer(src)
    want := []TokenKind{
        TokenNumber, TokenNumber, TokenString, TokenTrue, TokenFalse, TokenIdent,
        TokenAndAnd, TokenOrOr, TokenNeq, TokenLTE, TokenGTE,
        TokenPlus, TokenMinus, TokenStar, TokenSlash, TokenAmp, TokenBang, TokenEq,
        TokenLT, TokenGT, TokenLParen, TokenRParen, TokenComma, TokenLBracket, TokenRBracket,
        TokenEOF,
    }
    for i, k := range want {
        tok := lx.Next()
        if tok.Kind != k {
            t.Fatalf("token %d: got %v (%q) want %v", i, tok.Kind, tok.Lexeme, k)
        }
    }
}
