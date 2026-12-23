package analytics

import (
	"fmt"
	"strings"
	"testing"
)

func TestClaude(t *testing.T) {
	tr := utcTracker(2026)
	line := `{"type":"assistant","timestamp":"2026-01-01T01:00:00+01:00","sessionId":"s","message":{"id":"m","usage":{"input_tokens":10,"cache_read_input_tokens":23,"cache_creation_input_tokens":4,"output_tokens":5}}}` + "\n"
	for _, file := range []string{"original", "copy"} {
		if err := tr.scan(strings.NewReader(line), "Claude Code", file); err != nil {
			t.Fatal(err)
		}
	}
	if tr.Tokens() != 42 || tr.Months[0] != 42 || tr.Sessions != 1 || tr.PeakDay != "2026-01-01" || tr.CacheWrites != 4 {
		t.Fatal(tr.Report)
	}
}

func TestCodex(t *testing.T) {
	tr := utcTracker(2026)
	line := `{"type":"event_msg","timestamp":"2026-12-01T00:00:00Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":100,"cached_input_tokens":80,"output_tokens":7,"reasoning_output_tokens":4},"total_token_usage":{"total_tokens":999}}}}` + "\n"
	data := "broken\n" + line + line + strings.Replace(line, "999", "1106", 1)
	if err := tr.scan(strings.NewReader(data), "Codex", "a"); err != nil {
		t.Fatal(err)
	}
	if tr.Tokens() != 214 || tr.Input != 40 || tr.CacheReads != 160 || tr.ActiveDays != 1 || tr.Skipped != 1 || tr.Months[11] != 214 {
		t.Fatal(tr.Report)
	}
}

func TestYearBoundary(t *testing.T) {
	tr := utcTracker(2026)
	data := `{"type":"assistant","timestamp":"2026-01-01T00:01:00+01:00","message":{"usage":{"input_tokens":100}}}`
	if err := tr.scan(strings.NewReader(data), "Claude Code", "a"); err != nil {
		t.Fatal(err)
	}
	if tr.Tokens() != 0 || tr.Skipped != 0 {
		t.Fatal(tr.Report)
	}
}

func TestSessionRecords(t *testing.T) {
	tr := utcTracker(2024)
	line := `{"type":"assistant","timestamp":"2024-12-31T23:15:00Z","sessionId":"a","message":{"usage":{"input_tokens":11}}}` + "\n"
	if err := tr.scan(strings.NewReader(line+strings.Replace(line, "23:15", "21:00", 1)), "Claude Code", "log"); err != nil {
		t.Fatal(err)
	}
	if tr.Daily[365] != 22 || tr.MaxSessionTokens != 22 || tr.MaxEvents != 2 || tr.LongestMinutes != 135 {
		t.Fatal(tr.Report)
	}
}

func TestToolCalls(t *testing.T) {
	tr := utcTracker(2026)
	claude := `{"timestamp":"2026-03-01T00:00:00Z","type":"assistant","message":{"content":[{"type":"tool_use","id":"a"},{"type":"tool_use","id":"b"},{"type":"tool_result"}]}}` + "\n"
	codex := `{"timestamp":"2026-03-01T00:00:00Z","type":"response_item","payload":{"type":"function_call","call_id":"c"}}` + "\n"
	if err := tr.scan(strings.NewReader(claude+claude), "Claude Code", "x"); err != nil {
		t.Fatal(err)
	}
	if err := tr.scan(strings.NewReader(codex+codex+strings.Replace(codex, "function_call", "function_call_output", 1)+strings.Replace(codex, "2026", "2025", 1)+strings.NewReplacer("function_call", "custom_tool_call", `"c"`, `"d"`).Replace(codex)), "Codex", "x"); err != nil {
		t.Fatal(err)
	}
	if tr.ToolCalls != 4 || tr.Events != 0 {
		t.Fatal(tr.Report)
	}
}

func TestSessionDurationBuckets(t *testing.T) {
	tr := utcTracker(2026)
	line := `{"timestamp":"2026-01-03T00:00:00Z","type":"assistant","message":{"usage":{"input_tokens":10}}}` + "\n"
	if err := tr.scan(strings.NewReader(line+line+strings.Replace(line, "00:00:00", "07:00:00", 1)), "Claude Code", "x"); err != nil {
		t.Fatal(err)
	}
	if tr.ShortSessions != 0 || tr.LongSessions != 0 || tr.DeepSessions != 0 || tr.LongestMinutes != 420 || tr.WeekendEvents != 3 {
		t.Fatal(tr.Report)
	}
}

