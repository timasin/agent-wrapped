package autopsy

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "events.jsonl")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestBoth(t *testing.T) {
	zone, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 4, 10, 12, 0, 0, 0, zone)
	s := newScan(now, 30)
	if s.start.UTC().Format(time.RFC3339) != "2026-03-11T23:00:00Z" {
		t.Fatal(s.start)
	}
	const claude = `{"timestamp":"2026-03-11T23:00:00Z","sessionId":"x","type":"assistant","cwd":"/private/backend","message":{"id":"a","model":"claude-sonnet-4-5-20250929","usage":{"input_tokens":1000000,"output_tokens":100000,"cache_read_input_tokens":1000000,"cache_creation_input_tokens":200000,"cache_creation":{"ephemeral_1h_input_tokens":100000}},"content":[{"type":"tool_use","id":"c1","name":"Read","input":{"path":"SECRET"}}]}}
`
	before := strings.Replace(claude, "23:00:00", "22:59:59", 1)
	after := strings.Replace(claude, "2026-03-11", "2026-04-11", 1)
	data := before + after + claude + claude + strings.Replace(claude, "c1", "c2", 1)
	if err := s.load(fixture(t, data), "claude", false); err != nil {
		t.Fatal(err)
	}
	const codex = `{"type":"session_meta","payload":{"id":"x","cwd":"/private/frontend"}}
{"type":"turn_context","payload":{"model":"gpt-5.3-codex"}}
{"timestamp":"2026-04-01T10:00:00Z","type":"response_item","payload":{"type":"message","role":"developer","content":[{"text":"12345678"}]}}
{"timestamp":"2026-04-01T10:00:00Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"text":"1234"}]}}
{"timestamp":"2026-04-01T10:00:00Z","type":"response_item","payload":{"type":"function_call_output","call_id":"c","output":"abcdefgh1234"}}
`
	const usageLine = `{"timestamp":"2026-04-01T10:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":100000,"cached_input_tokens":80000,"output_tokens":10000,"reasoning_output_tokens":4000},"total_token_usage":{"total_tokens":110000}}}}
`
	if err := s.load(fixture(t, codex+usageLine+usageLine), "codex", false); err != nil {
		t.Fatal(err)
	}
	r := s.finish()
	if r.Requests != 2 || r.Sessions != 2 || r.Tokens != 2410000 || r.CacheReads != 1080000 || r.Repeated != 1 || r.ToolResults != 3 || r.Conversation != 1 || r.SystemContext != 2 || r.Project != "backend" || r.MaxSessionUSD != 5.775 || math.Abs(r.EstimatedUSD-5.964) > 1e-8 {
		t.Fatalf("%+v", r)
	}
	if r.Tokens != r.Other+r.Conversation+r.ToolResults+r.SystemContext+r.Output {
		t.Fatal(r)
	}
	var out bytes.Buffer
	r.render(&out, false)
	if strings.Contains(out.String(), "SECRET") || strings.Contains(out.String(), "private") || !strings.Contains(out.String(), "$5.96") {
		t.Fatal(out.String())
	}
}
func TestLoopBoundaries(t *testing.T) {
	s := newScan(time.Now(), 30)
	st := &session{calls: map[[32]byte]bool{}}
	for i := 0; i < 6; i++ {
		if i == 4 {
			s.content(st, "a", "user", []byte(`"next"`))
		}
		input := `{"a":1,"b":2}`
		if i%2 == 0 {
			input = `{"b":2,"a":1}`
		}
		s.call(st, "a", fmt.Sprint(i), "exec_command", []byte(input))
		s.result(st, "a", fmt.Sprint(i), []byte(strings.Repeat("x", 16000+i)))
	}
	if s.Loops != 1 || s.Repeated != 5 || s.Oversized != 5 {
		t.Fatal(s.Report)
	}
}
func TestCommand(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", root)
	t.Setenv("CODEX_HOME", root)
	raw := `{"type":"event_msg","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":100,"cached_input_tokens":50,"output_tokens":10}}}}`
	path := fixture(t, "bad json\n"+raw+"\n"+strings.Replace(raw, "100", "-1", 1))
	for _, args := range [][]string{{"autopsy", "--format", "text", "--agent", "codex", "--codex", path}, {"compare", "--codex", path}} {
		var out bytes.Buffer
		if err := Run(args, &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "N/A") || !strings.Contains(out.String(), "0 of 1 requests priced") {
			t.Fatal(out.String())
		}
	}
	for _, args := range [][]string{{"autopsy"}, {"autopsy", "--days", "0"}, {"autopsy", "--agent", "claude", "--codex", path}} {
		if Run(args, &bytes.Buffer{}) == nil {
			t.Fatal(args)
		}
	}
}
