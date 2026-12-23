package main

import (
	"os/exec"
	"slices"
	"testing"
)

func TestPersonaDistribution(t *testing.T) {
	// Hold tool use constant while changing timing, context size and cache share.
	counts := map[string]int{}
	for _, hour := range []int{1, 7, 11, 18} {
		for _, share := range []int{12, 16, 20} {
			for _, ratio := range []int64{10, 40, 120, 266} {
				for _, cached := range []int64{0, 975, 995} {
					var r Report
					r.Events, r.ActiveDays, r.Sessions = 20, 20, 20
					r.ToolCalls, r.MostUsedToolCount, r.MostUsedTool = 20, 20, "Bash"
					r.Output = 20000
					r.CacheReads = ratio * 20 * cached
					r.Input = ratio*r.Output - r.CacheReads
					r.Hours[hour], r.Hours[19] = share, 20-share
					if hour == 11 {
						r.OfficeEvents = share
					}
					r.Months[5] = r.Tokens()
					p := profile(r)
					counts[p.Name]++
					if cached > 0 && (p.Name == "Context Hoarder" || slices.Contains(p.Traits, "Context Hoarder")) {
						t.Fatal(p)
					}
					if expected := map[int]string{1: "Midnight Operator", 7: "Early Bird", 11: "Corporate Coder"}[hour]; share == 20 && expected != "" && p.Name != expected {
						t.Errorf("want %s, got %v", expected, p)
					}
				}
			}
		}
	}
	t.Log(counts)
	if len(counts) < 4 || counts["Cache Whisperer"]+counts["Context Hoarder"] >= 72 {
		t.Error("cache or context dominates the grid")
	}
}

func TestToolProfiles(t *testing.T) {
	for tool, want := range map[string]string{"exec_command": "Terminal Pilot", "Read": "Code Detective", "Edit": "Patch Artist", "spawn_agent": "Agent Conductor", "Other": "Explorer"} {
		var r Report
		r.ToolCalls, r.MostUsedToolCount, r.MostUsedTool = 20, 10, tool
		if p := profile(r); p.Name != want {
			t.Error(tool, p)
		}
		r.ToolCalls = 19
		if profile(r).Name != "Explorer" {
			t.Error("small sample", tool)
		}
		r.ToolCalls = 21
		if profile(r).Name != "Explorer" {
			t.Error("minority", tool)
		}
	}
}

func TestCardCopy(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("requires Node")
	}
	src, err := assets.ReadFile("web/personas.js")
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", "-e", string(src)+`
 const assert=require("node:assert/strict");
 const styles=Object.values(personalities);
 assert.equal(styles.length,21);
 for(const key of ["goal","pixels"]) assert.equal(new Set(styles.map(s=>JSON.stringify(s[key]))).size,21);
 for(const Name of Object.keys(personalities)){
 const seen=new Set();
 for(let Events=10;Events<110;Events++){
 const a=selectCopy({Name,Events});
 assert.deepEqual(a,selectCopy({Name,Events}));
 assert.equal(a.caption.length,2);
 assert.equal(a.goal.split("/").length,2);
 seen.add(a.caption.join("/"));
 }
 assert.equal(seen.size,5,Name);
 }`).CombinedOutput()
	if err != nil {
		t.Fatalf("%v %s", err, out)
	}
}

func TestMarathonShare(t *testing.T) {
	var r Report
	r.Events, r.Sessions, r.ActiveDays, r.LongSessions = 2000, 200, 100, 8
	if p := profile(r); p.Name == "Marathon Coder" || slices.Contains(p.Traits, "Marathon Coder") {
		t.Fatal(p)
	}
	r.LongSessions = 100
	if p := profile(r); p.Name != "Marathon Coder" {
		t.Fatal(p)
	}
}
