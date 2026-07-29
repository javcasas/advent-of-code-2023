package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Map []string `@Line (Endline @Line)* Endline*`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Line", Pattern: `[^\n]+`},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(lexer1),
	)

  symbols = "*-+$#=%@/&"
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

func IsSymbol(b byte) bool {
  for _, c := range symbols {
    if byte(c) == b {
      return true
    }
  }
  return false
}

func IsDigit(b byte) bool {
      switch b {
      case '1', '2', '3', '4', '5', '6', '7', '8', '9', '0':
        return true
      default:
        return false
      }
}

type Schema [][]byte;

func ExpandSymbols(id [][]byte) bool {
  hasExpanded := false
  isDigit := func(row, col int) bool {
    return IsDigit(id[row][col])
  }
  isSymbol := func(row, col int) bool {
    return IsSymbol(id[row][col])
  }
  copySymbol := func(sourceRow, sourceCol, destRow, destCol int) {
    if destRow < 0 || destCol < 0 || destRow >= len(id) || destCol >= len(id[destRow]) {
      return
    }
    if isDigit(destRow, destCol) {
      id[destRow][destCol] = id[sourceRow][sourceCol]
      hasExpanded = true
    }
  }
  for row := range id {
    for column := range id[row] {
      if isSymbol(row, column) {
        copySymbol(row, column, row - 1, column - 1)
        copySymbol(row, column, row - 1, column)
        copySymbol(row, column, row - 1, column + 1)
        copySymbol(row, column, row, column - 1)
        copySymbol(row, column, row, column + 1)
        copySymbol(row, column, row + 1, column - 1)
        copySymbol(row, column, row + 1, column)
        copySymbol(row, column, row + 1, column + 1)
      }
    }
  }
  return hasExpanded
}

func PrintMap(id [][]byte) {
  for _, row := range id {
    fmt.Println(string(row))
  }
  fmt.Println()
}

func ExtractNumbers(id [][]byte) int {
  result := make([]int, 0)
  for _, row := range id {
    p := string(row)
    for _, b := range symbols {
      p = strings.ReplaceAll(p, string(b), " ")
    }
    p = strings.ReplaceAll(p, ".", " ")
    for _, f := range strings.Fields(p) {
      if i, err := strconv.Atoi(f); err == nil {
        result = append(result, i)
      }
    }
  }
  r := 0
  for _, i := range result {
    r += i
  }
  return r
}

func CalcGears(id [][]byte) int {
  isGearSymbol := func(row, col int) bool {
    return id[row][col] == '*'
  }
  isDigit := func(row, col int) bool {
    if row < 0 || col < 0 || row >= len(id) || col >= len(id[row]) {
      return false
    }
    return IsDigit(id[row][col])
  }
  numberAt := func(row, col int) int {
    startCol := col
    for isDigit(row, startCol) {
      startCol --
    }
    startCol ++
    endCol := col
    for isDigit(row, endCol) {
      endCol ++
    }
    endCol --
    val, err := strconv.Atoi(string(id[row][startCol:endCol+1]))
    if err != nil {
      fmt.Println(startCol, endCol)
      panic(err)
    }
    return val
  }
  adjacentNumbers := func (row, col int) []int {
    result := make([]int, 0)
    if isDigit(row, col-1) {
      result = append(result, numberAt(row, col-1))
    }

    if isDigit(row, col+1) {
      result = append(result, numberAt(row, col+1))
    }
    if isDigit(row-1, col) {
      result = append(result, numberAt(row-1, col))
    } else {
      if isDigit(row-1, col-1) {
        result = append(result, numberAt(row-1, col-1))
      }
      if isDigit(row-1, col+1) {
        result = append(result, numberAt(row-1, col+1))
      }
    }
    if isDigit(row+1, col) {
      result = append(result, numberAt(row+1, col))
    } else {
      if isDigit(row+1, col-1) {
        result = append(result, numberAt(row+1, col-1))
      }
      if isDigit(row+1, col+1) {
        result = append(result, numberAt(row+1, col+1))
      }
    }
    return result
  }
  result := 0
  for row := range id {
    for column := range id[row] {
      if isGearSymbol(row, column) {
        if ad := adjacentNumbers(row, column); len(ad) == 2 {
          result += ad[0] * ad[1]
        }
      }
    }
  }
  return result
}

func main() {
  ast := Parse("./input.txt")
  ast2 := make([][]byte, len(ast.Map))
  for p, x := range ast.Map {
    ast2[p] = []byte(strings.Clone(x))
  }

  ast3 := make([][]byte, len(ast.Map))
  for p, x := range ast.Map {
    ast3[p] = []byte(strings.Clone(x))
  }

  hasExpanded := ExpandSymbols(ast2)
  for hasExpanded {
    hasExpanded = ExpandSymbols(ast2)
  }
  fmt.Println(2)
  PrintMap(ast2)
  fmt.Println(3)
  PrintMap(ast3)

  total2, total3 := ExtractNumbers(ast2), ExtractNumbers(ast3)
  fmt.Println(total2, total3, total3 - total2)
  fmt.Println(CalcGears(ast3))
}
