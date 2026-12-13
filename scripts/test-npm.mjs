// Exercise the exact packed npm artifact in an empty consumer project.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { appendFileSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const [archive, version] = process.argv.slice(2);
const cwd = mkdtempSync(join(tmpdir(), 'ldl npm '));
const app = join(cwd, 'node_modules', '@devpossible', 'ldl');
function run(program, args, expected = 0) {
  const result = spawnSync(program, args, { cwd, encoding: 'utf8' });
  if (result.error) throw result.error;
  assert.equal(result.status, expected, result.stdout + result.stderr);
  return result.stdout;
}
try {
  writeFileSync(join(cwd, 'package.json'), '{"private":true}\n');
  const options = ['install', '--prefix', cwd, '--offline', '--ignore-scripts', '--no-audit', '--no-fund', resolve(archive)];
  if (process.platform === 'win32') {
    // npm.cmd needs a command interpreter. Use the npm JS entrypoint instead.
    const npm = process.env.npm_execpath || join(process.execPath, '..', 'node_modules/npm/bin/npm-cli.js');
    run(process.execPath, [npm, ...options]);
  } else {
    run('npm', options);
  }
  const pkg = JSON.parse(readFileSync(join(app, 'package.json')));
  assert.equal(pkg.name, '@devpossible/ldl');
  assert.equal(pkg.version, version);
  const ldl = (args, status) => process.platform === 'win32'
    ? run(process.execPath, [join(app, pkg.bin.ldl), ...args], status)
    : run(join(cwd, 'node_modules/.bin/ldl'), args, status);
  assert.equal(ldl(['version']).trim(), version);
  assert.match(ldl(['export', '--list']), /skills\/ldl-extract\/SKILL\.md/);
  ldl(['export', '--out', 'offline kit']);
  ldl(['export', '--out', 'offline kit'], 1);
  const kit = join(cwd, 'offline kit');
  assert.equal(readFileSync(join(kit, 'ldl-helper/VERSION'), 'utf8'), version);
  assert.match(readFileSync(join(kit, 'skills/ldl-sales-reviews/SKILL.md'), 'utf8'), /sales\.reviews\.summary/);
  assert.ok(readFileSync(join(kit, 'docs/design.md')).length);
  ldl(['init', '--out', 'pricing demo']);
  const manifest = ['--manifest', 'pricing demo/ldl.json'];
  assert.match(ldl(['validate', ...manifest]), /2 operations, 15 cases/);
  assert.equal(JSON.parse(ldl(['plan', ...manifest])).nodes.length, 2);
  ldl(['translate', ...manifest]);
  ldl(['verify', ...manifest, '--locked', '--offline']);
  appendFileSync(join(cwd, 'generated/cases.feature'), '# drift\n');
  ldl(['check', ...manifest], 1);
  console.log('Verified @devpossible/ldl', version, process.platform, process.arch);
} finally {
  rmSync(cwd, { recursive: true, force: true });
}
