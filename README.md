# Agent Wrapped

**Your year in AI, in seven cards or fewer.** Find your peak hour, discover your AI personality and turn the highlights into a carousel or a short video.

| I want to… | I use… | Start here |
| --- | --- | --- |
| Make a recap of my conversations | ChatGPT or Claude | [Get the chat skill](#make-your-chat-recap) |
| See my coding year | Claude Code or Codex | [Run with npm](#run-with-one-command) or [download the app](#download-and-run) |
| Understand my token costs | Claude Code or Codex | [Run Token Autopsy](#token-autopsy) |

![Sample conversation cards showing a writing habit, a Spanish lesson and a chat personality](docs/chat-preview.png)

*All previews use fictional data.*

## Make your chat recap

[**Download the skill ZIP**](https://raw.githubusercontent.com/timasin/agent-wrapped/main/agent-wrapped-skill.zip) · [Review the skill](skills/agent-wrapped/SKILL.md)

Keep the ZIP intact. Upload it once, then start a new chat on web or desktop.

| App | Install |
| --- | --- |
| [ChatGPT](https://help.openai.com/en/articles/20001066-skills-in-chatgpt) | **Plugins → Skills → Add → Upload from your computer** |
| [Claude](https://support.claude.com/en/articles/12512180-use-skills-in-claude) | **Customize → Skills → + → Create skill**. Upload the ZIP and enable it. |

> Make my AI Wrapped for this year from the chats you can see. Show my busiest hour, give me a personality, roast me a little and make shareable cards.

**Highlights** use conversations your assistant can access or examples you supply. If only one thread is visible, the recap covers that thread. The assistant can generate a [downloadable replay](#save-and-share) when Python and file downloads are available. Without a Skills menu, use the prompt for a text recap.

**Want counts across more chats?** Use a conversation export. Your assistant can then count messages, active days and conversations in the files you provide.

<details>
<summary>Export from ChatGPT or Claude and make a measured recap</summary>

- [ChatGPT](https://help.openai.com/en/articles/7260999-exporting-your-chatgpt-history-and-data) — **Settings → Data Controls → Export Data**.
- [Claude](https://support.claude.com/en/articles/9450526-export-your-claude-data) — **Settings → Privacy → Export data**.

Unzip the download on your computer. Conversation files contain private messages. **Uploading a file shares its contents with the chat provider.** Only attach conversation JSON files you are comfortable sharing, such as `conversations.json` or its numbered parts. Leave the rest of the archive on your device.

> Make my 2026 Wrapped from these conversation files. Use Europe/Berlin time. Show me the results and make downloadable cards.

The calculator counts dated user messages, conversations and active days. It finds your peak hour, busiest month and longest thread by user message count. It follows the selected ChatGPT branch when available and counts human messages in Claude. Personalities use playful English keyword rules with a thread-length fallback. Results cover the supplied files only. The replay contains card text and aggregate figures, including daily message counts. It does not embed the original export.

![Sample export replay showing message volume, a prompt podium, daily activity and a chat personality](docs/chat-stats.png)

</details>

<details>
<summary>Early Bird or Midnight Hacker? How the rhythm card works</summary>

The **My rhythm** card shows when you chat most. Your chat style gets its own card, so you can be both an Early Bird and a Wordsmith.

![Examples of Midnight Hacker, Lunch Break Thinker, Early Bird and Afternoon Architect cards](docs/chat-rhythm.png)

*Fictional examples. Exports count your own messages by local hour. Highlights use available message times from at least two local dates. If those are missing, you can share your usual time for a self-reported card or skip it.*

| Busiest local hour | Personality |
| --- | --- |
| 10 PM to before 5 AM | Midnight Hacker |
| 5 AM to before 9 AM | Early Bird |
| 9 AM to before noon | Morning Maestro |
| Noon to before 2 PM | Lunch Break Thinker |
| 2 PM to before 6 PM | Afternoon Architect |
| 6 PM to before 10 PM | Evening Explorer |

Tied peak hours in different bands earn **Split Shift**. The rhythm card brings a full highlights replay to seven cards.

</details>

## Coding edition

See which models used the most tokens, which tool you reached for most and what earned you a personality like Midnight Operator or Patch Artist.

![Coding recap with model podium, activity calendar and developer personality](docs/preview.png)

### Run with one command

With Node.js 18+ and npm installed, run the following in a terminal.

```sh
npx @agent-wrapped/cli
```

Review the install prompt. The launcher downloads a checksum-verified executable for your platform and opens your recap in the browser. Use `npx @agent-wrapped/cli@latest` to request the newest npm release.

| Try it | Command |
| --- | --- |
| Preview fictional data without reading logs | `npx @agent-wrapped/cli -demo` |
| Pick a calendar year | `npx @agent-wrapped/cli -year 2026` |
| Get a terminal summary | `npx @agent-wrapped/cli -format text` |

### Download and run

No npm, Node.js or Go required. Choose your computer below. The app opens the recap in your default browser.

| System | Intel or AMD (x64) | ARM64 |
| --- | --- | --- |
| macOS | [Intel Mac ZIP](https://github.com/timasin/agent-wrapped/releases/latest/download/agent-wrapped-macos-amd64.zip) | [Apple silicon ZIP](https://github.com/timasin/agent-wrapped/releases/latest/download/agent-wrapped-macos-arm64.zip) |
| Windows | [Windows x64 EXE](https://github.com/timasin/agent-wrapped/releases/latest/download/agent-wrapped-windows-amd64.exe) | [Windows ARM64 EXE](https://github.com/timasin/agent-wrapped/releases/latest/download/agent-wrapped-windows-arm64.exe) |
| Linux | [Linux x64 ZIP](https://github.com/timasin/agent-wrapped/releases/latest/download/agent-wrapped-linux-amd64.zip) | [Linux ARM64 ZIP](https://github.com/timasin/agent-wrapped/releases/latest/download/agent-wrapped-linux-arm64.zip) |

- **Mac** — Extract the ZIP and open `Agent-Wrapped.command`. Choose Apple silicon for M-series Macs.
- **Windows** — Open the downloaded EXE. Most Intel and AMD PCs use x64.
- **Linux** — Extract the ZIP and run `./agent-wrapped` from the extracted directory.

These builds are unsigned. macOS or Windows may restrict them. [Release notes](https://github.com/timasin/agent-wrapped/releases/latest) and [SHA-256 checksums](https://github.com/timasin/agent-wrapped/releases/latest/download/SHA256SUMS.txt) are available for each release.

<details>
<summary>Install without Node.js on Mac or Linux, or build from source</summary>

```sh
curl -fsSL https://raw.githubusercontent.com/timasin/agent-wrapped/main/install.sh | sh
```

This runs the [installer](install.sh), replaces any previous installation at `~/.local/bin/agent-wrapped` and opens your recap. No sudo or shell configuration changes. Run `~/.local/bin/agent-wrapped` again offline, or just `agent-wrapped` if that directory is on your PATH. Repeat the installer to update.

The installer and npm launcher support x64 and ARM64. Installation and npm package resolution use the internet. Log processing stays local. The npm launcher caches binaries under `~/.agent-wrapped/`. To uninstall, remove the installed executable or the launcher cache, depending on the method used.

Examples below use `./agent-wrapped` for a local build. Substitute the npx command or installed executable to use the same flags.

### Build from source

Build from source with Git and Go 1.23 or later. These commands use a macOS or Linux shell.

```sh
git clone https://github.com/timasin/agent-wrapped.git
cd agent-wrapped
go build -o agent-wrapped .
./agent-wrapped
```

The last command opens your recap in your default browser. The compiled executable runs without Go or third-party packages. On Windows, build with `go build -o agent-wrapped.exe .` and run `.\agent-wrapped.exe`.

**Preview without reading your files** with `./agent-wrapped -demo`. The demo uses fictional data. Its loop counts, tool totals and session costs are illustrative.

</details>

## Token Autopsy

**Where did my tokens go?** Inspect the last 30 local calendar days of Claude Code and Codex activity. The command prints a summary and opens an offline dashboard with token usage, repeated calls, possible loops and estimated API costs.

**Use [GitHub v0.5.0](https://github.com/timasin/agent-wrapped/releases/tag/v0.5.0) for Token Autopsy.** The npm release v0.3.1 supports the coding recap only.

If you already [downloaded the app](#download-and-run), run the executable from a terminal with `autopsy` after its filename. For example, on Linux run `./agent-wrapped autopsy`. To install both `ob` and `agent-wrapped` globally with npm, run this once.

```sh
npm install -g https://codeload.github.com/timasin/agent-wrapped/tar.gz/refs/tags/v0.5.0
```

```sh
ob autopsy
```

| Task | Command |
| --- | --- |
| Analyze Claude Code only | `ob autopsy --agent claude` |
| Analyze the last seven days of Codex | `ob autopsy --agent codex --days 7` |
| Compare the same seven days across models | `ob compare --agent codex --days 7` |
| Skip the browser | `ob autopsy --format text` |
| Save a dashboard or raw totals | `ob autopsy --format html > autopsy.html` or `ob autopsy --format json > autopsy.json` |

**Already saved vs. additional savings.** The dashboard subtracts your estimated cost, including cache writes, from the cost of processing every input token at the standard rate. The slider only models extra savings on fresh input. Even at a 97.7% hit rate, the balance can include cache writes. The slider excludes those writes.

**Switching models.** Compare GPT-5.4, Claude Sonnet 4.6, DeepSeek V4.1 Flash and GPT-OSS 120B. Toggle between keeping the same cache mix and starting without cache hits. Both scenarios hold token counts fixed. They cannot predict answer quality or actual invoices.

<details>
<summary>Preview the Token Autopsy dashboard</summary>

![Sample dashboard with a cache simulator and model price comparison](docs/token-autopsy.png)

</details>

<details>
<summary>Pricing sources, calculation rules and data coverage</summary>

ob autopsy --format text

Compare the same workload with GPT-5.4, Claude Sonnet 4.6, DeepSeek V4.1 Flash and GPT-OSS 120B on Groq. **Same cache mix** preserves read counts and applies the target's write policy. **No cache** prices all target input at its normal input rate. Both compare with the current cached estimate, independently of the slider. DeepSeek shows two scenarios with all traffic priced off-peak or at peak rates. Requests over target limits are flagged and included for price comparison only.

Rates use [OpenAI](https://developers.openai.com/api/docs/models/gpt-5.4), [Anthropic](https://platform.claude.com/docs/en/about-claude/pricing), [DeepSeek](https://api-docs.deepseek.com/quick_start/pricing/) and [Groq](https://console.groq.com/docs/model/openai%2Fgpt-oss-120b) list prices checked 29 December 2026. This offline calculation sends no requests to these providers. It does not predict quality, changes in tokenization, output length, or whether another provider will achieve the same hit rate.

### Reading the report

- **Coverage.** The scanner looks under `~/.claude/projects` and `~/.codex/sessions`, respecting `CLAUDE_CONFIG_DIR` and `CODEX_HOME`. Missing default folders are optional. Counts cover saved records in the window. Claude requests use message IDs with request IDs as fallback. Codex uses the last usage block and deduplicates cumulative totals within each session when present. Sessions require a valid usage record.
- **Cost.** USD estimates use [Anthropic](https://platform.claude.com/docs/en/about-claude/pricing) and [OpenAI](https://developers.openai.com/api/docs/pricing) standard token rates in the [rate table](internal/autopsy/report.go). Unknown models are excluded from cost and flagged. Rankings use priced requests only. Cache writes default to five minutes unless a one-hour split is logged. Estimates exclude subscription terms, tool fees, special service tiers, regional pricing and discounts. Long-context adjustments are per request for GPT-5.4 and GPT-5.5. Actual invoices may differ.
- **Attribution.** Recorded output is exact for included usage records. The remaining categories estimate input from visible text at four UTF-8 bytes per token. The scanner carries user text, previous output tokens, tool results and visible system or developer text forward until a logged compaction. It caps the sum at each request’s input, scaling down proportionally. Other covers the remainder, including hidden context. Missing system text shows N/A. Truncation, branching, images, reasoning and missing history can affect the mix.
- **Repeated calls** count subsequent calls with the same tool and normalized arguments in a session. Three or more consecutive identical calls count as one potential loop. A different call, user text or compaction ends the streak. Results larger than 16,000 bytes count as oversized. These are review signals. Intentional retries and polling can trigger them.
- **Cache efficiency** is the share of all input tokens served by cache reads. Codex already includes hits in its input count. Claude reports them separately. The slider starts at 20% of fresh uncached input. It assumes no new writes and unchanged output. Actual reuse varies.
- **Privacy.** Analysis runs locally. The report shows a project directory basename derived from the logged working directory. Review it before sharing. Prompt bodies, tool arguments, session IDs and full paths are omitted from the report.

</details>

## Save and share

Open the recap HTML in a browser. Swipe or use the arrow keys to browse.

| Output | How to save it |
| --- | --- |
| Single card | **Save card** downloads a 1080 × 1350 PNG. |
| LinkedIn carousel | **Print / Save PDF** creates one page per card. |
| Video | **Save video** records a silent MP4 or WebM in supported browsers. Keep the tab visible until recording ends. |

The chat skill and GitHub v0.5.0 allow three seconds per card. Six cards run 18 seconds and seven run 21. Token Autopsy has a separate **Print / Save PDF** dashboard.

## Privacy and coverage

- **Chat skill** — Uploading conversation files shares their contents with the chat provider. Use highlights to avoid uploading an export.
- **Coding recap and Token Autopsy** — Installation requires internet access. The native executable processes saved logs locally without telemetry or an API key. It cannot recover deleted history or automatically combine laptops.
- **Before sharing** — The local CLI omits raw prompts, responses and tool arguments from reports. Token Autopsy shows the top project’s directory name. Browser mode prints a temporary HTML path. Delete the file when you no longer need it.

## Coding reference

Examples below use a local executable. Replace `./agent-wrapped` with `npx @agent-wrapped/cli` for the npm recap.

<details>
<summary>Calendar years, missing months and history-only days</summary>

By default, the CLI selects the **current calendar year**, from January 1 through the latest available activity in that year. To revisit a specific year, run:

```sh
./agent-wrapped -year 2026
```

The CLI uses your computer’s local clock when grouping events by year, day and hour. Cached dates without a timestamp stay on their recorded calendar day. A session crossing New Year's Eve can appear in both years, with only the relevant events counted in each report.

**The recap is only as complete as your local logs.** If you changed laptops in October and only have logs from October onward, the recap covers those months. It cannot recover deleted logs or fetch history from your provider. The default scan also checks `~/.claude/history.jsonl` timestamps and dated activity in `~/.claude/stats-cache.json`. These sources can recover calendar days without restoring missing token counts. Explicit agent paths disable this extra scan. A blank day in the heatmap can mean no activity or missing records. The CLI cannot tell which.

</details>

<details>
<summary>Log locations, deduplication and custom paths</summary>

1. **Find logs.** The CLI searches the directories below, including subdirectories, for regular files ending in `.jsonl`. You only need one supported agent.
2. **Read usage records.** It reads each file line by line and checks timestamps and token counts. It filters by event date, so even a single year report may read files from several years.
3. **Remove duplicates where possible.** Claude Code records are matched by assistant message ID. Codex records are matched by session and cumulative token total. Missing identifiers or totals can cause duplicates.
4. **Build the recap.** The CLI groups usage by agent, session, date and hour. Local rules select the personality and captions. The browser draws each card from the summary.

| Agent | Default location |
| --- | --- |
| Claude Code | `~/.claude/projects/` |
| Codex | `~/.codex/sessions/` or `$CODEX_HOME/sessions/` when `CODEX_HOME` is set |

### Choose which logs to include

Each path can point to a directory or a single JSONL file. **Providing either path disables automatic discovery for both agents.** Supply both flags to include both sources.

```sh
# Claude Code only
./agent-wrapped -claude "$HOME/.claude/projects"

# One Codex session file
./agent-wrapped -codex /path/to/rollout.jsonl

# Both agents from an archive
./agent-wrapped -year 2025 -claude /archive/claude -codex /archive/codex
```

</details>

<details>
<summary>Save the coding recap as HTML, SVG, JSON or text</summary>

```sh
./agent-wrapped -format text
./agent-wrapped -format html > wrapped.html
./agent-wrapped -format svg > wrapped.svg
./agent-wrapped -format json > wrapped.json
```

The HTML file contains the full interactive recap. The SVG is a single overview with a monthly chart. JSON includes aggregate daily and hourly data.

</details>

<details>
<summary>Token counts, activity, model rankings and tool calls</summary>

- **Usage events** are accepted records with token usage. One event does not necessarily equal one prompt, tool call or agent loop.
- **Sessions and token-backed active days** require at least one usage event. Session duration spans the first and last observed events in the selected year and includes idle time. A single event gives a duration of zero. For Marathon Coder and Deep Diver, a gap over 30 minutes between usage events starts a new run. Only the longest run per session counts. This estimates sustained activity from timestamps.
- **Activity** uses event count for the busiest hour and token volume for the top agent, busiest month and peak day. Tied peak days use the earliest date. Orange cells mark history-only days. Purple, teal and lime show increasing daily token volume relative to the busiest day. Even one token lights up a cell. In JSON, `ActiveDays` counts days with tokens and `HistoryDays` counts additional dates in `HistoryOnly`. Overlaps count once. Historical dates do not change token totals, session counts, model rankings or personality rules. Heatmap columns cover consecutive seven-day blocks starting January 1. JSON months run from January through December.
- **Claude Code tokens** include input, cache reads, cache writes and output. **Codex tokens** use `last_token_usage`. Cached input is already part of input, and reasoning tokens are included in output.

### Cost and savings

By default, the annual recap shows output tokens and average tokens per session. Token Autopsy calculates its cost estimates separately. To display your own estimates, enter whole US dollars. Savings cannot exceed cost.

```sh
./agent-wrapped -year 2026 -cost-usd 4827 -savings-usd 1240
```

### Model podium

The podium ranks up to three recognized model IDs by recorded tokens, including cache reads and writes. Ties use alphabetical order. Claude Code reports the message model. Codex uses the token event model when available, otherwise the current turn context. The podium uses dated session logs only. It never adds cumulative statistics from Claude's cache.

Unknown or private deployment names stay off the card. Their tokens still count towards your overall usage. JSON exposes `Models` and `UnattributedTokens`. When no models are recognized, the report skips this card.

### Recorded tool calls

The agent records card, text and JSON count Claude Code assistant `tool_use` blocks and Codex `response_item` entries of type `function_call` or `custom_tool_call`. The scanner checks their timestamps independently of token events. Results are excluded. Repeated call IDs within each agent count once. Missing IDs can lead to overcounting.

These are requests, including ones that may fail or be denied. Zero means no supported calls were observed. Arguments and commands are excluded from reports. You still need at least one usage event to generate a report.

### Most-used tool

The agent records card shows the most frequently requested named tool and its call count, for example **Bash × 134**. The terminal summary and JSON (`MostUsedTool`, `MostUsedToolCount`) include the same result.

The scanner counts exact, case-sensitive names across both agents after deduplication. Different names such as `Bash` and `exec_command` compete separately. Ties go to the alphabetically first name in Go string order. Unnamed calls contribute only to the overall total. If no names are available, the card shows Unavailable and JSON returns an empty name and zero count.

Only recognized built-in names appear in reports. MCP and unrecognized tools compete individually but display as **MCP tool** or **Custom tool** to keep private identifiers out of shared cards.

</details>

<details>
<summary>Developer personalities and scoring thresholds</summary>

The developer type card shows the strongest matching pattern, a measured reason and up to two other qualifying traits. Use `-format json` for `Name`, `Why`, `Traits` and `ToolCalls`. Scores rise linearly from 40% of the pattern’s weight at the threshold to 100% at the strong signal. Timing, session habits and agent mix have weight 1. Token volume and output share have weight 0.70, tool use 0.50, and cache and context patterns 0.45. Ties follow table order. These are playful local heuristics, not population rankings.

| Personality | Pattern | Threshold → strong signal |
| --- | --- | --- |
| Midnight Operator | Events from 22:00 to before 05:00 | 40% → 85% |
| Weekend Warrior | Saturday or Sunday events | 45% → 90% |
| Early Bird | Events from 05:00 to before 09:00 | 40% → 85% |
| Corporate Coder | Weekday events from 09:00 to before 17:00 | 80% → 100% |
| Sprint Specialist | Tokens in the busiest rolling 30 days, with activity spanning over 30 calendar days | 50% → 95% |
| December Convert | All recorded tokens in December | 1 → 15 active days |
| AI Polygamist | Token share of the less used agent | 25% → 50% |
| Cache Whisperer | Cache reads as a share of all input | 80% → 99% |
| Context Hoarder | New input tokens (uncached input + cache writes) per output token | 30 → 120 |
| Output Factory | Output share of total tokens | 40% → 85% |
| Tab Collector | Sessions per active day over at least 3 active days | 5 → 12 |
| Deep Diver | Sessions with a run of at least an hour, averaging up to 2 sessions per active day over at least 3 days | 50% → 95% |
| Token Billionaire | Recorded tokens | 1 billion → 3 billion |
| Marathon Coder | Share of sessions with a run of at least 6 hours (minimum 2 qualifying sessions) | 10% → 50% |
| Consistency Machine | Active days | 250 → 365 |
| Serial Starter | Sessions under 15 minutes with at least two events, out of 500+ sessions | 50% → 100% |
| Terminal Pilot | Bash, shell, shell_command or exec_command | 50% → 90% |
| Code Detective | Read, Grep or Glob | 50% → 90% |
| Patch Artist | Edit, MultiEdit, Write or apply_patch | 50% → 90% |
| Agent Conductor | Agent, Task or spawn_agent | 50% → 90% |

Tool patterns require at least 20 recorded calls. The percentage is the share of the single most-used tool. Cache reads still count toward total tokens. Each personality has a pixel badge, five possible captions and a resolution. The same report always selects the same wording. Different reports can share a caption.

The first 12 patterns require 10 usage events. When no threshold is met, reports with 10+ events check for Tab Collector at 3 sessions per active day, then Consistency Machine at 150 active days. Explorer marks limited or inconclusive evidence. These labels describe the available logs. December activity alone cannot establish when someone first used an agent.

</details>

## Troubleshooting

| Problem | What to check |
| --- | --- |
| No usage found | Check the year and log locations. Try a single JSONL file with `-claude` or `-codex`. |
| Missing months | Run `npx @agent-wrapped/cli -format text` to see which agents contributed. Check archived logs and warnings about skipped records. |
| Browser did not open | Open the printed HTML path or save a copy with `-format html > report.html`. |
| Unknown command or missing `ob` | Follow the [Token Autopsy installation](#token-autopsy) for the GitHub version. |

## Development

From a checkout with Go 1.23+, Node.js 18+ and Python 3.9+, run the same checks as CI.

```sh
go vet ./...
go test ./...
python3 scripts/build-chat-player.py --check
python3 scripts/test_recap.py
node scripts/test-video.cjs
go build .
```

[Apache 2.0 license](LICENSE)
