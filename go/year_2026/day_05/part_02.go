package day05

import "fmt"

func Part02(input string, _ ...any) string {
	buttons := ParseButtons(input)

	seen := map[int]struct{}{}
	queue := [][2]int{{0, 0}}

	for len(queue) > 0 {
		depth := queue[0][0]
		next := queue[0][1]
		queue = queue[1:]
		seen[next] = struct{}{}
		for _, button := range buttons {
			v := button.operate(next)
			if _, ok := seen[v]; !ok && v/10000 == 0 {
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
