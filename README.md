# Agent Wrapped

Generate a year-end recap of your Claude Code and Codex activity from local JSONL logs. See your busiest day, monthly activity, active days, sessions and token breakdown by agent and cache use.

## Run from the repository

Build with Go 1.23 or later. The compiled CLI runs without Go or third-party packages.

```sh
go build -o agent-wrapped .
./agent-wrapped -demo
./agent-wrapped
./agent-wrapped wrapped -year 2026 -format html > wrapped.html
./agent-wrapped -format text
./agent-wrapped -year 2026 -format svg > wrapped.svg
./agent-wrapped -year 2026 -format json > wrapped.json
```

The default command opens an interactive report in your browser. Use the arrow keys or chapter buttons, then download any card as a 1080 × 1350 PNG. The six portrait cards support swiping and Print / Save PDF for a LinkedIn carousel. The demo uses synthetic data and skips discovery. For a headless machine, use -format html to save a portable report.

The HTML, CSS and JavaScript are embedded in the binary. No server, API key, telemetry or external assets are required. The default command prints the temporary HTML path. The file remains available after exit until removed or cleaned up by the OS. It contains aggregate statistics for all chapters. Share a PNG to disclose only one card.

## Persona rules

The first match wins. Explorer means fewer than 10 usage events. Night Owl means at least half the events occurred from 22:00 to 05:59 UTC. Steady Builder requires 150 active days. Multitasker means at least three sessions per active day on average. Other profiles receive Focused Builder. These are playful labels based on usage patterns.

## Static exports

Open wrapped.svg in a browser to view the share card. It includes the year, total tokens, monthly chart, session count, active days and busiest date. Reports exclude prompts, responses, paths and identifiers. The CLI makes no network requests.

By default the CLI scans ~/.claude/projects and ~/.codex/sessions recursively for the current UTC year. CODEX_HOME overrides ~/.codex. Supply either or both paths to restrict the scan to specific files or directories.

```sh
./agent-wrapped -claude ~/.claude/projects
./agent-wrapped -codex /path/to/rollout.jsonl
```

## How to read the numbers

- Sessions and active days count only events with recorded usage. Peak day is the earliest UTC date with the most tokens. JSON Months runs January through December.
- Claude Code counts the first assistant usage record per message ID. Input, cache reads, cache writes and output are added separately.
- Codex uses last_token_usage, deduplicating repeated cumulative totals within each session. Cached input is a subset of input. Reasoning tokens are already part of output.
- Missing IDs or cumulative totals can prevent deduplication. Missing logs and unsupported formats can undercount activity. Totals describe recorded usage and do not estimate billing.
- Malformed records produce a warning on stderr. No matching usage produces a nonzero exit code.

Run tests with `go test ./...` and static checks with `go vet ./...`. Tests use synthetic data.

Licensed under Apache 2.0.

## Personal reports

Daily heatmap cells show token volume in consecutive seven-day columns starting January 1 UTC. The busiest hour uses event count. Session duration is the span between first and last observed usage within the selected year, including idle time. A single event has zero span.

Real reports show usage events, tokens, active days and the leading agent by token volume. Loop iterations, favourite tools, model names and session costs in the demo are illustrative. No prompts or tool arguments are included in the report.

To add your own annual API-equivalent and potential savings estimates in whole US dollars, use:

```sh
./agent-wrapped -year 2026 -cost-usd 4827 -savings-usd 1240
```

The CLI does not fetch prices or infer a bill. Without estimates the cards show output tokens and average tokens per session. All artwork, captions and personality rules run locally without an LLM.
