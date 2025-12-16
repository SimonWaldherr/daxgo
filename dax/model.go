package dax

import (
	"encoding/json"
	"fmt"
)

type Model struct {
	Tables   map[string]*Table
	Measures map[string]Expr
}

func NewModel() *Model {
	return &Model{
		Tables:   make(map[string]*Table),
		Measures: make(map[string]Expr),
	}
}

func (m *Model) AddTable(t *Table) {
	m.Tables[t.Name] = t
}

func (m *Model) RegisterMeasure(name, expr string) error {
	ast, err := Parse(expr)
	if err != nil {
		return err
	}
	m.Measures[name] = ast
	return nil
}

func (m *Model) Eval(expr string) (Value, error) {
	ast, err := Parse(expr)
	if err != nil {
		return Blank(), err
	}
	ctx := NewEvalCtx(m)
	return Eval(ast, ctx)
}

// JSON model format:
//
// {
//   "tables": {
//     "Sales": { "columns": { "Amount": [10,20], "Category": ["A","B"] } }
//   },
//   "measures": { "Umsatz": "SUM(Sales[Amount])" }
// }
func NewModelFromJSON(b []byte) (*Model, error) {
	var raw struct {
		Tables   map[string]struct {
			Columns map[string][]any `json:"columns"`
		} `json:"tables"`
		Measures map[string]string `json:"measures"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}

	m := NewModel()
	for tname, tdef := range raw.Tables {
		cols := make(map[string][]Value, len(tdef.Columns))
		for cname, arr := range tdef.Columns {
			col := make([]Value, len(arr))
			for i, x := range arr {
				switch v := x.(type) {
				case nil:
					col[i] = Blank()
				case bool:
					col[i] = Bool(v)
				case float64:
					col[i] = Num(v)
				case string:
					col[i] = Str(v)
				default:
					return nil, fmt.Errorf("table %s col %s: unsupported json value type %T", tname, cname, x)
				}
			}
			cols[cname] = col
		}
		t, err := NewTable(tname, cols)
		if err != nil {
			return nil, err
		}
		m.AddTable(t)
	}

	for name, expr := range raw.Measures {
		if err := m.RegisterMeasure(name, expr); err != nil {
			return nil, fmt.Errorf("measure %s: %w", name, err)
		}
	}

	return m, nil
}
