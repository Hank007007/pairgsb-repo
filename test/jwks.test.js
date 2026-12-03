import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createJwksClient } from '../src/jwt/jwks.js';
import { rsaKeyPair, jwksFor, mutableFetch, staticFetch } from './helpers.js';

test('selects the key named by the token header', async () => {
  const first = rsaKeyPair('key-1');
  const second = rsaKeyPair('key-2');
  const client = createJwksClient({
    url: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(first, second)),
  });

  const selected = await client.getKey({ kid: 'key-2', alg: 'RS256' });

  assert.equal(selected.jwk.kid, 'key-2');
  assert.equal(selected.key.asymmetricKeyType, 'rsa');
});

test('serves the key set from cache within its lifetime', async () => {
  const key = rsaKeyPair('key-1');
  const source = mutableFetch(jwksFor(key));
  const client = createJwksClient({
    url: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: source.fetch,
    cacheMs: 60_000,
  });

  await client.getKey({ kid: 'key-1', alg: 'RS256' });
  await client.getKey({ kid: 'key-1', alg: 'RS256' });
  await client.getKey({ kid: 'key-1', alg: 'RS256' });

  assert.equal(source.calls(), 1);
});

test('exposes the algorithm associated with the selected key', async () => {
  const key = rsaKeyPair('key-1');
  const client = createJwksClient({
    url: 'https://issuer.example.com/.well-known/jwks.json',
    fetchJwks: staticFetch(jwksFor(key)),
  });

  const { alg } = await client.getKey({ kid: 'key-1', alg: 'RS256' });

  assert.equal(alg, 'RS256');
});
