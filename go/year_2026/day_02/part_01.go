package day02

func Part01(input string) int {
	colors := [...]rune{'r', 'o', 'y', 'g', 'b', 'v'}

	distances := map[rune]map[rune]int{}
	for i, c := range colors {
		distances[c] = map[rune]int{}
		for j := 1; j <= len(colors); j++ {
			color := colors[(i+j)%len(colors)]
			distances[c][color] = j
		}
	}

	distance := 0

	for _, nextColor := range input {
		color := colors[distance%len(colors)]
		distance += distances[color][nextColor]
	}

	return distance
}
