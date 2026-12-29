package autopsy

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/timasin/agent-wrapped/internal/localreport"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Standard USD per million tokens. See the pricing sources in README.
type rate struct{ input, output, read float64 }

var rates = map[string]rate{
	"claude-opus-4-5":   {5, 25, .5},
	"claude-opus-4-6":   {5, 25, .5},
	"claude-opus-4-7":   {5, 25, .5},
	"claude-opus-4-8":   {5, 25, .5},
	"claude-opus-5":     {5, 25, .5},
	"claude-opus-5-5":   {4, 20, .2},
	"claude-opus-5-6":   {4, 20, .2},
	"claude-sonnet-4":   {3, 15, .3},
	"claude-sonnet-4-5": {3, 15, .3},
	"claude-sonnet-4-6": {3, 15, .3},
	"claude-sonnet-5":   {2, 10, .2},
	"claude-sonnet-5-5": {2, 10, .1},
	"claude-sonnet-5-6": {2, 10, .1},
	"claude-haiku-4-5":  {1, 5, .1},
	"claude-haiku-5-5":  {.1, .5, .01},
	"gpt-5":             {1.25, 10, .125},
	"gpt-5-codex":       {1.25, 10, .125},
	"gpt-5.1-codex":     {1.25, 10, .125},
	"gpt-5.2-codex":     {1.75, 14, .175},
	"gpt-5.3-codex":     {1.75, 14, .175},
	"gpt-5.4-mini":      {.75, 4.5, .075},
	"gpt-5.4":           {2.5, 15, .25},
	"gpt-5.5":           {5, 30, .5},
	"gpt-5.6":           {5, 30, .5},
}
var suffix = regexp.MustCompile(`-([0-9]{8}|[0-9]{4}-[0-9]{2}-[0-9]{2})$`)

type Report struct {
	WithoutCacheUSD, CacheSavingsUSD                       float64
	PricedFreshInput, PricedWrites, PricedReads            int64
	Comparisons                                            []Comparison
	Days                                                   int
	CacheEfficiencyPct                                     *float64
	ClaudeRequests, CodexRequests                          int
	Agent                                                  string
	Sessions, Requests, Unpriced, Skipped                  int
	Tokens, Input, CacheReads, CacheWrites, Output         int64
	ToolResults, Conversation, SystemContext, Other        int64
	Repeated, Loops, Oversized                             int
	EstimatedUSD, MaxSessionUSD, MaxProjectUSD, SavingsUSD float64
	Project                                                string
}

func (s *scan) request(sid, cwd, model string, u usage, st *session) {
	if u.Write == 0 {
		u.Write = u.Creation.Short + u.Creation.Long
	}
	for _, n := range []int64{u.Input, u.Output, u.Write, u.Read, u.Creation.Short, u.Creation.Long} {
		if n < 0 || n > 1e12 {
			s.Skipped++
			return
		}
	}
	input := u.Input + u.Read + u.Write
	if input+u.Output == 0 || u.Creation.Long+u.Creation.Short > u.Write {
		s.Skipped++
		return
	}
	s.Input += input
	s.Output += u.Output
	s.Tokens += input + u.Output
	s.CacheReads += u.Read
	s.CacheWrites += u.Write
	s.Requests++
	if strings.HasPrefix(sid, "claude:") {
		s.ClaudeRequests++
	} else {
		s.CodexRequests++
	}
	s.sessionCost[sid] += 0
	// Bound estimates by recorded input. Residual includes invisible prompts and schemas.
	denom := max(4*input, st.visible[0]+st.visible[1]+st.visible[2])
	remaining := input
	if input > 0 {
		for j, dst := range []*int64{&s.ToolResults, &s.Conversation, &s.SystemContext} {
			n := min(remaining, int64(float64(st.visible[j])*float64(input)/float64(denom)))
			*dst += n
			remaining -= n
		}
	}
	s.Other += remaining
	st.visible[1] += 4 * u.Output
	model = suffix.ReplaceAllString(model, "")
	if strings.HasPrefix(model, "claude-") {
		model = strings.ReplaceAll(model, ".", "-")
	}
	r, ok := rates[model]
	if !ok {
		s.Unpriced++
		return
	}
	cost, without := reprice(model, r, u)
	s.WithoutCacheUSD += without
	s.PricedFreshInput += u.Input
	s.PricedWrites += u.Write
	s.PricedReads += u.Read
	s.compareUsage(u)
	r = adjusted(model, r, input)
	s.EstimatedUSD += cost
	s.sessionCost[sid] += cost
	s.projectCost[cwd] += cost
	// What if one fifth of uncached input became eligible for hits?
	s.SavingsUSD += .2 * float64(u.Input) * (r.input - r.read) / 1e6
}

