#!/usr/bin/env node
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { createHash } = require('node:crypto');
const { gunzipSync } = require('node:zlib');
const { revision, sha256 } = require('./builds.json');

async function run() {
  const windows = process.platform === 'win32';
  const platform = windows ? 'windows' : process.platform;
  const arch = process.arch === 'x64' ? 'amd64' : process.arch;
  const target = platform + '-' + arch;
  const digest = sha256[target];
  if (!digest) throw new Error('Unsupported platform: ' + target);
  const dir = path.join(os.homedir(), '.agent-wrapped', target, digest);
  const binary = path.join(dir, windows ? 'agent-wrapped.exe' : 'agent-wrapped');
  if (!fs.existsSync(binary)) {
    const url = 'https://raw.githubusercontent.com/timasin/agent-wrapped/' + revision + '/' + target + '.gz';
    const response = await fetch(url, { signal: AbortSignal.timeout(60000) });
    if (!response.ok) throw new Error('CLI download failed: HTTP ' + response.status);
    const bytes = Buffer.from(await response.arrayBuffer());
    if (createHash('sha256').update(bytes).digest('hex') !== digest) {
      throw new Error('CLI checksum mismatch. Download discarded.');
    }
    fs.mkdirSync(dir, {recursive:true, mode:0o700});
    const tmp = fs.mkdtempSync(path.join(dir, 'install-'));
    try {
      const file = path.join(tmp, 'cli');
      fs.writeFileSync(file, gunzipSync(bytes), {mode:0o755});
      fs.renameSync(file, binary);
    } finally {
      fs.rmSync(tmp, {recursive:true, force:true});
    }
  }
  // Only npm releases include this marker. GitHub installs keep the GitHub command.
  process.env.AGENT_WRAPPED_SOURCE = fs.existsSync(path.join(__dirname, 'registry-launch')) ? 'npm' : 'github';
  const result = spawnSync(binary, process.argv.slice(2), {stdio:'inherit'});
  if (result.error) throw result.error;
  process.exitCode = result.status ?? 1;
}
run().catch(error => {
  console.error('Agent Wrapped:', error.message);
  process.exitCode = 1;
});
