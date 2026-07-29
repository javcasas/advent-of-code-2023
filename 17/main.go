package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Map []string `@MapLine (Endline @MapLine)* Endline*`
}

type Map [][]byte;

func (id InputData)ToMap() Map {
  res := make(Map, 0)
  for _, row := range id.Map {
    nrow := []byte(row)
    for i := range nrow {
      nrow[i] = nrow[i] - '0'
    }
    res = append(res, nrow)
  }
  return res
}

func (m Map)Print() {
  for _, row := range m {
    for _, cell := range row {
      fmt.Print(string('0' + cell))
    }
    fmt.Println()
  }
}


var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "MapLine", Pattern: "[0-9]+"},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)
  DirUp string = "Up"
  DirDown string = "Down"
  DirLeft string = "Left"
  DirRight string = "Right"
)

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
  ast := Parse("./input.sample.txt")
  fmt.Println(ast)
  ast.ToMap().Print()
}
