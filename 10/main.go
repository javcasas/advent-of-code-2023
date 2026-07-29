package main

import (
	"fmt"
	"math"
	"os"

	//  "sort"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Mazelines []string `@Mazeline (Endline @Mazeline)* Endline*`
}

type Maze [][]byte;

func (id InputData)ToMaze() Maze {
  res := make(Maze, len(id.Mazelines))
  for i, v := range id.Mazelines {
    res[i] = []byte(v)
  }
  return res
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Mazeline", Pattern: "[L\\.\\-F\\|7JS]+"},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)

  HorPipe byte = '-'
  VerPipe byte = '|'
  TopToRightPipe byte = 'L'
  TopToLeftPipe byte = 'J'
  BottomToRightPipe byte = 'F'
  BottomToLeftPipe byte = '7'
  EmptyPipe byte = '.'
  StartPipe byte = 'S'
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

func (m Maze)StartPos() (int, int) {
  for y, row := range m {
    for x, cell := range row {
      if cell == StartPipe {
        return x, y
      }
    }
  }
  panic("No start")
}

func calcStartTile(m Maze, x, y int) byte {
  validMove := func (x, y, x2, y2 int) bool {
    if x2 < 0 || x2 >= len(m[0]) || y2 < 0 || y2 >= len(m) {
      return false
    }
    pipe := m[y2][x2]
    switch {
    case x-1 == x2 && y == y2:
      // Move left
      if pipe == HorPipe || pipe == TopToRightPipe || pipe == BottomToRightPipe {
        return true
      } else {
        return false
      }
    case x+1 == x2 && y == y2:
      // Move right
      if pipe == HorPipe || pipe == TopToLeftPipe || pipe == BottomToLeftPipe {
        return true
      } else {
        return false
      }
    case x == x2 && y-1 == y2:
      // Move up
      if pipe == VerPipe || pipe == BottomToLeftPipe || pipe == BottomToRightPipe {
        return true
      } else {
        return false
      }
    case x == x2 && y+1 == y2:
      // Move down
      if pipe == VerPipe || pipe == TopToLeftPipe || pipe == TopToRightPipe {
        return true
      } else {
        return false
      }
    }
    panic("Invalid call to validMove")
  }
  res := make([]string, 0)
  if validMove(x, y, x-1, y) {
    res = append(res, "left")
  }
  if validMove(x, y, x+1, y) {
    res = append(res, "right")
  }
  if validMove(x, y, x, y-1) {
    res = append(res, "up")
  }
  if validMove(x, y, x, y+1) {
    res = append(res, "down")
  }
  if len(res) != 2 {
    panic("Bad calcStartTile")
  }
  if res[0] == "left" && res[1] == "up" {
    return TopToLeftPipe
  }
  if res[0] == "right" && res[1] == "up" {
    return TopToRightPipe
  }
  if res[0] == "left" && res[1] == "down" {
    return BottomToLeftPipe
  }
  if res[0] == "right" && res[1] == "down" {
    return BottomToRightPipe
  }
  if res[0] == "up" && res[1] == "down" {
    return VerPipe
  }
  if res[0] == "left" && res[1] == "right" {
    return HorPipe
  }
  panic("No")
}

func (m Maze)Sol1() (int, [][]int) {
  traversed := make([][]int, len(m))
  for i := range m {
    traversed[i] = make([]int, len(m[0]))
  }
  steps := -1
  markUsed := func(x, y int) {
    traversed[y][x] = steps
  }
  x0, y0 := m.StartPos()
  isUsed := func(x, y int) bool {
    return traversed[y][x] != 0
  }
  calcMoves := func(x, y int) (x1, y1, x2, y2 int) {
    currentPipe := m[y][x]
    switch currentPipe {
    case HorPipe:
      return x+1, y, x-1, y
    case VerPipe:
      return x, y+1, x, y-1
    case TopToLeftPipe:
      return x-1, y, x, y-1
    case TopToRightPipe:
      return x+1, y, x, y-1
    case BottomToLeftPipe:
      return x-1, y, x, y+1
    case BottomToRightPipe:
      return x+1, y, x, y+1
    case EmptyPipe:
      panic("No moves for empty pipe")
    case StartPipe:
      panic("No start pipe")
    }
    panic("Invalid input")
  }
  validMove := func (x, y, x2, y2 int) bool {
    if x2 < 0 || x2 >= len(m[0]) || y2 < 0 || y2 >= len(m) {
      return false
    }
    pipe := m[y2][x2]
    switch {
    case x-1 == x2 && y == y2:
      // Move left
      if pipe == HorPipe || pipe == TopToRightPipe || pipe == BottomToRightPipe {
        return true
      } else {
        return false
      }
    case x+1 == x2 && y == y2:
      // Move right
      if pipe == HorPipe || pipe == TopToLeftPipe || pipe == BottomToLeftPipe {
        return true
      } else {
        return false
      }
    case x == x2 && y-1 == y2:
      // Move up
      if pipe == VerPipe || pipe == BottomToLeftPipe || pipe == BottomToRightPipe {
        return true
      } else {
        return false
      }
    case x == x2 && y+1 == y2:
      // Move down
      if pipe == VerPipe || pipe == TopToLeftPipe || pipe == TopToRightPipe {
        return true
      } else {
        return false
      }
    }
    panic("Invalid call to validMove")
  }
  calcStartMoves := func(x, y int) (x1, y1, x2, y2 int) {
    xx, yy := make([]int, 0), make([]int, 0)
    if validMove(x, y, x-1, y) {
      xx = append(xx, x-1)
      yy = append(yy, y)
    }
    if validMove(x, y, x+1, y) {
      xx = append(xx, x+1)
      yy = append(yy, y)
    }
    if validMove(x, y, x, y-1) {
      xx = append(xx, x)
      yy = append(yy, y-1)
    }
    if validMove(x, y, x, y+1) {
      xx = append(xx, x)
      yy = append(yy, y+1)
    }
    if len(xx) != 2 || len(yy) != 2 {
      panic("Bad calcStartMoves")
    }
    return xx[0], yy[0], xx[1], yy[1]
  }
  x1, y1, x2, y2 := calcStartMoves(x0, y0)
  markUsed(x0, y0)
  steps += 2
  for {
    if isUsed(x1, y1) {
      return steps - 1, traversed
    }
    if isUsed(x2, y2) {
      return steps - 1, traversed
    }

    markUsed(x1, y1)
    markUsed(x2, y2)
    x11, y11, x12, y12 := calcMoves(x1, y1)
    if isUsed(x11, y11) {
      x1, y1 = x12, y12
    } else {
      x1, y1 = x11, y11
    }
    x21, y21, x22, y22 := calcMoves(x2, y2)
    if isUsed(x21, y21) {
      x2, y2 = x22, y22
    } else {
      x2, y2 = x21, y21
    }

    steps ++
  }
}

func Sol2(m Maze, traversed [][]int)int {
  result := 0
  for y, row := range traversed {
    count := 0.0
    for x, cell := range row {
      if cell == 0 {
        if int(math.Abs(math.Round(count))) % 2 == 1 {
          result ++
        }
      } else {
        pipe := m[y][x]
        if pipe == StartPipe {
          pipe = calcStartTile(m, x, y)
        }
        switch pipe {
          case VerPipe:
            count ++
          case TopToLeftPipe:
            count -= 0.5
          case TopToRightPipe:
            count += 0.5
          case BottomToLeftPipe:
            count += 0.5
          case BottomToRightPipe:
            count -= 0.5
        }
      }
    }
  }
  return result
}


func main() {
  ast := Parse("./input.txt")
  maze := ast.ToMaze()
  fmt.Println(maze.StartPos())
  sol1, traversed := maze.Sol1()
  fmt.Println(sol1)
  fmt.Println(Sol2(maze, traversed))
}
