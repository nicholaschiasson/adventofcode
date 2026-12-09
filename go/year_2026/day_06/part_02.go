package day06

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nicholaschiasson/adventofcode/utils"
)

type Grid [][]int

func (this Grid) String() string {
	var buf strings.Builder
	for i, row := range this {
		if i > 0 {
			fmt.Fprintln(&buf)
		}
		for j, col := range row {
			if j > 0 {
				fmt.Fprint(&buf, " ")
			}
			fmt.Fprintf(&buf, "%4d", col)
		}
	}
	return buf.String()
}

func rotateVec2(y, x int) (int, int) {
	return -x, y
}

func rotateGrid(grid Grid) Grid {
	width := len(grid)
	height := len(grid[0])
	newGrid := make(Grid, height)
	for i := range height {
		newGrid[i] = make([]int, width)
	}
	for y, row := range grid {
		for x, val := range row {
			dy, dx := rotateVec2(y, x)
			newGrid[dy+height-1][dx] = val
		}
	}
	return newGrid
}

func flipGrid(grid Grid) Grid {
	height := len(grid)
	width := len(grid[0])
	newGrid := make(Grid, height)
	for i := range height {
		newGrid[i] = make([]int, width)
	}
	for y, row := range grid {
		for x, val := range row {
			newGrid[y][width-1-x] = val
		}
	}
	return newGrid
}

func Part02(input string, args ...any) string {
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

	grid := make(Grid, width)
	for i := range grid {
		grid[i] = make([]int, width)
	}
	grid[0][0] = corner

	for i := 0; i < len(grid)-1; i++ {
		for j := 0; j < len(grid[i])-1; j++ {
			cell := grid[i][j]
			node := instructions[cell]
			for adj := range node {
				// Skip adjacent if it is above or left, as we have already processed it
				if (i > 0 && grid[i-1][j] == adj) || (j > 0 && grid[i][j-1] == adj) {
					continue
				}
				if j > 0 {
					// Check if our adjacent is connected to the node down to the left, if so then it belongs below current
					if _, exists := instructions[grid[i+1][j-1]][adj]; exists {
						grid[i+1][j] = adj
						continue
					}
				} else if i > 0 {
					// Check if our adjecent is connected to the node up to the right, if so then it belongs to the right of current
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

	last := width - 1
outer:
	for bottom := range instructions[grid[last][last-1]] {
		for right := range instructions[grid[last-1][last]] {
			if bottom == right && len(instructions[right]) == 2 {
				grid[last][last] = right
				break outer
			}
		}
	}

	y1, x1 := args[0].(int), args[1].(int)
	y2, x2 := args[2].(int), args[3].(int)
	y3, x3 := args[4].(int), args[5].(int)
	target := args[6].(int)

	dy2y1, dx2x1 := y2-y1, x2-x1
	dy3y1, dx3x1 := y3-y1, x3-x1
	dy3y2, dx3x2 := y3-y2, x3-x2

	for range 2 {
		for range 4 {
			coords := map[int][2]int{}
			for i, row := range grid {
				for j, n := range row {
					coords[n] = [2]int{i, j}
				}
			}
			r1, c1 := coords[1][0], coords[1][1]
			r2, c2 := coords[2][0], coords[2][1]
			r3, c3 := coords[3][0], coords[3][1]
			rt, ct := coords[target][0], coords[target][1]

			dr2r1, dc2c1 := r2-r1, c2-c1
			dr3r1, dc3c1 := r3-r1, c3-c1
			dr3r2, dc3c2 := r3-r2, c3-c2
			drtr1, dctc1 := rt-r1, ct-c1

			if dr2r1 == dy2y1 && dc2c1 == dx2x1 && dr3r1 == dy3y1 && dc3c1 == dx3x1 && dr3r2 == dy3y2 && dc3c2 == dx3x2 {
				return fmt.Sprintf("%d,%d", y1+drtr1, x1+dctc1)
			}

			grid = rotateGrid(grid)
		}
		grid = flipGrid(grid)
	}

	panic("failed")
}
