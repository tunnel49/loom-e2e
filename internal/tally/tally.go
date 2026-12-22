// Package tally counts how often each line of an input occurs (spec tally).
package tally

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// Main runs the command with its arguments and standard streams, and returns its exit code.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	input, _ := io.ReadAll(stdin)
	counts := map[string]int{}
	var order []string
	for line := range strings.Lines(string(input)) {
		line = strings.TrimSuffix(line, "\n")
		if counts[line] == 0 {
			order = append(order, line)
		}
		counts[line]++
	}
	slices.SortStableFunc(order, func(a, b string) int { return counts[b] - counts[a] })
	for _, line := range order {
		fmt.Fprintf(stdout, "%d %s\n", counts[line], line)
	}
	return 0
}
