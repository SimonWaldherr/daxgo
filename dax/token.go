package dax

// TokenKind is a lexical token category.
type TokenKind int

const (
	// Special
	TokenEOF TokenKind = iota
	TokenInvalid

	// Literals
	TokenNumber
	TokenString
	TokenIdent

	// Punctuation
	TokenLParen   // (
	TokenRParen   // )
	TokenComma    // ,
	TokenLBracket // [
	TokenRBracket // ]

	// Operators
	TokenPlus     // +
	TokenMinus    // -
	TokenStar     // *
	TokenSlash    // /
	TokenAmp      // & (string concat)
	TokenBang     // !
	TokenEq       // =
	TokenNeq      // <>
	TokenLT       // <
	TokenLTE      // <=
	TokenGT       // >
	TokenGTE      // >=
	TokenAndAnd   // &&
	TokenOrOr     // ||

	// Keywords (lexed as idents but upgraded)
	TokenTrue
	TokenFalse
)

// Token holds a single lexical token.
type Token struct {
	Kind   TokenKind
	Lexeme string
	Pos    int // byte offset in input
}