func TestMostUsedTool(t *testing.T) {
	tr := utcTracker(2026)
	scan := func(agent, record string) {
		t.Helper()
		if err := tr.scan(strings.NewReader(record+"\n"), agent, "file"); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string, n, total int) {
		t.Helper()
		if tr.MostUsedTool != name || tr.MostUsedToolCount != n || tr.ToolCalls != total {
			t.Fatalf("got %q x%d of %d", tr.MostUsedTool, tr.MostUsedToolCount, tr.ToolCalls)
		}
	}
	check("", 0, 0)
	scan("Claude Code", `{"timestamp":"2026-02-01T00:00:00Z","type":"assistant","message":{"content":[{"type":"tool_use","id":"a","name":"Read"},{"type":"tool_use","id":"b","name":"Bash"},{"type":"tool_use","id":"a","name":"Read"},{"type":"tool_use","id":"c"}]}}`)
	check("Bash", 1, 3)
	call := `{"timestamp":"2026-01-03T00:00:00Z","type":"response_item","payload":{"type":"function_call","name":"exec_command","call_id":"a"}}`
	scan("Codex", call)
	scan("Codex", call)
	scan("Codex", strings.Replace(call, "2026", "2025", 1))
	check("Bash", 1, 4)
	scan("Codex", strings.Replace(call, `"a"`, `"b"`, 1))
	check("exec_command", 2, 5)
	custom := strings.NewReplacer("function_call", "custom_tool_call", "exec_command", "mcp__private__tool", `"a"`, `""`).Replace(call)
	scan("Codex", custom)
	scan("Codex", strings.Replace(custom, "private", "other", 1))
	check("exec_command", 2, 7)
	scan("Codex", custom)
	scan("Codex", custom)
	check("MCP tool", 3, 9)
}

func TestModelPodium(t *testing.T) {
	tr := utcTracker(2026)
	line := `{"type":"assistant","timestamp":"2026-03-04T00:00:00Z","message":{"id":"m","model":"claude-sonnet-4-5-20250929","usage":{"input_tokens":10,"cache_read_input_tokens":30,"cache_creation_input_tokens":4,"output_tokens":6}}}` + "\n"
	if err := tr.scan(strings.NewReader(line+line), "Claude Code", "x"); err != nil {
		t.Fatal(err)
	}
	context := `{"type":"turn_context","payload":{"model":"gpt-5.3-codex"}}` + "\n"
	usage := `{"timestamp":"2026-04-04T00:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":48,"cached_input_tokens":30,"output_tokens":2}}}}` + "\n"
	log := context + usage + strings.Replace(context, "gpt-5.3-codex", "private-project", 1) + usage + strings.Replace(usage, `"info":{`, `"info":{"model":"gpt-5-mini",`, 1)
	if err := tr.scan(strings.NewReader(log), "Codex", "x"); err != nil {
		t.Fatal(err)
	}
	if err := tr.scan(strings.NewReader(usage), "Codex", "y"); err != nil {
		t.Fatal(err)
	}
	p := tr.Podium()
	if len(p) != 3 || p[0].Name != "claude-sonnet-4-5-20250929" || p[1].Name != "gpt-5-mini" || p[2].Name != "gpt-5.3-codex" || p[0].Tokens != 50 || tr.UnattributedTokens != 100 || tr.Tokens() != 250 {
		t.Fatal(p, tr.Report)
	}
	tr.Models["gpt-5"] = 80
	if p = tr.Podium(); len(p) != 3 || p[0].Name != "gpt-5" {
		t.Fatal(p)
	}
}

func TestSustainedRun(t *testing.T) {
	tr := utcTracker(2026)
	add := func(i int) {
		line := fmt.Sprintf(`{"timestamp":"2026-01-03T%02d:%02d:00Z","type":"assistant","message":{"usage":{"input_tokens":10}}}`, i/60, i%60)
		if err := tr.scan(strings.NewReader(line), "Claude Code", "x"); err != nil {
			t.Fatal(err)
		}
	}
	for i := 360; i >= 0; i -= 30 {
		if i != 180 {
			add(i)
		}
	}
	if tr.LongSessions != 0 || tr.DeepSessions != 1 || tr.sessions["Claude Code:x"].longest.Minutes() != 150 {
		t.Fatal(tr.Report)
	}
	add(180)
	add(391)
	if tr.LongSessions != 1 || tr.DeepSessions != 1 || tr.sessions["Claude Code:x"].longest.Minutes() != 360 || tr.Sessions != 1 {
		t.Fatal(tr.Report)
	}
}
