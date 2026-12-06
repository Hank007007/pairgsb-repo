'use strict';

const TENANT_PARAM = 'tenant';

/**
 * Restrict a compiled query to a single tenant.
 *
 * The predicate is attached to the existing WHERE clause when there is one,
 * otherwise it is inserted ahead of RETURN.
 */
function injectTenant(cypher, params, tenant) {
  const predicate = `n.tenant = $${TENANT_PARAM}`;
  const text = String(cypher);
  const lines = text.split('\n');
  const isWhere = (line) => line === 'WHERE' || line.startsWith('WHERE ');
  const isReturn = (line) => line === 'RETURN' || line.startsWith('RETURN ');
  let scoped = null;

  const whereIndex = lines.findIndex(isWhere);
  if (whereIndex !== -1) {
    const existing = lines[whereIndex].slice('WHERE'.length);
    lines[whereIndex] = existing.trim() === ''
      ? `WHERE ${predicate}`
      : `WHERE ${predicate} AND${existing}`;
    scoped = lines.join('\n');
  }

  if (scoped === null) {
    const returnIndex = lines.findIndex(isReturn);
    if (returnIndex !== -1) {
      lines.splice(returnIndex, 0, `WHERE ${predicate}`);
      scoped = lines.join('\n');
    }
  }

  if (scoped === null) {
    const whereMatch = /(^|\s)WHERE\b/.exec(text);
    if (whereMatch) {
      const index = whereMatch.index + whereMatch[1].length + 'WHERE'.length;
      scoped = `${text.slice(0, index)} ${predicate} AND${text.slice(index)}`;
    }
  }

  if (scoped === null) {
    const returnMatch = /(^|\s)RETURN\b/.exec(text);
    if (returnMatch) {
      const index = returnMatch.index + returnMatch[1].length;
      scoped = `${text.slice(0, index)}WHERE ${predicate}\n${text.slice(index)}`;
    }
  }

  if (scoped === null) {
    scoped = `${text}\nWHERE ${predicate}`;
  }

  return {
    cypher: scoped,
    params: { ...params, [TENANT_PARAM]: tenant },
  };
}

module.exports = {
  TENANT_PARAM,
  injectTenant,
};
