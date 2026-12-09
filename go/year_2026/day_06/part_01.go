package day06

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nicholaschiasson/adventofcode/utils"
)

type Nil struct{}

func Part01(input string, _ ...any) string {
	instructions := map[int]map[int]Nil{}

	for line := range strings.SplitSeq(input, "\n") {
		keyValues := strings.Split(line, "-")
		strKey := keyValues[0]
		strValues := strings.Split(keyValues[1], ",")

		key, err := strconv.Atoi(strKey)
		utils.Check(err)

		for _, v := range strValues {
			value, err := strconv.Atoi(v)
			utils.Check(err)
			if _, exists := instructions[key]; exists {
				instructions[key][value] = Nil{}
			} else {
				instructions[key] = map[int]Nil{value: Nil{}}
			}
			if _, exists := instructions[value]; exists {
				instructions[value][key] = Nil{}
			} else {
				instructions[value] = map[int]Nil{key: Nil{}}
			}
		}
	}

	var corner int
	for k, v := range instructions {
		if len(v) == 2 {
			corner = k
			break
		}
	}

	width := int(math.Sqrt(float64(len(instructions))))

	grid := make([][]int, width)
	for i := range grid {
		grid[i] = make([]int, width)
	}
	grid[0][0] = corner

	for i := 0; i < len(grid)-1; i++ {
		for j := 0; j < len(grid[i])-1; j++ {
			cell := grid[i][j]
			node := instructions[cell]
			for adj := range node {
				if (i > 0 && grid[i-1][j] == adj) || (j > 0 && grid[i][j-1] == adj) {
					continue
				}
				if j > 0 {
					if _, exists := instructions[grid[i+1][j-1]][adj]; exists {
						grid[i+1][j] = adj
						continue
					}
				} else if i > 0 {
					if _, exists := instructions[grid[i-1][j+1]][adj]; exists {
						grid[i][j+1] = adj
						continue
					}
				}
				if grid[i][j+1] == 0 {
					grid[i][j+1] = adj
				} else if grid[i+1][j] == 0 {
					grid[i+1][j] = adj
				}
			}
		}
	}

	mid := width / 2

	return fmt.Sprint(grid[mid][mid])
}
