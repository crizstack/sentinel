package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Sample struct {
	Time      time.Time
	Status    int
	LatencyMs int64
	Online    bool
	Event     string
}
type Monitor struct{ seen, online bool }

func (m *Monitor) check(url string) Sample {
	start := time.Now()
	c := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := c.Get(url)
	s := Sample{Time: start.UTC(), LatencyMs: time.Since(start).Milliseconds()}
	if err == nil {
		r.Body.Close()
		s.Status = r.StatusCode
		s.Online = r.StatusCode >= 200 && r.StatusCode < 300
	}
	if !s.Online && (!m.seen || m.online) {
		s.Event = "incident"
	}
	if s.Online && m.seen && !m.online {
		s.Event = "recovered"
	}
	m.seen = true
	m.online = s.Online
	return s
}
func main() {
	url := flag.String("url", "", "URL de saúde do seu serviço")
	every := flag.Duration("every", 10*time.Second, "intervalo")
	n := flag.Int("n", 1, "amostras, 0 para monitorar continuamente")
	flag.Parse()
	if *url == "" || *every < time.Second || *n < 0 {
		flag.Usage()
		os.Exit(2)
	}
	var m Monitor
	out := json.NewEncoder(os.Stdout)
	for i := 0; *n == 0 || i < *n; i++ {
		if i > 0 {
			time.Sleep(*every)
		}
		if err := out.Encode(m.check(*url)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
