package autopsy

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"time"
)

//go:embed report.html
var page string

type segment struct {
	Label, Share string
	Tokens       int64
	Percent      float64
}
type dashboard struct {
	Report
	Period, Cache string
	Priced        int
	Breakdown     []segment
}

var dashboardTemplate = template.Must(template.New("autopsy").Funcs(template.FuncMap{
	"change": change, "count": count, "compact": compact,
	"usd": func(v float64) string { return fmt.Sprintf("$%.2f", v) },
}).Parse(page))

func (r Report) html(w io.Writer, start, end time.Time) error {
	d := dashboard{Report: r, Period: start.Format("2 Jan 2006") + " – " + end.Format("2 Jan 2006"), Priced: r.Requests - r.Unpriced, Cache: "N/A"}
	if r.CacheEfficiencyPct != nil {
		d.Cache = fmt.Sprintf("%.1f%%", *r.CacheEfficiencyPct)
	}
	add := func(label string, n int64) {
		pct := 100 * float64(n) / float64(max(1, r.Tokens))
		share := fmt.Sprintf("%.1f%%", pct)
		if n > 0 && pct < .05 {
			share = "<0.1%"
		}
		if label == "System context" && n == 0 {
			share = "N/A"
		}
		d.Breakdown = append(d.Breakdown, segment{label, share, n, pct})
	}
	add("Tool results", r.ToolResults)
	add("Conversation", r.Conversation)
	add("System context", r.SystemContext)
	add("Model output", r.Output)
	add("Other", r.Other)
	return dashboardTemplate.Execute(w, d)
}
