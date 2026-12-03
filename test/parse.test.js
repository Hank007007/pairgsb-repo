import assert from 'node:assert/strict';
import test from 'node:test';

import { buildLookup, formatSecret, parseSecret } from '../src/secret/parse.js';

test('parseSecret splits a well-formed secret into its documented segments', () => {
  const secret = formatSecret({ env: 'prod', slug: 'acme-portal', random: 'a'.repeat(32) });
  assert.equal(secret.startsWith('sr_prod_acme-portal_'), true);

  const parsed = parseSecret(secret);
  assert.ok(parsed);
  assert.equal(parsed.prefix, 'sr');
  assert.equal(parsed.env, 'prod');
  assert.equal(parsed.slug, 'acme-portal');
  assert.equal(parsed.random, 'a'.repeat(32));
  assert.equal(parsed.raw, secret);
  assert.equal(parsed.lookup, 'sr_prod_acme-portal');
});

test('buildLookup stops before the random segment', () => {
  assert.equal(buildLookup({ env: 'staging', slug: 'billing' }), 'sr_staging_billing');
});

test('parseSecret rejects strings that do not match the format', () => {
  for (const bad of [
    '',
    'sr_prod_slug',
    'sr_prod_slug_short',
    'xx_prod_slug_' + 'a'.repeat(32),
    'sr_Prod_slug_' + 'a'.repeat(32),
    'sr_prod_bad_slug_' + 'a'.repeat(32),
    null,
    42,
  ]) {
    assert.equal(parseSecret(bad), null, `expected null for ${String(bad)}`);
  }
});
