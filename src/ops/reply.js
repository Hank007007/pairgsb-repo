'use strict';

function toJson(node) {
  if (node === null || node === undefined) {
    return null;
  }
  if (Array.isArray(node)) {
    return node.map(toJson);
  }
  if (node.type === 'array') {
    return node.value.map(toJson);
  }
  if (node.type === 'null') {
    return null;
  }
  return node.value;
}

function adaptReply(reply, op) {
  const value = toJson(reply);

  if (op === 'scan') {
    return value;
  }

  return value;
}

module.exports = {
  adaptReply,
};
