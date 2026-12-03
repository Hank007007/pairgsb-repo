# kekcarousel

Envelope-encryption key service: data-encryption keys (DEKs) are wrapped by
versioned key-encryption keys (KEKs), and only the wrapped DEK is persisted.

The behaviour this service is expected to provide is specified in
[docs/key-rotation.md](docs/key-rotation.md).
