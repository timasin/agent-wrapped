package autopsy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDashboard(t *testing.T) {
	r := Report{Agent: "Claude Code + Codex", Requests: 2, Unpriced: 1, Tokens: 500, Output: 100, Other: 400, Project: "<script>alert(1)</script>", EstimatedUSD: 12.34, Skipped: 1}
	var buf bytes.Buffer
	if err := r.html(&buf, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"1 of 2 requests", "Skipped records: 1", "80.0%", "width:80%", "&lt;script&gt;", "$12.34", "Print / Save PDF"} {
		if !strings.Contains(buf.String(), part) {
			t.Error("missing", part)
		}
	}
	for _, part := range []string{r.Project, "ZgotmplZ", "https://"} {
		if strings.Contains(buf.String(), part) {
			t.Error("unexpected", part)
		}
	}
}
func TestAutopsyFormats(t *testing.T) {
	path := fixture(t, `{"timestamp":"`+time.Now().UTC().Format(time.RFC3339)+`","type":"assistant","message":{"content":"PRIVATE_TEXT","usage":{"input_tokens":20,"output_tokens":5}}}`)
	t.Setenv("PATH", t.TempDir()) // Do not start a real browser during tests.
	for _, format := range []string{"", "html", "json", "text"} {
		args := []string{"autopsy", "--claude", path}
		if format != "" {
			args = append(args, "--format", format)
		}
		var out bytes.Buffer
		if err := Run(args, &out); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if strings.Contains(text, "PRIVATE_TEXT") {
			t.Fatal("unexpected message content")
		}
		if format == "" {
			_, name, ok := strings.Cut(text, "Local report ")
			if !ok || !strings.Contains(text, "TOKEN AUTOPSY") {
				t.Fatal("missing terminal report")
			}
			name = strings.TrimSpace(name)
			defer os.Remove(name)
			if filepath.Ext(name) != ".html" {
				t.Fatal("expected HTML")
			}
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			text = string(data)
		} else if strings.Contains(text, "Local report ") {
			t.Fatal("unexpected browser launch")
		}
		if format == "" || format == "html" {
			if !strings.HasPrefix(text, "<!doctype html>") || !strings.Contains(text, "No matching model prices") || strings.Contains(text, "PRIVATE_TEXT") {
				t.Fatal("invalid dashboard")
			}
		} else if strings.Contains(text, "<!doctype") {
			t.Fatal("unexpected HTML")
		}
	}
}
