package main

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalReports(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "wrapped")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	file := filepath.Join(dir, "private-project.jsonl")
	data := `{"type":"assistant","timestamp":"2026-03-04T00:00:00Z","sessionId":"private-session","message":{"content":"private-prompt","usage":{"input_tokens":1234}}}`
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"text", "json", "svg", "html"} {
		out, err := exec.Command(binary, "-year", "2026", "-claude", dir, "-format", format).Output()
		if err != nil || len(out) == 0 || strings.Contains(string(out), "private-") {
			t.Fatalf("invalid %s report, err=%v", format, err)
		}
		switch format {
		case "json":
			var r struct{ TotalTokens int64 }
			if json.Unmarshal(out, &r) != nil || r.TotalTokens != 1234 {
				t.Fatal("invalid JSON total")
			}
		case "svg":
			var svg struct {
				XMLName xml.Name `xml:"svg"`
			}
			if err := xml.Unmarshal(out, &svg); err != nil {
				t.Fatal(err)
			}
		}
	}
}
func TestPersonalities(t *testing.T) {
	cases := map[string]func(*Report){
		"Midnight Operator":   func(r *Report) { r.Hours[23] = 80 },
		"Early Bird":          func(r *Report) { r.Hours[6] = 50 },
		"Weekend Warrior":     func(r *Report) { r.WeekendEvents = 60 },
		"Corporate Coder":     func(r *Report) { r.OfficeEvents = 90 },
		"Sprint Specialist":   func(r *Report) { r.Daily[0] = 80; r.Daily[50] = 20 },
		"Token Billionaire":   func(r *Report) { r.Input = 1000000000; r.Output = 100000000 },
		"AI Polygamist":       func(r *Report) { r.Agents = map[string]int64{"Claude Code": 60, "Codex": 40} },
		"Context Hoarder":     func(r *Report) { r.Output = 1 },
		"Cache Whisperer":     func(r *Report) { r.CacheReads = 500 },
		"Consistency Machine": func(r *Report) { r.ActiveDays = 260; r.Sessions = 260 },
		"Tab Collector":       func(r *Report) { r.Sessions = 60 },
		"Serial Starter":      func(r *Report) { r.Sessions = 500; r.ShortSessions = 450; r.ActiveDays = 120 },
		"Deep Diver":          func(r *Report) { r.DeepSessions = 8 },
		"Output Factory":      func(r *Report) { r.Output = 150 },
		"December Convert":    func(r *Report) { r.Months[11] = 100 },
		"Marathon Coder":      func(r *Report) { r.LongSessions = 3 },
		"Explorer":            func(r *Report) { r.Events = 2 },
	}
	for want, setup := range cases {
		var r Report
		r.Input = 80
		r.Output = 20
		r.ActiveDays = 10
		r.Sessions = 10
		r.Events = 100
		setup(&r)
		if p := profile(r); p.Name != want || p.Why == "" {
			t.Errorf("%s: %+v", want, p)
		}
	}
	p := profile(Report{sample(2026)})
	if p.Name != "Midnight Operator" || len(p.Traits) != 2 {
		t.Fatal(p)
	}
}

func TestTokenLabel(t *testing.T) {
	for n, want := range map[int64]string{
		0: "0", 999: "999", 12345: "12.35 thousand", 999999: "1 million", 1000000: "1 million",
		6603673: "6.6 million", 999990000: "999.99 million", 999999999: "1 billion",
		1000000000: "1 billion", 1762338271: "1.76 billion", 1780000000: "1.78 billion", 1000000000000: "1 trillion",
	} {
		if got := tokenLabel(n); got != want {
			t.Errorf("%d: got %q want %q", n, got, want)
		}
	}
}

func TestCoverageNote(t *testing.T) {
	if !strings.Contains(coverageNote(false), "saved on this device") || !strings.Contains(coverageNote(true), "simulated") {
		t.Fatal("missing report coverage note")
	}
}
