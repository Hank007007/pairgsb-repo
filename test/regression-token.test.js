import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHmac } from 'node:crypto';
import { createHandler } from '../src/server/handler.js';
import { createJwksClient } from '../src/jwt/jwks.js';
import { verifyAccessToken } from '../src/jwt/verify.js';
import { AuthError } from '../src/util/errors.js';
import { base64url } from '../src/util/encoding.js';
import {
  rsaKeyPair,
  ecKeyPair,
  makeAccessToken,
  makeProof,
  jwksFor,
  mutableFetch,
  staticFetch,
  jwkThumbprint,
} from './helpers.js';

const ISSUER = 'https://issuer.example.com';
const AUDIENCE = 'https://api.example.com';
const JWKS_URL = 'https://issuer.example.com/.well-known/jwks.json';
const URL = 'https://api.example.com/v1/items';

function clientWith(source, options = {}) {
  return createJwksClient({ url: JWKS_URL, fetchJwks: source, ...options });
}

function hmacToken({ header, payload, secret }) {
  const signingInput = `${base64url(JSON.stringify(header))}.${base64url(JSON.stringify(payload))}`;
  const signature = createHmac('sha256', secret).update(signingInput, 'utf8').digest();
  return `${signingInput}.${base64url(signature)}`;
}

function tokenPayload(key, overrides = {}) {
  const now = Math.floor(Date.now() / 1000);
  return {
    iss: ISSUER,
    aud: AUDIENCE,
    iat: now,
    exp: now + 300,
    sub: 'client-1',
    scope: 'items.read',
    cnf: { jkt: jwkThumbprint(key.publicJwk) },
    ...overrides,
  };
}

