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

function readValue(buf, cursor, depth) {
  const line = readLine(buf, cursor);
  if (line === null) {
    return null;
  }

  const header = line.text;
  const type = header[0];

  if (type === '*') {
    const count = Number(header.slice(1));
    const start = cursor;
    let pos = line.next;
    const items = [];

    for (let i = 0; i < count; i += 1) {
      const child = readValue(buf, pos, depth + 1);
      if (child === null) {
        return null;
      }
      items.push(child.value);
      pos = child.next;
    }

    if (depth > 0) {
      return {
        value: { type: 'bulk', value: buf.toString('utf8', start, pos) },
        next: pos,
      };
    }

    return { value: { type: 'array', value: items }, next: pos };
  }

  if (type === '$') {
    const len = Number(header.slice(1));
    const bodyStart = line.next;
    const size = len < 0 ? 0 : len;
    const value = buf.toString('utf8', bodyStart, bodyStart + size);
    return {
      value: { type: 'bulk', value },
      next: bodyStart + size,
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
      value: { type: 'bulk', value: header },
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
    const parsed = readValue(buf, cursor, 0);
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
