package autopsy

import (
	"fmt"
	"io"
	"math"
	"strings"
)

// USD per million tokens, standard API pricing, 2026-12-29.
// DeepSeek scenarios bracket off-peak and peak instead of guessing future usage times.
type target struct {
	name, model        string
	price              rate
	context, maxOutput int64
}

var targets = []target{
	{"GPT-5.4", "gpt-5.4", rates["gpt-5.4"], 1050000, 128000},
	{"Claude Sonnet 4.6", "claude-sonnet-4-6", rates["claude-sonnet-4-6"], 1000000, 64000},
	{"DeepSeek V4.1 Flash · off-peak", "deepseek-flash", rate{.15, .60, .003}, 1000000, 384000},
	{"DeepSeek V4.1 Flash · peak", "deepseek-flash", rate{.30, 1.20, .006}, 1000000, 384000},
	{"GPT-OSS 120B · Groq", "gpt-oss-120b", rate{.33, .71, .17}, 131072, 65536},
}

type Comparison struct {
	Name                                             string
	CostUSD, WithoutCacheUSD, SavingsUSD, SavingsPct float64
	OverLimit                                        int
}

func adjusted(model string, r rate, input int64) rate {
	if model == "claude-haiku-5-5" && input > 100000 {
		return rate{.5, 2.5, .05}
	}
	if (model == "gpt-5.4" || model == "gpt-5.5") && input > 272000 {
		r.input *= 2
		r.read *= 2
		r.output *= 1.5
	}
	return r
}

// Apply the destination model's write policy to the same observed usage.
func reprice(model string, r rate, u usage) (cost, without float64) {
	input := u.Input + u.Read + u.Write
	r = adjusted(model, r, input)
	writes := float64(u.Write)
	if strings.HasPrefix(model, "claude-") {
		writes = float64(u.Write-u.Creation.Long)*1.25 + float64(u.Creation.Long)*2
	}
	output := float64(u.Output) * r.output
	return ((float64(u.Input)+writes)*r.input + float64(u.Read)*r.read + output) / 1e6, (float64(input)*r.input + output) / 1e6
}

func (r *Report) compareUsage(u usage) {
	if r.Comparisons == nil {
		r.Comparisons = make([]Comparison, len(targets))
	}
	for i, t := range targets {
		c := &r.Comparisons[i]
		c.Name = t.name
		if u.Input+u.Write+u.Read+u.Output > t.context || u.Output > t.maxOutput {
			c.OverLimit++
		}
		cost, cold := reprice(t.model, t.price, u)
		c.CostUSD += cost
		c.WithoutCacheUSD += cold
	}
}

func (r *Report) finalizeCosts() {
	r.CacheSavingsUSD = r.WithoutCacheUSD - r.EstimatedUSD
	for i := range r.Comparisons {
		c := &r.Comparisons[i]
		c.SavingsUSD = r.EstimatedUSD - c.CostUSD
		if r.EstimatedUSD > 0 {
			c.SavingsPct = 100 * c.SavingsUSD / r.EstimatedUSD
		}
	}
}
func change(pct float64) string {
	if math.Abs(pct) < .05 {
		return "Even"
	}
	if pct < 0 {
		return fmt.Sprintf("%.1f%% more", -pct)
	}
	return fmt.Sprintf("%.1f%% less", pct)
}

func (r Report) table(w io.Writer) {
	fmt.Fprintln(w, "\n  MODEL SWITCH · priced requests only")
	fmt.Fprintf(w, "  %-31s %11s %11s %13s\n", "Model", "Same cache", "No cache", "vs current¹")
	for _, c := range r.Comparisons {
		fmt.Fprintf(w, "  %-31s $%10.2f $%10.2f %13s\n", c.Name, c.CostUSD, c.WithoutCacheUSD, change(c.SavingsPct))
		if c.OverLimit > 0 {
			fmt.Fprintf(w, "    %d requests exceed limits. Price illustration only.\n", c.OverLimit)
		}
	}
	fmt.Fprintln(w, "  ¹ Same cache mix versus current estimated cost. Token counts held fixed.")
}
