package day11

import (
	"fmt"
	"strconv"
	"strings"
)

type Program struct {
	instructions []Expression
	variables    map[string]int
}

func (this Program) run() {
	for _, instruction := range this.instructions {
		instruction.evaluate(&this)
	}
}

type Expression interface {
	evaluate(program *Program) int
	String() string
}

type Literal struct {
	value int
}

func (this Literal) evaluate(program *Program) int {
	return this.value
}

func (this Literal) String() string {
	return strconv.Itoa(this.value)
}

type Variable struct {
	name string
}

func (this Variable) evaluate(program *Program) int {
	return program.variables[this.name]
}

func (this Variable) String() string {
	return this.name
}

type Assignment struct {
	variable   string
	expression Expression
}

func (this Assignment) evaluate(program *Program) int {
	program.variables[this.variable] = this.expression.evaluate(program)
	return program.variables[this.variable]
}

func (this Assignment) String() string {
	return fmt.Sprintf("%s = (%s)", this.variable, this.expression)
}

type Addition struct {
	left  Expression
	right Expression
}

func (this Addition) evaluate(program *Program) int {
	return this.left.evaluate(program) + this.right.evaluate(program)
}

func (this Addition) String() string {
	return fmt.Sprintf("(%s) + (%s)", this.left, this.right)
}

type Subtraction struct {
	left  Expression
	right Expression
}

func (this Subtraction) evaluate(program *Program) int {
	return this.left.evaluate(program) - this.right.evaluate(program)
}

func (this Subtraction) String() string {
	return fmt.Sprintf("(%s) - (%s)", this.left, this.right)
}

type Condition struct {
	condition   Expression
	trueResult  Expression
	falseResult Expression
}

func (this Condition) evaluate(program *Program) int {
	if this.condition.evaluate(program) == 1 {
		return this.trueResult.evaluate(program)
	} else {
		return this.falseResult.evaluate(program)
	}
}

func (this Condition) String() string {
	return fmt.Sprintf("if (%s) then { %s } else { %s }", this.condition, this.trueResult, this.falseResult)
}

type GreaterThan struct {
	left  Expression
	right Expression
}

func (this GreaterThan) evaluate(program *Program) int {
	if this.left.evaluate(program) > this.right.evaluate(program) {
		return 1
	} else {
		return 0
	}
}

func (this GreaterThan) String() string {
	return fmt.Sprintf("(%s) > (%s)", this.left, this.right)
}

type LessThan struct {
	left  Expression
	right Expression
}

func (this LessThan) evaluate(program *Program) int {
	if this.left.evaluate(program) < this.right.evaluate(program) {
		return 1
	} else {
		return 0
	}
}

func (this LessThan) String() string {
	return fmt.Sprintf("(%s) < (%s)", this.left, this.right)
}

func parseExpression(line string) Expression {
	cond := strings.Split(line, " if ")
	if len(cond) == 2 {
		return Condition{
			condition:   parseExpression(cond[1]),
			trueResult:  parseExpression(cond[0]),
			falseResult: Literal{},
		}
	}
	asgn := strings.Split(cond[0], " = ")
	if len(asgn) == 2 {
		return Assignment{
			variable:   asgn[0],
			expression: parseExpression(asgn[1]),
		}
	}
	addn := strings.Split(asgn[0], " + ")
	if len(addn) == 2 {
		return Addition{
			left:  parseExpression(addn[0]),
			right: parseExpression(addn[1]),
		}
	}
	sbtr := strings.Split(addn[0], " - ")
	if len(sbtr) == 2 {
		return Subtraction{
			left:  parseExpression(sbtr[0]),
			right: parseExpression(sbtr[1]),
		}
	}
	grtr := strings.Split(sbtr[0], " > ")
	if len(grtr) == 2 {
		return GreaterThan{
			left:  parseExpression(grtr[0]),
			right: parseExpression(grtr[1]),
		}
	}
	less := strings.Split(grtr[0], " < ")
	if len(less) == 2 {
		return LessThan{
			left:  parseExpression(less[0]),
			right: parseExpression(less[1]),
		}
	}
	if literal, err := strconv.Atoi(less[0]); err == nil {
		return Literal{
			value: literal,
		}
	}
	return Variable{
		name: less[0],
	}
}

func Part01(input string, _ ...any) string {
	program := Program{
		instructions: []Expression{},
		variables:    map[string]int{"acc": 2026},
	}
	for line := range strings.SplitSeq(input, "\n") {
		program.instructions = append(program.instructions, parseExpression(line))
	}
	program.run()
	return fmt.Sprint(program.variables["acc"])
}
