// Exercise the exact packed npm artifact in an empty consumer project.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { appendFileSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const [archive, version] = process.argv.slice(2);
const cwd = mkdtempSync(join(tmpdir(), 'ldl npm '));
const app = join(cwd, 'node_modules', '@devpossible', 'ldl');
function run(program, args, expected = 0, input = '') {
  const result = spawnSync(program, args, { cwd, encoding: 'utf8', input });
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
  const ldl = (args, status, input) => process.platform === 'win32'
    ? run(process.execPath, [join(app, pkg.bin.ldl), ...args], status, input)
    : run(join(cwd, 'node_modules/.bin/ldl'), args, status, input);
  assert.equal(ldl(['version']).trim(), version);
  const paths = ldl(['export', '--list']).trim().split('\n');
  assert.equal(paths.length, 7);
  const skills = ['ldl-consume', 'ldl-extract', 'ldl-publish'];
  assert.deepEqual(paths.filter(path => path.endsWith('/SKILL.md')), skills.map(name => name + '/SKILL.md'));
  const before = readdirSync(cwd);
  assert.match(ldl(['init'], 0, 'extract\n\n'), /Installed/);
  assert.deepEqual(readdirSync(cwd).filter(path => !before.includes(path)), ['.agents']);
  assert.match(ldl(['install', '--workflow', 'migrate']), /Already installed/);
  mkdirSync(join(cwd, '.claude'));
  ldl(['install', '--workflow', 'consume']);
  ldl(['install', '--workflow', 'publish', '--agent', 'github']);
  const custom = join(cwd, '.claude/skills/ldl-consume/SKILL.md');
  assert.match(ldl(['update', '--skills']), /Current/);
  writeFileSync(custom, 'customized');
  ldl(['init', '--workflow', 'consume'], 1);
  ldl(['update', '--skills', '--apply'], 1);
  assert.equal(readFileSync(custom, 'utf8'), 'customized');
  assert.match(readFileSync(join(cwd, '.github/skills/ldl-publish/SKILL.md'), 'utf8'), /name: ldl-publish/);
  ldl(['export', '--out', 'offline kit']);
  ldl(['export', '--out', 'offline kit'], 1);
  const kit = join(cwd, 'offline kit');
  assert.deepEqual(readdirSync(kit).sort(), skills);
  for (const path of paths) {
    assert.deepEqual(readFileSync(join(kit, path)), readFileSync(new URL('../skills/' + path, import.meta.url)));
  }
  // Test fixtures stay in the repository, outside the tarball and the executable.
  const manifest = ['--manifest', resolve('docs/examples/discount.consumer.ton')];
  assert.equal(JSON.parse(ldl(['read', resolve('docs/examples/discount.ldl.ton')])).cases.length, 10);
  assert.match(ldl(['validate', ...manifest]), /2 operations, 15 cases/);
  assert.equal(JSON.parse(ldl(['plan', ...manifest])).nodes.length, 2);
  assert.match(ldl(['explain', 'example/round', ...manifest]), /discount -> example\/round@1\.0\.0#nearest/);
  ldl(['translate', ...manifest]);
  ldl(['verify', ...manifest, '--locked', '--offline']);
  appendFileSync(join(cwd, 'generated/cases.feature'), '# drift\n');
  ldl(['check', ...manifest], 1);
  console.log('Verified @devpossible/ldl', version, process.platform, process.arch);
} finally {
  rmSync(cwd, { recursive: true, force: true });
}
