package analytics

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Usage struct {
	Input  int64 `json:"input_tokens"`
	Output int64 `json:"output_tokens"`
	Read   int64 `json:"cache_read_input_tokens"`
	Write  int64 `json:"cache_creation_input_tokens"`
	Cached int64 `json:"cached_input_tokens"`
	Total  int64 `json:"total_tokens"`
}

type Event struct {
	Timestamp                  string
	Type, SessionID, RequestID string
	Message                    struct {
		ID      string
		Usage   *Usage
		Content json.RawMessage
	}
	Payload struct {
		Type, ID string
		CallID   string `json:"call_id"`
		Info     *struct {
			Last  *Usage `json:"last_token_usage"`
			Total *Usage `json:"total_token_usage"`
		}
	}
}

type Report struct {
	Year, Sessions, ActiveDays, Skipped                                               int
	Input, Output, CacheReads, CacheWrites                                            int64
	Agents                                                                            map[string]int64
	Months                                                                            [12]int64
	Hours                                                                             [24]int
	Events                                                                            int
	ToolCalls, WeekendEvents, OfficeEvents, ShortSessions, LongSessions, DeepSessions int
	PeakDay                                                                           string
	Daily                                                                             [366]int64
	MaxEvents, LongestMinutes                                                         int
	MaxSessionTokens                                                                  int64
}

func (r Report) Tokens() int64 { return r.Input + r.Output + r.CacheReads + r.CacheWrites }

type sessionStats struct {
	first, last time.Time
	events      int
	tokens      int64
}

type Tracker struct {
	Report
	days     map[string]int64
	sessions map[string]sessionStats
	seen     map[string]bool
}

func New(year int) *Tracker {
	return &Tracker{Report: Report{Year: year, Agents: map[string]int64{}}, days: map[string]int64{}, sessions: map[string]sessionStats{}, seen: map[string]bool{}}
}

func (t *Tracker) scan(reader io.Reader, agent, session string) error {
	s := bufio.NewScanner(reader)
	s.Buffer(make([]byte, 65536), 64<<20)
	for s.Scan() {
		var e Event
		if json.Unmarshal(s.Bytes(), &e) != nil {
			t.Skipped++
			continue
		}
		// Calls may occur without usage or in separate chunks of one message.
		if e.Type == "assistant" && agent == "Claude Code" || e.Type == "response_item" && agent == "Codex" {
			if stamp, err := time.Parse(time.RFC3339Nano, e.Timestamp); err == nil && stamp.UTC().Year() == t.Year {
				t.countCalls(e, agent)
			}
		}
		var u Usage
		var key string
		if agent == "Claude Code" {
			if e.Type != "assistant" || e.Message.Usage == nil {
				continue
			}
			u = *e.Message.Usage
			if e.SessionID != "" {
				session = e.SessionID
			}
			if e.Message.ID != "" {
				key = agent + ":" + e.Message.ID
			}
		} else {
			if e.Type == "session_meta" && e.Payload.ID != "" {
				session = e.Payload.ID
			}
			info := e.Payload.Info
			if e.Type != "event_msg" || e.Payload.Type != "token_count" || info == nil {
				continue
			}
			if info.Last == nil {
				t.Skipped++
				continue
			}
			u = *info.Last
			// Codex input already includes cache hits.
			u.Read = u.Cached
			u.Input -= u.Read
			if info.Total != nil && info.Total.Total > 0 {
				key = fmt.Sprintf("%s:%s:%d", agent, session, info.Total.Total)
			}
		}
		stamp, err := time.Parse(time.RFC3339Nano, e.Timestamp)
		if err != nil || u.Input < 0 || u.Output < 0 || u.Read < 0 || u.Write < 0 {
			t.Skipped++
			continue
		}
		stamp = stamp.UTC()
		if stamp.Year() != t.Year || t.seen[key] {
			continue
		}
		total := u.Input + u.Output + u.Read + u.Write
		if total == 0 {
			continue
		}
		if key != "" {
			t.seen[key] = true
		}
		id := agent + ":" + session
		stats := t.sessions[id]
		if stats.events == 0 || stamp.Before(stats.first) {
			stats.first = stamp
		}
		if stats.events == 0 || stamp.After(stats.last) {
			stats.last = stamp
		}
		t.adjustDurations(t.sessions[id], -1)
		stats.events++
		t.adjustDurations(stats, 1)
		stats.tokens += total
		t.sessions[id] = stats
		t.MaxEvents = max(t.MaxEvents, stats.events)
		t.MaxSessionTokens = max(t.MaxSessionTokens, stats.tokens)
		t.LongestMinutes = max(t.LongestMinutes, int(stats.last.Sub(stats.first)/time.Minute))
		t.Daily[stamp.YearDay()-1] += total
		t.Sessions = len(t.sessions)
		t.Events++
		if stamp.Weekday() == time.Saturday || stamp.Weekday() == time.Sunday {
			t.WeekendEvents++
		} else if stamp.Hour() >= 9 && stamp.Hour() < 17 {
			t.OfficeEvents++
		}
		t.Hours[stamp.Hour()]++
		t.Input += u.Input
		t.Output += u.Output
		t.CacheReads += u.Read
		t.CacheWrites += u.Write
		t.Agents[agent] += total
		t.Months[stamp.Month()-1] += total
		day := stamp.Format("2006-01-02")
		t.days[day] += total
		t.ActiveDays = len(t.days)
		if t.days[day] > t.days[t.PeakDay] || (t.days[day] == t.days[t.PeakDay] && day < t.PeakDay) {
			t.PeakDay = day
		}
	}
	return s.Err()
}

func (t *Tracker) Load(root, agent string, optional bool) error {
	if _, err := os.Stat(root); optional && os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return t.scan(f, agent, path)
	})
}

// Replace each session's contribution as its observed time span grows.
func (t *Tracker) adjustDurations(s sessionStats, delta int) {
	if s.events < 2 {
		return
	}
	span := s.last.Sub(s.first)
	if span < 15*time.Minute {
		t.ShortSessions += delta
	}
	if span >= time.Hour {
		t.DeepSessions += delta
	}
	if span >= 6*time.Hour {
		t.LongSessions += delta
	}
}

func (t *Tracker) countCalls(e Event, agent string) {
	count := func(id string) {
		if id != "" {
			key := "tool:" + agent + ":" + id
			if t.seen[key] {
				return
			}
			t.seen[key] = true
		}
		t.ToolCalls++
	}
	if agent == "Claude Code" {
		var blocks []struct{ Type, ID string }
		if json.Unmarshal(e.Message.Content, &blocks) == nil {
			for _, block := range blocks {
				if block.Type == "tool_use" {
					count(block.ID)
				}
			}
		}
		return
	}
	switch e.Payload.Type {
	case "function_call", "custom_tool_call":
		count(e.Payload.CallID)
	}
}
