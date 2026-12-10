package day08

import (
	"math"
	"strconv"
	"strings"

	"github.com/nicholaschiasson/adventofcode/utils"
)

func Part02(input string, _ ...any) string {
	var seed string
	var passwordStart int
	var passwordLength int
	var err error

	for line := range strings.SplitSeq(input, "\n") {
		parameter := strings.Split(line, ": ")
		switch parameter[0] {
		case "Seed":
			{
				seed = parameter[1]
			}
		case "Password start":
			{
				passwordStart, err = strconv.Atoi(parameter[1])
				utils.Check(err)
				passwordStart-- // 1-based indexing
				passwordStart += 100000000000000
			}
		case "Password length":
			{
				passwordLength, err = strconv.Atoi(parameter[1])
				utils.Check(err)
			}
		}
	}

	password := []byte{}
	for i := passwordStart; i < passwordStart+passwordLength; i++ {
		idx := i
		for idx >= len(seed) {
			idxAfterSeed := idx - len(seed)
			segment := int((math.Sqrt(float64(1+8*idxAfterSeed)) - 1) / 2)
			offset := idxAfterSeed - (segment * (segment + 1) / 2)
			idx = 2*segment - offset
		}
		password = append(password, seed[idx])
	}

	return string(password)
}
