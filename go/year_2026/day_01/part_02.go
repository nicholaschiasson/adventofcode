package day01

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nicholaschiasson/adventofcode/utils"
)

func Part02(input string, _ ...any) string {
	occurences := make(map[int]int)

	for _, line := range strings.Split(input, "\n") {
		num, e := strconv.Atoi(line)
		utils.Check(e)

		occurences[num]++
	}

	var tops [3]int

	for k := range occurences {
		for i, t := range tops {
			if t == 0 {
				tops[i] = k
				break
			}
			occ, top := occurences[k], occurences[t]
			if occ < top {
				k, tops[i] = t, k
			}
		}
	}

	return fmt.Sprint(tops[0] * tops[1] * tops[2])
}
