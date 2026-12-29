Run Agent Wrapped without Node.js, npm or Go. Choose the file for your computer under **Assets**.

- **Mac** — Choose macos-arm64 for Apple silicon or macos-amd64 for Intel. Extract the ZIP and open Agent-Wrapped.command.
- **Windows** — Choose windows-amd64 for Intel or AMD, or windows-arm64 for ARM. Open the EXE.
- **Linux** — Extract the matching ZIP and run `./agent-wrapped` from the extracted directory.

The executable opens your report in your browser. The report uses only activity saved on this computer. The builds are unsigned, so operating system security controls may restrict opening them. SHA256SUMS.txt lists the download checksums. The automatic source archives are for developers.

Run the executable with `autopsy` for a 30-day Claude Code and Codex report. Use `autopsy --agent claude` or `autopsy --agent codex` to select one agent. Costs and input attribution are estimates.

Token Autopsy now opens an offline HTML dashboard with a cache simulator and PDF printing. Use `--format text` for terminal-only output.

Compare net cache savings, additional reuse and alternative model prices with or without cache hits in the dashboard or with `ob compare`.
