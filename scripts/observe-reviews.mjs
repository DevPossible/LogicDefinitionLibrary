// An independent implementation of the two training targets.
// Read case inputs only. The Go verifier owns expected results and policy checks.
import { readFileSync, writeFileSync } from 'node:fs';

const [resolved, destination, fault] = process.argv.slice(2);
if (!destination || (fault && fault !== '--omit-audit')) {
  throw new Error('Expected resolved.json, output path and optional --omit-audit');
}
const { selection, fingerprint, format } = JSON.parse(readFileSync(resolved, 'utf8'));
if (format !== 'ldl-domain-resolved-draft/1') throw new Error('Unsupported resolution');

function editNote({ args, given }) {
  const [id, expected, note, requestId] = args;
  const rows = new Map([[id, { revision: given.revision, note: null }]]);
  const completed = new Map();
  const audit = [];
  const append = entry => {
    if (!given.auditAvailable) throw new Error('AUDIT_UNAVAILABLE');
    audit.push(entry);
  };
  function commit() {
    if (completed.has(requestId)) return completed.get(requestId);
    const prior = rows.get(id);
    if (prior.revision !== expected) return { error: 'STALE' };
    const revision = prior.revision + 1;
    if (!fault) {
      try {
        append({
          actor: given.actor, at: given.at, record: id, fields: ['note'],
          beforeRevision: prior.revision, afterRevision: revision
        });
      } catch (error) {
        if (error.message === 'AUDIT_UNAVAILABLE') return { error: error.message };
        throw error;
      }
    }
    rows.set(id, { revision, note });
    const result = { result: revision };
    completed.set(requestId, result);
    return result;
  }
  if (![1, 2].includes(given.attempts)) throw new Error('Unsupported delivery count');
  let outcome;
  for (let i = 0; i < given.attempts; i++) outcome = commit();
  const stored = rows.get(id);
  return { ...outcome, revision: stored.revision, changed: stored.note === note, records: rows.size, audit };
}

function observe(name, input) {
  switch (name) {
    case 'editNote': return editNote(input);
    case 'status': return { result: input.row.status };
    case 'note': return { result: input.row.note };
    case 'summary': {
      const [status, note] = input.replies;
      if (status === 'NOT_FOUND' || note === 'NOT_FOUND') return { error: 'NOT_FOUND' };
      return { result: { status, note } };
    }
    default: throw new Error('Unsupported review operation');
  }
}

const cases = {};
for (const [id, input] of Object.entries(selection.cases)) {
  const [domain, module, name] = id.split('.');
  if (domain !== 'sales' || module !== 'reviews') throw new Error('Unexpected case owner');
  cases[id] = observe(name, input);
}
const report = { format: 'ldl-observations-draft/1', target: selection.target, fingerprint, cases };
writeFileSync(destination, JSON.stringify(report, null, 2) + '\n', { flag: 'wx' });
