// Keep the GitHub landing page intact while packaging the CLI documentation.
const fs = require('node:fs');
const path = require('node:path');
const root = path.resolve(__dirname, '..');
const dest = path.join(root, 'dist', 'npm');
fs.mkdirSync(dest, {recursive: true});
for (const name of ['cli.cjs', 'builds.json', 'LICENSE', 'package.json', 'npm/README.md']) {
  fs.copyFileSync(path.join(root, name), path.join(dest, path.basename(name)));
}
