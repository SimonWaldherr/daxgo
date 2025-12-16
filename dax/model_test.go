package dax

import "testing"

var sampleModelJSON = `{"tables":{"Sales":{"columns":{"Amount":[100,200,50,75,300],"Category":["A","B","A","B","B"],"Qty":[1,2,1,3,4]}}},"measures":{"Umsatz":"SUM(Sales[Amount])","UmsatzB":"CALCULATE([Umsatz], Sales[Category] = \"B\")"}}`

func TestModelEvalBasicAggregations(t *testing.T) {
    m, err := NewModelFromJSON([]byte(sampleModelJSON))
    if err != nil {
        t.Fatalf("model json: %v", err)
    }

    v, err := m.Eval("SUM(Sales[Amount])")
    if err != nil {
        t.Fatalf("eval sum: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 725 {
        t.Fatalf("SUM got %v", v)
    }

    v, err = m.Eval("AVERAGE(Sales[Qty])")
    if err != nil {
        t.Fatalf("avg err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 11.0/5.0 {
        t.Fatalf("AVERAGE got %v", v)
    }

    v, err = m.Eval("COUNTROWS(Sales)")
    if err != nil {
        t.Fatalf("countrows err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 5 {
        t.Fatalf("COUNTROWS got %v", v)
    }

    v, err = m.Eval("DISTINCTCOUNT(Sales[Category])")
    if err != nil {
        t.Fatalf("distinctcount err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 2 {
        t.Fatalf("DISTINCTCOUNT got %v", v)
    }

    // Measure reference
    v, err = m.Eval("[Umsatz]")
    if err != nil {
        t.Fatalf("measure eval err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 725 {
        t.Fatalf("measure got %v", v)
    }

    // DIVIDE by zero -> BLANK
    v, err = m.Eval("DIVIDE(1,0)")
    if err != nil {
        t.Fatalf("divide err: %v", err)
    }
    if v.Kind != KindBlank {
        t.Fatalf("DIVIDE by zero expected BLANK got %v", v)
    }

    // string concat
    v, err = m.Eval("\"a\" & \"b\"")
    if err != nil {
        t.Fatalf("concat err: %v", err)
    }
    if v.Kind != KindString || v.Str != "ab" {
        t.Fatalf("concat got %v", v)
    }

    // IF expression
    v, err = m.Eval("IF(1=1, \"yes\", \"no\")")
    if err != nil {
        t.Fatalf("if err: %v", err)
    }
    if v.Kind != KindString || v.Str != "yes" {
        t.Fatalf("IF got %v", v)
    }
}
