package main

import (
	"fmt"
	"os"
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

type InputData struct {
  RulesChains []RuleChain `@@ (Endline @@)* Endline`
  Parts []Part `@@ (Endline @@)* Endline+`
}

type RuleChain struct {
  Name string `@Identifier`
  Rules []Rule `'{' @@ (Comma @@)* '}'`
}

type Rule struct {
  Condition *Condition `@@`
  Always *string `| @Identifier`
}

type Condition struct {
  Field string `@Identifier`
  Comparator string `@Comparator`
  Amount int `@Number`
  Destination string `':' @Identifier`
}

type Part struct {
  Fields []Field `'{' @@ (Comma @@)+ '}'`
}

type Field struct {
  Key string `@Identifier '='`
  Value int `@Number`
}

var (
	lexer1 = lexer.MustSimple([]lexer.SimpleRule{
    {Name: "Identifier", Pattern: `[a-zA-Z]+`},
    {Name: "Comma", Pattern: `,`},
    {Name: ":", Pattern: `:`},
    {Name: "=", Pattern: `=`},
    {Name: "Comparator", Pattern: `[\<\>]`},
    {Name: "Number", Pattern: `[0-9]+`},
    {Name: "{", Pattern: `{`},
    {Name: "}", Pattern: `}`},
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

func (rc RuleChain)SortPart(p Part) string {
  for _, r := range rc.Rules {
    if r.Always != nil {
      return *r.Always
    }
    for _, v := range p.Fields {
      if r.Condition.Field == v.Key {
        switch r.Condition.Comparator {
        case ">":
          if v.Value > r.Condition.Amount {
            return r.Condition.Destination
          }
        case "<":
          if v.Value < r.Condition.Amount {
            return r.Condition.Destination
          }
        }
      }
    }
  }
  panic("Invalid")
}

func (id InputData)FindChain(name string) RuleChain {
  for _, r := range id.RulesChains {
    if r.Name == name {
      return r
    }
  }
  panic("Invalid")
}

func (id InputData)SortPart(p Part) string {
  chainName := "in"
  for {
    if chainName == "A" || chainName == "R" {
      return chainName
    }
    chain := id.FindChain(chainName)
    chainName = chain.SortPart(p)
  }
}

func (id InputData)Sol1() int {
  accepted := make([]Part, 0)
  for _, part := range id.Parts {
    if id.SortPart(part) == "A" {
      accepted = append(accepted, part)
    }
  }

  res := 0
  for _, part := range accepted {
    for _, field := range part.Fields {
      res += field.Value
    }
  }
  return res
}

type FieldsRating []FieldRating

type FieldRating struct {
  Name string
  Min int
  Max int
}

func NewFieldsRating() FieldsRating {
  res := make(FieldsRating, 4)
  res[0] = NewFieldRating("x")
  res[1] = NewFieldRating("m")
  res[2] = NewFieldRating("a")
  res[3] = NewFieldRating("s")
  return res
}

func NewFieldRating(name string) FieldRating {
  return FieldRating{Name: name, Min: 1, Max: 4000}
}

func Min(a, b int) int {
  if a < b {
    return a
  }
  return b
}

func Max(a, b int) int {
  if a > b {
    return a
  }
  return b
}

func (fr FieldRating)PassConstraint(r Rule) FieldRating {
  if r.Always != nil {
    return fr
  }
  if r.Condition.Field != fr.Name {
    return fr
  }
  result := NewFieldRating(fr.Name)
  if r.Condition.Comparator == ">" {
    result.Max = fr.Max
    result.Min = Max(fr.Min, r.Condition.Amount - 1)
  }
  if r.Condition.Comparator == "<" {
    result.Max = Min(fr.Max, r.Condition.Amount - 1)
    result.Min = fr.Min
  }
  return result
}

func (fr FieldRating)FailConstraint(r Rule) FieldRating {
  if r.Always != nil {
    panic("Invalid")
  }
  if r.Condition.Field != fr.Name {
    return fr
  }
  result := NewFieldRating(fr.Name)
  if r.Condition.Comparator == "<" {
    result.Max = fr.Max
    result.Min = Max(fr.Min, r.Condition.Amount)
  }
  if r.Condition.Comparator == ">" {
    result.Max = Min(fr.Max, r.Condition.Amount)
    result.Min = fr.Min
  }
  return result
}

func (fs FieldsRating)ApplyConstraint(r Rule) (FieldsRating, *FieldsRating) {
  if r.Always != nil {
    return fs, nil
  }
  res1 := make(FieldsRating, 0)
  for _, f := range fs {
    res1 = append(res1, f.PassConstraint(r))
  }
  res2 := make(FieldsRating, 0)
  for _, f := range fs {
    res2 = append(res2, f.FailConstraint(r))
  }
  return res1, &res2
}

func (fs FieldsRating)ChainConstraintRuleChain(rs RuleChain, id InputData) []FieldsRating {
  if len(rs.Rules) == 0 {
    return []FieldsRating{}
  }
  r := rs.Rules[0]
  if r.Always != nil {
    if *r.Always == "A" {
      return []FieldsRating{fs}
    }
    if r.Always != nil && *r.Always == "R" {
      return []FieldsRating{}
    }
    return fs.ChainConstraintRuleChain(id.FindChain(*r.Always), id)
  }
  pass, fail := fs.ApplyConstraint(r)
  if r.Condition.Destination == "A" {
    rest := fail.ChainConstraintRuleChain(RuleChain{Rules: rs.Rules[1:]}, id)
    return append([]FieldsRating{pass}, rest...) 
  }
  if r.Condition.Destination == "R" {
    return fail.ChainConstraintRuleChain(RuleChain{Rules: rs.Rules[1:]}, id)
  }
  rPass := pass.ChainConstraintRuleChain(id.FindChain(r.Condition.Destination), id)
  rFail := pass.ChainConstraintRuleChain(RuleChain{Rules: rs.Rules[1:]}, id)
  return append(rPass, rFail...) 
}

func (id InputData)Sol2() int {
  accepted := 0
  for x := 1; x <= 4000; x ++ {
    fmt.Println(x)
    fx := Field{Key: "x", Value: x}
    for m := 1; m <= 4000; m ++ {
      fmt.Println(m)
      fm := Field{Key: "m", Value: m}
      for a := 1; a <= 4000; a ++ {
        fa := Field{Key: "a", Value: a}
        for s := 1; s <= 4000; s ++ {
          fs := Field{Key: "s", Value: s}
          part := Part{
            Fields: []Field{fx, fm, fa, fs},
          }
          if id.SortPart(part) == "A" {
            accepted++
          }
        }
      }
    }
  }
  return accepted
}

func main() {
  ast := Parse("./input.sample.txt")
  //fmt.Println(ast)
  fmt.Println(ast.Sol1())
  fmt.Println(ast.Sol2())
}
