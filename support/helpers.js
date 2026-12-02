import { createHash, randomBytes } from 'node:crypto';

/**
 * Build an S256 challenge and its verifier.
 *
 * @returns {{ verifier: string, challenge: string }}
 */
export function pkcePair() {
  const verifier = randomBytes(32).toString('base64url');
  const challenge = createHash('sha256').update(verifier, 'ascii').digest('base64url');
  return { verifier, challenge };
}

/**
 * Build a valid authorize query for the demo public client.
 *
 * @param {Record<string, string|undefined>} [overrides]
 * @returns {URLSearchParams}
 */
export function baseParams(overrides = {}) {
  const { challenge } = pkcePair();
  const params = new URLSearchParams({
    client_id: 'demo-public',
    redirect_uri: 'https://app.example.com/cb',
    response_type: 'code',
    scope: 'profile',
    state: 'opaque-state-123',
    code_challenge: challenge,
    code_challenge_method: 'S256',
  });
  for (const [key, value] of Object.entries(overrides)) {
    if (value === undefined) {
      params.delete(key);
    } else {
      params.set(key, value);
    }
  }
  return params;
}
