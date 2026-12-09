package day03

import (
	"fmt"
	"strings"
)

func Part02(input string, _ ...any) string {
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

	for i, treesByCol := range treesByRow {
		for _, tree := range treesByCol {
			row, col := tree[0], tree[1]
			for _, nextRow := range treesByRow[i:] {
				for _, nextTree := range nextRow {
					nextRow, nextCol := nextTree[0], nextTree[1]
					if nextCol <= col {
						continue
					}
					dRow, dCol := nextRow-row, nextCol-col
					p2Row, p2Col := nextRow+dCol, nextCol-dRow
					p3Row, p3Col := p2Row-dRow, p2Col-dCol
					if p2Row < gridHeight && p2Col >= 0 && grid[p2Row][p2Col] && p3Row < gridHeight && p3Col >= 0 && grid[p3Row][p3Col] {
						squares++
					}
				}
			}
		}
	}

	return fmt.Sprint(squares)
}
