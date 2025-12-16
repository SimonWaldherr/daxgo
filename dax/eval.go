package dax

import (
	"fmt"
	"math"
	"strings"
)

type EvalCtx struct {
	Model   *Model
	Filters map[string]Bitset // table -> allowed rows
	Row     map[string]int    // table -> current row index (row context)
}

func NewEvalCtx(m *Model) *EvalCtx {
	return &EvalCtx{
		Model:   m,
		Filters: make(map[string]Bitset),
		Row:     make(map[string]int),
	}
}

func (c *EvalCtx) table(name string) (*Table, error) {
	t, ok := c.Model.Tables[name]
	if !ok {
		return nil, &EvalError{Msg: "unknown table: " + name}
	}
	return t, nil
}

func (c *EvalCtx) visibleRows(name string) (Bitset, error) {
	t, err := c.table(name)
	if err != nil {
		return Bitset{}, err
	}
	if f, ok := c.Filters[name]; ok {
		return f, nil
	}
	return t.AllRows(), nil
}

func (c *EvalCtx) withRow(table string, row int, fn func() (Value, error)) (Value, error) {
	prev, had := c.Row[table]
	c.Row[table] = row
	v, err := fn()
	if had {
		c.Row[table] = prev
	} else {
		delete(c.Row, table)
	}
	return v, err
}

func (c *EvalCtx) cloneWithSameModel() *EvalCtx {
	nc := &EvalCtx{
		Model:   c.Model,
		Filters: make(map[string]Bitset, len(c.Filters)),
		Row:     make(map[string]int, len(c.Row)),
	}
	for k, v := range c.Filters {
		nc.Filters[k] = v.Clone()
	}
	for k, v := range c.Row {
		nc.Row[k] = v
	}
	return nc
}

func Eval(e Expr, ctx *EvalCtx) (Value, error) {
	switch n := e.(type) {
	case *NumberLit:
		return Num(n.V), nil
	case *StringLit:
		return Str(n.V), nil
	case *BoolLit:
		return Bool(n.V), nil
	case *MeasureRef:
		ast, ok := ctx.Model.Measures[n.Name]
		if !ok {
			return Blank(), &EvalError{Msg: "unknown measure: " + n.Name}
		}
		// Measures should not see row context (approximation of DAX behavior).
		savedRow := ctx.Row
		ctx.Row = make(map[string]int)
		v, err := Eval(ast, ctx)
		ctx.Row = savedRow
		return v, err
	case *ColumnRef:
		// If row context exists for that table, return the scalar cell value.
		if row, ok := ctx.Row[n.Table]; ok {
			t, err := ctx.table(n.Table)
			if err != nil {
				return Blank(), err
			}
			cell, ok := t.Cell(n.Column, row)
			if !ok {
				return Blank(), &EvalError{Msg: "unknown column: " + n.Table + "[" + n.Column + "]"}
			}
			return cell, nil
		}
		// Otherwise it's a column value for aggregators.
		return Column(n.Table, n.Column), nil
	case *TableRef:
		rows, err := ctx.visibleRows(n.Name)
		if err != nil {
			return Blank(), err
		}
		return TableVal(TableView{Table: n.Name, Rows: rows}), nil
	case *UnaryExpr:
		x, err := Eval(n.X, ctx)
		if err != nil {
			return Blank(), err
		}
		switch n.Op {
		case TokenMinus:
			return Num(-toNumber(x)), nil
		case TokenBang:
			return Bool(!toBool(x)), nil
		default:
			return Blank(), &EvalError{Msg: "unsupported unary operator"}
		}
	case *BinaryExpr:
		return evalBinary(n, ctx)
	case *CallExpr:
		return evalCall(n, ctx)
	default:
		return Blank(), &EvalError{Msg: "unknown AST node"}
	}
}

