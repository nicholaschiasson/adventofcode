package day08

import (
	"strconv"
	"strings"

	"github.com/nicholaschiasson/adventofcode/utils"
)

func extendString(seed string, step int) string {
	extension := []rune(seed[step-1 : step+step-1])
	for i, j := 0, len(extension)-1; i < j; i, j = i+1, j-1 {
		extension[i], extension[j] = extension[j], extension[i]
	}
	return seed + string(extension)
}

func Part01(input string, _ ...any) string {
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
			}
		case "Password length":
			{
				passwordLength, err = strconv.Atoi(parameter[1])
				utils.Check(err)
			}
		}
	}

	for i := 0; len(seed) < passwordStart+passwordLength; i++ {
		seed = extendString(seed, i+1)
	}

	return seed[passwordStart : passwordStart+passwordLength]
}
