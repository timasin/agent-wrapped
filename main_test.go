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

func TestPersonaRules(t *testing.T) {
	var r Report
	for _, tc := range []struct {
		events, night, days, sessions int
		want                          string
	}{
		{9, 9, 1, 1, "Explorer"},
		{10, 5, 4, 10, "Night Owl"},
		{200, 20, 150, 161, "Steady Builder"},
		{100, 25, 10, 30, "Multitasker"},
		{100, 25, 10, 29, "Focused Builder"},
	} {
		r.Events, r.Hours[23], r.ActiveDays, r.Sessions = tc.events, tc.night, tc.days, tc.sessions
		if name, _ := profile(r); name != tc.want {
			t.Errorf("got %s, want %s", name, tc.want)
		}
	}
}
