package main

import (
	"fmt"
	"strings"
)

func backspaceCompare(s string, t string) bool {
	iS, iT := len(s)-1, len(t)-1
	skipS, skipT := 0, 0
	for iS >= 0 || iT >= 0 {
		for iS >= 0 {
			if s[iS] == '#' {
				skipS++
				iS--
			} else if skipS > 0 {
				skipS--
				iS--
			} else {
				break
			}
		}

		for iT >= 0 {
			if t[iT] == '#' {
				skipT++
				iT--
			} else if skipT > 0 {
				skipT--
				iT--
			} else {
				break
			}
		}

		if iS >= 0 && iT >= 0 {
			if s[iS] != t[iT] {
				return false
			}
		} else if iS >= 0 || iT >= 0 {
			return false
		}

		iS--
		iT--
	}
	return true
}

func main() {
	type testCase struct {
		s, t string
	}
	testCases := []testCase{
		{"abc###", ""},
		{"x#y#z", "z"},
		{"hello##", "hel"},
		{"a##c", "#ac"},
		{"abc#d##", "ac"},
	}

	for idx, tc := range testCases {
		result := backspaceCompare(tc.s, tc.t)
		fmt.Printf("%d.\tInput s: \"%s\"\n", idx+1, tc.s)
		fmt.Printf("\tInput t: \"%s\"\n", tc.t)
		fmt.Printf("\tResult: %v\n", result)
		fmt.Println(strings.Repeat("-", 100))
	}
}
