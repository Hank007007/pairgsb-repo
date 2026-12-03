/**
 * Built-in value types that checkpoints may reference through tags.
 *
 * Instances receive the properties of the tagged node during revive, so the
 * stored representation travels with the instance.
 */

export class Money {}

export class Instant extends Date {
  constructor(value) {
    super(value);
  }
}

export class Duration {}

export class Blob {}