test('token: HS256 signed with the published public key SPKI bytes is rejected (algorithm confusion)', async () => {
  const signing = rsaKeyPair('key-1');
  const jwksDocument = jwksFor(signing);
  const handler = createHandler({
    issuer: ISSUER,
    audience: AUDIENCE,
    jwksUrl: JWKS_URL,
    fetchJwks: staticFetch(jwksDocument),
  });

  // This is exactly the secret the vulnerable verifier used: the SPKI DER
  // encoding of the public key anyone can read from the JWKS endpoint.
  const publicKeyDer = signing.publicKey.export({ type: 'spki', format: 'der' });
  const forged = hmacToken({
    header: { alg: 'HS256', typ: 'at+jwt', kid: 'key-1' },
    payload: tokenPayload(signing),
    secret: publicKeyDer,
  });
  const proof = makeProof({ key: signing, accessToken: forged, url: URL });

  await assert.rejects(
    handler.handle({
      method: 'GET',
      url: URL,
      headers: { authorization: `DPoP ${forged}`, dpop: proof },
    }),
    (error) => error instanceof AuthError
      && error.code === 'invalid_token'
      && error.detail === 'alg_not_allowed',
  );

  const jwks = clientWith(staticFetch(jwksDocument));
  await assert.rejects(
    verifyAccessToken({ token: forged, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('token: HS256 keyed with the JWK JSON document is rejected as well', async () => {
  const signing = rsaKeyPair('key-1');
  const jwksDocument = jwksFor(signing);
  const forged = hmacToken({
    header: { alg: 'HS256', typ: 'at+jwt', kid: 'key-1' },
    payload: tokenPayload(signing),
    secret: Buffer.from(JSON.stringify(jwksDocument.keys[0]), 'utf8'),
  });
  const jwks = clientWith(staticFetch(jwksDocument));

  await assert.rejects(
    verifyAccessToken({ token: forged, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError && error.detail === 'alg_not_allowed',
  );
});

test('token: alg "none" is rejected before key selection', async () => {
  const key = rsaKeyPair('key-1');
  const token = makeAccessToken({
    key,
    alg: 'none',
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });
  const jwks = clientWith(staticFetch(jwksFor(key)));

  await assert.rejects(
    verifyAccessToken({ token, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError && error.detail === 'alg_not_allowed',
  );
});

test('rotation (INC-2402): an unknown kid refreshes the JWKS and the new token verifies', async () => {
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
    scope: ['items.read'],
    jwks,
  });

  assert.equal(result.header.kid, 'key-2');
  assert.equal(result.payload.sub, 'client-1');
  assert.equal(source.calls(), 2);
});

test('rotation: unknown-kid refreshes are rate-limited against a random-kid flood', async () => {
  const key = rsaKeyPair('key-1');
  const source = mutableFetch(jwksFor(key));
  const jwks = clientWith(source.fetch, { forcedRefreshThrottleMs: 60_000 });

  await jwks.getKey({ kid: 'key-1', alg: 'RS256' });
  const baselineCalls = source.calls();

  for (let index = 0; index < 6; index += 1) {
    await assert.rejects(
      jwks.getKey({ kid: `random-kid-${index}`, alg: 'RS256' }),
      (error) => error instanceof AuthError && error.code === 'invalid_token',
    );
  }

  assert.equal(source.calls(), baselineCalls + 1);
});

test('rotation: a failed refresh leaves the previous key set usable', async () => {
  const key = rsaKeyPair('key-1');
  let refreshShouldFail = false;
  const jwks = createJwksClient({
    url: JWKS_URL,
    fetchJwks: async () => {
      if (refreshShouldFail) {
        throw new Error('JWKS endpoint unavailable');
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

  refreshShouldFail = true;
  await assert.rejects(
    jwks.getKey({ kid: 'missing-after-rotation', alg: 'RS256' }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );

  const stillVerifies = await verifyAccessToken({
    token: goodToken,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks,
  });
  assert.equal(stillVerifies.payload.sub, 'client-1');
});

test('kid selection: a token without kid works when the set has exactly one key', async () => {
  const key = rsaKeyPair();
  const jwks = clientWith(staticFetch(jwksFor(key)));
  const token = makeAccessToken({
    key,
    issuer: ISSUER,
    audience: AUDIENCE,
    header: { kid: undefined },
    claims: { cnf: { jkt: jwkThumbprint(key.publicJwk) } },
  });

  const result = await verifyAccessToken({ token, issuer: ISSUER, audience: AUDIENCE, jwks });
  assert.equal(result.payload.sub, 'client-1');
});

test('kid selection: no kid with multiple equally usable keys is ambiguous and rejected', async () => {
  const first = rsaKeyPair();
  const second = rsaKeyPair();
  const jwks = clientWith(staticFetch(jwksFor(first, second)));
  const token = makeAccessToken({
    key: second,
    issuer: ISSUER,
    audience: AUDIENCE,
    header: { kid: undefined },
  });

  await assert.rejects(
    verifyAccessToken({ token, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('kid selection: no kid picks the single key usable for the declared alg in a mixed set', async () => {
  const rsaKey = rsaKeyPair('rsa-1');
  const ecKey = ecKeyPair('ec-1');
  const jwks = clientWith(staticFetch(jwksFor(rsaKey, ecKey)));

  const rsaToken = makeAccessToken({
    key: rsaKey,
    alg: 'RS256',
    issuer: ISSUER,
    audience: AUDIENCE,
    header: { kid: undefined },
    claims: { cnf: { jkt: jwkThumbprint(rsaKey.publicJwk) } },
  });
  const rsaResult = await verifyAccessToken({
    token: rsaToken,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks,
  });
  assert.equal(rsaResult.payload.sub, 'client-1');

  const ecToken = makeAccessToken({
    key: ecKey,
    alg: 'ES256',
    issuer: ISSUER,
    audience: AUDIENCE,
    header: { kid: undefined },
    claims: { cnf: { jkt: jwkThumbprint(ecKey.publicJwk) } },
  });
  const ecResult = await verifyAccessToken({
    token: ecToken,
    issuer: ISSUER,
    audience: AUDIENCE,
    jwks,
  });
  assert.equal(ecResult.payload.sub, 'client-1');
});

test("key set: keys marked use \"enc\" are not usable for signature verification", async () => {
  const encKey = rsaKeyPair('enc-1');
  const jwks = createJwksClient({
    url: JWKS_URL,
    fetchJwks: staticFetch({ keys: [{ ...encKey.publicJwk, use: 'enc', alg: 'RS256' }] }),
  });
  const token = makeAccessToken({
    key: encKey,
    issuer: ISSUER,
    audience: AUDIENCE,
    claims: { cnf: { jkt: jwkThumbprint(encKey.publicJwk) } },
  });

  await assert.rejects(
    verifyAccessToken({ token, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError && error.code === 'invalid_token',
  );
});

test('key set: an unreachable JWKS with no cached set surfaces server_error', async () => {
  const key = rsaKeyPair('key-1');
  const jwks = createJwksClient({
    url: JWKS_URL,
    fetchJwks: async () => {
      throw new TypeError('connect ECONNREFUSED 127.0.0.1:443');
    },
  });
  const token = makeAccessToken({ key, issuer: ISSUER, audience: AUDIENCE });

  await assert.rejects(
    verifyAccessToken({ token, issuer: ISSUER, audience: AUDIENCE, jwks }),
    (error) => error instanceof AuthError
      && error.code === 'server_error'
      && error.detail === 'jwks_fetch_failed',
  );
});
