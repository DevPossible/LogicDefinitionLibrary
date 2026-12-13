import { chmodSync, copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const [version, binaries, dest] = process.argv.slice(2);
if (process.platform === 'win32') {
  throw new Error('Stage the release on Linux to preserve Unix executable permissions in npm pack.');
}
if (!/^\d+\.\d+\.\d+$/.test(version) || !binaries || !dest) {
  throw new Error('Expected a release version, binary directory and new staging directory');
}
const source = new URL('../npm/', import.meta.url);
const pkg = JSON.parse(readFileSync(new URL('package.json', source)));
pkg.version = version;
mkdirSync(dest);
mkdirSync(join(dest, 'native'));
writeFileSync(join(dest, 'package.json'), JSON.stringify(pkg, null, 2) + '\n');
for (const file of ['README.md', 'ldl.cjs']) {
  copyFileSync(new URL(file, source), join(dest, file));
}
chmodSync(join(dest, 'ldl.cjs'), 0o755);
for (const os of ['windows', 'linux', 'darwin']) {
  for (const arch of ['amd64', 'arm64']) {
    const file = 'ldl-' + os + '-' + arch + (os === 'windows' ? '.exe' : '');
    const target = join(dest, 'native', file);
    copyFileSync(join(binaries, file), target);
    chmodSync(target, 0o755);
  }
}
