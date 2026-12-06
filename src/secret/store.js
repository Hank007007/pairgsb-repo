import { createHmac, randomBytes, timingSafeEqual } from 'node:crypto';
import { buildLookup, formatSecret, parseSecret } from './parse.js';

const CLIENT_ID_BYTES = 8;
const VERSION_ID_BYTES = 8;
const SECRET_RANDOM_BYTES = 24;

export function digestOf(pepper, secret) {
  return createHmac('sha256', pepper).update(secret, 'utf8').digest('hex');
}

function newClientId() {
  return `cl_${randomBytes(CLIENT_ID_BYTES).toString('hex')}`;
}

function newVersionId() {
  return `sv_${randomBytes(VERSION_ID_BYTES).toString('hex')}`;
}

function newRandomSegment() {
  return randomBytes(SECRET_RANDOM_BYTES).toString('hex');
}

function safeEqualHex(left, right) {
  if (typeof left !== 'string' || typeof right !== 'string') return false;
  const a = Buffer.from(left, 'hex');
  const b = Buffer.from(right, 'hex');
  if (a.length === 0 || a.length !== b.length) return false;
  return timingSafeEqual(a, b);
}

export function createStore({ pepper = randomBytes(32).toString('hex'), now = Date.now, cache = null } = {}) {
  const clients = new Map();
  const versions = new Map();
  const versionsByLookup = new Map();

  function indexVersion(version) {
    versions.set(version.id, version);
    const bucket = versionsByLookup.get(version.lookup) ?? [];
    bucket.push(version);
    versionsByLookup.set(version.lookup, bucket);
  }

  const api = {
    cache,

    attachCache(incoming) {
      api.cache = incoming;
      return incoming;
    },

    invalidateCache(clientId) {
      if (!api.cache) return 0;
      return api.cache.invalidateClient(clientId);
    },

    now() {
      return now();
    },

    hmac(value) {
      return createHmac('sha256', pepper).update(value, 'utf8').digest('hex');
    },

    digestOf(secret) {
      return digestOf(pepper, secret);
    },

    createClient({ clientId, env = 'prod', slug, name = slug } = {}) {
      if (typeof slug !== 'string' || slug.length === 0) {
        throw new Error('slug is required');
      }
      if (clients.has(clientId)) {
        throw new Error(`client ${clientId} already exists`);
      }
      const createdAt = now();
      const client = {
        id: clientId ?? newClientId(),
        env,
        slug,
        name,
        status: 'active',
        createdAt,
        revokedAt: null,
        versions: [],
      };
      clients.set(client.id, client);
      const issued = api.issueSecret(client.id);
      return { clientId: client.id, secret: issued.secret, client };
    },

    issueSecret(clientId, providedSecret) {
      const client = clients.get(clientId);
      if (!client) throw new Error(`unknown client ${clientId}`);
      const secret = providedSecret ??
        formatSecret({ env: client.env, slug: client.slug, random: newRandomSegment() });
      const parsed = parseSecret(secret);
      if (!parsed) throw new Error('issued secret does not match the secret format');
      const version = {
        id: newVersionId(),
        clientId,
        lookup: parsed.lookup,
        digest: digestOf(pepper, secret),
        status: 'active',
        createdAt: now(),
        rotatedAt: null,
      };
      indexVersion(version);
      client.versions.push(version);
      return { version, secret };
    },

    getClient(clientId) {
      return clients.get(clientId) ?? null;
    },

    listClients() {
      return [...clients.values()];
    },

    getVersion(versionId) {
      return versions.get(versionId) ?? null;
    },

    listVersions(clientId) {
      const client = clients.get(clientId);
      return client ? [...client.versions] : [];
    },

    findVersionsByLookup(lookup) {
      return [...(versionsByLookup.get(lookup) ?? [])];
    },

    lookupFor({ env, slug }) {
      return buildLookup({ env, slug });
    },

    compareDigest(expected, provided) {
      return safeEqualHex(expected, provided);
    },

    revokeClient(clientId) {
      const client = clients.get(clientId);
      if (!client) return null;
      if (client.status === 'revoked') return client;
      client.status = 'revoked';
      client.revokedAt = now();
      api.invalidateCache(clientId);
      return client;
    },
  };

  return api;
}
