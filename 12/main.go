package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  GeyserLines []GeyserlineAst `@@ (Endline @@)* Endline*`
}

type GeyserlineAst struct {
  Row string `@GeyserRow Whitespace`
  Allocations []int `@Number (Comma @Number)*`
}

type Geyserline struct {
  Row []byte `@GeyserRow Whitespace`
  Allocations []int `@Number (Comma @Number)*`
}

func (g GeyserlineAst)ToGeyserline() Geyserline {
  return Geyserline{Row: []byte(g.Row), Allocations: g.Allocations}
}


func (g Geyserline)Clone() Geyserline {
  n := make([]byte, len(g.Row))
  copy(n, g.Row)
  a := make([]int, len(g.Allocations))
  copy(a, g.Allocations)
  return Geyserline{Row: n, Allocations: a}
}

type Allocation struct {
  Geyser int
  Space int
}

type AllocationLine []Allocation

func (a AllocationLine)String() string {
  res := make([]byte, 0)
  for _, ax := range a {
    if ax.Space > 0 {
      for i := 0; i < ax.Space; i++ {
        res = append(res, '.')
      }
    } else {
      for i := 0; i < ax.Geyser; i++ {
        res = append(res, '#')
      }
    }
  }
  return string(res)
}

func GenSpaces(size, spaces int) [][]int {
  if spaces == 0 {
    panic("Invalid gen allocations")
  }
  if spaces == 1 {
    return [][]int{{size}}
  }
  res := make([][]int, 0)
  for i:=0; i<=size; i++ {
    rest := GenSpaces(size - i, spaces-1)
    for _, v := range rest {
      res = append(res, append([]int{i}, v...))
    }
  }
  return res
}

func (g Geyserline)GenAllocations(size int) []AllocationLine {
  remainingSize := size
  for _, x := range g.Allocations {
    remainingSize -= x
  }

  spaces := GenSpaces(remainingSize, len(g.Allocations)+1)

  toAllocations := func (spaces []int) []Allocation {
    res := make([]Allocation, 0)
    for i:=0; i < len(spaces) + len(g.Allocations); i++ {
      index := i / 2
      if i % 2 == 0 {
        res = append(res, Allocation{Space: spaces[index], Geyser: -1})
      } else {
        res = append(res, Allocation{Geyser: g.Allocations[index], Space: -1})
      }
    }
    return res
  }

  res := make([]AllocationLine, 0)
  for _, s := range spaces {
    res = append(res, toAllocations(s))
  }
  return res
}

func ValidAllocation(allocation AllocationLine, pattern []byte) bool {
  for i, a := range allocation {
    if a.Space == 0 {
      if i > 0 && i < len(allocation) - 1 {
        return false
      }
      continue
    }
    if a.Space > 0 {
      for i:=0; i<a.Space; i++ {
        if pattern[0] != '.' && pattern[0] != '?' {
          return false
        }
        pattern = pattern[1:]
      }
    }
    if a.Geyser > 0 {
      for i:=0; i<a.Geyser; i++ {
        if pattern[0] != '#' && pattern[0] != '?' {
          return false
        }
        pattern = pattern[1:]
      }
    }
  }
  return true
}

func FilterValid(al []AllocationLine, pattern []byte) []AllocationLine {
  res := make([]AllocationLine, 0)
  for _, a := range al {
    if ValidAllocation(a, pattern) {
      res = append(res, a)
    }
  }
  return res
}

func (g Geyserline)Sol1() int {
  all := g.GenAllocations(len(g.Row))
  valid := FilterValid(all, g.Row)
  return len(valid)
}

func (id InputData)Sol1() int {
  res := 0
  for _, g := range id.GeyserLines {
    res += g.ToGeyserline().Sol1()
  }
  return res
}

func (id InputData)Sol2() int {
  res := 0
  for _, g := range id.GeyserLines {
    fmt.Println(g)
    s2 := g.ToGeyserline().ToSol2()
    fmt.Println(s2)
    res += s2.Sol1()
  }
  return res
}

func (g Geyserline)ToSol2() Geyserline {
  allocs := make([]int, 0)
  allocs = append(allocs, g.Allocations...)
  allocs = append(allocs, g.Allocations...)
  allocs = append(allocs, g.Allocations...)
  allocs = append(allocs, g.Allocations...)
  allocs = append(allocs, g.Allocations...)

  row := make([]byte, 0)
  row = append(row, g.Row...)
  row = append(row, '?')
  row = append(row, g.Row...)
  row = append(row, '?')
  row = append(row, g.Row...)
  row = append(row, '?')
  row = append(row, g.Row...)
  row = append(row, '?')
  row = append(row, g.Row...)

  return Geyserline{Allocations: allocs, Row: row}
}


var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Number", Pattern: "[0-9]+"},
    {Name: "Whitespace", Pattern: " "},
    {Name: "Comma", Pattern: ","},
    {Name: "GeyserRow", Pattern: "[\\?\\.\\#]+"},
    {Name: "StarMapLine", Pattern: "[\\.\\#]+"},
    {Name: "Endline", Pattern: `[\n]+`},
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

func main() {
  ast := Parse("./input.sample.txt")
  fmt.Println(ast)
  fmt.Println(ast.Sol1())
  fmt.Println(ast.Sol2())
}
