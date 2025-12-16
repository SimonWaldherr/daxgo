package dax

import (
	"fmt"
)

type Kind uint8

const (
	KindBlank Kind = iota
	KindNumber
	KindString
	KindBool
	KindColumn
	KindTable
)

type Value struct {
	Kind  Kind
	Num   float64
	Str   string
	Bool  bool
	Col   ColumnValue
	Table TableView
}

func Blank() Value                  { return Value{Kind: KindBlank} }
func Num(v float64) Value           { return Value{Kind: KindNumber, Num: v} }
func Str(v string) Value            { return Value{Kind: KindString, Str: v} }
func Bool(v bool) Value             { return Value{Kind: KindBool, Bool: v} }
func Column(table, col string) Value { return Value{Kind: KindColumn, Col: ColumnValue{Table: table, Column: col}} }
func TableVal(tv TableView) Value   { return Value{Kind: KindTable, Table: tv} }

func (v Value) String() string {
	switch v.Kind {
	case KindBlank:
		return "BLANK"
	case KindNumber:
		return fmt.Sprintf("%g", v.Num)
	case KindString:
		return v.Str
	case KindBool:
		if v.Bool {
			return "TRUE"
		}
		return "FALSE"
	case KindColumn:
		return v.Col.Table + "[" + v.Col.Column + "]"
	case KindTable:
		return "TABLE(" + v.Table.Table + ")"
	default:
		return "<?>"
	}
}

type ColumnValue struct {
	Table  string
	Column string
}

type Table struct {
	Name    string
	Columns map[string][]Value
	Len     int
	allRows Bitset
}

func NewTable(name string, cols map[string][]Value) (*Table, error) {
	t := &Table{Name: name, Columns: cols}
	n := -1
	for _, col := range cols {
		if n == -1 {
			n = len(col)
		} else if len(col) != n {
			return nil, fmt.Errorf("table %s: column length mismatch", name)
		}
	}
	if n < 0 {
		n = 0
	}
	t.Len = n
	t.allRows = NewBitsetAll(n)
	return t, nil
}

func (t *Table) AllRows() Bitset { return t.allRows }

func (t *Table) Cell(col string, row int) (Value, bool) {
	c, ok := t.Columns[col]
	if !ok {
		return Blank(), false
	}
	if row < 0 || row >= len(c) {
		return Blank(), false
	}
	return c[row], true
}

type TableView struct {
	Table string
	Rows  Bitset
}

func (tv TableView) Count() int { return tv.Rows.Count() }
