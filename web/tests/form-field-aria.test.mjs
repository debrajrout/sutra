import test from 'node:test';
import assert from 'node:assert/strict';
import { fieldAriaProps, fieldLinks, mergeDescribedBy } from '../src/lib/formFieldAria.mjs';

test('a control inside a field refers to its shown hint and keeps its own described-by ids', () => {
  const links = fieldLinks('wf-run-timeout', '30m', undefined);
  assert.deepEqual(links, { hintId: 'wf-run-timeout-hint', errorId: undefined });
  assert.deepEqual(
    fieldAriaProps(links, { describedBy: 'custom-help' }),
    { 'aria-describedby': 'custom-help wf-run-timeout-hint', 'aria-invalid': undefined },
  );
});

test('a field error is referenced and marks the control invalid', () => {
  const links = fieldLinks('wf-run-timeout', '30m', 'Use a value such as 30m');
  assert.deepEqual(
    fieldAriaProps(links),
    { 'aria-describedby': 'wf-run-timeout-hint wf-run-timeout-error', 'aria-invalid': true },
  );
});

test('a field with neither hint nor error refers to nothing and keeps the caller aria-invalid', () => {
  assert.deepEqual(fieldLinks('wf-run-timeout'), { hintId: undefined, errorId: undefined });
  assert.deepEqual(
    fieldAriaProps(fieldLinks('wf-run-timeout'), { invalid: false }),
    { 'aria-describedby': undefined, 'aria-invalid': false },
  );
});

test('clearing the error removes its reference and keeps the caller aria-invalid', () => {
  const links = fieldLinks('wf-run-timeout', '30m', undefined);
  assert.deepEqual(
    fieldAriaProps(links, { invalid: false }),
    { 'aria-describedby': 'wf-run-timeout-hint', 'aria-invalid': false },
  );
});

test('a control outside any field passes its own attributes through', () => {
  assert.deepEqual(fieldAriaProps(null, { describedBy: 'help', invalid: true }), {
    'aria-describedby': 'help',
    'aria-invalid': true,
  });
});

test('merged described-by lists keep order and drop repeats and blanks', () => {
  assert.equal(mergeDescribedBy('a', undefined, ' b  a ', false, ''), 'a b');
  assert.equal(mergeDescribedBy(undefined, null), undefined);
});
