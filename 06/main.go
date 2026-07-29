package main

import (
	"fmt"
	"math/big"
	"os"

	//  "sort"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Times []int `Time @Number (Whitespace @Number)* Endline`
  Distances []int `Distance @Number (Whitespace @Number)* Endline*`
}

type InputData2 struct {
  Time []string `Time @Number (Whitespace @Number)* Endline`
  Distance []string `Distance @Number (Whitespace @Number)* Endline*`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Time", Pattern: "Time: +"},
    {Name: "Distance", Pattern: `Distance: +`},
    {Name: "Number", Pattern: `[0-9]+`},
    {Name: "Whitespace", Pattern: " +"},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)
	parser2 = participle.MustBuild[InputData2](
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

func Parse2(fname string) InputData2 {
	dat, err := os.ReadFile(fname)
	if err != nil {
		panic(err)
	}
	ast, err := parser2.ParseString(fname, string(dat))
	if err != nil {
		panic(err)
	}
  return *ast
}

func DistanceTravelled(pressedTime, maxTime, distance int) int {
  return - pressedTime * pressedTime + pressedTime * maxTime - distance
  // ax2 + bx + c
  // a = -1
  // b = maxTime
  // c = -distance
}

func MarginError(time, distance int) int {
  minTime := 0
  for t := 0; t < time / 2; t++ {
    if DistanceTravelled(t, time, distance) > 0 {
      minTime = t
      break
    }
  }
  maxTime := 0
  for t := minTime; t < time; t++ {
    if DistanceTravelled(t, time, distance) > 0 {
      maxTime = t
    } else {
      break
    }
  }

  a := big.NewInt(-1)
  b := big.NewInt(int64(time))
  c := big.NewInt(-int64(distance))
  four := big.NewInt(4)
  two := big.NewInt(2)

  // (-b + sqrt(b*b - 4ac))/2a
  bsquare := big.NewInt(0)
  bsquare.Add(bsquare, b).Mul(bsquare, b)
  ac4 := big.NewInt(0)
  ac4.Add(ac4, four).Mul(ac4, a).Mul(ac4, c)
  disc := big.NewInt(0)
  disc.Add(disc, bsquare).Sub(disc, ac4).Sqrt(disc)
  a2 := big.NewInt(0)
  a2.Add(a2, two).Mul(a2, a)
  sol1 := big.NewInt(0)
  sol1.Sub(sol1, b).Add(sol1, disc).Div(sol1, a2)
  sol2 := big.NewInt(0)
  sol2.Sub(sol2, b).Sub(sol2, disc).Div(sol2, a2)

  fmt.Println("s1", sol1, minTime, "s2", sol2, maxTime)




  return maxTime - minTime + 1
}

func (id InputData)Sol1() int {
  total := 1
  for i := range id.Distances {
    time := id.Times[i]
    distance := id.Distances[i]
    total *= MarginError(time, distance)
  }
  return total
}

func main() {
  ast := Parse("./input.txt")
  fmt.Println(ast)
  fmt.Println(ast.Sol1())
  ast2 := Parse2("./input.txt")
  fmt.Println(ast2)
  fullTime := ""
  fullDistance := ""
  for i := range ast2.Distance {
    fullTime = fullTime + ast2.Distance[i]
    fullDistance = fullDistance + ast2.Distance[i]
  }
  fmt.Println(fullTime, fullDistance)
}
