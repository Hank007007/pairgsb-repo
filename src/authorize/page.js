// Consent page rendering.
//
// The page is deliberately minimal: it lists the client, the requested scopes,
// and an approve/decline control. Interaction is only allowed in interactive
// flows; silent flows never reach this module.

/**
 * @param {{
 *   client: { client_id: string, name: string },
 *   scopes: string[],
 *   redirect_uri: string,
 *   response_type: string,
 *   state?: string,
 *   code_challenge?: string|null,
 *   code_challenge_method?: string|null,
 * }} input
 * @returns {string}
 */
export function renderConsentPage(input) {
  const {
    client,
    scopes,
    redirect_uri,
    response_type,
    state,
    code_challenge,
    code_challenge_method,
  } = input;
  const scopeItems = scopes.length
    ? scopes.map((scope) => `<li><code>${escapeHtml(scope)}</code></li>`).join('')
    : '<li><em>basic access</em></li>';

  const hidden = [
    hiddenField('client_id', client.client_id),
    hiddenField('redirect_uri', redirect_uri),
    hiddenField('response_type', response_type),
    hiddenField('scope', scopes.join(' ')),
    hiddenField('state', state),
    hiddenField('code_challenge', code_challenge ?? undefined),
    hiddenField('code_challenge_method', code_challenge_method ?? undefined),
  ].join('');

  return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Authorize ${escapeHtml(client.name)}</title>
  <style>
    body { font-family: system-ui, sans-serif; max-width: 32rem; margin: 4rem auto; padding: 0 1rem; }
    .card { border: 1px solid #d0d7de; border-radius: 8px; padding: 1.5rem; }
    ul { padding-left: 1.25rem; }
    .actions { display: flex; gap: 0.75rem; margin-top: 1.5rem; }
    button { padding: 0.5rem 1rem; border-radius: 6px; border: 1px solid #d0d7de; cursor: pointer; }
    .approve { background: #1f6feb; color: #fff; border-color: #1f6feb; }
  </style>
</head>
<body>
  <div class="card">
    <h1>Authorize ${escapeHtml(client.name)}</h1>
    <p><strong>${escapeHtml(client.name)}</strong> is requesting access to:</p>
    <ul>${scopeItems}</ul>
    <form method="post" action="/authorize/consent">
      ${hidden}
      <div class="actions">
        <button class="approve" type="submit" name="decision" value="approve">Approve</button>
        <button type="submit" name="decision" value="deny">Deny</button>
      </div>
    </form>
  </div>
</body>
</html>`;
}

/**
 * @param {string} name
 * @param {string|undefined} value
 * @returns {string}
 */
function hiddenField(name, value) {
  if (value === undefined || value === null || value === '') {
    return '';
  }
  return `<input type="hidden" name="${escapeHtml(name)}" value="${escapeHtml(value)}">`;
}

/**
 * @param {string} value
 * @returns {string}
 */
export function escapeHtml(value) {
  return String(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}