func (s *scan) finish() Report {
	s.finalizeCosts()
	s.Sessions = len(s.sessionCost)
	if s.ClaudeRequests == 0 {
		s.Agent = "Codex"
	} else if s.CodexRequests == 0 {
		s.Agent = "Claude Code"
	}
	if s.Input > 0 {
		pct := 100 * float64(s.CacheReads) / float64(s.Input)
		s.CacheEfficiencyPct = &pct
	}
	for _, v := range s.sessionCost {
		s.MaxSessionUSD = max(s.MaxSessionUSD, v)
	}
	var best string
	for cwd, v := range s.projectCost {
		if v > s.MaxProjectUSD || v == s.MaxProjectUSD && cwd < best {
			best = cwd
			s.MaxProjectUSD = v
		}
	}
	s.Project = "Unknown"
	if best != "" {
		name := filepath.Base(strings.ReplaceAll(best, "\\", "/"))
		name = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
				return -1
			}
			return r
		}, name)
		if name != "" && name != "." && name != "/" {
			s.Project = fmt.Sprintf("%.32s", name)
		}
	}
	return s.Report
}

func compact(n int64) string {
	for _, unit := range []struct {
		scale int64
		name  string
	}{{1e9, "B"}, {1e6, "M"}, {1e3, "K"}} {
		if n >= unit.scale {
			return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/float64(unit.scale)), ".0") + unit.name
		}
	}
	return fmt.Sprint(n)
}

