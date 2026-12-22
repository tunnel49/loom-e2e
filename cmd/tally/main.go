// Command tally counts how often each line of its input occurs (spec tally).
package main

import (
	"os"

	"github.com/tunnel49/loom-e2e/internal/tally"
)

func main() {
	os.Exit(tally.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
