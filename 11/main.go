package main

import (
	"fmt"
	"math"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  StarMapLines []string `@StarMapLine (Endline @StarMapLine)* Endline*`
}

type GalaxyMap [][]byte;

func (id InputData)ToGalaxyMap() GalaxyMap {
  result := make(GalaxyMap, 0)
  for _, line := range id.StarMapLines {
    result = append(result, []byte(line))
  }
  return result
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "StarMapLine", Pattern: "[\\.\\#]+"},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)

  Galaxy byte = '#'
  Empty byte = '.'
  Million byte = 'M'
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

func IsEmptyRow(r []byte) bool {
  for _, v := range r {
    if v == Galaxy {
      return false
    }
  }
  return true
}

func (m *GalaxyMap)IsEmptyColumn(i int) bool {
  for _, row := range *m {
    if row[i] == Galaxy {
      return false
    }
  }
  return true
}

func (m GalaxyMap)VInflate() GalaxyMap {
  result := make(GalaxyMap, 0)
  for _, line := range m {
    if IsEmptyRow(line) {
      result = append(result, line, line)
    } else {
      result = append(result, line)
    }
  }
  return result
}

func (m GalaxyMap)HInflate() GalaxyMap {
  extraColumns := make([]int, 0)
  for i := range m[0] {
    if m.IsEmptyColumn(i) {
      extraColumns = append(extraColumns, i)
    }
  }

  isExtraColumn := func(i int) bool {
    for _, c := range extraColumns {
      if i == c {
        return true
      }
    }
    return false
  }
  result := make(GalaxyMap, 0)
  for _, row := range m {
    newRow := make([]byte, len(m[0]) + len(extraColumns))
    coloff := 0
    for i, c := range row {
      if isExtraColumn(i) {
        newRow[coloff] = Empty
        coloff ++
      }
      newRow[coloff] = c
      coloff ++
    }
    result = append(result, newRow)
  }
  return result
}

func (g GalaxyMap)Inflate() GalaxyMap {
  return g.VInflate().HInflate()
}

func (g GalaxyMap)Print() {
  for _, row := range g {
    fmt.Println(string(row))
  }
}

type GalaxyCoord struct {
  X int
  Y int
}

func (g GalaxyMap)Sol1() int {
  result := 0

  coords := make([]GalaxyCoord, 0)

  inflated := g.Inflate()
  for y, row := range inflated {
    for x, cell := range row {
      if cell == Galaxy {
        coords = append(coords, GalaxyCoord{X:x, Y:y})
      }
    }
  }

  distance := func(a, b GalaxyCoord) int {
    return int(math.Abs(float64(a.X - b.X)) + math.Abs(float64(a.Y - b.Y)))
  }

  for i, g := range coords {
    for j := i+1; j<len(coords); j++ {
      g2 := coords[j]
      result += distance(g, g2)
    }
  }
  return result

}

func (m GalaxyMap)VInflate2() GalaxyMap {
  result := make(GalaxyMap, 0)
  for _, line := range m {
    if IsEmptyRow(line) {
      newline := make([]byte, len(line))
      for i := range newline {
        newline[i] = Million
      }
      result = append(result, newline)
    } else {
      result = append(result, line)
    }
  }
  return result
}

func (m GalaxyMap)HInflate2() GalaxyMap {
  extraColumns := make([]int, 0)
  for i := range m[0] {
    if m.IsEmptyColumn(i) {
      extraColumns = append(extraColumns, i)
    }
  }

  isExtraColumn := func(i int) bool {
    for _, c := range extraColumns {
      if i == c {
        return true
      }
    }
    return false
  }
  result := make(GalaxyMap, 0)
  for _, row := range m {
    newRow := make([]byte, len(m[0]))
    for i, c := range row {
      if isExtraColumn(i) {
        newRow[i] = Million
      } else {
        newRow[i] = c
      }
    }
    result = append(result, newRow)
  }
  return result
}

func (g GalaxyMap)Inflate2() GalaxyMap {
  return g.VInflate2().HInflate2()
}

func (g GalaxyMap)Sol2() int {
  result := 0

  coords := make([]GalaxyCoord, 0)

  inflated := g.Inflate2()
  for y, row := range inflated {
    for x, cell := range row {
      if cell == Galaxy {
        coords = append(coords, GalaxyCoord{X:x, Y:y})
      }
    }
  }

  min := func(a, b int) int {
    if a < b {
      return a
    }
    return b
  }
  max := func(a, b int) int {
    if a > b {
      return a
    }
    return b
  }

  distance := func(a, b GalaxyCoord) int {
    d := 0
    // Horizontal
    for x := min(a.X, b.X); x < max(a.X, b.X); x++ {
      if inflated[a.Y][x] == Million {
        d += 1000000
      } else {
        d++
      }
    }
    // Vertical
    for y := min(a.Y, b.Y); y < max(a.Y, b.Y); y++ {
      if inflated[y][a.X] == Million {
        d += 1000000
      } else {
        d++
      }
    }
    return d
  }

  for i, g := range coords {
    for j := i+1; j<len(coords); j++ {
      g2 := coords[j]
      result += distance(g, g2)
    }
  }
  return result
}

func main() {
  ast := Parse("./input.txt")
  fmt.Println(ast.ToGalaxyMap().Sol1())
  //ast.ToGalaxyMap().Inflate2().Print()
  fmt.Println(ast.ToGalaxyMap().Sol2())
}
