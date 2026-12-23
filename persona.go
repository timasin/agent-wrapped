package main

import (
	"fmt"
	"sort"
)

type Persona struct {
	Name, Why string
	Traits    []string
}

// Exact built-in labels only. Private tool identifiers never reach this map.
var toolPersonas = map[string]string{
	"Bash": "Terminal Pilot", "shell": "Terminal Pilot", "shell_command": "Terminal Pilot", "exec_command": "Terminal Pilot",
	"Grep": "Code Detective", "Glob": "Code Detective", "Read": "Code Detective",
	"Edit": "Patch Artist", "MultiEdit": "Patch Artist", "apply_patch": "Patch Artist", "Write": "Patch Artist",
	"Task": "Agent Conductor", "Agent": "Agent Conductor", "spawn_agent": "Agent Conductor",
}

type match struct {
	name, why string
	score     float64
}

// Interpolate between a minimum signal and a strong signal. Scores rank
// patterns within one report, never against other developers.
func profile(r Report) Persona {
	var matches []match
	add := func(name, why string, value, threshold, strong float64) {
		if value >= threshold {
			// Give a qualifying habit a head start over infrastructure effects.
			strength := min(1, (value-threshold)/(strong-threshold))
			weight := 1.0
			switch name {
			case "Cache Whisperer", "Context Hoarder":
				weight = .45
			case "Token Billionaire", "Output Factory":
				weight = .70
			case "Terminal Pilot", "Code Detective", "Patch Artist", "Agent Conductor":
				weight = .50
			}
			matches = append(matches, match{name, why, weight * (.4 + .6*strength)})
		}
	}
	events := float64(max(1, r.Events))
	sessions := float64(max(1, r.Sessions))
	total := float64(max(int64(1), r.Tokens()))
	inputs := float64(r.Input + r.CacheReads + r.CacheWrites)
	var night, early int
	for h, n := range r.Hours {
		if h >= 22 || h < 5 {
			night += n
		}
		if h >= 5 && h < 9 {
			early += n
		}
	}
	var window, peak int64
	first, last := -1, -1
	for i, n := range r.Daily {
		if n > 0 {
			if first < 0 {
				first = i
			}
			last = i
		}
		window += n
		if i >= 30 {
			window -= r.Daily[i-30]
		}
		peak = max(peak, window)
	}
	percent := func(name, label string, v, start, end float64) {
		add(name, fmt.Sprintf("%.0f%% %s", 100*v, label), v, start, end)
	}
	if r.Events >= 10 {
		percent("Midnight Operator", "of events at night", float64(night)/events, .4, .85)
		percent("Weekend Warrior", "of events on weekends", float64(r.WeekendEvents)/events, .45, .9)
		percent("Early Bird", "of events from 05–09", float64(early)/events, .4, .85)
		percent("Corporate Coder", "weekday 9–5 events", float64(r.OfficeEvents)/events, .8, 1)
		if last-first >= 30 {
			percent("Sprint Specialist", "of tokens in 30 days", float64(peak)/total, .5, .95)
		}
		if r.Months[11] == r.Tokens() && r.Tokens() > 0 {
			add("December Convert", "Only December activity recorded", float64(r.ActiveDays), 1, 15)
		}
		percent("AI Polygamist", "of tokens on the second agent", float64(min(r.Agents["Claude Code"], r.Agents["Codex"]))/total, .25, .5)
		if inputs > 0 {
			percent("Cache Whisperer", "of input from cache", float64(r.CacheReads)/inputs, .8, .99)
		}
		if r.Output > 0 {
			ratio := float64(r.Input+r.CacheWrites) / float64(r.Output)
			add("Context Hoarder", fmt.Sprintf("%.0f new input tokens per output token", ratio), ratio, 30, 120)
		}
		percent("Output Factory", "of tokens were output", float64(r.Output)/total, .4, .85)
		if r.ActiveDays >= 3 {
			rate := sessions / float64(r.ActiveDays)
			add("Tab Collector", fmt.Sprintf("%.1f sessions per active day", rate), rate, 5, 12)
			if rate <= 2 {
				percent("Deep Diver", "of sessions lasted 1h+", float64(r.DeepSessions)/sessions, .5, .95)
			}
		}
	}
	add("Token Billionaire", tokenLabel(r.Tokens())+" tokens", total, 1e9, 3e9)
	if r.LongSessions >= 2 {
		add("Marathon Coder", fmt.Sprintf("%d of %d sessions had a 6h+ run", r.LongSessions, r.Sessions), float64(r.LongSessions)/sessions, .1, .5)
	}
	add("Consistency Machine", fmt.Sprintf("%d active days", r.ActiveDays), float64(r.ActiveDays), 250, 365)
	if r.Sessions >= 500 {
		percent("Serial Starter", "of sessions under 15 min", float64(r.ShortSessions)/sessions, .5, 1)
	}
	if name := toolPersonas[r.MostUsedTool]; name != "" && r.ToolCalls >= 20 {
		percent(name, "of calls used "+r.MostUsedTool, float64(r.MostUsedToolCount)/float64(r.ToolCalls), .5, .9)
	}
	if len(matches) == 0 {
		if r.Events < 10 {
			return Persona{Name: "Explorer", Why: "Fewer than 10 usage events"}
		}
		// Describe measured cadence when no strong signal qualifies.
		if r.Sessions >= 3*r.ActiveDays {
			return Persona{Name: "Tab Collector", Why: "At least 3 sessions per active day"}
		}
		if r.ActiveDays >= 150 {
			return Persona{Name: "Consistency Machine", Why: fmt.Sprintf("%d active days", r.ActiveDays)}
		}
		return Persona{Name: "Explorer", Why: fmt.Sprintf("%d sessions across %d active days", r.Sessions, r.ActiveDays)}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	p := Persona{Name: matches[0].name, Why: matches[0].why}
	for _, m := range matches[1:min(3, len(matches))] {
		p.Traits = append(p.Traits, m.name)
	}
	return p
}
