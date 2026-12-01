'use strict';

const CRLF = Buffer.from('\r\n', 'ascii');

function readLine(buf, cursor) {
  const end = buf.indexOf(CRLF, cursor);
  if (end === -1) {
    return null;
  }
  return {
    text: buf.toString('utf8', cursor, end),
    next: end + 2,
  };
}

function readValue(buf, cursor) {
  const line = readLine(buf, cursor);
  if (line === null) {
    return null;
  }

  const header = line.text;
  const type = header[0];

  if (type === '*') {
    const count = Number(header.slice(1));
    if (!Number.isInteger(count)) {
      throw new Error('invalid array header');
    }
    if (count === -1) {
      return {
        value: { type: 'null', value: null },
        next: line.next,
      };
    }
    if (count < 0) {
      throw new Error('invalid array length');
    }

    let pos = line.next;
    const items = [];

    for (let i = 0; i < count; i += 1) {
      const child = readValue(buf, pos);
      if (child === null) {
        return null;
      }
      items.push(child.value);
      pos = child.next;
    }

    return { value: { type: 'array', value: items }, next: pos };
  }

  if (type === '$') {
    const len = Number(header.slice(1));
    if (!Number.isInteger(len)) {
      throw new Error('invalid bulk header');
    }

    if (len === -1) {
      return {
        value: { type: 'null', value: null },
        next: line.next,
      };
    }
    if (len < 0) {
      throw new Error('invalid bulk length');
    }

    const bodyStart = line.next;
    const bodyEnd = bodyStart + len;
    if (bodyEnd + CRLF.length > buf.length) {
      return null;
    }

    const value = buf.toString('utf8', bodyStart, bodyEnd);
    return {
      value: { type: 'bulk', value },
      next: bodyEnd + CRLF.length,
    };
  }

  if (type === ':') {
    return {
      value: { type: 'integer', value: Number(header.slice(1)) },
      next: line.next,
    };
  }

  if (type === '+') {
    return {
      value: { type: 'status', value: header.slice(1) },
      next: line.next,
    };
  }

  if (type === '-') {
    return {
      value: { type: 'error', value: header.slice(1) },
      next: line.next,
    };
  }

  return {
    value: { type: 'bulk', value: header },
    next: line.next,
  };
}

function decodeReply(input) {
  const buf = Buffer.isBuffer(input) ? input : Buffer.from(String(input), 'utf8');
  const replies = [];
  let cursor = 0;

  while (cursor < buf.length) {
    const parsed = readValue(buf, cursor);
    if (parsed === null) {
      break;
    }
    replies.push(parsed.value);
    cursor = parsed.next;
  }

  return replies;
}

module.exports = {
  decodeReply,
};
