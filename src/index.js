import { LocalKeyStore } from './kms/key-store.js';
import { KeyService } from './kms/kms.js';
import { DekCache } from './cache/dek-cache.js';
import { DekProvider } from './cache/dek-provider.js';
import { CiphertextStore } from './store/ciphertext-store.js';
import { seal } from './seal/encrypt.js';
import { open } from './seal/decrypt.js';
import { rotateKek } from './kms/rotate.js';
import { decodeEnvelope } from './seal/envelope.js';

/**
 * Ties the key service, DEK cache and ciphertext store together.
 *
 * The same instance must be used for sealing and opening so the cache can be
 * shared; a fresh instance starts with an empty cache.
 */
export function createDekfence(options = {}) {
  const {
    keyStore = new LocalKeyStore(),
    cache = new DekCache(options.cache),
    ciphertextStore = new CiphertextStore()
  } = options;

  const kms = new KeyService(keyStore);
  const provider = new DekProvider({ kms, cache });
  const store = ciphertextStore;

  const api = {
    kms,
    provider,
    store,
    createKek: (kekId, versions) => keyStore.createKek(kekId, versions),
    seal: (params) => seal({ provider, ...params }),
    open: (params) => open({ provider, ...params }),
    rotateKek: (kekId, rotateOptions) =>
      rotateKek({ kms, provider, store }, kekId, rotateOptions),
    sealAndStore: async (params) => {
      const envelope = await seal({ provider, ...params });
      const { keyVersion } = decodeEnvelope(envelope);
      const id = store.put({
        envelope,
        kekId: params.kekId,
        keyVersion,
        context: params.context,
        label: params.label
      });
      return { id, envelope };
    },
    openStored: async (id, params) => {
      const record = store.get(id);
      if (!record) throw new Error(`no stored ciphertext ${id}`);
      return open({ provider, context: params.context, envelope: record.envelope });
    }
  };

  api.http = createHttpHandler(api);
  return api;
}

/**
 * Thin request mapper used by the sample server. It parses JSON, delegates to
 * the library and maps error codes to status codes.
 */
export function createHttpHandler(api) {
  const routes = {
    'POST /v1/seal': async (body) => {
      const envelope = await api.seal({
        kekId: body.kekId,
        context: body.context,
        plaintext: body.plaintext
      });
      return { status: 200, body: { envelope } };
    },
    'POST /v1/open': async (body) => {
      const result = await api.open({ context: body.context, envelope: body.envelope });
      return {
        status: 200,
        body: {
          plaintext: result.plaintext.toString('utf8'),
          kekId: result.kekId,
          keyVersion: result.keyVersion
        }
      };
    },
    'POST /v1/rotate': async (body) => {
      const report = await api.rotateKek(body.kekId, { keyVersion: body.keyVersion ?? null });
      return { status: 200, body: report };
    },
    'GET /healthz': async () => ({ status: 200, body: { ok: true } })
  };

  return async function handle({ method, url, body }) {
    const path = String(url || '').split('?')[0];
    const key = `${String(method || 'GET').toUpperCase()} ${path}`;
    const route = routes[key];
    if (!route) return { status: 404, body: { error: 'not found' } };
    try {
      let parsed = body;
      if (typeof body === 'string' && body.length > 0) parsed = JSON.parse(body);
      return await route(parsed || {});
    } catch (error) {
      return { status: statusFor(error), body: { error: error.code ?? 'ERROR', message: error.message } };
    }
  };
}

function statusFor(error) {
  switch (error && error.code) {
    case 'INVALID_CONTEXT':
    case 'ENVELOPE_FORMAT':
      return 400;
    case 'INTEGRITY_FAILURE':
      return 422;
    case 'KEY_NOT_FOUND':
    case 'KEY_VERSION_UNAVAILABLE':
      return 409;
    default:
      return 500;
  }
}
