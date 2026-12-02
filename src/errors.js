export class DekfenceError extends Error {
  constructor(message, code = 'DEKFENCE_ERROR') {
    super(message);
    this.name = new.target.name;
    this.code = code;
  }
}

export class InvalidContextError extends DekfenceError {
  constructor(message = 'encryption context is invalid') {
    super(message, 'INVALID_CONTEXT');
  }
}

export class KeyNotFoundError extends DekfenceError {
  constructor(message = 'KEK is not configured') {
    super(message, 'KEY_NOT_FOUND');
  }
}

export class KeyVersionError extends DekfenceError {
  constructor(message = 'KEK version is not available') {
    super(message, 'KEY_VERSION_UNAVAILABLE');
  }
}

export class EnvelopeFormatError extends DekfenceError {
  constructor(message = 'envelope is malformed') {
    super(message, 'ENVELOPE_FORMAT');
  }
}

export class IntegrityError extends DekfenceError {
  constructor(message = 'ciphertext failed authentication') {
    super(message, 'INTEGRITY_FAILURE');
  }
}

export class StorageError extends DekfenceError {
  constructor(message = 'ciphertext storage failed') {
    super(message, 'STORAGE_ERROR');
  }
}
