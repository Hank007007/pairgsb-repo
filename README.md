# dekfence

Field-level envelope encryption for multi-tenant services, with a thin HTTP
surface.

## Layout

```
src/
  index.js          wiring + HTTP request mapper
  errors.js         error categories
  cache/            process-local DEK cache and the provider in front of the KMS
  kms/              key store, wrap/unwrap, KEK rotation
  seal/             context validation, AAD, nonce, envelope, seal/open
  store/            persisted ciphertext records
bin/server.js       sample HTTP server
docs/envelope.md    design contract
test/               node:test suites
```

## Run the tests

```
node --test
```

## Run the sample server

```
node bin/server.js
# or
PORT=8080 DEK_KEK_ID=local-dev-kek node bin/server.js
```

Then:

```
curl -s -X POST localhost:8080/v1/seal \
  -H 'content-type: application/json' \
  -d '{"kekId":"local-dev-kek","context":{"tenant":"acme","purpose":"billing","field":"card_last4"},"plaintext":"4242"}'
```

The sample server only exists to exercise the HTTP surface. It uses an in-memory
key store; see `docs/envelope.md` §5.3.