func evalBinary(b *BinaryExpr, ctx *EvalCtx) (Value, error) {
	lv, err := Eval(b.L, ctx)
	if err != nil {
		return Blank(), err
	}
	rv, err := Eval(b.R, ctx)
	if err != nil {
		return Blank(), err
	}

	switch b.Op {
	case TokenPlus:
		return Num(toNumber(lv) + toNumber(rv)), nil
	case TokenMinus:
		return Num(toNumber(lv) - toNumber(rv)), nil
	case TokenStar:
		return Num(toNumber(lv) * toNumber(rv)), nil
	case TokenSlash:
		d := toNumber(rv)
		if d == 0 {
			return Blank(), nil
		}
		return Num(toNumber(lv) / d), nil
	case TokenAmp:
		return Str(lv.String() + rv.String()), nil
	case TokenAndAnd:
		return Bool(toBool(lv) && toBool(rv)), nil
	case TokenOrOr:
		return Bool(toBool(lv) || toBool(rv)), nil
	case TokenEq, TokenNeq, TokenLT, TokenLTE, TokenGT, TokenGTE:
		ok, err := compare(b.Op, lv, rv)
		if err != nil {
			return Blank(), err
		}
		return Bool(ok), nil
	default:
		return Blank(), &EvalError{Msg: "unsupported operator"}
	}
}

func compare(op TokenKind, a, b Value) (bool, error) {
	// normalize blanks
	if a.Kind == KindBlank && b.Kind == KindBlank {
		switch op {
		case TokenEq, TokenLTE, TokenGTE:
			return true, nil
		case TokenNeq, TokenLT, TokenGT:
			return false, nil
		}
	}
	// If one side is blank, treat as 0 or "" for simple usability.
	if a.Kind == KindBlank {
		a = coerceLikeBlank(b)
	}
	if b.Kind == KindBlank {
		b = coerceLikeBlank(a)
	}

	switch {
	case a.Kind == KindNumber || b.Kind == KindNumber:
		x := toNumber(a)
		y := toNumber(b)
		switch op {
		case TokenEq:
			return x == y, nil
		case TokenNeq:
			return x != y, nil
		case TokenLT:
			return x < y, nil
		case TokenLTE:
			return x <= y, nil
		case TokenGT:
			return x > y, nil
		case TokenGTE:
			return x >= y, nil
		}
	case a.Kind == KindString || b.Kind == KindString:
		x := a.String()
		y := b.String()
		switch op {
		case TokenEq:
			return x == y, nil
		case TokenNeq:
			return x != y, nil
		case TokenLT:
			return x < y, nil
		case TokenLTE:
			return x <= y, nil
		case TokenGT:
			return x > y, nil
		case TokenGTE:
			return x >= y, nil
		}
	case a.Kind == KindBool || b.Kind == KindBool:
		x := toBool(a)
		y := toBool(b)
		switch op {
		case TokenEq:
			return x == y, nil
		case TokenNeq:
			return x != y, nil
		default:
			return false, &EvalError{Msg: "unsupported boolean comparison"}
		}
	}
	return false, &EvalError{Msg: "unsupported comparison"}
}

func coerceLikeBlank(other Value) Value {
	switch other.Kind {
	case KindNumber:
		return Num(0)
	case KindString:
		return Str("")
	case KindBool:
		return Bool(false)
	default:
		return Blank()
	}
}

func toNumber(v Value) float64 {
	switch v.Kind {
	case KindNumber:
		return v.Num
	case KindBool:
		if v.Bool {
			return 1
		}
		return 0
	case KindString:
		// best-effort
		// (avoid strconv for speed; minimal support)
		// if not numeric -> 0
		var sign float64 = 1
		s := strings.TrimSpace(v.Str)
		if s == "" {
			return 0
		}
		if s[0] == '-' {
			sign = -1
			s = s[1:]
		}
		var n float64
		var frac float64
		var fracDiv float64 = 1
		seenDot := false
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c == '.' && !seenDot {
				seenDot = true
				continue
			}
			if c < '0' || c > '9' {
				return 0
			}
			d := float64(c - '0')
			if !seenDot {
				n = n*10 + d
			} else {
				fracDiv *= 10
				frac += d / fracDiv
			}
		}
		return sign * (n + frac)
	case KindBlank:
		return 0
	default:
		return math.NaN()
	}
}

