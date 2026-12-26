// Package autopsy summarizes saved coding-agent events without retaining prompt bodies.
package autopsy

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/timasin/agent-wrapped/internal/analytics"
)

type usage struct {
	analytics.Usage
	Creation struct {
		Short int64 `json:"ephemeral_5m_input_tokens"`
		Long  int64 `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
}
type block struct {
	Type, ID, Name, Text string
	Input, Content       json.RawMessage
	ToolID               string `json:"tool_use_id"`
}
type event struct {
	Type, Timestamp, SessionID, RequestID, Cwd, UUID, Subtype string
	Message                                                   struct {
		ID, Model string
		Usage     *usage
		Content   json.RawMessage
	}
	Payload struct {
		ID, Type, Model, Cwd, Name, Role  string
		Content, Output, Input, Arguments json.RawMessage
		CallID                            string `json:"call_id"`
		Info                              *struct {
			Model string
			Last  *usage `json:"last_token_usage"`
			Total *usage `json:"total_token_usage"`
		}
	}
}

type session struct {
	// Approximate visible input in bytes, reset at compaction boundaries.
	visible [3]int64
	calls   map[[32]byte]bool
	last    [32]byte
	streak  int
}
type scan struct {
	Report
	start, end               time.Time
	seen                     map[string]bool
	sessions                 map[string]*session
	sessionCost, projectCost map[string]float64
}

func newScan(now time.Time, days int) *scan {
	y, m, d := now.Date()
	return &scan{start: time.Date(y, m, d, 0, 0, 0, 0, now.Location()).AddDate(0, 0, 1-days), end: now,
		seen: map[string]bool{}, sessions: map[string]*session{}, sessionCost: map[string]float64{}, projectCost: map[string]float64{}}
}

func (s *scan) duplicate(key string) bool {
	if key == "" {
		return false
	}
	if s.seen[key] {
		return true
	}
	s.seen[key] = true
	return false
}

func (s *scan) load(root, agent string, optional bool) error {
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
		lines := bufio.NewScanner(f)
		lines.Buffer(make([]byte, 65536), 64<<20)
		id, model, cwd := path, "", ""
		for lines.Scan() {
			var e event
			if json.Unmarshal(lines.Bytes(), &e) != nil {
				s.Skipped++
				continue
			}
			p := e.Payload
			if agent == "codex" {
				if e.Type == "session_meta" {
					id = first(p.ID, path)
					model = p.Model
					cwd = p.Cwd
					continue
				}
				if e.Type == "turn_context" {
					model = first(p.Model, model)
					cwd = first(p.Cwd, cwd)
					continue
				}
				if e.Type != "event_msg" && e.Type != "response_item" && e.Type != "compacted" {
					continue
				}
			} else {
				if e.Type != "assistant" && e.Type != "user" && e.Type != "system" {
					continue
				}
				id = first(e.SessionID, id)
				cwd = first(e.Cwd, cwd)
			}
			stamp, err := time.Parse(time.RFC3339Nano, e.Timestamp)
			if err != nil {
				s.Skipped++
				continue
			}
			if stamp.Before(s.start) || stamp.After(s.end) {
				continue
			}
			sid := agent + ":" + id
			if e.UUID != "" && s.duplicate(sid+":event:"+e.UUID) {
				continue
			}
			st := s.sessions[sid]
			if st == nil {
				st = &session{calls: map[[32]byte]bool{}}
				s.sessions[sid] = st
			}
			if e.Subtype == "compact_boundary" || e.Type == "compacted" {
				st.visible = [3]int64{}
				st.streak = 0
				continue
			}
			if agent == "claude" {
				if e.Type == "assistant" && e.Message.Usage != nil {
					key := first(e.Message.ID, e.RequestID)
					if key == "" || !s.duplicate(sid+":request:"+key) {
						s.request(sid, cwd, e.Message.Model, *e.Message.Usage, st)
					}
				}
				s.content(st, sid, e.Type, e.Message.Content)
			} else if e.Type == "event_msg" && p.Type == "token_count" && p.Info != nil {
				if p.Info.Last == nil {
					s.Skipped++
					continue
				}
				if t := p.Info.Total; t != nil && t.Total > 0 && s.duplicate(fmt.Sprintf("%s:usage:%d", sid, t.Total)) {
					continue
				}
				u := *p.Info.Last
				u.Read = u.Cached
				u.Input -= u.Read
				s.request(sid, cwd, first(p.Info.Model, p.Model, model), u, st)
			} else if e.Type == "response_item" {
				switch p.Type {
				case "message":
					s.content(st, sid, p.Role, p.Content)
				case "function_call", "custom_tool_call":
					input := p.Arguments
					if len(input) == 0 {
						input = p.Input
					}
					s.call(st, sid, p.CallID, p.Name, input)
				case "function_call_output", "custom_tool_call_output":
					s.result(st, sid, p.CallID, p.Output)
				}
			}
		}
		return lines.Err()
	})
}

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func (s *scan) content(st *session, sid, role string, raw json.RawMessage) {
	if role == "assistant" { // Count tool blocks even on split assistant messages.
		if !bytes.Contains(raw, []byte("tool_use")) {
			return
		}
	}
	var parts []block
	if len(raw) == 0 {
		return
	}
	if raw[0] == '"' {
		parts = []block{{Text: plain(raw)}}
	} else if json.Unmarshal(raw, &parts) != nil {
		return
	}
	for _, b := range parts {
		switch b.Type {
		case "tool_result":
			s.result(st, sid, b.ToolID, b.Content)
		case "tool_use":
			s.call(st, sid, b.ID, b.Name, b.Input)
		default:
			if b.Text == "" {
				continue
			}
			switch role {
			case "user":
				st.streak = 0
				st.visible[1] += int64(len(b.Text))
			case "system", "developer":
				st.visible[2] += int64(len(b.Text))
			}
		}
	}
}

func plain(raw json.RawMessage) string {
	var v string
	if len(raw) > 0 && raw[0] == '"' && json.Unmarshal(raw, &v) == nil {
		return v
	}
	return string(raw)
}

func (s *scan) result(st *session, sid, id string, raw json.RawMessage) {
	if id != "" && s.duplicate(sid+":result:"+id) {
		return
	}
	n := int64(len(plain(raw)))
	if len(raw) > 0 && raw[0] == '[' {
		var parts []block
		if json.Unmarshal(raw, &parts) == nil {
			n = 0
			for _, part := range parts {
				n += int64(len(part.Text))
			}
		}
	}
	st.visible[0] += n
	if n > 16000 {
		s.Oversized++
	}
}

func (s *scan) call(st *session, sid, id, name string, input json.RawMessage) {
	if name == "" || id != "" && s.duplicate(sid+":call:"+id) {
		return
	}
	// Normalize JSON object key order, including string-encoded Codex arguments.
	arg := plain(input)
	var value any
	if json.Unmarshal([]byte(arg), &value) == nil {
		if b, err := json.Marshal(value); err == nil {
			arg = string(b)
		}
	}
	key := sha256.Sum256([]byte(name + "\x00" + arg))
	if st.calls[key] {
		s.Repeated++
	}
	st.calls[key] = true
	if st.last == key {
		st.streak++
	} else {
		st.last = key
		st.streak = 1
	}
	if st.streak == 3 {
		s.Loops++
	}
}
