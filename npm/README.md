# Agent Wrapped CLI

Turn your Claude Code and Codex logs into a year in review, inspect recent token usage, or compare model costs. Runs locally on macOS, Windows and Linux with Node.js 18+ and npm.

## Your coding year

```sh
npx @agent-wrapped/cli
```

Open up to seven cards in your browser. See your busiest hour, top models, most-used tool and developer personality. Save a PNG, print a PDF carousel or record a short video.

![Sample Agent Wrapped cards showing the model podium, coding habits and developer personality](https://raw.githubusercontent.com/timasin/agent-wrapped/main/docs/preview.png)

## Token Autopsy

```sh
npx @agent-wrapped/cli autopsy
```

Scan the last 30 local calendar days. The CLI prints a summary and opens an offline dashboard showing estimated API costs, token distribution, repeated tool calls and potential loops. See how much caching already saved after write fees, then adjust the slider to estimate additional savings on fresh input.

![Example Token Autopsy dashboard with cache savings and model comparisons](https://raw.githubusercontent.com/timasin/agent-wrapped/main/docs/token-autopsy.png)

## Compare model costs

```sh
npx @agent-wrapped/cli compare
```

See a terminal comparison for GPT-5.4, Claude Sonnet 4.6, DeepSeek V4.1 Flash and GPT-OSS 120B. Compare the same token counts with the recorded cache mix and with no cache hits. The command does not switch models or send requests to providers.

Costs use bundled list prices for recognized models. Unknown models are flagged and excluded from cost comparisons. Input categories are estimates. Actual invoices, token counts and model quality can vary. [See the calculation rules](https://github.com/timasin/agent-wrapped#token-autopsy).

## Common commands

| Task | Command |
| --- | --- |
| Preview fictional data without reading logs | `npx @agent-wrapped/cli -demo` |
| Pick a calendar year | `npx @agent-wrapped/cli -year 2026` |
| Analyze Claude Code only | `npx @agent-wrapped/cli autopsy --agent claude` |
| Analyze the last seven days of Codex | `npx @agent-wrapped/cli autopsy --agent codex --days 7` |
| Compare the same Codex window | `npx @agent-wrapped/cli compare --agent codex --days 7` |
| Print a summary without opening a browser | `npx @agent-wrapped/cli autopsy --format text` |
| Save the interactive dashboard | `npx @agent-wrapped/cli autopsy --format html > autopsy.html` |
| Export machine-readable totals | `npx @agent-wrapped/cli autopsy --format json > autopsy.json` |

For the newest version, use `npx @agent-wrapped/cli@latest`. To install both shortcuts permanently, run the following once.

```sh
npm install -g @agent-wrapped/cli
```

Then use `agent-wrapped`, `ob autopsy` or `ob compare`.

## Local data and privacy

The first run downloads a checksum-verified executable for x64 or ARM64. It scans saved Claude Code logs in `~/.claude/projects` and Codex logs in `~/.codex/sessions` by default. Either agent is enough. The annual recap can also recover activity dates from Claude history and stats files. Deleted logs and activity on other computers may be missing.

Analysis runs locally without telemetry or API keys. Reports omit raw prompts, responses and tool arguments. Token Autopsy includes the top project’s directory name. Review the report before sharing. Browser mode prints the local HTML file path.

[ChatGPT and Claude chat skill](https://github.com/timasin/agent-wrapped#make-your-chat-recap) · [Standalone downloads](https://github.com/timasin/agent-wrapped#download-and-run) · [Source and troubleshooting](https://github.com/timasin/agent-wrapped#troubleshooting) · [Apache 2.0](https://github.com/timasin/agent-wrapped/blob/main/LICENSE)
