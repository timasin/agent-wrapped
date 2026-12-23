package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"github.com/timasin/agent-wrapped/internal/analytics"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed web/*
var assets embed.FS

func sample(year int) analytics.Report {
	r := analytics.Report{Year: year, Sessions: 1847, Agents: map[string]int64{}, Hours: [24]int{950, 1800, 900, 450, 230, 130, 45, 80, 120, 350, 240, 350, 150, 240, 260, 280, 300, 330, 240, 150, 160, 300, 700, 860}, LongestMinutes: 462, MaxEvents: 47, MaxSessionTokens: 45000000}
	for _, n := range r.Hours {
		r.Events += n
	}
	var peak int64
	for i := 0; i < 365; i++ {
		d := time.Date(year, 1, 1+i, 0, 0, 0, 0, time.UTC)
		n := int64((i*37 + i*i*13) % 97)
		if n < 28 {
			continue
		}
		if d.Month() == time.November {
			n *= 3
		}
		r.ActiveDays++
		r.Daily[i] = n
		r.Input += n
		if n > peak {
			peak = n
			r.PeakDay = d.Format("2006-01-02")
		}
	}
	const target = 1240000000
	var sum int64
	for i, n := range r.Daily {
		v := n * target / r.Input
		r.Daily[i] = v
		sum += v
		r.Months[time.Date(year, 1, 1+i, 0, 0, 0, 0, time.UTC).Month()-1] += v
	}
	r.Daily[1] += target - sum
	r.Months[0] += target - sum
	r.Input = target
	total := r.Input
	r.CacheReads = total / 2
	r.CacheWrites = total / 10
	r.Output = total / 8
	r.Input -= r.CacheReads + r.CacheWrites + r.Output
	r.Agents["Claude Code"] = total * 3 / 5
	r.Agents["Codex"] = total * 2 / 5
	return r
}

func profile(r Report) (string, string) {
	var night int
	for h, v := range r.Hours {
		if h >= 22 || h < 6 {
			night += v
		}
	}
	switch {
	case r.Events < 10:
		return "Explorer", "Fewer than 10 usage events were recorded."
	case night*2 >= r.Events:
		return "Night Owl", "At least half your usage events fell between 22:00 and 06:00 UTC."
	case r.ActiveDays >= 150:
		return "Steady Builder", "You worked with coding agents on at least 150 days."
	case r.Sessions >= 3*r.ActiveDays:
		return "Multitasker", "You averaged at least three sessions per active day."
	default:
		return "Focused Builder", "You averaged fewer than three sessions per active day."
	}
}

func show(r Report, open, demo bool, cost, savings int) error {
	if demo {
		cost, savings = 4827, 1240
	}
	name, why := profile(r)
	data, err := json.Marshal(struct {
		Report
		Name, Why     string
		Demo          bool
		Cost, Savings int
	}{r, name, why, demo, cost, savings})
	if err != nil {
		return err
	}
	page, err := assets.ReadFile("web/index.html")
	if err != nil {
		return err
	}
	html := string(page)
	for _, file := range []string{"styles.css", "app.js"} {
		b, err := assets.ReadFile("web/" + file)
		if err != nil {
			return err
		}
		html = strings.ReplaceAll(html, "@@"+file+"@@", string(b))
	}
	html = strings.ReplaceAll(html, "@@data@@", string(data))
	if !open {
		_, err = fmt.Print(html)
		return err
	}
	f, err := os.CreateTemp("", "agent-wrapped-*.html")
	if err != nil {
		return err
	}
	_, err = f.WriteString(html)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	path, err := filepath.Abs(f.Name())
	if err != nil {
		return err
	}
	fmt.Println("Local report", path)
	cmd := exec.Command("xdg-open", path)
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "Open the report file manually.")
	}
	return nil
}
