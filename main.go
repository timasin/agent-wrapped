package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/timasin/agent-wrapped/internal/analytics"
	"github.com/timasin/agent-wrapped/internal/autopsy"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Report struct{ analytics.Report }

func number(n int64) string {
	str := fmt.Sprint(n)
	for i := len(str) - 3; i > 0; i -= 3 {
		str = str[:i] + "," + str[i:]
	}
	return str
}

const card = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
<rect width="1200" height="630" rx="32" fill="#101712"/>
<g font-family="monospace" fill="#edfaef">
<text x="64" y="82" font-size="32" fill="#bafa56">AGENT WRAPPED / {{.Year}}</text>
<text x="64" y="202" font-size="82" font-weight="bold">{{num .Tokens}}</text>
<text x="68" y="249" font-size="25">TOKENS INCLUDING CACHE</text>
{{range .Bars}}<rect x="{{.X}}" y="{{.Y}}" width="72" height="{{.H}}" rx="5" fill="#bafa56"/>
<text x="{{.X}}" y="467" font-size="21">{{.Label}}</text>{{end}}
<text x="64" y="555" font-size="31">{{.Sessions}} sessions   ·   {{.ActiveDays}} active days   ·   Peak {{.PeakDay}}</text>
<text x="64" y="591" font-size="24" fill="#bafa56">npx @agent-wrapped/cli</text>
<text x="64" y="618" font-size="19">{{.Coverage}}</text>
</g></svg>`

type bar struct {
	X, Y, H int
	Label   string
}

func (r Report) Bars() []bar {
	peak := int64(1)
	for _, n := range r.Months {
		peak = max(peak, n)
	}
	var bars []bar
	for i, n := range r.Months {
		h := int(140 * float64(n) / float64(peak))
		if n > 0 {
			h = max(h, 3)
		}
		bars = append(bars, bar{64 + i*90, 426 - h, h, time.Month(i + 1).String()[:3]})
	}
	return bars
}

func run() error {
	if len(os.Args) > 1 && autopsy.Command(os.Args[1]) {
		return autopsy.Run(os.Args[1:], os.Stdout)
	}
	year := flag.Int("year", time.Now().Year(), "calendar year")
	claude := flag.String("claude", "", "Claude Code projects directory or JSONL file")
	codex := flag.String("codex", "", "Codex sessions directory or JSONL file")
	format := flag.String("format", "browser", "browser, html, text, json or svg")
	cost := flag.Int("cost-usd", 0, "estimated annual API equivalent in whole USD")
	savings := flag.Int("savings-usd", 0, "estimated savings in whole USD")
	demo := flag.Bool("demo", false, "use synthetic data without reading logs")
	if len(os.Args) > 1 && os.Args[1] == "wrapped" {
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}
	flag.Parse()
	if *cost < 0 || *savings < 0 || *savings > *cost {
		return fmt.Errorf("require 0 <= savings-usd <= cost-usd")
	}
	if flag.NArg() != 0 || *year < 1 || *year > 9999 {
		return fmt.Errorf("invalid arguments, see -help")
	}
	t := analytics.New(*year)
	if *demo {
		t.Report = sample(*year)
	} else {
		defaults := *claude == "" && *codex == ""
		if defaults {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			*claude = filepath.Join(home, ".claude", "projects")
			base := os.Getenv("CODEX_HOME")
			if base == "" {
				base = filepath.Join(home, ".codex")
			}
			*codex = filepath.Join(base, "sessions")
		}
		for agent, path := range map[string]string{"Claude Code": *claude, "Codex": *codex} {
			if path != "" {
				if err := t.Load(path, agent, defaults); err != nil {
					return err
				}
			}
		}
		if defaults {
			if err := t.LoadActivity(filepath.Dir(*claude)); err != nil {
				fmt.Fprintln(os.Stderr, "Could not read all supplemental activity:", err)
			}
		}
	}
	r := Report{t.Report}
	if r.Skipped > 0 {
		fmt.Fprintf(os.Stderr, "Skipped %d malformed or unsupported records\n", r.Skipped)
	}
	if r.Sessions == 0 {
		return fmt.Errorf("no usage found for %d, check -year, -claude and -codex", r.Year)
	}
	switch *format {
	case "html", "browser":
		return show(r, *format == "browser", *demo, *cost, *savings)
	case "json":
		return json.NewEncoder(os.Stdout).Encode(struct {
			Report
			Persona
			TotalTokens int64
		}{r, profile(r), r.Tokens()})
	case "svg":
		return template.Must(template.New("card").Funcs(template.FuncMap{"num": tokenLabel}).Parse(card)).Execute(os.Stdout, struct {
			Report
			Coverage string
		}{r, coverageNote(*demo)})
	case "text":
		fmt.Println(coverageNote(*demo))
		if r.HistoryDays > 0 {
			fmt.Printf("%d recorded days (%d with tokens, %d history only)\n", r.ActiveDays+r.HistoryDays, r.ActiveDays, r.HistoryDays)
		}
		p := profile(r)
		fmt.Printf("%s · %s · %d recorded tool calls\n", p.Name, p.Why, r.ToolCalls)
		if r.MostUsedToolCount > 0 {
			fmt.Printf("Most-used tool: %s (%d calls)\n", r.MostUsedTool, r.MostUsedToolCount)
		}
		fmt.Printf("AGENT WRAPPED / %d\n%s tokens · %d sessions · %d active days · peak %s\n", r.Year, number(r.Tokens()), r.Sessions, r.ActiveDays, r.PeakDay)
		fmt.Printf("Uncached input %s | Output %s | Cache reads %s | Cache writes %s\n", number(r.Input), number(r.Output), number(r.CacheReads), number(r.CacheWrites))
		for _, a := range []string{"Claude Code", "Codex"} {
			if n := r.Agents[a]; n > 0 {
				fmt.Printf("%s  %s\n", a, number(n))
			}
		}
		for i, m := range r.Podium() {
			fmt.Printf("#%d %s · %s tokens\n", i+1, m.Name, number(m.Tokens))
		}
		if r.UnattributedTokens > 0 {
			fmt.Printf("Unattributed to a model: %s tokens\n", number(r.UnattributedTokens))
		}
		for i, b := range r.Bars() {
			fmt.Printf("%s %-28s %s\n", b.Label, strings.Repeat("█", (b.H+4)/5), number(r.Months[i]))
		}
		return nil
	default:
		return fmt.Errorf("unknown format %q", *format)
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
