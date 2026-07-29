package main

import (
	"fmt"
	"os"
  "sort"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Seeds []int `Seeds @Number (Whitespace @Number)* Endline`
  SeedToSoil NumberMap `SeedToSoil @@`
  SoilToFertilizer NumberMap `SoilToFertilizer @@`
  FertilizerToWater NumberMap `FertilizerToWater @@`
  WaterToLight NumberMap `WaterToLight @@`
  LightToTemperature NumberMap `LightToTemperature @@`
  TemperatureToHumidity NumberMap `TemperatureToHumidity @@`
  HumidityToLocation NumberMap `HumidityToLocation @@`
}

type NumberMap struct {
  Entries []NumberMapEntry `@@ (Endline @@)* Endline*`
}

func (m *NumberMap) Len() int {
  return len(m.Entries)
}

func (m *NumberMap) Less(i, j int) bool {
  return m.Entries[i].SourceRangeStart < m.Entries[j].SourceRangeStart
}

func (m *NumberMap) Swap(i, j int) {
  m.Entries[i], m.Entries[j] = m.Entries[j], m.Entries[i]
}

type NumberMapEntry struct {
  DestinationRangeStart int `@Number Whitespace`
  SourceRangeStart int `@Number Whitespace`
  RangeLength int `@Number`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Seeds", Pattern: "seeds: "},
    {Name: "Whitespace", Pattern: " +"},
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

func (m *NumberMap) ConvertThrough(i int) int {
  for _, me := range m.Entries {
    if i >= me.SourceRangeStart && i < me.SourceRangeStart + me.RangeLength {
      return i - me.SourceRangeStart + me.DestinationRangeStart
    }
  }
  return i
}

func (id *InputData) ConvertThrough(i int) int {
  i = id.SeedToSoil.ConvertThrough(i)
  i = id.SoilToFertilizer.ConvertThrough(i)
  i = id.FertilizerToWater.ConvertThrough(i)
  i = id.WaterToLight.ConvertThrough(i)
  i = id.LightToTemperature.ConvertThrough(i)
  i = id.TemperatureToHumidity.ConvertThrough(i)
  i = id.HumidityToLocation.ConvertThrough(i)
  return i
}


func (m *NumberMap) FindMinimum() int {
  min := 10000000000
  val := -1
  for _, me := range m.Entries {
    if me.DestinationRangeStart < min {
      min = me.DestinationRangeStart
      val = me.SourceRangeStart
    }
  }
  if val == -1 {
    panic("Invalid reversing")
  }
  return val
}

func SplitNumberMap (m NumberMap, i int) NumberMap {
  result := NumberMap{Entries: append([]NumberMapEntry{}, m.Entries...)}

}


func CombineNumberMaps (m1, m2 NumberMap) NumberMap {
  return result
}

func main() {
  ast := Parse("./input.sample.txt")
  res := 10000000000
  for _, n := range ast.Seeds {
    v := ast.ConvertThrough(n)
    if v < res {
      res = v
    }
  }
  fmt.Println(res)
  fmt.Println(ast.HumidityToLocation.FindMinimum())
  sort.Sort(&ast.SeedToSoil)
  fmt.Println(ast.SeedToSoil)
}
