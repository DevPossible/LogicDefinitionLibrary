import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';

const [, , input, policy] = process.argv;
assert.ok(['up', 'even'].includes(policy));

function nearest(n, d) {
  if (!Number.isInteger(n) || n < 0 || n > 100000000 ||
      !Number.isInteger(d) || d < 1 || d > 10000) return 'RANGE';
  const whole = Math.floor(n / d);
  const twice = 2 * (n % d);
  if (twice === d && policy === 'even') return whole + whole % 2;
  return twice >= d ? whole + 1 : whole;
}

function discount(cents, percent) {
  if (!Number.isInteger(cents) || cents < 0 || cents > 1000000 ||
      !Number.isInteger(percent) || percent < 0 || percent > 100) return 'RANGE';
  return nearest(cents * percent, 100);
}

let cases = 0;
const functions = { 'example/discount': discount, 'example/round': nearest };
for (const library of JSON.parse(readFileSync(input, 'utf8'))) {
  for (const test of library.cases) {
    assert.equal(functions[library.id](...test.args), test.result ?? test.error,
      library.id + '/' + test.id + ' failed');
    cases++;
  }
}

assert.deepEqual([nearest(1, 2), nearest(3, 2), nearest(4999, 10000), nearest(100000000, 10000)],
  [policy === 'up' ? 1 : 0, 2, 0, 10000]);
for (const pair of [[1, 10001], [-1, 1], [1.5, 2], [100000001, 3]]) {
  assert.equal(nearest(...pair), 'RANGE');
}
assert.deepEqual([discount(1, 50), discount(3, 50), discount(1999, 15), discount(1, 101)],
  [policy === 'up' ? 1 : 0, 2, 300, 'RANGE']);
assert.equal(discount(1, 0.5), 'RANGE');
assert.equal(discount('1', 50), 'RANGE');

const values = [];
for (let cents = 0; cents <= 500; cents++) {
  let last = 0;
  for (let percent = 0; percent <= 100; percent++) {
    const saving = discount(cents, percent);
    assert.ok(last <= saving && saving <= cents, [cents, percent].join(','));
    values.push(saving);
    last = saving;
  }
}
const sha256 = createHash('sha256').update(values.join(',')).digest('hex');
console.log(JSON.stringify({ cases, pairs: values.length, sha256 }));
