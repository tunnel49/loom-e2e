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
	reverse := false
	if len(args) == 1 && args[0] == "--version" {
		_, err := io.WriteString(stdout, "tally 0.1.0\n")
		if err != nil {
			fmt.Fprintf(stderr, "tally: writing the version: %v\n", err)
			return 1
		}
		return 0
	}
	if len(args) == 2 && args[0] == "--top" {
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 0 {
			fmt.Fprintf(stderr, "tally: --top needs a non-negative number, got %s\n", args[1])
			return 2
		}
		top = n
	} else if len(args) == 2 && args[0] == "--min" {
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 0 {
			fmt.Fprintf(stderr, "tally: --min needs a non-negative number, got %s\n", args[1])
			return 2
		}
		min = n
	} else if len(args) == 1 && args[0] == "--reverse" {
		reverse = true
	} else if len(args) > 0 {
		fmt.Fprintf(stderr, "tally: takes no arguments except --top N, --min N or --reverse, got %s\n", strings.Join(args, " "))
		return 2
	}
	input, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "tally: reading the input: %v\n", err)
		return 1
	}
	if _, err := io.WriteString(stdout, report(count(string(input)), top, min, reverse)); err != nil {
		fmt.Fprintf(stderr, "tally: writing the counts: %v\n", err)
		return 1
	}
	return 0
}

// count returns how often each distinct line of text occurs.
func count(text string) map[string]int {
	counts := map[string]int{}
	for line := range strings.Lines(text) {
		counts[strings.TrimSuffix(line, "\n")]++
	}
	return counts
}

// report lists the counted lines, the most frequent first and equal counts in byte order.
// With reverse, the least frequent come first; equal counts stay in byte order.
// A top of zero or more limits the list to that many lines; lines that occur fewer than min times are left out.
func report(counts map[string]int, top, min int, reverse bool) string {
	lines := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		byCount := cmp.Compare(counts[b], counts[a])
		if reverse {
			byCount = -byCount
		}
		return cmp.Or(byCount, cmp.Compare(a, b))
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
