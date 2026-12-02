// Consent records and the consent decision.
//
// A consent record stores which scopes a given user approved for a given
// client. The decision function answers whether an interactive consent page
// is required for a request.

const records = new Map();

/**
 * @param {string} clientId
 * @param {string} userId
 * @returns {string} storage key
 */
function key(clientId, userId) {
  return `${clientId}\u0000${userId}`;
}

/**
 * @typedef {Object} ConsentRecord
 * @property {string} client_id
 * @property {string} user_id
 * @property {string[]} scopes
 * @property {number} granted_at
 */

/**
 * @param {string} clientId
 * @param {string} userId
 * @returns {ConsentRecord|undefined}
 */
export function getConsent(clientId, userId) {
  if (typeof clientId !== 'string' || typeof userId !== 'string') {
    return undefined;
  }
  return records.get(key(clientId, userId));
}

/**
 * Record approval of a scope set for a user and client. A newer approval
 * replaces the previous record.
 *
 * @param {string} clientId
 * @param {string} userId
 * @param {string[]} scopes
 * @returns {ConsentRecord}
 */
export function recordConsent(clientId, userId, scopes) {
  if (typeof clientId !== 'string' || clientId.length === 0) {
    throw new TypeError('clientId is required');
  }
  if (typeof userId !== 'string' || userId.length === 0) {
    throw new TypeError('userId is required');
  }
  const record = {
    client_id: clientId,
    user_id: userId,
    scopes: [...new Set(scopes ?? [])],
    granted_at: Date.now(),
  };
  records.set(key(clientId, userId), record);
  return record;
}

/**
 * Decide whether to show the consent page for this request.
 *
 * @param {{
 *   client: { client_id: string },
 *   user: { user_id: string }|null|undefined,
 *   scopes: string[],
 *   prompt: string[],
 * }} input
 * @returns {boolean} true when the consent page must be shown
 */
export function needsConsent({ client, user, scopes, prompt }) {
  const prompts = Array.isArray(prompt) ? prompt : [];

  if (prompts.includes('none')) {
    return true;
  }

  if (prompts.includes('consent')) {
    return true;
  }

  const existing = user ? getConsent(client.client_id, user.user_id) : undefined;
  if (existing) {
    return false;
  }

  return true;
}

/**
 * Test helper: drop every consent record.
 */
export function clearConsents() {
  records.clear();
}
