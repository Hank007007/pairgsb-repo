'use strict';

const crypto = require('node:crypto');
const { AuthzError } = require('../errors');

const ASYMMETRIC_ALGORITHMS = {
  RS256: { type: 'rsa', hash: 'sha256' },
  ES256: { type: 'ec', hash: 'sha256', dsaEncoding: 'ieee-p1363' },
};

function decodeSegment(segment) {
  return Buffer.from(segment, 'base64url');
}

function parseToken(token) {
  if (typeof token !== 'string') throw new AuthzError('token is not a string');
  const parts = token.split('.');
  if (parts.length !== 3) throw new AuthzError('token is not a JWT');
  let header;
  let payload;
  try {
    header = JSON.parse(decodeSegment(parts[0]).toString('utf8'));
    payload = JSON.parse(decodeSegment(parts[1]).toString('utf8'));
  } catch (err) {
    throw new AuthzError('token header or payload is not JSON');
  }
  return { header, payload, signingInput: `${parts[0]}.${parts[1]}`, signature: decodeSegment(parts[2]) };
}

/**
 * Resolve the key a token names through its `kid`.
 *
 * @param {object} header decoded JWT header
 * @param {Object<string,string>} keys configured key material by kid
 * @returns {{kid:string, material:string}}
 */
function selectKey(header, keys) {
  const kid = header && header.kid;
  if (typeof kid !== 'string' || kid.length === 0) {
    throw new AuthzError('token has no key id');
  }
  const material = keys && keys[kid];
  if (!material) throw new AuthzError(`no key configured for kid: ${kid}`);
  return { kid, material };
}

/**
 * Verify a token's signature according to the algorithm in its header.
 */
function verifySignature(header, signingInput, signature, material) {
  const alg = header && header.alg;

  const spec = ASYMMETRIC_ALGORITHMS[alg];
  if (!spec) throw new AuthzError(`unsupported algorithm: ${alg}`);

  let key;
  try {
    key = crypto.createPublicKey(material);
  } catch (err) {
    throw new AuthzError('configured key is not a public key');
  }
  if (key.asymmetricKeyType !== spec.type) {
    throw new AuthzError(`key type does not match algorithm: ${alg}`);
  }
  if (!signature || signature.length === 0) return false;

  try {
    return crypto.verify(
      spec.hash,
      Buffer.from(signingInput),
      { key, dsaEncoding: spec.dsaEncoding },
      signature,
    );
  } catch (err) {
    return false;
  }
}

/**
 * Validate a bearer token and return its claims.
 *
 * @param {string} token raw JWT
 * @param {Object<string,string>} keys configured key material by kid
 * @param {object} [options] additional expectations for this route
 * @param {number} [options.now] current instant in milliseconds
 * @returns {object} verified claims
 */
function verifyToken(token, keys, options = {}) {
  const { header, payload, signingInput, signature } = parseToken(token);

  const key = selectKey(header, keys);
  if (!verifySignature(header, signingInput, signature, key.material)) {
    throw new AuthzError('signature does not verify');
  }

  if (typeof payload.sub !== 'string' || payload.sub.length === 0) {
    throw new AuthzError('token has no subject');
  }

  if (payload.iat !== undefined && typeof payload.iat !== 'number') {
    throw new AuthzError('token iat is not a number');
  }

  const now = Math.floor((options.now === undefined ? Date.now() : options.now) / 1000);
  const CLOCK_SKEW_SECONDS = 30;
  if (payload.nbf !== undefined) {
    if (typeof payload.nbf !== 'number') throw new AuthzError('token nbf is not a number');
    if (payload.nbf > now + CLOCK_SKEW_SECONDS) {
      throw new AuthzError('token is not yet valid', 401, 'token_not_yet_valid');
    }
  }
  if (payload.exp !== undefined) {
    if (typeof payload.exp !== 'number') throw new AuthzError('token exp is not a number');
    if (now >= payload.exp) {
      throw new AuthzError('token is expired', 401, 'token_expired');
    }
  }

  return payload;
}

/**
 * Check that the token audience array contains the route audience exactly.
 */
function checkAudience(claims, audience) {
  const declared = claims && claims.aud;
  if (!Array.isArray(declared)) return false;
  return declared.some((entry) => entry === audience);
}

/**
 * Check that every scope required by the route is declared by the token.
 */
function checkScopes(claims, required) {
  const declared = String((claims && claims.scope) || '');
  const granted = new Set(declared.split(' ').filter(Boolean));
  return (required || []).every((scope) => granted.has(scope));
}

module.exports = {
  parseToken,
  selectKey,
  verifySignature,
  verifyToken,
  checkAudience,
  checkScopes,
};
