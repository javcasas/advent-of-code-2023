package main

import (
	"fmt"
	"os"
	"strings"

	//	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
	//Rows []Row `(@@ ("\n"|"\n\n"))*`
  Rows []Row `(@@ Endline)+ Endline?`
}

type Row struct {
  S []RowEntry `@@+`
}

type RowEntry struct {
  S RowEntryItem `@@`
}

type RowEntryItem struct {
  S string `@Digit`
  T string `| @TextDigit | Other`
}


func (row *Row) ToDigits1() int {
  var first, last string
  for _, e := range row.S {
    if e.S.S == "" {
      continue
    }
    if first == "" {
      first = e.S.S
    }
    last = e.S.S
  }
  digit1 := first[0] - '0'
  digit2 := last[0] - '0'
  return int(digit1 * 10 + digit2)
}

func (v *RowEntryItem) ToDigit2() (int, bool) {
  if v.S != "" {
    return int(v.S[0] - '0'), true
  }
  switch v.T {
  case "one":
    return 1, true
  case "two":
    return 2, true
  case "three":
    return 3, true
  case "four":
    return 4, true
  case "five":
    return 5, true
  case "six":
    return 6, true
  case "seven":
    return 7, true
  case "eight":
    return 8, true
  case "nine":
    return 9, true
  case "zero":
    return 0, true
  }
  return 0, false
}


func maybeImprove(source string, first, firstIndex, last, lastIndex int, match string, value int) (int, int, int, int) {
  if i := strings.Index(source, match); i != -1 {
    if firstIndex == -1 || firstIndex > i {
      first = value
      firstIndex = i
    }
  }
  if i := strings.LastIndex(source, match); i != -1 {
    if lastIndex == -1 || lastIndex < i {
      last = value
      lastIndex = i
    }
  }
  return first, firstIndex, last, lastIndex
}

func ToDigits22(s string) int {
  first, firstIndex, last, lastIndex := -1, -1, -1, -1
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "1", 1)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "one", 1)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "2", 2)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "two", 2)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "3", 3)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "three", 3)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "4", 4)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "four", 4)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "5", 5)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "five", 5)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "6", 6)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "six", 6)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "7", 7)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "seven", 7)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "8", 8)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "eight", 8)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "9", 9)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "nine", 9)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "0", 0)
  first, firstIndex, last, lastIndex = maybeImprove(s, first, firstIndex, last, lastIndex, "zero", 0)
  return int(first * 10 + last)
}

func (row *Row) ToDigits2() int {
  first, last := -1, -1
  for _, e := range row.S {
    if value, valid := e.S.ToDigit2(); valid {
      if first == -1 {
        first = value
      }
      last = value
    }
  }
  if first == -1 && last == -1 {
    return 0
  }
  return int(first * 10 + last)
}

type InputData1 struct {
	Rows []string `(@Other "\n"?)*`
}

var (
	basicLexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Other", Pattern: `[^\n]*\n`},
	})
	parser1 = participle.MustBuild[InputData1](
		participle.Lexer(basicLexer1),
  )
	basicLexer = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Digit", Pattern: `[0-9]`},
    {Name: "TextDigit", Pattern: `(one)|(two)|(three)|(four)|(five)|(six)|(seven)|(eight)|(nine)|(zero)`},
    {Name: "Other", Pattern: `[^\n]`},
    {Name: "Endline", Pattern: `[\n]+`},
	})

	parser = participle.MustBuild[InputData](
		participle.Lexer(basicLexer),
	)
)

func main() {
  file := "./input.txt"
  /*
  ast, err := parser.ParseString(file, "88onethreea3\n22\n\n")
	if err != nil {
		panic(err)
  }
	fmt.Println(ast, len(ast.Rows))
 */ 
	dat, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
  ast1, err := parser1.ParseString(file, string(dat))
	if err != nil {
		panic(err)
	}
  //fmt.Println(ast1)
	ast2, err := parser.ParseString(file, string(dat))
	if err != nil {
		panic(err)
	}
  //fmt.Println(ast2)
  
  total := 0
  total2 := 0
  for _, row := range(ast2.Rows) {
    total += row.ToDigits1()
  }
  for _, row := range(ast1.Rows) {
    total2 += ToDigits22(row)
  }
  fmt.Println(total, total2)
}
