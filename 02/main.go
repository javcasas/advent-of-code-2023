package main

import (
	"fmt"
	"math"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Games []Game `@@ (Endline @@)* Endline*`
}

type Game struct {
  Id int `Game @Digits Colon`
  Reveals []Reveal `@@ (Semicolon @@)*`
}

type Reveal struct {
  S []RevealEntry `@@ (Comma @@)*`
}

type RevealEntry struct {
  Amount int `@Digits " "`
  Color string `@Color`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Digits", Pattern: `[0-9]+`},
    {Name: "Color", Pattern: `(red)|(green)|(blue)`},
    {Name: "Comma", Pattern: `, `},
    {Name: "Colon", Pattern: `: `},
    {Name: "Semicolon", Pattern: `; `},
    {Name: "Game", Pattern: "Game "},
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

func (r RevealEntry) IsValidRevealEntry () bool {
  switch r.Color {
  case "red":
    return r.Amount <= 12
  case "green":
    return r.Amount <= 13
  case "blue":
    return r.Amount <= 14
  }
  return false
}

func (r Reveal) IsValidReveal () bool {
  for _, v := range r.S {
    if !v.IsValidRevealEntry() {
      return false
    }
  }
  return true
}

func (g Game) IsValidGame() bool {
  for _, v := range g.Reveals {
    if !v.IsValidReveal() {
      return false
    }
  }
  return true
}

func (gs InputData) Solution1() int {
  result := 0
  for _, v := range gs.Games {
    if v.IsValidGame() {
      result += v.Id
    }
  }
  return result
}

func (gs InputData) Solution2() int {
  result := 0
  for _, game := range gs.Games {
    minRed, minGreen, minBlue := 0, 0, 0
    for _, reveal := range game.Reveals {
      for _, revealEntry := range reveal.S {
        switch revealEntry.Color {
        case "red":
          minRed = int(math.Max(float64(minRed), float64(revealEntry.Amount)))
        case "green":
          minGreen = int(math.Max(float64(minGreen), float64(revealEntry.Amount)))
        case "blue":
          minBlue = int(math.Max(float64(minBlue), float64(revealEntry.Amount)))
        }
      }
    }
    result += minRed * minGreen * minBlue
  }
  return result
}

func main() {
  ast := Parse("./input.txt")
  fmt.Println(ast.Solution1(), ast.Solution2())
}
