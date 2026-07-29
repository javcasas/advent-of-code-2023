package main

import (
	"fmt"
	"os"
	"sort"

	//  "sort"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Rounds []Round `@@ (Endline @@)* Endline*`
}

type Round struct {
  Cards Cards `@@ Whitespace`
  Bid int `@Number`
}

type Cards struct {
  C string `@Cards`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Whitespace", Pattern: " +"},
    {Name: "Cards", Pattern: `[2-9AKQJT]{5}`},
    {Name: "Number", Pattern: `[0-9]+`},
    {Name: "SeedToSoil", Pattern: `seed-to-soil map:\n`},
    {Name: "SoilToFertilizer", Pattern: `soil-to-fertilizer map:\n`},
    {Name: "FertilizerToWater", Pattern: `fertilizer-to-water map:\n`},
    {Name: "WaterToLight", Pattern: `water-to-light map:\n`},
    {Name: "LightToTemperature", Pattern: `light-to-temperature map:\n`},
    {Name: "TemperatureToHumidity", Pattern: `temperature-to-humidity map:\n`},
    {Name: "HumidityToLocation", Pattern: `humidity-to-location map:\n`},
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

func (c *Cards)ToMap() map[rune]int {
  m := make(map[rune]int)
  for _, c := range c.C {
    m[c] += 1
  }
  return m
}

func (c *Cards)IsFiveOfAKind() bool {
  first := c.C[0]
  for _, c := range c.C {
    if byte(c) != first {
      return false
    }
  }
  return true
}

type CardsClassification string
type Card rune
const (
  FiveOfAKind CardsClassification = "7FiveOfAKind"
  FourOfAKind CardsClassification = "6FourOfAKind"
  FullHouse CardsClassification = "5FullHouse"
  ThreeOfAKind CardsClassification = "4ThreeOfAKind"
  TwoPair CardsClassification = "3TwoPair"
  OnePair CardsClassification = "2OnePair"
  HighCard CardsClassification = "1HighCard"
  CardOrder = "23456789TJQKA"
  CardOrder2 = "J23456789TQKA"
)

func (c *Cards) Classify() CardsClassification {
  m := c.ToMap()
  if len(m) == 1 {
    return FiveOfAKind
  }
  if len(m) == 2 {
    for _, amount := range m {
      if amount == 1 || amount == 4 {
        return FourOfAKind
      } else {
        return FullHouse
      }
    }
  }
  if len(m) == 3 {
    for _, amount := range m {
      if amount == 3 {
        return ThreeOfAKind
      }
      if amount == 2 {
        return TwoPair
      }
    }
  }
  if len(m) == 4 {
    return OnePair
  }
  return HighCard
}

func (c Card) CardIndex() int {
  for v, x := range CardOrder {
    if x == rune(c) {
      return v
    }
  }
  panic("Not a card")
}

func CardLessThan (c1, c2 Card) bool {
  res := c1.CardIndex() < c2.CardIndex()
  return res
}

func CardsLessThan(c1, c2 Cards) bool {
  cl1, cl2 := c1.Classify(), c2.Classify()
  if cl1 == cl2 {
    for i := range c1.C {
      cc1, cc2 := Card(c1.C[i]), Card(c2.C[i])
      if cc1 != cc2 {
        return CardLessThan(cc1, cc2)
      }
    }
    return false
  }
  return cl1[0] < cl2[0]
}

func (id InputData)Winnings() int {
  sort.SliceStable(
    id.Rounds,
    func(i, j int) bool {
      return CardsLessThan(id.Rounds[i].Cards, id.Rounds[j].Cards)
    },
  )
  total := 0
  for i, c := range id.Rounds {
    total += (i + 1) * c.Bid
  }
  return total
}

func (c *Cards) Classify2() (res CardsClassification) {
  m := c.ToMap()
  jokers := m['J']
  if jokers == 0 {
    return c.Classify()
  }
  delete(m, 'J')
  if len(m) == 0 {
    return FiveOfAKind
  }
  if len(m) == 1 {
    return FiveOfAKind
  }
  if len(m) == 2 {
    for _, amount := range m {
      if amount == 1 {
        return FourOfAKind
      }
    }
    return FullHouse
  }
  if len(m) == 3 {
    return ThreeOfAKind
  }
  return OnePair
}


func CardLessThan2 (c1, c2 Card) bool {
  CardIndex2 := func (c Card) int {
    for v, x := range CardOrder2 {
      if x == rune(c) {
        return v
      }
    }
    panic("Not a card")
  }
  res := CardIndex2(c1) < CardIndex2(c2)
  return res
}

func CardsLessThan2(c1, c2 Cards) bool {
  cl1, cl2 := c1.Classify2(), c2.Classify2()
  if cl1 == cl2 {
    for i := range c1.C {
      cc1, cc2 := Card(c1.C[i]), Card(c2.C[i])
      if cc1 != cc2 {
        return CardLessThan2(cc1, cc2)
      }
    }
    return false
  }
  return cl1[0] < cl2[0]
}

func (id InputData)Winnings2() int {
  sort.SliceStable(
    id.Rounds,
    func(i, j int) bool {
      return CardsLessThan2(id.Rounds[i].Cards, id.Rounds[j].Cards)
    },
  )
  total := 0
  for i, c := range id.Rounds {
    total += (i + 1) * c.Bid
  }
  return total
}

func main() {
  ast := Parse("./input.txt")
  sort.SliceStable(
    ast.Rounds,
    func(i, j int) bool {
      return CardsLessThan(ast.Rounds[i].Cards, ast.Rounds[j].Cards)
    })
  fmt.Println(ast.Winnings())
  fmt.Println(ast.Winnings2())
}
