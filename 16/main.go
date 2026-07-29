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
    res = append(res, []byte(row))
  }
  return res
}

func (m *Map)CloneEmpty() Map {
  res := make(Map, 0)
  for _, row := range *m {
    nrow := make([]byte, len(row))
    for i := range nrow {
      nrow[i] = Empty
    }
    res = append(res, nrow)
  }
  return res
}

type Ray struct {
  X int
  Y int
  Direction string
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "MapLine", Pattern: "[\\.\\-\\|\\\\/]+"},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)
  Empty byte = '.'
  HSplitter byte = '-'
  VSplitter byte = '|'
  TopLeftBottomRightMirror byte = '\\'
  BottomLeftTopRightMirror byte = '/'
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

func (r Ray)Step() Ray {
  switch r.Direction {
  case DirDown:
    return Ray{X: r.X, Y: r.Y + 1, Direction: r.Direction}
  case DirLeft:
    return Ray{X: r.X - 1, Y: r.Y, Direction: r.Direction}
  case DirRight:
    return Ray{X: r.X + 1, Y: r.Y, Direction: r.Direction}
  case DirUp:
    return Ray{X: r.X, Y: r.Y - 1, Direction: r.Direction}
  }
  panic("Invalid")
}

func (r Ray)Mirror(m byte) Ray {
  switch m {
  case TopLeftBottomRightMirror:
    switch r.Direction {
    case DirDown:
      return Ray{X: r.X, Y: r.Y, Direction: DirRight}
    case DirLeft:
      return Ray{X: r.X, Y: r.Y, Direction: DirUp}
    case DirUp:
      return Ray{X: r.X, Y: r.Y, Direction: DirLeft}
    case DirRight:
      return Ray{X: r.X, Y: r.Y, Direction: DirDown}
    }
  case BottomLeftTopRightMirror:
    switch r.Direction {
    case DirDown:
      return Ray{X: r.X, Y: r.Y, Direction: DirLeft}
    case DirLeft:
      return Ray{X: r.X, Y: r.Y, Direction: DirDown}
    case DirUp:
      return Ray{X: r.X, Y: r.Y, Direction: DirRight}
    case DirRight:
      return Ray{X: r.X, Y: r.Y, Direction: DirUp}
    }
  }
  panic("Invalid")
}

func (r Ray)Split(m byte) (*Ray, *Ray) {
  switch m {
  case HSplitter:
    switch r.Direction {
    case DirDown, DirUp:
      return &Ray{X: r.X, Y: r.Y, Direction: DirLeft}, &Ray{X: r.X, Y: r.Y, Direction: DirRight}
    case DirLeft, DirRight:
      return nil, nil
    }
  case VSplitter:
    switch r.Direction {
    case DirDown, DirUp:
      return nil, nil
    case DirLeft, DirRight:
      return &Ray{X: r.X, Y: r.Y, Direction: DirUp}, &Ray{X: r.X, Y: r.Y, Direction: DirDown}
    }
  }
  panic("Invalid")
}

type RaySet []Ray;

func (rs RaySet)Append(r Ray) RaySet  {
  for _, x := range rs {
    if x.X == r.X && x.Y == r.Y && x.Direction == r.Direction {
      return rs
    }
  }
  return append(rs, r)
}

func (m Map)Sol1() int {
  return m.LightCells(Ray{X: 0, Y:0, Direction: DirRight})
}

func (m Map)LightCells(r Ray) int {
  ligthMap := m.CloneEmpty()
  rays := make(RaySet, 0)
  rays = rays.Append(r)
  for i := 0; i < len(rays); i++ {
    ray := rays[i]
    for {
      if ray.X < 0 || ray.Y < 0 || ray.X >= len(ligthMap[0]) || ray.Y >= len(ligthMap) {
        // Ray escapes
        break
      }
      ligthMap[ray.Y][ray.X] = '#'
      switch m[ray.Y][ray.X] {
      case Empty:
      case TopLeftBottomRightMirror, BottomLeftTopRightMirror:
        ray = ray.Mirror(m[ray.Y][ray.X])
      case HSplitter, VSplitter:
        r1, r2 := ray.Split(m[ray.Y][ray.X])
        if r1 != nil && r2 != nil {
          rays = rays.Append(*r1)
          rays = rays.Append(*r2)
          goto Exit
        }
      }
      ray = ray.Step()
    }
    Exit:
  }
  res := 0
  for _, row := range ligthMap {
    //fmt.Println(string(row))
    for _, cell := range row {
      if cell == '#' {
        res ++
      }
    }
  }
  return res
}

func (m Map)Sol2() int {
  res := 0
  for row := range m {
    ray1 := Ray{X:0, Y: row, Direction: DirRight}
    ray2 := Ray{X:len(m[row]) - 1, Y: row, Direction: DirLeft}
    res1 := m.LightCells(ray1)
    if res < res1 {
      res = res1
    }
    res2 := m.LightCells(ray2)
    if res < res2 {
      res = res2
    }
  }
  for col := range m[0] {
    ray3 := Ray{X:col, Y: 0, Direction: DirDown}
    ray4 := Ray{X:col, Y: len(m) - 1, Direction: DirUp}
    res3 := m.LightCells(ray3)
    if res < res3 {
      res = res3
    }
    res4 := m.LightCells(ray4)
    if res < res4 {
      res = res4
    }
  }
  return res
}

func main() {
  ast := Parse("./input.txt")
  //fmt.Println(ast)
  fmt.Println(ast.ToMap().Sol1())
  fmt.Println(ast.ToMap().Sol2())
}
