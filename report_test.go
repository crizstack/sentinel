package main

import (
	"os"
	"strings"
	"testing"
)

func TestSummary(t *testing.T) {
	f, err := os.Open("example.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s, err := summarize(f)
	if err != nil || s != (Summary{Samples: 5, Failures: 2, Incidents: 1, AvailabilityPct: 60, P50Ms: 25, P95Ms: 80}) {
		t.Fatal(s, err)
	}
	for _, bad := range []string{"", "{}", "abc", `{"Status":200,"Online":false,"LatencyMs":3}`} {
		if _, err := summarize(strings.NewReader(bad)); err == nil {
			t.Fatal(bad)
		}
	}
}
