# boundarylatch

`boundarylatch` is the upload intake layer for a multi-tenant file collection
service. Clients POST a `multipart/form-data` body containing form fields and
files; the service frames the parts itself, applies the tenant's quota,
normalises file names, stores blobs in a per-tenant directory, and writes a
metadata record used by the download endpoint.

The implementation is deliberately streaming: a part body is decoded as it
arrives and can be handed to storage without buffering the whole file, so a
large upload does not translate into a large heap allocation.

## Layout

```
cmd/collector/         service entry point and configuration loading
internal/multipart/    streaming multipart/form-data framing
internal/upload/       file-name normalisation and tenant quota resolution
internal/store/        blob writing and metadata records
internal/service/      HTTP intake and download handlers
docs/                  normative specifications
```

## Specifications

Two documents describe required behaviour:

- `docs/upload-intake.md` — body framing, delimiter rules, part limits,
  `filename*` decoding, framing errors.
- `docs/tenant-limits.md` — per-tenant quota resolution, storage naming,
  storage key uniqueness, content-type handling, download headers.

The intake layer is the only parser between the client and storage. It has no
downstream parser to fall back on, so framing and validation decisions made
here are final.

## Running

```
go build ./cmd/collector
./collector -config config.json
```

Upload:

```
curl -H 'X-Tenant-Id: acme' \
     -F 'note=hello' \
     -F 'file=@report.pdf' \
     http://localhost:8080/upload
```

Download (the key is returned by the upload flow in metadata; query it by
tenant and key):

```
curl 'http://localhost:8080/download?tenant=acme&key=acme/report.pdf'
```

## Tests

```
go test ./...
```

The test suite covers the normal path: a well-formed multi-part body under the
default quota, name normalisation for plain names, storage round-trips, and
tenant separation.
