package main

import (
	"fmt"
	"os"
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Patterns []Pattern `@@ (Endline @@)* Endline?`
}

type Pattern struct {
  Rows []string `(@Row Endline)+`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Row", Pattern: `[#\\.]+`},
    {Name: "Endline", Pattern: `[\n]`},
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

func (p Pattern)Transpose() Pattern {
  res := make([][]byte, len(p.Rows[0]))
  for x := range p.Rows[0] {
    res[x] = make([]byte, len(p.Rows))
  }
  for y := range p.Rows {
    for x := range p.Rows[y] {
      res[x][y] = p.Rows[y][x]
    }
  }
  res2 := make([]string, 0)
  for _, r := range res {
    res2 = append(res2, string(r))
  }
  return Pattern{res2}
}


func (p Pattern)HMirrorPos() int {
  isHMirror := func (i int) bool {
    for row := 0; row<i; row++ {
      reflect := i + i - row - 1
      if reflect >= len(p.Rows) {
        continue
      }
      if p.Rows[row] != p.Rows[reflect] {
        return false
      }
    }
    return true
  }

  for i := 1; i<len(p.Rows); i++ {
    if isHMirror(i) {
      return i
    }
  }
  return -1
}

func (p Pattern)MirrorValue() int {
  hmirror := p.HMirrorPos()
  if hmirror != -1 {
    return 100 * hmirror
  }
  vmirror := p.Transpose().HMirrorPos()
  if vmirror != -1 {
    return vmirror
  }
  panic("Invalid")
}

func (id InputData)Sol1() int {
  res := 0
  for _, m := range id.Patterns {
    res += m.MirrorValue()
  }
  return res
}

func (p Pattern)IsValid() bool {
  hmirror := p.HMirrorPos()
  vmirror := p.Transpose().HMirrorPos()
  if hmirror != -1 && vmirror == -1 {
    return true
  }
  if hmirror == -1 && vmirror != -1 {
    return true
  }
  return false
}

func (p *Pattern)Flip(x, y int) {
  row := p.Rows[y]
  cells := []byte(row)
  if cells[x] == '.' {
    cells[x] = '#'
  } else {
    cells[x] = '.'
  }
  p.Rows[y] = string(cells)
}

func (p Pattern)Smudge() int {
  mv := p.MirrorValue()
  for y := range p.Rows {
    for x := range p.Rows[y] {
      (&p).Flip(x, y)
      hmirror := p.HMirrorPos()
      vmirror := p.Transpose().HMirrorPos()
      fmt.Println(p)
      if p.IsValid() {
        v := p.MirrorValue()
        (&p).Flip(x, y)
        return v
      }
      (&p).Flip(x, y)
    }
  }
  panic("Invalid")
}

func main() {
  ast := Parse("./input.sample.txt")
  //fmt.Println(ast)
  fmt.Println(ast.Sol1())
  fmt.Println(ast.Patterns[0].MirrorValue())
  fmt.Println(ast.Patterns[0].Smudge())
}
