package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"daxgo/dax"
)

const sampleModelJSON = `{
  "tables": {
    "Sales": {
      "columns": {
        "Amount":   [100, 200, 50, 75, 300],
        "Category": ["A", "B", "A", "B", "B"],
        "Qty":      [1, 2, 1, 3, 4]
      }
    }
  },
  "measures": {
    "Umsatz": "SUM(Sales[Amount])",
    "UmsatzB": "CALCULATE([Umsatz], Sales[Category] = \"B\")"
  }
}`

func main() {
	fmt.Println("daxrepl - small DAX subset interpreter (daxgo)")
	fmt.Println("Commands:")
	fmt.Println("  MODEL sample")
	fmt.Println("  EVAL <expr>")
	fmt.Println("  MEASURE <Name> = <expr>")
	fmt.Println("  EXIT")
	fmt.Println()

	model := dax.NewModel()
	loadSample := func() {
		m, err := dax.NewModelFromJSON([]byte(sampleModelJSON))
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		model = m
		fmt.Println("Loaded sample model with table Sales and measures [Umsatz], [UmsatzB].")
	}

	in := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			fmt.Print("> ")
			continue
		}
		up := strings.ToUpper(line)
		switch {
		case up == "EXIT" || up == "QUIT":
			return
		case up == "MODEL SAMPLE":
			loadSample()
		case strings.HasPrefix(up, "MEASURE "):
			// MEASURE Name = expr
			rest := strings.TrimSpace(line[len("MEASURE "):])
			eq := strings.Index(rest, "=")
			if eq < 0 {
				fmt.Println("syntax: MEASURE Name = <expr>")
				fmt.Print("> ")
				continue
			}
			name := strings.TrimSpace(rest[:eq])
			expr := strings.TrimSpace(rest[eq+1:])
			if name == "" || expr == "" {
				fmt.Println("syntax: MEASURE Name = <expr>")
				fmt.Print("> ")
				continue
			}
			if err := model.RegisterMeasure(name, expr); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println("ok")
			}
		case strings.HasPrefix(up, "EVAL "):
			expr := strings.TrimSpace(line[len("EVAL "):])
			v, err := func() (dax.Value, error) {
				ast, err := dax.Parse(expr)
				if err != nil {
					return dax.Blank(), err
				}
				return dax.Eval(ast, dax.NewEvalCtx(model))
			}()
			if err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println(v.String())
			}
		default:
			fmt.Println("unknown command")
		}
		fmt.Print("> ")
	}
	if err := in.Err(); err != nil {
		fmt.Println("error:", err)
	}
}
