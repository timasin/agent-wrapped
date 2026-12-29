# Agent Wrapped

**What did you keep asking AI this year?** Discover your recurring themes, your most unexpected detour and the personality behind your prompts.

[**Get the ChatGPT and Claude skill**](https://raw.githubusercontent.com/timasin/agent-wrapped/main/agent-wrapped-skill.zip) · [**How it works**](#make-your-chat-recap) · [**Coding recap**](#coding-edition) · [**Token Autopsy**](#token-autopsy)

![Four sample conversation cards about writing, learning Spanish, a playful personality and a resolution](docs/chat-preview.png)

*Fictional example. The conversation edition works in chat without a terminal, npm or a coding account.*

## Make your chat recap

1. [Download the skill ZIP](https://raw.githubusercontent.com/timasin/agent-wrapped/main/agent-wrapped-skill.zip) and keep it zipped. [Review the source](skills/agent-wrapped/).
2. In [ChatGPT](https://help.openai.com/en/articles/20001066-skills-in-chatgpt), open **Plugins → Skills → Add → Upload from your computer**. In [Claude](https://support.claude.com/en/articles/12512180-use-skills-in-claude), open **Customize → Skills → + → Create skill**. Upload the ZIP and enable the skill.
3. Start a chat on web or desktop and try this prompt.

> Make my AI Wrapped for this year from the chats you can see. Give me a playful personality, a surprising theme and a resolution. Make shareable cards.

**No upload needed for highlights.** The assistant uses available conversations or examples you supply. It tells you what it could see. A skill cannot unlock every past conversation or reach into your other accounts. If only one thread is visible, the result covers that thread.

The skill returns cards in the chat. Where Python and file downloads are available, it also makes a self-contained HTML replay with the same pixel art and controls as the coding edition. Open it in your browser and swipe through the cards or use the arrow keys.

- **Save card** downloads a 1080 × 1350 PNG.
- **Print / Save PDF** gives you a carousel with one page per card.
- **Play recap** previews the animation. **Save video** records it as MP4 or WebM in supported browsers. Keep the tab visible for the full replay. Each card gets three seconds, so six cards run 18 seconds and seven run 21.

Highlights have a cover, up to five story cards and an optional rhythm card. Export-based replays add measured activity and rankings. Review the cards before sharing. Skill availability and tools vary by account and workspace.

**No Skills menu?** Paste the prompt above in a regular chat for a text recap. The bundled export calculator and replay require the skill.

### Early Bird or Midnight Hacker?

Your **My rhythm** card shows when you chat most. Your chat style gets its own card, so you can be both an Early Bird and a Wordsmith.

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

### Want numbers?

For counts across more conversations, use your account export where available.

- [ChatGPT](https://help.openai.com/en/articles/7260999-exporting-your-chatgpt-history-and-data) — **Settings → Data Controls → Export Data**.
- [Claude](https://support.claude.com/en/articles/9450526-export-your-claude-data) — **Settings → Privacy → Export data**.

Unzip the download on your computer. Conversation files contain private messages. **Uploading a file shares its contents with the chat provider.** Only attach conversation JSON files you are comfortable sharing, such as `conversations.json` or its numbered parts. Leave the rest of the archive on your device.

> Make my 2026 Wrapped from these conversation files. Use Europe/Berlin time. Show me the results and make downloadable cards.

The calculator counts dated user messages, conversations and active days. It finds your peak hour, busiest month and longest thread by user message count. It follows the selected ChatGPT branch when available and counts human messages in Claude. Personalities use playful English keyword rules with a thread-length fallback. Results cover the supplied files only. The replay contains card text and aggregate figures, including daily message counts. It does not embed the original export.

![Sample export replay showing message volume, a prompt podium, daily activity and a chat personality](docs/chat-stats.png)

*Seven cards from an export — cover, messages, prompt mix, activity, chat records, personality and resolution. Figures shown here are fictional.*

## Token Autopsy

**Where did my tokens go?** OpenBricks Token Autopsy reads saved Claude Code and Codex logs locally. The default window includes today and the previous 29 local calendar days. No API key or chat export is required.

After scanning, **Token Autopsy prints a terminal summary and opens a local HTML dashboard**. Explore token categories, cache efficiency, potential loops and project costs. Adjust the cache slider to model savings, or use **Print / Save PDF**. The report works offline and contains aggregate figures and the top project name. The terminal prints the temporary file path so you can open it manually or copy it before the system removes it.

![Example Token Autopsy dashboard with fictional usage](docs/token-autopsy.png)

Run directly from GitHub with npm and Node 18+.

```sh
npx https://codeload.github.com/timasin/agent-wrapped/tar.gz/main autopsy
```

For the short command, install the CLI once with `npm install -g https://codeload.github.com/timasin/agent-wrapped/tar.gz/main`. This also adds the `agent-wrapped` command. With Go 1.23+, use `go install ./cmd/ob` from a checkout instead.

```sh
ob autopsy
ob autopsy --agent claude
ob autopsy --agent codex --days 7
ob autopsy --format text
ob autopsy --format html > autopsy.html
ob autopsy --format json
ob compare --agent codex --days 7
```

Explicit text, HTML and JSON formats write to standard output without opening the browser. The standalone executable also accepts `autopsy`, `token-autopsy` and `compare`. Repeat the same filters for comparisons. To analyze an archive, pass `--claude PATH`, `--codex PATH` or both. Each path accepts a JSONL file or directory. A single explicit path limits the scan to that agent unless you specify `--agent both`.

### How much did caching save?

The dashboard and `ob compare` use the same priced requests for all scenarios. **Without caching** bills all input, including cache reads and writes, at standard input rates. **Net cache savings** subtracts estimated current cost, including cache write premiums, from that baseline. A negative result means the write premiums outweighed the read discounts.

**Additional savings** only models fresh input. Even with billions of cache reads, the slider can show a few cents when nearly all remaining input is cache creation. Existing reads and writes are held fixed. The slider starts at 20%.

### What if you switched models?

Compare the same workload with GPT-5.4, Claude Sonnet 4.6, DeepSeek V4.1 Flash and GPT-OSS 120B on Groq. **Same cache mix** preserves read counts and applies the target's write policy. **No cache** prices all target input at its normal input rate. Both compare with the current cached estimate, independently of the slider. DeepSeek shows two scenarios with all traffic priced off-peak or at peak rates. Requests over target limits are flagged and included for price comparison only.

Rates use [OpenAI](https://developers.openai.com/api/docs/models/gpt-5.4), [Anthropic](https://platform.claude.com/docs/en/about-claude/pricing), [DeepSeek](https://api-docs.deepseek.com/quick_start/pricing/) and [Groq](https://console.groq.com/docs/model/openai%2Fgpt-oss-120b) list prices checked 29 December 2026. This offline calculation sends no requests to these providers. It does not predict quality, changes in tokenization, output length, or whether another provider will achieve the same hit rate.

### Reading the report

- **Coverage.** The scanner looks under `~/.claude/projects` and `~/.codex/sessions`, respecting `CLAUDE_CONFIG_DIR` and `CODEX_HOME`. Missing default folders are optional. Counts cover saved records in the window. Claude requests use message IDs with request IDs as fallback. Codex uses the last usage block and deduplicates cumulative totals within each session when present. Sessions require a valid usage record.
- **Cost.** USD estimates use [Anthropic](https://platform.claude.com/docs/en/about-claude/pricing) and [OpenAI](https://developers.openai.com/api/docs/pricing) standard token rates in the [rate table](internal/autopsy/report.go). Unknown models are excluded from cost and flagged. Rankings use priced requests only. Cache writes default to five minutes unless a one-hour split is logged. Estimates exclude subscription terms, tool fees, special service tiers, regional pricing and discounts. Long-context adjustments are per request for GPT-5.4 and GPT-5.5. Actual invoices may differ.
- **Attribution.** Recorded output is exact for included usage records. The remaining categories estimate input from visible text at four UTF-8 bytes per token. The scanner carries user text, previous output tokens, tool results and visible system or developer text forward until a logged compaction. It caps the sum at each request’s input, scaling down proportionally. Other covers the remainder, including hidden context. Missing system text shows N/A. Truncation, branching, images, reasoning and missing history can affect the mix.
- **Repeated calls** count subsequent calls with the same tool and normalized arguments in a session. Three or more consecutive identical calls count as one potential loop. A different call, user text or compaction ends the streak. Results larger than 16,000 bytes count as oversized. These are review signals. Intentional retries and polling can trigger them.
- **Cache efficiency** is the share of all input tokens served by cache reads. Codex already includes hits in its input count. Claude reports them separately. The comparison models moving 20% of fresh uncached input to existing cache entries. It assumes no new writes and unchanged output. This is a hypothetical scenario, not a forecast.
- **Privacy.** Analysis runs locally. The report shows a project directory basename derived from the logged working directory. Review it before sharing. Prompt bodies, tool arguments, session IDs and full paths are omitted from the report.

## Coding edition

For **Claude Code and Codex** users, the separate local app creates up to seven cards and an 18- or 21-second video from saved coding logs. It runs offline without an AI account. The downloads, npm command and technical reference below apply only to the coding edition.

[**Download the coding app**](#download-and-run) · [**Run with npm**](#run-with-one-command)

![Fictional examples of coding activity, top models and a developer personality](docs/preview.png)

## Download and run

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

## Run with one command

On macOS, Linux or Windows with Node.js 18+ and npm, run this from any directory:

```sh
npx @agent-wrapped/cli
```

Review the package when npm asks for approval. The CLI then reads local Claude Code and Codex logs and opens your recap in the browser. The first run downloads a checksum-verified native executable for your platform. No Go build, manual clone or API key is required. To explicitly request the latest release, run `npx @agent-wrapped/cli@latest`.

To try fictional data without reading session logs:

```sh
npx @agent-wrapped/cli -demo
```

<details>
<summary>Other installation options</summary>

To try the development version directly from GitHub:

```sh
npx https://codeload.github.com/timasin/agent-wrapped/tar.gz/main
```

### Install and run without Node.js on macOS or Linux

```sh
curl -fsSL https://raw.githubusercontent.com/timasin/agent-wrapped/main/install.sh | sh
```

This runs the [installer](install.sh), replaces any previous installation at `~/.local/bin/agent-wrapped` and opens your recap. No sudo or shell configuration changes. Run `~/.local/bin/agent-wrapped` again offline, or just `agent-wrapped` if that directory is on your PATH. Repeat the installer to update.

Both methods support x64 and ARM64. Installation and npm package resolution use the internet. Log processing stays local. The npm launcher caches binaries under `~/.agent-wrapped/`. To uninstall, remove the installed executable or the launcher cache, depending on the method used.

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

## How much of my year does it cover?

By default, the CLI selects the **current calendar year**, from January 1 through the latest available activity in that year. To revisit a specific year, run:

```sh
./agent-wrapped -year 2026
```

The CLI uses your computer’s local clock when grouping events by year, day and hour. Cached dates without a timestamp stay on their recorded calendar day. A session crossing New Year's Eve can appear in both years, with only the relevant events counted in each report.

**The recap is only as complete as your local logs.** If you changed laptops in October and only have logs from October onward, the recap covers those months. It cannot recover deleted logs or fetch history from your provider. The default scan also checks `~/.claude/history.jsonl` timestamps and dated activity in `~/.claude/stats-cache.json`. These sources can recover calendar days without restoring missing token counts. Explicit agent paths disable this extra scan. A blank day in the heatmap can mean no activity or missing records. The CLI cannot tell which.

## How it works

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

## Save and share

Swipe, use the arrow keys or select a chapter. Choose **Save card** for a 1080 × 1350 PNG. For a LinkedIn carousel, choose **Print / Save PDF**, select your browser's PDF destination and check that the preview shows one page per card.

Choose **Play recap** for an animated preview. **Save video** records the 1080 × 1350 canvas locally in real time. Keep the tab visible for the full replay. Each card gets three seconds, so six cards run 18 seconds and seven run 21. The browser saves a silent H.264 MP4 when supported, otherwise WebM. Recording requires browser support for canvas capture and MediaRecorder. No camera, microphone, or screen recording permission is needed.

Cards and videos include the local-history disclaimer. The demo uses a separate simulated-data label.

For a terminal summary or a saved report, use one of these commands:

```sh
./agent-wrapped -format text
./agent-wrapped -format html > wrapped.html
./agent-wrapped -format svg > wrapped.svg
./agent-wrapped -format json > wrapped.json
```

The HTML file contains the full interactive recap. The SVG is a single overview with a monthly chart. JSON includes aggregate daily and hourly data.

**Privacy:** The CLI makes no network requests and sends no telemetry. Reports exclude prompts, responses, tool arguments, session IDs and source paths. Browser mode prints the location of a temporary HTML file that may remain on disk after exit. Delete it when finished if you want to remove the recap. Share a single PNG to reveal only that card.

## Understanding your results

- **Usage events** are accepted records with token usage. One event does not necessarily equal one prompt, tool call or agent loop.
- **Sessions and token-backed active days** require at least one usage event. Session duration spans the first and last observed events in the selected year and includes idle time. A single event gives a duration of zero. For Marathon Coder and Deep Diver, a gap over 30 minutes between usage events starts a new run. Only the longest run per session counts. This estimates sustained activity from timestamps.
- **Activity** uses event count for the busiest hour and token volume for the top agent, busiest month and peak day. Tied peak days use the earliest date. Orange cells mark history-only days. Purple, teal and lime show increasing daily token volume relative to the busiest day. Even one token lights up a cell. In JSON, `ActiveDays` counts days with tokens and `HistoryDays` counts additional dates in `HistoryOnly`. Overlaps count once. Historical dates do not change token totals, session counts, model rankings or personality rules. Heatmap columns cover consecutive seven-day blocks starting January 1. JSON months run from January through December.
- **Claude Code tokens** include input, cache reads, cache writes and output. **Codex tokens** use `last_token_usage`. Cached input is already part of input, and reasoning tokens are included in output.

### Cost and savings

The CLI does not fetch prices or calculate a bill. By default, the cards show output tokens and average tokens per session. To display your own estimates, enter whole US dollars. Savings cannot exceed cost.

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

### Developer personality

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

## Troubleshooting

- **No usage found:** Check the year and log locations. Try a single known file with `-claude` or `-codex`. The CLI exits with a nonzero status if no matching usage is found.
- **Totals look low:** Check for missing archives, custom paths and warnings about malformed records. Unsupported event formats may be ignored. Run `./agent-wrapped -format text` to see which agents contributed tokens.
- **Browser did not open:** Open the printed HTML path manually or use `-format html` to save a portable copy.

## Development

Run `go test ./...` and `go vet ./...`. Tests use synthetic data.

[Apache 2.0 license](LICENSE)
