package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Cards []Card `@@ (Endline @@)* Endline*`
}

type Card struct {
  Id int `Card Whitespace @Number Colon`
  WinningNumbers []int `Whitespace @Number (Whitespace @Number)* Whitespace Pipe`
  HaveNumbers []int `Whitespace @Number (Whitespace @Number)*`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Card", Pattern: "Card"},
    {Name: "Whitespace", Pattern: " +"},
    {Name: "Number", Pattern: `[0-9]+`},
    {Name: "Colon", Pattern: `:`},
    {Name: "Pipe", Pattern: `\|`},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)
)

func (card *Card) Score1() int {
  hits := 0
  for _, w := range card.WinningNumbers {
    for _, h := range card.HaveNumbers {
      if w == h {
        hits ++
        break
      }
    }
  }
  if hits > 0 {
    return 1 << (hits-1)
  }
  return 0
}

func (id *InputData) Score1() int {
  total := 0
  for _, c := range id.Cards {
    total += c.Score1()
  }
  return total
}

func Parse(fname string) InputData {
	dat, err := os.ReadFile(fname)
	if err != nil {
		panic(err)
	}
	ast, err := parser.ParseString(fname, string(dat))
	if err != nil {
		panic(err)
	}
  return *ast
}


func main() {
  ast := Parse("./input.txt")
  fmt.Println(ast.Score1())
}
