package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"testing"
)

func TestSkillDownload(t *testing.T) {
	z, err := zip.OpenReader("agent-wrapped-skill.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	names := []string{"agent-wrapped/SKILL.md", "agent-wrapped/agents/openai.yaml", "agent-wrapped/scripts/recap.py", "agent-wrapped/scripts/cards.html"}
	if len(z.File) != len(names) {
		t.Fatal("unexpected files in skill ZIP")
	}
	for _, name := range names {
		source, err := os.ReadFile("skills/" + name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := z.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(f)
		f.Close()
		if err != nil || !bytes.Equal(got, source) {
			t.Fatalf("regenerate %s with python3 scripts/package-skill.py", name)
		}
	}
}
