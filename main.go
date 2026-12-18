package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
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
	report := flag.String("report", "", "arquivo de amostras JSONL")
	history := flag.String("history", "", "acrescentar amostras ao arquivo")
	flag.Parse()
	if *report != "" {
		f, err := os.Open(*report)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		s, err := summarize(f)
		if err != nil {
			log.Fatal(err)
		}
		if err = json.NewEncoder(os.Stdout).Encode(s); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *url == "" || *every < time.Second || *n < 0 {
		flag.Usage()
		os.Exit(2)
	}
	var m Monitor
	out := json.NewEncoder(os.Stdout)
	var save *json.Encoder
	if *history != "" {
		f, err := os.OpenFile(*history, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		save = json.NewEncoder(f)
	}
	for i := 0; *n == 0 || i < *n; i++ {
		if i > 0 {
			time.Sleep(*every)
		}
		s := m.check(*url)
		if save != nil {
			if err := save.Encode(s); err != nil {
				log.Fatal(err)
			}
		}
		if err := out.Encode(s); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
