package utils

import (
	"fmt"
	"testing"
)

type TestCase struct {
	Name, Input string
	Extra       []any
	Want        string
}

func RunTestCases(t *testing.T, aocFunc AocFunc, testCases []TestCase) {
	for i, tt := range testCases {
		t.Run(fmt.Sprintf("%v#%03v", tt.Name, i), func(t *testing.T) {
			ans := aocFunc(tt.Input, tt.Extra...)
			if ans != tt.Want {
				t.Errorf("got %s, want %s", ans, tt.Want)
			}
		})
	}
}
