import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createJwksClient } from '../src/jwt/jwks.js';
import { verifyAccessToken } from '../src/jwt/verify.js';
import { AuthError } from '../src/util/errors.js';
import {
  rsaKeyPair,
  makeAccessToken,
  jwksFor,
  mutableFetch,
  staticFetch,
  jwkThumbprint,
} from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const JWKS_URL = 'https://issuer.example.com/.well-known/jwks.json';

function clientWith(source, options = {}) {
  return createJwksClient({ url: JWKS_URL, fetchJwks: source, ...options });
}

test('rotation (INC-2402): an unknown kid triggers a refresh and the new token verifies', async () => {
  const oldKey = rsaKeyPair('key-1');
  const newKey = rsaKeyPair('key-2');
  const source = mutableFetch(jwksFor(oldKey));
  const jwks = clientWith(source.fetch, { cacheMs: 10 * 60 * 1000 });

  await jwks.getKey({ kid: 'key-1', alg: 'RS256' });
  assert.equal(source.calls(), 1);

  source.set(jwksFor(oldKey, newKey));
  const rotatedToken = makeAccessToken({
    key: newKey,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(newKey.publicJwk) } },
  });

  const result = await verifyAccessToken({
    token: rotatedToken,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks,
  });

  assert.equal(result.payload.sub, 'client-1');
  assert.equal(source.calls(), 2);
});

test('rotation: unknown-kid refreshes are rate-limited against a flood of random kids', async () => {
  const key = rsaKeyPair('key-1');
  const source = mutableFetch(jwksFor(key));
  const jwks = clientWith(source.fetch);
  await jwks.getKey({ kid: 'key-1', alg: 'RS256' });
  const baseline = source.calls();

  for (let index = 0; index < 5; index += 1) {
    await assert.rejects(
      jwks.getKey({ kid: `random-${index}`, alg: 'RS256' }),
      (error) => error instanceof AuthError && error.code === 'invalid_token',
    );
  }

  assert.equal(source.calls(), baseline + 1);
});

test('rotation: a failed refresh keeps the previous key set usable', async () => {
  const key = rsaKeyPair('key-1');
  let shouldFail = false;
  const jwks = createJwksClient({
    url: JWKS_URL,
    fetchJwks: async () => {
      if (shouldFail) {
        throw new Error('network down');
      }
      return jwksFor(key);
    },
  });
  const goodToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  await verifyAccessToken({ token: goodToken, issuer: ISSUER, audience: AUDIENCE, jwks });

  shouldFail = true;
  await assert.rejects(
    jwks.getKey({ kid: 'missing', alg: 'RS256' }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );

  const stillGood = await verifyAccessToken({
    token: goodToken,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks,
  });
  assert.equal(stillGood.payload.sub, 'client-1');
});

test('no kid: the single usable key is selected and verifies', async () => {
  const key = rsaKeyPair();
  const jwks = clientWith(staticFetch(jwksFor(key)));
  const token = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    header: { kid: undefined },
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });

  const result = await verifyAccessToken({
    token,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks,
  });
  assert.equal(result.payload.sub, 'client-1');
});

test('no kid: an ambiguous choice among multiple keys is rejected rather than first-picked', async () => {
  const first = rsaKeyPair();
  const second = rsaKeyPair();
  const jwks = createJwksClient({
    url: JWKS_URL,
    fetchJwks: staticFetch(jwksFor(first, second)),
  });

  await assert.rejects(
    jwks.getKey({ alg: 'RS256' }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('no kid: exactly one key usable for the declared alg wins in a mixed set', async () => {
  const encKey = rsaKeyPair();
  const sigKey = rsaKeyPair();
  const mixed = {
    keys: [
      { ...encKey.publicJwk, use: 'enc', alg: 'RS256' },
      { ...sigKey.publicJwk, use: 'sig', alg: 'RS256' },
    ],
  };
  const jwks = createJwksClient({ url: JWKS_URL, fetchJwks: staticFetch(mixed) });

  const selected = await jwks.getKey({ alg: 'RS256' });
  assert.equal(selected.jwk.kid, sigKey.kid);
});

test('alg: none and other non-allowlisted algorithms are rejected', async () => {
  const key = rsaKeyPair('key-1');
  const jwks = clientWith(staticFetch(jwksFor(key)));
  const noneToken = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    alg: 'none',
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });

  await assert.rejects(
    verifyAccessToken({ token: noneToken, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});
