package cli

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSkillExamples(t *testing.T) {
	b, err := os.ReadFile("../../skills/go-flights/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "go-flights ") {
			continue
		}
		count++
		args := strings.Fields(line)[1:]
		// Preserve offsets and range lengths when the illustrative week ages out.
		var start time.Time
		for i, arg := range args {
			switch arg {
			case "-date", "-return", "-date-end":
				date, err := time.Parse(time.DateOnly, args[i+1])
				if err != nil {
					t.Fatal(line, err)
				}
				if start.IsZero() {
					start = date
				}
				args[i+1] = day(30 + int(date.Sub(start)/(24*time.Hour)))
			}
		}
		_, o, err := Parse(args, io.Discard)
		if err != nil || o.Output != "json" {
			t.Errorf("%s: %v", line, err)
		}
	}
	if count != 5 {
		t.Fatalf("found %d examples", count)
	}
}
