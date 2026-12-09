package day03

import (
	"fmt"
	"strings"
)

func Part01(input string, _ ...any) string {
	rows := strings.Split(input, "\n")
	gridHeight := len(rows)
	grid := make([][]bool, gridHeight)
	treesByRow := [][][2]int{}

	for row, cols := range rows {
		grid[row] = make([]bool, len(cols))
		treesByCol := [][2]int{}
		for col, tree := range cols {
			isTree := tree == '#'
			grid[row][col] = isTree
			if isTree {
				treesByCol = append(treesByCol, [2]int{row, col})
			}
		}
		if len(treesByCol) > 0 {
			treesByRow = append(treesByRow, treesByCol)
		}
	}

	squares := 0

	for _, treesByCol := range treesByRow {
		for i, tree := range treesByCol {
			row, col := tree[0], tree[1]
			for _, nextTree := range treesByCol[i+1:] {
				nextCol := nextTree[1]
				distance := nextCol - col
				nextRow := row + distance
				if nextRow < gridHeight && grid[nextRow][col] && grid[nextRow][nextCol] {
					squares++
				}
			}
		}
	}

	return fmt.Sprint(squares)
}
