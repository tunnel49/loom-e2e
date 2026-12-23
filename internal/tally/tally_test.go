package tally_test

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/tunnel49/loom-e2e/internal/tally"
)

// result is what one run of tally left behind.
type result struct {
	stdout, stderr string
	code           int
}

// run calls tally in-process, as the command does.
func run(stdin io.Reader, args ...string) result {
	var stdout, stderr strings.Builder
	code := tally.Main(args, stdin, &stdout, &stderr)
	return result{stdout.String(), stderr.String(), code}
}

// expect checks a run that succeeds: it prints want, and nothing on standard error.
func expect(t *testing.T, input, want string) {
	t.Helper()
	if got := run(strings.NewReader(input)); got != (result{stdout: want}) {
		t.Errorf("tally with input %q:\n got %+v\nwant %+v", input, got, result{stdout: want})
	}
}

// Scenario: Empty input
func TestEmptyInput(t *testing.T) {
	expect(t, "", "")
}

// Scenario: Repeated lines are counted together
func TestRepeatedLinesAreCountedTogether(t *testing.T) {
	expect(t, "warp\nweft\nwarp\n", "2 warp\n1 weft\n")
}

// Scenario: The last line has no line ending
func TestLastLineHasNoLineEnding(t *testing.T) {
	expect(t, "warp\nwarp", "2 warp\n")
}

// Scenario: Different counts
func TestDifferentCounts(t *testing.T) {
	expect(t, "reed\nweft\nweft\n", "2 weft\n1 reed\n")
}

// Scenario: Equal counts
func TestEqualCounts(t *testing.T) {
	expect(t, "weft\nreed\nwarp\n", "1 reed\n1 warp\n1 weft\n")
}

// Scenario: Only the most frequent lines
func TestOnlyTheMostFrequentLines(t *testing.T) {
	got := run(strings.NewReader("reed\nweft\nwarp\nweft\nwarp\nwarp\n"), "--top", "2")
	if want := (result{stdout: "3 warp\n2 weft\n"}); got != want {
		t.Errorf("tally --top 2:\n got %+v\nwant %+v", got, want)
	}
}

// Scenario: Only lines that occur often enough
func TestOnlyLinesThatOccurOftenEnough(t *testing.T) {
	got := run(strings.NewReader("reed\nweft\nwarp\nweft\nwarp\nwarp\n"), "--min", "2")
	if want := (result{stdout: "3 warp\n2 weft\n"}); got != want {
		t.Errorf("tally --min 2:\n got %+v\nwant %+v", got, want)
	}
}

// Scenario: The rarest lines first
func TestTheRarestLinesFirst(t *testing.T) {
	got := run(strings.NewReader("reed\nweft\nwarp\nweft\nwarp\nwarp\n"), "--reverse")
	if want := (result{stdout: "1 reed\n2 weft\n3 warp\n"}); got != want {
		t.Errorf("tally --reverse:\n got %+v\nwant %+v", got, want)
	}
}

// Scenario: An argument is given
func TestAnArgumentIsGiven(t *testing.T) {
	got := run(strings.NewReader("warp\n"), "--loud")
	if got.stdout != "" || !strings.Contains(got.stderr, "--loud") || got.code != 2 {
		t.Errorf("tally --loud: got %+v, want no counts, --loud on standard error and code 2", got)
	}
}

// Scenario: The input can't be read
func TestInputCannotBeRead(t *testing.T) {
	broken := io.MultiReader(strings.NewReader("warp\n"), iotest.ErrReader(errors.New("disk on fire")))
	got := run(broken)
	if got.stdout != "" || !strings.Contains(got.stderr, "disk on fire") || got.code != 1 {
		t.Errorf("tally with a broken input: got %+v, want no counts, the reason on standard error and code 1", got)
	}
}

// failingWriter is an output that can't be written to.
type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

// Scenario: The output can't be written
func TestOutputCannotBeWritten(t *testing.T) {
	var stderr strings.Builder
	code := tally.Main(nil, strings.NewReader("warp\n"), failingWriter{errors.New("no space left")}, &stderr)
	if !strings.Contains(stderr.String(), "no space left") || code != 1 {
		t.Errorf("tally with a broken output: got code %d and %q, want code 1 and the reason", code, stderr.String())
	}
}

// Scenario: Lines that differ in case
func TestLinesThatDifferInCase(t *testing.T) {
	got := run(strings.NewReader("weft\nWarp\nwarp\nWARP\n"), "--ignore-case")
	if want := (result{stdout: "3 Warp\n1 weft\n"}); got != want {
		t.Errorf("tally --ignore-case:\n got %+v\nwant %+v", got, want)
	}
}

// Scenario: Joined counts and `--min`
func TestJoinedCountsAndMin(t *testing.T) {
	got := run(strings.NewReader("Reed\nweft\nreed\n"), "--ignore-case", "--min", "2")
	if want := (result{stdout: "2 Reed\n"}); got != want {
		t.Errorf("tally --ignore-case --min 2:\n got %+v\nwant %+v", got, want)
	}
}
