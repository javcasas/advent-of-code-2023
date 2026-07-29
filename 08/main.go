package main

import (
	"fmt"
	"os"

	//  "sort"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Instructions string `@Instructions Endline*`
  Map []MapEntry `@@ (Endline @@)* Endline*`
}

type MapEntry struct {
  Destination string `@MapLocation Equals`
  LeftRoute string `OpenParens @MapLocation Comma`
  RightRoute string `@MapLocation CloseParens`
}


var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Instructions", Pattern: "[LR]{3}[LR]+"},
    {Name: "MapLocation", Pattern: "[A-Z]{3}"},
    {Name: "Endline", Pattern: `[\n]+`},
    {Name: "Equals", Pattern: " = "},
    {Name: "OpenParens", Pattern: "\\("},
    {Name: "CloseParens", Pattern: "\\)"},
    {Name: "Comma", Pattern: ", "},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)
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

func (id InputData) ToMaps() (map[string]string, map[string]string) {
  resultl := make(map[string]string)
  resultr := make(map[string]string)
  for _, m := range id.Map {
    resultl[m.Destination] = m.LeftRoute
    resultr[m.Destination] = m.RightRoute
  }
  return resultl, resultr
}

func (id InputData) Sol1() int {
  l, r := id.ToMaps()
  current := "AAA"
  steps := 0
  for {
    if current == "ZZZ" {
      break
    }
    for _, dir := range id.Instructions {
      if dir == 'L' {
        current = l[current]
        steps++
        continue
      }
      if dir == 'R' {
        current = r[current]
        steps++
        continue
      }
      panic(dir)
    }
    if steps > 100000 {
      panic("Too many")
    }
  }
  return steps
}

func (id InputData) Sol2Lane(lane string) int {
  l, r := id.ToMaps()
  current := lane

  steps := 0
  for {
    if current[2] == 'Z' {
      break
    }
    for _, dir := range id.Instructions {
      if dir == 'L' {
        current = l[current]
        steps++
        continue
      }
      if dir == 'R' {
        current = r[current]
        steps++
        continue
      }
      panic(dir)
    }
    if steps > 100000000 {
      panic("Too many")
    }
  }
  return steps
}

func (id InputData) Sol2() int {
  current := make([]string, 0)
  for _, v := range id.Map {
    if v.Destination[2] == 'A' {
      current = append(current, v.Destination)
    }
  }
  fmt.Println(current)

  for _, v := range current {
    fmt.Println(v, id.Sol2Lane(v))
  }
  // Use an online calculator to calculate Least Common Multiple
  return -1
}

func main() {
  ast := Parse("./input.txt")
  fmt.Println(ast.Sol1())
  fmt.Println(ast.Sol2())
}
