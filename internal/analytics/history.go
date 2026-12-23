package analytics

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Supplemental dates can fill gaps in the calendar, never token totals.
// Call after transcript discovery so overlapping dates keep measured usage.
func (t *Tracker) LoadActivity(dir string) error {
	mark := func(day time.Time) {
		if day.Year() != t.Year {
			return
		}
		i := day.YearDay() - 1
		if t.Daily[i] == 0 && !t.HistoryOnly[i] {
			t.HistoryOnly[i] = true
			t.HistoryDays++
		}
	}
	var problems []error
	data, err := os.ReadFile(filepath.Join(dir, "stats-cache.json"))
	if err == nil {
		var cache struct {
			DailyActivity []struct {
				Date                                      string
				MessageCount, SessionCount, ToolCallCount int64
			}
			DailyModelTokens []struct {
				Date          string
				TokensByModel map[string]int64
			}
		}
		if json.Unmarshal(data, &cache) != nil {
			t.Skipped++
		} else {
			date := func(s string) {
				d, err := time.ParseInLocation(time.DateOnly, s, t.location)
				if err != nil {
					t.Skipped++
					return
				}
				mark(d)
			}
			for _, a := range cache.DailyActivity {
				if a.MessageCount > 0 || a.SessionCount > 0 || a.ToolCallCount > 0 {
					date(a.Date)
				}
			}
			for _, a := range cache.DailyModelTokens {
				for _, v := range a.TokensByModel {
					if v > 0 {
						date(a.Date)
						break
					}
				}
			}
		}
	} else if !os.IsNotExist(err) {
		problems = append(problems, err)
	}
	f, err := os.Open(filepath.Join(dir, "history.jsonl"))
	if err == nil {
		defer f.Close()
		s := bufio.NewScanner(f)
		s.Buffer(make([]byte, 65536), 64<<20)
		for s.Scan() {
			var e struct{ Timestamp int64 }
			if json.Unmarshal(s.Bytes(), &e) != nil || e.Timestamp <= 0 {
				t.Skipped++
				continue
			}
			mark(time.UnixMilli(e.Timestamp).In(t.location))
		}
		problems = append(problems, s.Err())
	} else if !os.IsNotExist(err) {
		problems = append(problems, err)
	}
	return errors.Join(problems...)
}
