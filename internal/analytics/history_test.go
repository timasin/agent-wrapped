package analytics

import (
	"os"
	"path/filepath"
	"testing"
)

func TestActivityCalendar(t *testing.T) {
	dir := t.TempDir()
	tr := utcTracker(2026)
	if err := tr.LoadActivity(dir); err != nil {
		t.Fatal(err)
	}
	tr.Daily[0] = 1
	tr.Input = 1
	files := map[string]string{
		"stats-cache.json": `{"dailyActivity":[{"date":"2026-01-01","messageCount":2},{"date":"2026-01-02","sessionCount":1},{"date":"2026-01-03","messageCount":0},{"date":"2025-01-02","messageCount":2}],"dailyModelTokens":[{"date":"2026-01-04","tokensByModel":{"test":999999}}]}`,
		"history.jsonl": `{"timestamp":1767312000000}
{"timestamp":1767571200000}
{"timestamp":1767571200000}
{"timestamp":1767225599999}
bad`,
	}
	for name, s := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := tr.LoadActivity(dir); err != nil {
		t.Fatal(err)
	}
	if tr.HistoryDays != 3 || !tr.HistoryOnly[1] || !tr.HistoryOnly[3] || !tr.HistoryOnly[4] || tr.Tokens() != 1 || tr.Skipped != 1 {
		t.Fatal(tr.HistoryDays, tr.Skipped)
	}
}
