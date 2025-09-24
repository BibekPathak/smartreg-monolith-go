package stringutils

import "strings"

// returns slice of strings that lie between the start and end markers
func SubstringsBetween(s, start, end string) []string {
	substrings := make([]string, 0)

	for {
		i := strings.Index(s, start)
		if i == -1 {
			break
		}
		s = s[i+len(start):]
		j := strings.Index(s, end)
		if j == -1 {
			break
		}
		substrings = append(substrings, s[:j])
		s = s[j+len(end):]
	}

	return substrings
}
