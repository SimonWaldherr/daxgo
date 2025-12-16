package dax

// Expr is an AST expression node.
type Expr interface {
	exprNode()
}

type NumberLit struct{ V float64 }

func (*NumberLit) exprNode() {}

type StringLit struct{ V string }

func (*StringLit) exprNode() {}

type BoolLit struct{ V bool }

func (*BoolLit) exprNode() {}

type MeasureRef struct{ Name string }

func (*MeasureRef) exprNode() {}

type ColumnRef struct {
	Table  string
	Column string
}

func (*ColumnRef) exprNode() {}

type TableRef struct{ Name string }

func (*TableRef) exprNode() {}

type UnaryExpr struct {
	Op TokenKind
	X  Expr
}

func (*UnaryExpr) exprNode() {}

type BinaryExpr struct {
	Op TokenKind
	L  Expr
	R  Expr
}

func (*BinaryExpr) exprNode() {}

type CallExpr struct {
	Name string
	Args []Expr
}

func (*CallExpr) exprNode() {}
