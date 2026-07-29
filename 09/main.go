package main

import (
	"fmt"
	"os"

	//  "sort"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Series []Serie `@@ (Endline @@)* Endline*`
}

type Serie struct {
  Values []int64 `@Number (Whitespace @Number)*`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Number", Pattern: "-?[0-9]+"},
    {Name: "Whitespace", Pattern: " "},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)
)

type ProcessedSerie struct {
  Values [][]int64
}

func DiffSerie (values []int64) []int64 {
  result := make([]int64, len(values) - 1)
  current := values[0]
  for i, v := range values[1:] {
    result[i] = v - current
    current = v
  }
  return result
}

func allZeros(values []int64) bool {
  for _, v := range values {
    if v != 0 {
      return false
    }
  }
  return true
}

func ProcessSerie (values []int64) [][]int64 {
  result := make([][]int64, 1)
  result[0] = values
  current := values
  for {
    if allZeros(current) {
      break
    }
    current = DiffSerie(current)
    result = append(result, current)
  }
  return result
}

func ExtendSerie (serie [][]int64) {
  serie[len(serie) - 1] = append(serie[len(serie) - 1], 0)
  for i := len(serie) - 2; i >= 0; i-- {
    serie[i] = append(serie[i], serie[i][len(serie[i]) - 1] + serie[i+1][len(serie[i+1]) - 1])
  }
}

func ExtendSerieBackwards (serie [][]int64) {
  serie[len(serie) - 1] = append([]int64{0}, serie[len(serie) - 1]...)
  for i := len(serie) - 2; i >= 0; i-- {
    serie[i] = append([]int64{serie[i][0] - serie[i+1][0]}, serie[i]...)
  }
}

func LastValue(serie [][]int64) int64 {
  return serie[0][len(serie[0]) - 1]
}

func FirstValue(serie [][]int64) int64 {
  return serie[0][0]
}

func (id InputData)Sol1() int64 {
  var result int64
  for _, s := range id.Series {
    serie := ProcessSerie(s.Values)
    ExtendSerie(serie)
    result += LastValue(serie)
  }
  return result
}

func (id InputData)Sol2() int64 {
  var result int64
  for _, s := range id.Series {
    serie := ProcessSerie(s.Values)
    ExtendSerieBackwards(serie)
    result += FirstValue(serie)
  }
  return result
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
  fmt.Println(ast.Sol1())
  fmt.Println(ast.Sol2())
}
