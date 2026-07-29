package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  Instructions []string `@Instruction (Comma @Instruction)* Endline*`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Comma", Pattern: ","},
    {Name: "Instruction", Pattern: "[^,^\n]+"},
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

func HASH(s string) int {
  current_value := 0
  for _, c := range []byte(s) {
    current_value += int(c)
    current_value *= 17
    current_value %= 256
  }
  return current_value
}

func (id InputData)Sol1() int {
  total := 0
  for _, i := range id.Instructions {
    total += HASH(i)
  }
  return total
}

type Lens struct {
  label string
  focal int
}

type Box []Lens

type Instruction struct {
  Remove bool
  ReplaceOrAdd bool
  Label string
  ReplaceOrAddFocal int
}

func ParseInstruction(i string)Instruction {
  res := Instruction{}
  label := make([]byte, 0)
  pos := 0
  for ; pos < len(i); pos ++ {
    if i[pos] != '=' && i[pos] != '-' {
      label = append(label, i[pos])
    } else {
      break
    }
  }
  if i[pos] == '=' {
    res.ReplaceOrAdd = true
    res.Label = string(label)
    res.ReplaceOrAddFocal = int(i[pos+1] - '1') + 1
    return res
  }
  if i[pos] == '-' {
    res.Remove = true
    res.Label = string(label)
    return res
  }
  return res
}

func (b Box)Remove(label string) Box {
  result := make(Box, 0)
  for _, l := range b {
    if l.label != label {
      result = append(result, l)
    }
  }
  return result
}

func (b Box)ReplaceOrAdd(label string, focal int) Box {
  result := make(Box, 0)
  replaced := false
  for _, l := range b {
    if l.label != label {
      result = append(result, l)
    } else {
      result = append(result, Lens{label: label, focal: focal})
      replaced = true
    }
  }
  if !replaced {
    result = append(result, Lens{label: label, focal: focal})
  }
  return result
}

func (id InputData)Sol2() int {
  boxes := make([]Box, 256)
  for _, t := range id.Instructions {
    instruction := ParseInstruction(t)
    boxIndex := HASH(instruction.Label)
    if instruction.Remove {
      boxes[boxIndex] = boxes[boxIndex].Remove(instruction.Label)
    }
    if instruction.ReplaceOrAdd {
      boxes[boxIndex] = boxes[boxIndex].ReplaceOrAdd(instruction.Label, instruction.ReplaceOrAddFocal)
    }
  }

  for i, box := range boxes {
    if len(box) > 0 {
      fmt.Println(i, box)
    }
  }

  totalFocusingPower := 0
  for i, box := range boxes {
    for j, lens := range box {
      focusingPower := (1 + i) * (1 + j) * lens.focal
      totalFocusingPower += focusingPower
    }
  }
  return totalFocusingPower
}

func main() {
  ast := Parse("./input.txt")
  //fmt.Println(ast)
  fmt.Println(ast.Sol1())
  fmt.Println(ast.Sol2())
}
