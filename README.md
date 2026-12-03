# filterfork-mediacmd

A small media transcode service. The API accepts transcode requests, the worker
pulls jobs off a queue, and both ultimately invoke `ffmpeg` and write results
under a local output root.

## Layout

```
cmd/api/          synchronous thumbnail endpoint (HTTP)
cmd/worker/       asynchronous queue worker
internal/profile/ request validation
internal/render/  filtergraph, argv, output path and dedupe key construction
internal/queue/   in-process job queue
docs/             design notes
```

## Behaviour

The contract for validation, filtergraph structure, destination containment and
cache-key derivation is documented in
[`docs/transcode-profiles.md`](docs/transcode-profiles.md).

## Usage

Async worker:

```
go run ./cmd/worker -source uploads/clip.mov -preset standard -format mp4 \
    -resolution 1280x720 -watermark "Acme Corp" -out output
```

Sync thumbnail endpoint:

```
go run ./cmd/api -addr :8080 -out output
curl -X POST localhost:8080/thumbnail -d '{
  "source_key": "uploads/clip.mov",
  "preset": "standard",
  "format": "jpg",
  "resolution": "640x360"
}'
```

`ffmpeg` must be available on `PATH`.

## Tests

```
go test ./...
```
