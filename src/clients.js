// In-memory client registry.
//
// A registration is the only source of truth for what a client may do. It
// holds exact redirect URIs (never patterns), the scopes a client may request,
// its default scopes, and whether it may use offline_access.

const registrations = new Map();

/**
 * @typedef {Object} ClientRegistration
 * @property {string} client_id
 * @property {string} name
 * @property {'public'|'confidential'} type
 * @property {string[]} redirect_uris  exact strings, no fragments
 * @property {string[]} scopes         scopes this client may request
 * @property {string[]} default_scopes scopes used when the request omits scope
 * @property {boolean} offline_access_allowed
 * @property {string} [client_secret]  confidential clients only
 */

/**
 * @param {ClientRegistration} registration
 */
export function registerClient(registration) {
  if (!registration || typeof registration.client_id !== 'string' || !registration.client_id) {
    throw new TypeError('client_id is required');
  }
  if (registrations.has(registration.client_id)) {
    throw new Error(`client already registered: ${registration.client_id}`);
  }
  const scopes = [...new Set(registration.scopes ?? [])];
  const defaults = [...new Set(registration.default_scopes ?? [])];
  const redirects = [...new Set(registration.redirect_uris ?? [])];
  for (const uri of redirects) {
    if (typeof uri !== 'string' || uri.length === 0) {
      throw new TypeError('redirect_uris must be non-empty strings');
    }
    if (uri.includes('#')) {
      throw new Error('redirect URIs must not contain a fragment');
    }
  }
  registrations.set(registration.client_id, Object.freeze({
    client_id: registration.client_id,
    name: registration.name ?? registration.client_id,
    type: registration.type === 'confidential' ? 'confidential' : 'public',
    redirect_uris: Object.freeze(redirects),
    scopes: Object.freeze(scopes),
    default_scopes: Object.freeze(defaults),
    offline_access_allowed: registration.offline_access_allowed === true,
    client_secret: registration.client_secret,
  }));
}

/**
 * @param {string} clientId
 * @returns {ClientRegistration|undefined}
 */
export function getClient(clientId) {
  return registrations.get(clientId);
}

export function hasClient(clientId) {
  return registrations.has(clientId);
}

export function listClients() {
  return [...registrations.values()];
}

/**
 * Test helper: clears the registry and registers a fixed demo set.
 */
export function resetClients() {
  registrations.clear();
  seedDemoClients();
}

export function seedDemoClients() {
  registerClient({
    client_id: 'demo-public',
    name: 'Demo Public Client',
    type: 'public',
    redirect_uris: ['https://app.example.com/cb', 'http://127.0.0.1:8080/cb'],
    scopes: ['profile', 'email', 'offline_access'],
    default_scopes: ['profile'],
    offline_access_allowed: true,
  });
  registerClient({
    client_id: 'demo-confidential',
    name: 'Demo Confidential Client',
    type: 'confidential',
    redirect_uris: ['https://web.example.com/oauth/callback'],
    scopes: ['profile', 'email', 'admin'],
    default_scopes: ['profile'],
    offline_access_allowed: false,
    client_secret: 'demo-secret',
  });
}

seedDemoClients();
