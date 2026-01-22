package utils

import (
	"strconv"
	"strings"
)

// ParseFloat parses a string representation of a number to float64.
// It handles currency symbols and commas.
func ParseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")

	if s == "" {
		return 0.0
	}

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	return val
}
