// OAuth error representations for the authorization endpoint.
//
// Two channels exist (see docs/authorize-spec.md §3):
//
//   * an untrusted redirect target must never be redirected to; the error is
//     returned to the user agent as a JSON body with HTTP 400;
//   * once the redirect target is trusted, every later error is delivered to
//     the client by redirecting to the registered redirect URI.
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
  const url = new URL(base);
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') {
      continue;
    }
    url.searchParams.set(key, value);
  }
  return url.toString();
}
