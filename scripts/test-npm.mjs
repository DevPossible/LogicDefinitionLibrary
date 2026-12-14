// Exercise the exact packed npm artifact in an empty consumer project.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { appendFileSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, realpathSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const [archive, version] = process.argv.slice(2);
// The host's temp directory may be an alias such as /var on macOS.
const cwd = mkdtempSync(join(realpathSync.native(tmpdir()), 'ldl npm '));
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
  const scratch = join(cwd, 'session draft.ton');
  // Replay each skill's inspection through the CLI and a scoped MCP client.
  const inspections = [
    ['extract', 'discount.ldl.ton', 'requirement', 'D1'],
    ['migrate', 'dashboard.application.ton', 'surface', 'review'],
    ['publish', 'governance.ldl.ton', 'policy', 'P003'],
    ['consume', 'adoption/edit.ton', 'target', 'sales.reviews.editNote']
  ];
  for (const [workflow, path, kind, id] of inspections) {
    const file = resolve('docs/examples', path);
    const page = JSON.parse(ldl(['get', file, kind, id]));
    assert.equal(page.total, 1, workflow);
    assert.equal(page.items[0].id, id, workflow);
    const steps = [
      { id: 1, method: 'initialize', params: { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: workflow, version } } },
      { method: 'notifications/initialized' },
      { id: 2, method: 'tools/call', params: { name: 'ldl_get', arguments: { kind, id } } }
    ];
    const transcript = steps.map(step => JSON.stringify({ jsonrpc: '2.0', ...step })).join('\n') + '\n';
    const output = ldl(['mcp', '--file', file, '--stdio'], 0, transcript).trim().split('\n');
    const response = JSON.parse(output[1]);
    assert.equal(response.id, 2, workflow);
    assert.deepEqual(JSON.parse(response.result.content[0].text), page, workflow);
  }
  assert.match(ldl(['explain', 'sales', '--governance', resolve('docs/examples/governance.ldl.ton'), '--scope', 'userEdits']), /P003/);
  const source = readFileSync(resolve('docs/examples/discount.ldl.ton'));
  const demo = join(cwd, 'discount.ldl.ton');
  writeFileSync(demo, source);
  const feature = ldl(['gherkin', demo]);
  assert.match(feature, /@rule\.D1\n  Scenario: D1\n    Given /);
  assert.match(feature, /# Requirement "D2": "Return RANGE/);
  assert.equal(feature.match(/\n  Scenario: /g).length, 1);
  const edit = ['add', demo, 'requirement', 'D3', '--given', 'a price in cents',
    '--when', 'the discount rate is zero percent', '--then', 'the amount saved is zero cents',
    '--case-id', 'zeroRate', '--arg-number', '300', '--arg-number', '0', '--result-number', '0'];
  const preview = JSON.parse(ldl([...edit, '--dry-run']));
  assert.deepEqual(readFileSync(demo), source);
  ldl([...edit, '--if-sha256', preview.sha256]);
  const candidate = readFileSync(demo, 'utf8');
  const updated = JSON.parse(ldl(['read', demo]));
  assert.equal(updated.specVersion, '1.1');
  assert.equal(updated.cases.at(-1).source, '#RQ3');
  ldl(['gherkin', demo, '--out', 'requirements.feature']);
  assert.match(readFileSync(join(cwd, 'requirements.feature'), 'utf8'), /@rule\.D3 @RQ3\n  Scenario: D3\n    Given a price in cents/);
  assert.ok(candidate.includes('// Keep both ties.'));
  assert.ok(candidate.endsWith(source.toString().slice(source.indexOf('// Additional checks'))));
  ldl(['remove', demo, 'requirement', 'RQ3'], 1);
  assert.equal(readFileSync(demo, 'utf8'), candidate);
  const pricing = ['discount', 'round'].map(name => resolve('docs/examples/' + name + '.ldl.ton'));
  ldl(['bundle', ...pricing, manifest[1], '--out', 'pricing.bundle.ton']);
  const bundled = ['--bundle', 'pricing.bundle.ton', '--manifest', 'discount.consumer.ton'];
  assert.equal(ldl(['plan', ...bundled]), ldl(['plan', ...manifest]));
  ldl(['unbundle', 'pricing.bundle.ton', '--out', 'sources']);
  assert.deepEqual(readFileSync(join(cwd, 'sources/discount.ldl.ton')), source);
  ldl(['merge', ...pricing, '--id', 'example/pricing', '--version', '1.0.0', '--domain', 'pricing', '--out', 'merged.ton']);
  assert.deepEqual(JSON.parse(ldl(['read', 'merged.ton'])).domain.definitions.discount.calls, ['nearest']);
  writeFileSync(scratch, source);
  const requests = [
    { id: 1, method: 'initialize', params: { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: 'npm-test', version } } },
    { method: 'notifications/initialized' },
    { id: 2, method: 'tools/list' },
    { id: 3, method: 'tools/call', params: { name: 'ldl_rename', arguments: { kind: 'case', id: 'tie', newId: 'newTie' } } },
    { id: 4, method: 'tools/call', params: { name: 'ldl_get', arguments: { kind: 'case', id: 'newTie' } } }
  ];
  const input = requests.map(req => JSON.stringify({ jsonrpc: '2.0', ...req })).join('\n') + '\n';
  const replies = ldl(['mcp', '--stdio', '--file', scratch], 0, input).trim().split('\n').map(line => JSON.parse(line));
  assert.deepEqual(replies.map(reply => reply.id), [1, 2, 3, 4]);
  assert.equal(replies[0].result.protocolVersion, '2025-06-18');
  assert.ok(replies[1].result.tools.some(tool => tool.name === 'ldl_save'));
  assert.equal(JSON.parse(replies[2].result.content[0].text).dirty, true);
  assert.equal(JSON.parse(replies[3].result.content[0].text).items[0].id, 'newTie');
  assert.deepEqual(readFileSync(scratch), source, 'EOF must discard unsaved edits');
  assert.match(ldl(['validate', ...manifest]), /2 operations, 15 cases/);
  assert.equal(JSON.parse(ldl(['plan', ...manifest])).nodes.length, 2);
  assert.match(ldl(['explain', 'example/round', ...manifest]), /discount -> example\/round@1\.0\.0#nearest/);
  ldl(['translate', ...manifest]);
  ldl(['verify', ...manifest, '--locked', '--offline']);
  appendFileSync(join(cwd, 'generated/cases.feature'), '# drift\n');
  ldl(['check', ...manifest], 1);
  const adoption = ['--adoption', resolve('docs/examples/adoption/edit.ton'), '--out', 'review'];
  ldl(['translate', ...adoption]);
  ldl(['verify', ...adoption], 1);
  run(process.execPath, [resolve('scripts/observe-reviews.mjs'), 'review/resolved.json', 'observed.json']);
  assert.match(ldl(['verify', ...adoption, '--observations', 'observed.json', '--locked', '--offline']), /3 policies, 4 cases/);
  console.log('Verified @devpossible/ldl', version, process.platform, process.arch);
} finally {
  rmSync(cwd, { recursive: true, force: true });
}
