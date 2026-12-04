package day04

import (
	"strings"
)

func Part01(input string) int {
	type Color struct {
		idx int
		col rune
	}

	instructions := 0

	for barcode := range strings.SplitSeq(input, "\n") {
		colors := []Color{}
		for i, color := range barcode {
			if color != '?' {
				colors = append(colors, Color{i, color})
			}
		}
		i := 1
		possibleBarcode := make([]rune, len(barcode))
		for ; ; i++ {
			clear(possibleBarcode)
			valid := true
			for _, color := range colors {
				idx := color.idx % i
				if possibleBarcode[idx] == 0 {
					possibleBarcode[idx] = color.col
				} else if possibleBarcode[idx] != color.col {
					valid = false
					break
				}
			}
			if valid {
				break
			}
		}
		instructions += i
	}

	return instructions
}