func count(n int) string {
	text := fmt.Sprint(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

func (r Report) render(w io.Writer, compare bool) {
	row := func(k, v string) { fmt.Fprintf(w, "  %-26s %16s\n", k, v) }
	money := func(x float64) string {
		if r.Unpriced == r.Requests {
			return "N/A"
		}
		return fmt.Sprintf("$%.2f", x)
	}
	title := "TOKEN AUTOPSY"
	if compare {
		title = "COST COMPARISON"
	}
	fmt.Fprintf(w, "\n  OPENBRICKS / %s\n  %s\n  Last %d days · %s\n\n", title, strings.Repeat("─", 43), r.Days, r.Agent)
	if r.Unpriced > 0 {
		fmt.Fprintf(w, "  Partial pricing · %d of %d requests priced\n", r.Requests-r.Unpriced, r.Requests)
	}
	if r.Skipped > 0 {
		fmt.Fprintf(w, "  Skipped records · %d\n", r.Skipped)
	}
	row("EST. API COST", money(r.EstimatedUSD))
	if r.Requests > r.Unpriced {
		row("Without caching", money(r.WithoutCacheUSD))
		if r.CacheSavingsUSD < 0 {
			row("Net cache overhead", money(-r.CacheSavingsUSD))
		} else {
			row("Net cache savings", money(r.CacheSavingsUSD))
		}
	}
	if compare {
		if r.Requests == r.Unpriced {
			return
		}
		row("Modeled API cost", money(r.EstimatedUSD-r.SavingsUSD))
		row("Additional savings", money(r.SavingsUSD))
		fmt.Fprintln(w, "\n    Models 20% of fresh input as cache hits.\n  Assumes existing cache entries. Actual reuse varies.")
		r.table(w)
		return
	}
	row("Sessions", count(r.Sessions))
	row("Model requests", count(r.Requests))
	row("Total tokens", compact(r.Tokens))
	if r.ClaudeRequests > 0 && r.CodexRequests > 0 {
		row("Claude Code requests", count(r.ClaudeRequests))
		row("Codex requests", count(r.CodexRequests))
	}
	fmt.Fprintln(w, "\n  WHERE YOUR TOKENS WENT · estimated mix\n ")
	for _, b := range []struct {
		name string
		n    int64
	}{{"Tool results", r.ToolResults}, {"Conversation", r.Conversation}, {"System context", r.SystemContext}, {"Model output", r.Output}, {"Other", r.Other}} {
		share := float64(b.n) / float64(r.Tokens)
		bars := int(math.Round(share * 18))
		if b.n > 0 {
			bars = max(1, bars)
		}
		label := fmt.Sprintf("%.0f%%", share*100)
		if b.name == "System context" && b.n == 0 {
			label = "N/A"
		}
		if b.n > 0 && share < .005 {
			label = "<1%"
		}
		fmt.Fprintf(w, "  %-18s %-18s %5s\n", b.name, strings.Repeat("█", bars), label)
	}
	fmt.Fprintln(w, "\n  DETECTED INEFFICIENCIES\n ")
	row("Repeated tool calls", count(r.Repeated))
	row("Potential agent loops", count(r.Loops))
	row("Oversized tool results", count(r.Oversized))
	cache := "N/A"
	if r.Input > 0 {
		cache = fmt.Sprintf("%.1f%%", 100*float64(r.CacheReads)/float64(r.Input))
	}
	row("Cache efficiency", cache)
	fmt.Fprintln(w)
	row("Most expensive session", money(r.MaxSessionUSD))
	project := r.Project
	if r.Unpriced == r.Requests {
		project = "N/A"
	}
	row("Most expensive project", project)
	fmt.Fprintln(w, "\n  Saved logs only · Other includes unseen context.\n  Run ob compare to explore savings.")
}

func Command(name string) bool {
	return name == "autopsy" || name == "token-autopsy" || name == "compare"
}

func Run(args []string, w io.Writer) error {
	if len(args) == 0 || !Command(args[0]) {
		return errors.New("usage: ob autopsy | ob compare [--agent claude|codex|both] [--days 30]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	days := flags.Int("days", 30, "local calendar days including today")
	agent := flags.String("agent", "both", "claude, codex or both")
	defaultFormat := "text"
	if args[0] != "compare" {
		defaultFormat = "browser"
	}
	format := flags.String("format", defaultFormat, "browser, html, text or json")
	claude := flags.String("claude", "", "Claude Code projects directory or JSONL")
	codex := flags.String("codex", "", "Codex sessions directory or JSONL")
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *days < 1 || *days > 3650 || flags.NArg() != 0 || (*format != "json" && *format != "text" && *format != "html" && *format != "browser") {
		return errors.New("expected 1–3650 days, browser, html, text or json, and no positional arguments")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if *agent == "both" && (*claude == "") != (*codex == "") && !hasAgent(flags) {
		if *claude != "" {
			*agent = "claude"
		} else {
			*agent = "codex"
		}
	}
	labels := map[string]string{"both": "Claude Code + Codex", "claude": "Claude Code", "codex": "Codex"}
	if labels[*agent] == "" || *agent == "claude" && *codex != "" || *agent == "codex" && *claude != "" {
		return errors.New("invalid or conflicting agent selection")
	}
	s := newScan(time.Now(), *days)
	s.Agent = labels[*agent]
	s.Days = *days
	if *agent != "codex" {
		root := filepath.Join(first(os.Getenv("CLAUDE_CONFIG_DIR"), filepath.Join(home, ".claude")), "projects")
		if err := s.load(first(*claude, root), "claude", *claude == ""); err != nil {
			return err
		}
	}
	if *agent != "claude" {
		root := filepath.Join(first(os.Getenv("CODEX_HOME"), filepath.Join(home, ".codex")), "sessions")
		if err := s.load(first(*codex, root), "codex", *codex == ""); err != nil {
			return err
		}
	}
	if s.Requests == 0 {
		return fmt.Errorf("no usage found for %s in the last %d days (%d skipped records)", s.Agent, *days, s.Skipped)
	}
	r := s.finish()
	if *format == "json" {
		return json.NewEncoder(w).Encode(r)
	}
	render := func(out io.Writer) error { return r.html(out, s.start, s.end) }
	if *format == "html" {
		return render(w)
	}
	r.render(w, args[0] == "compare")
	if *format == "browser" {
		return localreport.Open(w, "token-autopsy", render)
	}
	return nil
}

func hasAgent(flags *flag.FlagSet) bool {
	found := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "agent" {
			found = true
		}
	})
	return found
}