func toBool(v Value) bool {
	switch v.Kind {
	case KindBool:
		return v.Bool
	case KindNumber:
		return v.Num != 0
	case KindString:
		s := strings.TrimSpace(strings.ToUpper(v.Str))
		if s == "TRUE" {
			return true
		}
		if s == "FALSE" || s == "" {
			return false
		}
		return true
	case KindBlank:
		return false
	default:
		return false
	}
}

func expectArgs(name string, got, min, max int) error {
	if got < min {
		return &EvalError{Msg: fmt.Sprintf("%s expects at least %d args", name, min)}
	}
	if max >= 0 && got > max {
		return &EvalError{Msg: fmt.Sprintf("%s expects at most %d args", name, max)}
	}
	return nil
}

func evalCall(c *CallExpr, ctx *EvalCtx) (Value, error) {
	name := strings.ToUpper(c.Name)

	switch name {
	case "BLANK":
		if err := expectArgs("BLANK", len(c.Args), 0, 0); err != nil {
			return Blank(), err
		}
		return Blank(), nil
	case "NOT":
		if err := expectArgs("NOT", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		v, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		return Bool(!toBool(v)), nil
	case "IF":
		if err := expectArgs("IF", len(c.Args), 2, 3); err != nil {
			return Blank(), err
		}
		cond, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if toBool(cond) {
			return Eval(c.Args[1], ctx)
		}
		if len(c.Args) == 3 {
			return Eval(c.Args[2], ctx)
		}
		return Blank(), nil
	case "DIVIDE":
		if err := expectArgs("DIVIDE", len(c.Args), 2, 3); err != nil {
			return Blank(), err
		}
		n, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		d, err := Eval(c.Args[1], ctx)
		if err != nil {
			return Blank(), err
		}
		den := toNumber(d)
		if den == 0 || math.IsNaN(den) {
			if len(c.Args) == 3 {
				return Eval(c.Args[2], ctx)
			}
			return Blank(), nil
		}
		return Num(toNumber(n) / den), nil
	case "SUM":
		if err := expectArgs("SUM", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		col, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if col.Kind != KindColumn {
			return Blank(), &EvalError{Msg: "SUM expects a column reference like Sales[Amount]"}
		}
		return aggSum(col.Col, ctx)
	case "AVERAGE":
		if err := expectArgs("AVERAGE", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		col, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if col.Kind != KindColumn {
			return Blank(), &EvalError{Msg: "AVERAGE expects a column reference"}
		}
		return aggAverage(col.Col, ctx)
	case "MIN":
		if err := expectArgs("MIN", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		col, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if col.Kind != KindColumn {
			return Blank(), &EvalError{Msg: "MIN expects a column reference"}
		}
		return aggMin(col.Col, ctx)
	case "MAX":
		if err := expectArgs("MAX", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		col, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if col.Kind != KindColumn {
			return Blank(), &EvalError{Msg: "MAX expects a column reference"}
		}
		return aggMax(col.Col, ctx)
	case "COUNTROWS":
		if err := expectArgs("COUNTROWS", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		tv, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if tv.Kind != KindTable {
			return Blank(), &EvalError{Msg: "COUNTROWS expects a table expression"}
		}
		return Num(float64(tv.Table.Count())), nil
	case "DISTINCTCOUNT":
		if err := expectArgs("DISTINCTCOUNT", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		col, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if col.Kind != KindColumn {
			return Blank(), &EvalError{Msg: "DISTINCTCOUNT expects a column reference"}
		}
		return aggDistinctCount(col.Col, ctx)
	case "FILTER":
		if err := expectArgs("FILTER", len(c.Args), 2, 2); err != nil {
			return Blank(), err
		}
		tv, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if tv.Kind != KindTable {
			return Blank(), &EvalError{Msg: "FILTER expects a table as first argument"}
		}
		table := tv.Table.Table
		out := NewBitset(tv.Table.Rows.Len())
		tv.Table.Rows.ForEachSet(func(i int) bool {
			okv, err2 := ctx.withRow(table, i, func() (Value, error) {
				return Eval(c.Args[1], ctx)
			})
			if err2 != nil {
				// surface error via panic-like capture
				err = err2
				return false
			}
			if toBool(okv) {
				out.Set(i)
			}
			return true
		})
		if err != nil {
			return Blank(), err
		}
		return TableVal(TableView{Table: table, Rows: out}), nil
	case "ALL":
		if err := expectArgs("ALL", len(c.Args), 1, 1); err != nil {
			return Blank(), err
		}
		tv, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if tv.Kind != KindTable {
			return Blank(), &EvalError{Msg: "ALL expects a table reference"}
		}
		t, err := ctx.table(tv.Table.Table)
		if err != nil {
			return Blank(), err
		}
		return TableVal(TableView{Table: t.Name, Rows: t.AllRows()}), nil
	case "SUMX":
		if err := expectArgs("SUMX", len(c.Args), 2, 2); err != nil {
			return Blank(), err
		}
		tv, err := Eval(c.Args[0], ctx)
		if err != nil {
			return Blank(), err
		}
		if tv.Kind != KindTable {
			return Blank(), &EvalError{Msg: "SUMX expects a table as first argument"}
		}
		table := tv.Table.Table
		var sum float64
		tv.Table.Rows.ForEachSet(func(i int) bool {
			v, err2 := ctx.withRow(table, i, func() (Value, error) {
				return Eval(c.Args[1], ctx)
			})
			if err2 != nil {
				err = err2
				return false
			}
			if v.Kind != KindBlank {
				sum += toNumber(v)
			}
			return true
		})
		if err != nil {
			return Blank(), err
		}
		return Num(sum), nil
	case "CALCULATE":
		if err := expectArgs("CALCULATE", len(c.Args), 1, -1); err != nil {
			return Blank(), err
		}
		// new context: copy filters, but do not copy row context (DAX calculate is filter-context-centric)
		nc := &EvalCtx{
			Model:   ctx.Model,
			Filters: make(map[string]Bitset, len(ctx.Filters)),
			Row:     make(map[string]int),
		}
		for k, v := range ctx.Filters {
			nc.Filters[k] = v.Clone()
		}

		for i := 1; i < len(c.Args); i++ {
			if err := applyCalculateFilter(nc, c.Args[i]); err != nil {
				return Blank(), err
			}
		}
		return Eval(c.Args[0], nc)
	default:
		return Blank(), &EvalError{Msg: "unsupported function: " + name}
	}
}

func applyCalculateFilter(ctx *EvalCtx, e Expr) error {
	// Handle ALL(...) and FILTER(...)
	if call, ok := e.(*CallExpr); ok {
		switch strings.ToUpper(call.Name) {
		case "ALL":
			v, err := evalCall(call, ctx) // returns table view all rows
			if err != nil {
				return err
			}
			if v.Kind != KindTable {
				return &EvalError{Msg: "ALL(...) did not return a table"}
			}
			t, err := ctx.table(v.Table.Table)
			if err != nil {
				return err
			}
			ctx.Filters[t.Name] = t.AllRows().Clone()
			return nil
		case "FILTER":
			v, err := evalCall(call, ctx)
			if err != nil {
				return err
			}
			if v.Kind != KindTable {
				return &EvalError{Msg: "FILTER(...) did not return a table"}
			}
			// Replace / intersect table filter
			if existing, ok := ctx.Filters[v.Table.Table]; ok {
				ex := existing.Clone()
				ex.AndWith(v.Table.Rows)
				ctx.Filters[v.Table.Table] = ex
			} else {
				ctx.Filters[v.Table.Table] = v.Table.Rows.Clone()
			}
			return nil
		}
	}

	// Handle binary comparisons like Table[Col] = "X"
	if be, ok := e.(*BinaryExpr); ok {
		// If either side is a column ref, interpret as a filter.
		var col *ColumnRef
		var scalar Expr
		var colOnLeft bool
		switch l := be.L.(type) {
		case *ColumnRef:
			col = l
			scalar = be.R
			colOnLeft = true
		}
		switch r := be.R.(type) {
		case *ColumnRef:
			if col != nil {
				return &EvalError{Msg: "filter comparisons must have exactly one column reference"}
			}
			col = r
			scalar = be.L
			colOnLeft = false
		}
		if col == nil {
			// Fallback: evaluate bool and ignore (not supported)
			v, err := Eval(e, ctx)
			if err != nil {
				return err
			}
			if v.Kind != KindBool {
				return &EvalError{Msg: "unsupported CALCULATE filter expression"}
			}
			// If it's TRUE, do nothing; if FALSE, filter everything out? We'll filter everything out conservatively.
			if !v.Bool {
				t, err := ctx.tableGuessFromExpr(e)
				if err == nil && t != nil {
					ctx.Filters[t.Name] = NewBitset(t.Len) // empty
				}
			}
			return nil
		}

		sv, err := Eval(scalar, ctx)
		if err != nil {
			return err
		}
		// if scalar was on left and column on right, reverse comparison
		op := be.Op
		if !colOnLeft {
			op = flipComparison(op)
		}

		bs, err := buildColumnComparisonFilter(ctx, col.Table, col.Column, op, sv)
		if err != nil {
			return err
		}
		if existing, ok := ctx.Filters[col.Table]; ok {
			ex := existing.Clone()
			ex.AndWith(bs)
			ctx.Filters[col.Table] = ex
		} else {
			ctx.Filters[col.Table] = bs
		}
		return nil
	}

	return &EvalError{Msg: "unsupported CALCULATE filter argument (supported: ALL, FILTER, Column = scalar)"}
}

func flipComparison(op TokenKind) TokenKind {
	switch op {
	case TokenLT:
		return TokenGT
	case TokenLTE:
		return TokenGTE
	case TokenGT:
		return TokenLT
	case TokenGTE:
		return TokenLTE
	default:
		return op
	}
}

func buildColumnComparisonFilter(ctx *EvalCtx, table, column string, op TokenKind, scalar Value) (Bitset, error) {
	t, err := ctx.table(table)
	if err != nil {
		return Bitset{}, err
	}
	rows, err := ctx.visibleRows(table)
	if err != nil {
		return Bitset{}, err
	}
	out := NewBitset(t.Len)
	rows.ForEachSet(func(i int) bool {
		cell, ok := t.Cell(column, i)
		if !ok {
			err = &EvalError{Msg: "unknown column: " + table + "[" + column + "]"}
			return false
		}
		okCmp, err2 := compare(op, cell, scalar)
		if err2 != nil {
			err = err2
			return false
		}
		if okCmp {
			out.Set(i)
		}
		return true
	})
	if err != nil {
		return Bitset{}, err
	}
	return out, nil
}

func (c *EvalCtx) tableGuessFromExpr(_ Expr) (*Table, error) {
	// Placeholder for future enhancements (relationship inference etc.)
	return nil, nil
}

// Aggregations

func aggSum(col ColumnValue, ctx *EvalCtx) (Value, error) {
	t, err := ctx.table(col.Table)
	if err != nil {
		return Blank(), err
	}
	rows, err := ctx.visibleRows(col.Table)
	if err != nil {
		return Blank(), err
	}
	var s float64
	rows.ForEachSet(func(i int) bool {
		v, ok := t.Cell(col.Column, i)
		if !ok {
			err = &EvalError{Msg: "unknown column: " + col.Table + "[" + col.Column + "]"}
			return false
		}
		if v.Kind != KindBlank {
			s += toNumber(v)
		}
		return true
	})
	if err != nil {
		return Blank(), err
	}
	return Num(s), nil
}

func aggAverage(col ColumnValue, ctx *EvalCtx) (Value, error) {
	t, err := ctx.table(col.Table)
	if err != nil {
		return Blank(), err
	}
	rows, err := ctx.visibleRows(col.Table)
	if err != nil {
		return Blank(), err
	}
	var s float64
	var n int
	rows.ForEachSet(func(i int) bool {
		v, ok := t.Cell(col.Column, i)
		if !ok {
			err = &EvalError{Msg: "unknown column: " + col.Table + "[" + col.Column + "]"}
			return false
		}
		if v.Kind != KindBlank {
			s += toNumber(v)
			n++
		}
		return true
	})
	if err != nil {
		return Blank(), err
	}
	if n == 0 {
		return Blank(), nil
	}
	return Num(s / float64(n)), nil
}

func aggMin(col ColumnValue, ctx *EvalCtx) (Value, error) {
	t, err := ctx.table(col.Table)
	if err != nil {
		return Blank(), err
	}
	rows, err := ctx.visibleRows(col.Table)
	if err != nil {
		return Blank(), err
	}
	found := false
	var minV float64
	rows.ForEachSet(func(i int) bool {
		v, ok := t.Cell(col.Column, i)
		if !ok {
			err = &EvalError{Msg: "unknown column: " + col.Table + "[" + col.Column + "]"}
			return false
		}
		if v.Kind == KindBlank {
			return true
		}
		x := toNumber(v)
		if !found || x < minV {
			minV = x
			found = true
		}
		return true
	})
	if err != nil {
		return Blank(), err
	}
	if !found {
		return Blank(), nil
	}
	return Num(minV), nil
}

func aggMax(col ColumnValue, ctx *EvalCtx) (Value, error) {
	t, err := ctx.table(col.Table)
	if err != nil {
		return Blank(), err
	}
	rows, err := ctx.visibleRows(col.Table)
	if err != nil {
		return Blank(), err
	}
	found := false
	var maxV float64
	rows.ForEachSet(func(i int) bool {
		v, ok := t.Cell(col.Column, i)
		if !ok {
			err = &EvalError{Msg: "unknown column: " + col.Table + "[" + col.Column + "]"}
			return false
		}
		if v.Kind == KindBlank {
			return true
		}
		x := toNumber(v)
		if !found || x > maxV {
			maxV = x
			found = true
		}
		return true
	})
	if err != nil {
		return Blank(), err
	}
	if !found {
		return Blank(), nil
	}
	return Num(maxV), nil
}

func aggDistinctCount(col ColumnValue, ctx *EvalCtx) (Value, error) {
	t, err := ctx.table(col.Table)
	if err != nil {
		return Blank(), err
	}
	rows, err := ctx.visibleRows(col.Table)
	if err != nil {
		return Blank(), err
	}
	// Two small maps instead of one any->struct{} to avoid allocations for common cases.
	nums := make(map[float64]struct{})
	strs := make(map[string]struct{})
	bools := make(map[bool]struct{})
	rows.ForEachSet(func(i int) bool {
		v, ok := t.Cell(col.Column, i)
		if !ok {
			err = &EvalError{Msg: "unknown column: " + col.Table + "[" + col.Column + "]"}
			return false
		}
		switch v.Kind {
		case KindNumber:
			nums[v.Num] = struct{}{}
		case KindString:
			strs[v.Str] = struct{}{}
		case KindBool:
			bools[v.Bool] = struct{}{}
		case KindBlank:
			// ignore BLANK in distinctcount? DAX counts BLANK as a distinct value for DISTINCTCOUNT? Actually it counts BLANK.
			// We'll count BLANK as one distinct value to be closer.
			strs[""] = struct{}{}
		}
		return true
	})
	if err != nil {
		return Blank(), err
	}
	return Num(float64(len(nums) + len(strs) + len(bools))), nil
}
