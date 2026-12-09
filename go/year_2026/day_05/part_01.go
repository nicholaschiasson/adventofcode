package day05

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nicholaschiasson/adventofcode/utils"
)

type Button interface {
	operate(value int) int
}

type ValueButton struct {
	value int
}

func (this ValueButton) operate(value int) int {
	return value*10 + this.value
}

type MultiplyButton struct {
	value int
}

func (this MultiplyButton) operate(value int) int {
	return value * this.value
}

type DivideButton struct {
	value int
}

func (this DivideButton) operate(value int) int {
	return value / this.value
}

type ReplaceButton struct {
	oldValue string
	newValue string
}

func (this ReplaceButton) operate(value int) int {
	v, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(value), this.oldValue, this.newValue))
	utils.Check(err)
	return v
}

type OctalButton struct {
}

func (this OctalButton) operate(value int) int {
	v, err := strconv.Atoi(strconv.FormatInt(int64(value), 8))
	utils.Check(err)
	return v
}

type BackspaceButton struct {
}

func (this BackspaceButton) operate(value int) int {
	return value / 10
}

func ParseButtons(input string) map[string]Button {
	buttons := map[string]Button{}

	for s := range strings.SplitSeq(input, " ") {
		b := strings.Trim(s, "[]")
		if b[0] == '*' {
			v, err := strconv.Atoi(b[1:])
			utils.Check(err)
			buttons[s] = MultiplyButton{v}
		} else if b[0] == '/' {
			v, err := strconv.Atoi(b[1:])
			utils.Check(err)
			buttons[s] = DivideButton{v}
		} else if b == "oct" {
			buttons[s] = OctalButton{}
		} else if b == "bksp" {
			buttons[s] = BackspaceButton{}
		} else if v := strings.Split(b, "->"); len(v) > 1 {
			buttons[s] = ReplaceButton{v[0], v[1]}
		} else {
			v, err := strconv.Atoi(b)
			utils.Check(err)
			buttons[s] = ValueButton{v}
		}
	}

	return buttons
}

func Part01(input string, _ ...any) string {
	buttons := ParseButtons(input)

	seen := map[int]struct{}{}
	queue := [][2]int{{0, 0}}
	maxdepth := 3

	for len(queue) > 0 {
		depth := queue[0][0]
		next := queue[0][1]
		queue = queue[1:]
		seen[next] = struct{}{}
		if depth >= maxdepth {
			continue
		}
		for _, button := range buttons {
			v := button.operate(next)
			if _, ok := seen[v]; !ok {
				queue = append(queue, [2]int{depth + 1, v})
			}
		}
	}

	sum := 0

	for n := range seen {
		sum += n
	}

	return fmt.Sprint(sum)
}
