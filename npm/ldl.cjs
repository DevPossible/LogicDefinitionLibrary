#!/usr/bin/env node
const { spawnSync } = require('node:child_process');
const { join } = require('node:path');

const os = { win32: 'windows', linux: 'linux', darwin: 'darwin' }[process.platform];
const arch = { x64: 'amd64', arm64: 'arm64' }[process.arch];
if (!os || !arch) {
  console.error('ldl: unsupported platform', process.platform, process.arch);
  process.exitCode = 1;
} else {
  const file = 'ldl-' + os + '-' + arch + (os === 'windows' ? '.exe' : '');
  const child = spawnSync(join(__dirname, 'native', file), process.argv.slice(2), { stdio: 'inherit' });
  if (child.error) console.error('ldl:', child.error.message);
  process.exitCode = child.status ?? 1;
}
