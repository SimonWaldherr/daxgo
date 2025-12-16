package dax

import "testing"

func TestCalculateAndFilters(t *testing.T) {
    m, err := NewModelFromJSON([]byte(sampleModelJSON))
    if err != nil {
        t.Fatalf("model json: %v", err)
    }

    // CALCULATE with column filter on right
    v, err := m.Eval(`CALCULATE(SUM(Sales[Amount]), Sales[Category] = "B")`)
    if err != nil {
        t.Fatalf("calculate err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 575 {
        t.Fatalf("CALCULATE filtered sum got %v", v)
    }

    // CALCULATE with scalar on left (flipComparison)
    v, err = m.Eval(`CALCULATE(SUM(Sales[Qty]), 1 = Sales[Qty])`)
    if err != nil {
        t.Fatalf("calculate flip err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 2 {
        t.Fatalf("CALCULATE flipped got %v", v)
    }

    // SUMX over FILTER
    v, err = m.Eval(`SUMX(FILTER(Sales, Sales[Category] = "A"), Sales[Qty])`)
    if err != nil {
        t.Fatalf("sumx err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 2 {
        t.Fatalf("SUMX got %v", v)
    }

    // ALL inside CALCULATE should return full table
    v, err = m.Eval(`CALCULATE(SUM(Sales[Amount]), ALL(Sales))`)
    if err != nil {
        t.Fatalf("calculate all err: %v", err)
    }
    if v.Kind != KindNumber || v.Num != 725 {
        t.Fatalf("CALCULATE ALL got %v", v)
    }

    // unknown column -> error
    _, err = m.Eval(`SUM(Sales[Unknown])`)
    if err == nil {
        t.Fatalf("expected error for unknown column")
    }
}
