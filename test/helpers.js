'use strict';

const crypto = require('node:crypto');

function b64url(value) {
  return Buffer.from(value).toString('base64url');
}

function makeKeyPair(type) {
  if (type === 'ec') {
    const { privateKey, publicKey } = crypto.generateKeyPairSync('ec', { namedCurve: 'P-256' });
    return {
      type,
      alg: 'ES256',
      privateKey,
      publicPem: publicKey.export({ type: 'spki', format: 'pem' }),
    };
  }
  const { privateKey, publicKey } = crypto.generateKeyPairSync('rsa', { modulusLength: 2048 });
  return {
    type,
    alg: 'RS256',
    privateKey,
    publicPem: publicKey.export({ type: 'spki', format: 'pem' }),
  };
}

/**
 * Sign a set of claims with the given key pair. `header` may override the
 * default `{ alg, kid, typ }`.
 */
function signToken(claims, keyPair, header = {}) {
  const h = { alg: keyPair.alg, typ: 'JWT', kid: keyPair.kid || 'rsa-1', ...header };
  const signingInput = `${b64url(JSON.stringify(h))}.${b64url(JSON.stringify(claims))}`;
  const options = keyPair.type === 'ec'
    ? { key: keyPair.privateKey, dsaEncoding: 'ieee-p1363' }
    : keyPair.privateKey;
  const signature = crypto.sign('sha256', Buffer.from(signingInput), options);
  return `${signingInput}.${signature.toString('base64url')}`;
}

function claimsFor(sub, extra = {}) {
  const now = Math.floor(Date.now() / 1000);
  return {
    sub,
    aud: ['svc-api'],
    scope: '',
    iat: now,
    exp: now + 600,
    ...extra,
  };
}

module.exports = { b64url, makeKeyPair, signToken, claimsFor };
