package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

type Summary struct {
	Samples         int
	Failures        int
	Incidents       int
	AvailabilityPct float64
	P50Ms           int64
	P95Ms           int64
}

func summarize(r io.Reader) (Summary, error) {
	var result Summary
	var delays []int64
	lines := bufio.NewScanner(r)
	down := false
	for lines.Scan() {
		var sample struct {
			Status    *int
			Online    *bool
			LatencyMs *int64
		}
		if err := json.Unmarshal(lines.Bytes(), &sample); err != nil || sample.Status == nil || sample.Online == nil || sample.LatencyMs == nil || *sample.LatencyMs < 0 || *sample.Online != (*sample.Status >= 200 && *sample.Status < 300) {
			return Summary{}, fmt.Errorf("amostra inválida na linha %d", result.Samples+1)
		}
		result.Samples++
		if !*sample.Online {
			if !down {
				result.Incidents++
			}
			result.Failures++
		} else {
			delays = append(delays, *sample.LatencyMs)
		}
		down = !*sample.Online
	}
	if err := lines.Err(); err != nil {
		return Summary{}, err
	}
	if result.Samples == 0 {
		return Summary{}, errors.New("histórico vazio")
	}
	result.AvailabilityPct = 100 * float64(len(delays)) / float64(result.Samples)
	if len(delays) > 0 {
		sort.Slice(delays, func(i, j int) bool { return delays[i] < delays[j] })
		result.P50Ms = delays[(len(delays)*50-1)/100]
		result.P95Ms = delays[(len(delays)*95-1)/100]
	}
	return result, nil
}
