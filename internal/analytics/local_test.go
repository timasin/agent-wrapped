package analytics

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

func utcTracker(year int) *Tracker {
	tr := New(year)
	tr.location = time.UTC
	return tr
}

func TestLocalCalendar(t *testing.T) {
	tr := New(2026)
	if tr.location != time.Local {
		t.Fatal("expected system location")
	}
	zone, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	tr.location = zone
	var logs strings.Builder
	for _, stamp := range []string{"2025-12-31T23:30:00Z", "2026-03-29T00:30:00Z", "2026-03-29T01:30:00Z", "2026-07-03T22:30:00Z", "2026-12-31T23:30:00Z"} {
		fmt.Fprintf(&logs, `{"type":"assistant","timestamp":"%s","sessionId":"%s","message":{"content":[{"type":"tool_use","name":"Read"}],"usage":{"input_tokens":1}}}`+"\n", stamp, stamp[:10])
	}
	if err := tr.scan(strings.NewReader(logs.String()), "Claude Code", "log"); err != nil {
		t.Fatal(err)
	}
	if tr.Events != 4 || tr.ToolCalls != 4 || tr.PeakDay != "2026-03-29" || tr.Months[0] != 1 || tr.Months[11] != 0 || tr.Daily[0] != 1 || tr.WeekendEvents != 3 || tr.Hours[0] != 2 || tr.Hours[1] != 1 || tr.Hours[3] != 1 || tr.LongestMinutes != 60 {
		t.Fatal(tr.Report)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "history.jsonl"), []byte(`{"timestamp":1767225599999}`), 0600); err != nil {
		t.Fatal(err)
	}
	history := New(2026)
	history.location = zone
	if err := history.LoadActivity(dir); err != nil || !history.HistoryOnly[0] {
		t.Fatal("missing local New Year activity", err)
	}
}
