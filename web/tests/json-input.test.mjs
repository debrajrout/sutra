import test from 'node:test';
import assert from 'node:assert/strict';
import { parseJsonInput } from '../src/lib/json.ts';

test('blank input omits the value while JSON null supplies one', () => {
  assert.deepEqual(parseJsonInput(''), { ok: true, value: undefined });
  assert.deepEqual(parseJsonInput(' \t\n '), { ok: true, value: undefined });
  assert.deepEqual(parseJsonInput(' null '), { ok: true, value: null });
});

test('falsy JSON values keep their types', () => {
  assert.deepEqual(parseJsonInput('false'), { ok: true, value: false });
  assert.deepEqual(parseJsonInput('0'), { ok: true, value: 0 });
  assert.deepEqual(parseJsonInput('""'), { ok: true, value: '' });
});

test('nested workflow input preserves objects and arrays', () => {
  const input = '{"order":{"id":"007","items":[0,false,null]}}';
  assert.deepEqual(parseJsonInput(input), {
    ok: true,
    value: { order: { id: '007', items: [0, false, null] } },
  });
});

test('malformed JSON returns an error instead of throwing', () => {
  const result = parseJsonInput('{"order":');
  assert.equal(result.ok, false);
  assert.match(result.error, /\S/);
});
