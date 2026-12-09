package day04

import (
	"fmt"
	"strings"
)

func Part02(input string, _ ...any) string {
	type Color struct {
		idx int
		col rune
	}

	barcode := strings.Join(strings.Split(input, "\n"), "")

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

	return fmt.Sprint(i)
}
