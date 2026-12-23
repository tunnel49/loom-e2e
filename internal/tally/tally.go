// Package tally counts how often each line of an input occurs (spec tally).
package tally

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Main runs the command with its arguments and standard streams, and returns its exit code.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	top := -1 // no limit
	min := 0  // no lowest count
	fold := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--ignore-case":
			fold = true
		case "--top", "--min":
			name := args[i]
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "tally: %s needs a number\n", name)
				return 2
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				fmt.Fprintf(stderr, "tally: %s needs a non-negative number, got %s\n", name, args[i])
				return 2
			}
			if name == "--top" {
				top = n
			} else {
				min = n
			}
		default:
			fmt.Fprintf(stderr, "tally: takes no arguments except --top N, --min N or --ignore-case, got %s\n", strings.Join(args, " "))
			return 2
		}
	}
	input, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "tally: reading the input: %v\n", err)
		return 1
	}
	if _, err := io.WriteString(stdout, report(count(string(input), fold), top, min)); err != nil {
		fmt.Fprintf(stderr, "tally: writing the counts: %v\n", err)
		return 1
	}
	return 0
}

// count returns how often each distinct line of text occurs.
// With fold, lines that differ only in case count as one, under the spelling that came first.
func count(text string, fold bool) map[string]int {
	counts := map[string]int{}
	first := map[string]string{}
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		if fold {
			key := strings.ToLower(line)
			if f, ok := first[key]; ok {
				line = f
			} else {
				first[key] = line
			}
		}
		counts[line]++
	}
	return counts
}

// report lists the counted lines, the most frequent first and equal counts in byte order.
// A top of zero or more limits the list to that many lines; lines that occur fewer than min times are left out.
func report(counts map[string]int, top, min int) string {
	lines := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	lines = slices.DeleteFunc(lines, func(l string) bool { return counts[l] < min })
	if top >= 0 && top < len(lines) {
		lines = lines[:top]
	}
	var out strings.Builder
	for _, line := range lines {
		fmt.Fprintf(&out, "%d %s\n", counts[line], line)
	}
	return out.String()
}
