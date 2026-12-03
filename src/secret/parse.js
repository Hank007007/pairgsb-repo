const ENV_PATTERN = /^[a-z][a-z0-9]*$/;
const SLUG_PATTERN = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
const RANDOM_PATTERN = /^[A-Za-z0-9]{16,}$/;
const PREFIX = 'sr';

export function formatSecret({ env, slug, random }) {
  return `${PREFIX}_${env}_${slug}_${random}`;
}

export function buildLookup({ env, slug }) {
  return `${PREFIX}_${env}_${slug}`;
}

export function parseSecret(secret) {
  if (typeof secret !== 'string' || secret.length === 0) return null;
  const segments = secret.split('_');
  if (segments.length !== 4) return null;
  const [prefix, env, slug, random] = segments;
  if (prefix !== PREFIX) return null;
  if (!ENV_PATTERN.test(env)) return null;
  if (!SLUG_PATTERN.test(slug)) return null;
  if (!RANDOM_PATTERN.test(random)) return null;
  return {
    raw: secret,
    prefix,
    env,
    slug,
    random,
    lookup: buildLookup({ env, slug }),
  };
}
