package day12

import (
	"fmt"
	"strings"
)

func Part02(input string, _ ...any) string {
	lines := strings.Split(input, "\n")
	arrangements := 0
	for _, line := range lines {
		arrangements += RecordFromString(line).unfold().arrangements(0, 0)
	}
	return fmt.Sprint(arrangements)
}
