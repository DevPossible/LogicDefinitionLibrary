import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';

const file = process.argv[2];
const hash = createHash('sha256').update(readFileSync(file)).digest('hex');
const lines = readFileSync('CLI-SHA256SUMS', 'utf8').split(/\r?\n/);
assert.ok(lines.includes(hash + '  ' + file), 'Release archive checksum mismatch');
