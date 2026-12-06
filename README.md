# labelweave-cypher

A multi-tenant graph query gateway. Clients send a structured query object;
the gateway compiles it into Cypher text plus driver parameters and runs it
through a Neo4j driver. A batch entry point accepts several query objects per
request.

## Layout

```
src/
  validate.js   identifier grammar, literal rendering, query shape checks
  build.js      Cypher text construction
  scope.js      tenant scope injection
  params.js     pagination parameter binding
server/
  index.js      HTTP app and router
  http.js       request parsing and JSON responses
  session.js    session resolution
  driver.js     development driver
  cache.js      compiled-query cache
  compile.js    shared validate/compile/scope/cache pipeline
  routes/
    query.js    POST /query
    batch.js    POST /batch
docs/
  query-contract.md   required behaviour
```

## Requirements

Node.js 20 or newer. No third-party dependencies.

## Running

```
npm start
```

The server listens on `PORT` (default `8787`). Requests must carry a session
tenant header:

```
curl -s http://localhost:8787/query \
  -H 'content-type: application/json' \
  -H 'x-session-tenant: tenant-a' \
  -d '{"query":{"label":"Person","props":{"name":"Alice"}}}'
```

```
curl -s http://localhost:8787/batch \
  -H 'content-type: application/json' \
  -H 'x-session-tenant: tenant-a' \
  -d '{"queries":[{"label":"Person"},{"label":"Company"}]}'
```

## Testing

```
node --test
```

## Contract

`docs/query-contract.md` is the authoritative description of expected
behaviour, including identifier rules, parameter binding, tenant scoping,
batch consistency, cache key composition, and error responses.
