'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const { buildQuery } = require('../src/build');
const { bindPagination } = require('../src/params');

test('compiles a single-node query with one property filter', () => {
  const compiled = buildQuery({
    label: 'Person',
    props: { name: 'Alice' },
  });

  assert.match(compiled.cypher, /MATCH \(n:`Person`\)/);
  assert.match(compiled.cypher, /WHERE n\.`name` = 'Alice'/);
  assert.match(compiled.cypher, /RETURN n/);
  assert.deepEqual(compiled.params, {});
});

test('compiles a relationship traversal', () => {
  const compiled = buildQuery({
    label: 'Person',
    relType: 'KNOWS',
    direction: 'out',
  });

  assert.match(compiled.cypher, /MATCH \(n:`Person`\)-\[`KNOWS`\]->\(m\)/);
  assert.match(compiled.cypher, /RETURN n/);
});

test('renders a normal page window', () => {
  const pagination = bindPagination({ limit: '25', skip: '5' });

  assert.equal(pagination.clause, 'SKIP 5 LIMIT 25');
});

test('applies a default page window when none is supplied', () => {
  const pagination = bindPagination({});

  assert.equal(pagination.clause, 'SKIP 0 LIMIT 20');
});

test('includes ordering after the return clause', () => {
  const compiled = buildQuery({
    label: 'Person',
    orderBy: 'name',
    order: 'desc',
  });

  assert.match(compiled.cypher, /ORDER BY n\.`name` DESC/);
});
