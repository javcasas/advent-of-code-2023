package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Lines []LineAst `@@ (Endline @@)* Endline*`
}

type LineAst struct {
  Row string `@Row`
}

type DishMap [][]byte;

func (id InputData)ToDishMap() DishMap {
  res := make(DishMap, 0)
  for _, row := range id.Lines {
    res = append(res, []byte(row.Row))
  }
  return res
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Row", Pattern: "[O\\.\\#]+"},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)

  Empty byte = '.'
  Boulder byte = 'O'
  Cube byte = '#'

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

func (dm DishMap)Clone() DishMap {
  res := make(DishMap, 0)
  for _, row := range dm {
    res = append(res, []byte(row))
  }
  return res
}

func (dm DishMap)RollNorth() DishMap {
  pending := true
  moved1 := dm.Clone()
  for pending {
    pending = false
    for y := len(moved1)-1; y > 0; y-- {
      row := moved1[y]
      for x := 0; x<len(row); x++ {
        if moved1[y][x] == Boulder && moved1[y - 1][x] == Empty {
          pending = true
          moved1[y][x] = Empty
          moved1[y-1][x] = Boulder
        }
      }
    }
  }
  return moved1
}

func (dm DishMap)RollWest() DishMap {
  pending := true
  moved1 := dm.Clone()
  for pending {
    pending = false
    for y, row := range moved1 {
      for x := len(row) - 1; x>0; x-- {
        if moved1[y][x] == Boulder && moved1[y][x - 1] == Empty {
          pending = true
          moved1[y][x - 1] = Boulder
          moved1[y][x] = Empty
        }
      }
    }
  }
  return moved1
}

func (dm DishMap)RollSouth() DishMap {
  pending := true
  moved1 := dm.Clone()
  for pending {
    pending = false
    for y := 0; y < len(moved1) - 1; y++ {
      row := moved1[y]
      for x := range row {
        if moved1[y][x] == Boulder && moved1[y + 1][x] == Empty {
          pending = true
          moved1[y + 1][x] = Boulder
          moved1[y][x] = Empty
        }
      }
    }
  }
  return moved1
}

func (dm DishMap)RollEast() DishMap {
  pending := true
  moved1 := dm.Clone()
  for pending {
    pending = false
    for y, row := range moved1 {
      for x := 0; x < len(row) - 1; x++ {
        if moved1[y][x] == Boulder && moved1[y][x + 1] == Empty {
          pending = true
          moved1[y][x + 1] = Boulder
          moved1[y][x] = Empty
        }
      }
    }
  }
  return moved1
}

func Load(row []byte) int {
  res := 0
  for _, c := range row {
    if c == Boulder {
      res ++
    }
  }
  return res
}

func (dm DishMap)Load() int {
  res := 0
  for i, row := range dm {
    rowLoad := Load(row)
    multiplier := len(dm) - i
    res += rowLoad * multiplier

  }
  return res
}

func (dm DishMap)Print() {
  for _, r := range dm {
    fmt.Println(string(r))
  }
}

func (dm DishMap)Cycle() DishMap {
  return dm.RollNorth().RollWest().RollSouth().RollEast()
}

func (dm DishMap)Fixpoint() DishMap {
  c := dm
  for i := 0; i < 100; i++ {
    c = c.Cycle()
    load := c.Load()
    if load == 101293 {
      fmt.Println(i, load)
      //99 101293
      // 183 101293
      // 267 101293
      // 351 101293
      // 435 101293
      // 519 101293
      // 603 101293
      // 687 101293
      // 771 101293
      // 855 101293
      // 939 101293
    }
  }
  return c
}

func cycle() {
  series := []int{
      99,
      183,
      267,
      351,
      435,
      519,
      603,
      687,
      771,
      855,
      939,
  }
  for i:=0; i<len(series) - 1; i ++ {
    fmt.Println(series[i+1] - series[i])
    // 84, it repeats every 84 entries
  }
}

func (dm DishMap)Fixpoint2() {
  fmt.Println(1000000000 % 84 + 84)
  c := dm
  for i := 1 ; i < 161; i++ {
    c = c.Cycle()

  }
  load := c.Load()
  fmt.Println(load)
}

func main() {
  ast := Parse("./input.txt")
  //fmt.Println(ast.ToDishMap())
  //ast.ToDishMap().Print()
  //fmt.Println()
  fmt.Printf("ast.ToDishMap().RollNorth().Load(): %v\n", ast.ToDishMap().RollNorth().Load())
  //ast.ToDishMap().Fixpoint()
  //cycle()
  ast.ToDishMap().Fixpoint2()
}
