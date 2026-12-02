# consentgate

consentgate is the authorization-endpoint half of a small OAuth 2.1 + PKCE
authorization server. It validates authorize requests, decides whether the user
must see a consent screen, issues authorization codes, records consent, and
redeems codes at the token endpoint.

The project uses only Node.js built-in modules.

## Requirements

- Node.js 20 or newer

## Run the service

```sh
npm start
```

The server listens on `http://127.0.0.1:3000` by default. Set `PORT` to change
the port.

Two demonstration clients are registered at startup:

- `demo-public` — public client, redirect URIs
  `https://app.example.com/cb` and `http://127.0.0.1:8080/cb`
- `demo-confidential` — confidential client, redirect URI
  `https://web.example.com/oauth/callback`

A demo session can be created with:

```sh
curl -i "http://127.0.0.1:3000/login?user=alice"
```

The response sets the `cg_session` cookie. Reuse that cookie when calling
`/authorize`.

### Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/authorize` | Authorization endpoint |
| `POST` | `/authorize/consent` | Consent form submission |
| `POST` | `/token` | Authorization-code redemption |
| `GET` | `/login` | Demo-only session bootstrap |
| `GET` | `/health` | Health check |

Example authorization request:

```sh
# verifier: 43-char base64url string; challenge = base64url(sha256(verifier))
VERIFIER="$(node -e "process.stdout.write(require('crypto').randomBytes(32).toString('base64url'))")"
CHALLENGE="$(node -e "process.stdout.write(require('crypto').createHash('sha256').update(process.argv[1]).digest('base64url'))" "$VERIFIER")"

curl -i --cookie "cg_session=<session-id>" \
  "http://127.0.0.1:3000/authorize?client_id=demo-public&redirect_uri=https%3A%2F%2Fapp.example.com%2Fcb&response_type=code&scope=profile&state=abc&code_challenge=$CHALLENGE&code_challenge_method=S256"
```

## Test

```sh
node --test
```

or

```sh
npm test
```

## Layout

```text
docs/                    normative behavior and incident notes
src/authorize/           authorize request handling
src/token/               token-endpoint code redemption
src/clients.js           in-memory client registry
src/sessions.js          in-memory session registry
src/server.js            demo HTTP server
test/                    node:test suites
```

Start with `docs/design.md` for the architecture, then read
`docs/authorize-spec.md` and `docs/redirect-uri.md` for the normative rules.
`docs/token-spec.md` covers code redemption.
