// OAuth error representations for the authorization endpoint.
//
// Two response channels exist (see docs/authorize-spec.md §3): a JSON body for
// the user agent, and a redirect to a client endpoint. Which one applies is
// decided by the caller based on whether the redirect target is trusted.
//
// The shape of the objects returned here is part of the interface between the
// authorize handler and the HTTP layer and is consumed as-is.

/**
 * Build a JSON error response for the user agent. Used only when the redirect
 * target cannot be trusted.
 *
 * @param {string} error
 * @param {string} [description]
 * @returns {{ status: number, headers: Record<string,string>, body: string }}
 */
export function jsonError(error, description) {
  const payload = { error };
  if (description) {
    payload.error_description = description;
  }
  return {
    status: 400,
    headers: {
      'content-type': 'application/json; charset=utf-8',
      'cache-control': 'no-store',
    },
    body: JSON.stringify(payload),
  };
}

/**
 * Build a redirect to the client's redirect endpoint carrying an OAuth error.
 *
 * @param {string} redirectUri  a URI that has already been matched against the
 *                              client's registrations
 * @param {string} error
 * @param {string} [description]
 * @param {string|undefined} [state]
 * @returns {{ status: number, headers: Record<string,string>, body: string }}
 */
export function redirectError(redirectUri, error, description, state) {
  const location = buildRedirectLocation(redirectUri, {
    error,
    error_description: description,
    state,
  });
  return redirectResponse(location);
}

/**
 * Build a redirect to the client's redirect endpoint carrying a result.
 *
 * @param {string} redirectUri
 * @param {Record<string, string|undefined>} params
 * @returns {{ status: number, headers: Record<string,string>, body: string }}
 */
export function redirectResponse(location) {
  return {
    status: 302,
    headers: {
      location,
      'cache-control': 'no-store',
    },
    body: '',
  };
}

/**
 * Append parameters to a URI's query component, preserving any existing query.
 * Undefined values are omitted.
 *
 * @param {string} base
 * @param {Record<string, string|undefined>} params
 * @returns {string}
 */
export function buildRedirectLocation(base, params) {
  const separator = base.includes('?') ? '&' : '?';
  const encoded = Object.entries(params)
    .filter(([, value]) => value !== undefined && value !== null && value !== '')
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(value)}`)
    .join('&');
  if (!encoded) {
    return base;
  }
  const hashIndex = base.indexOf('#');
  if (hashIndex !== -1) {
    return `${base.slice(0, hashIndex)}${separator}${encoded}${base.slice(hashIndex)}`;
  }
  return `${base}${separator}${encoded}`;
}
