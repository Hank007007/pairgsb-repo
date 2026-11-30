'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { compileRoute } = require('../route/match');

/**
 * Read a policy document and the key set it references.
 *
 * @param {string} policyPath path to the policy JSON file
 * @param {string} keysDir directory holding the PEM files named by the policy
 * @returns {{version:number, keys:Object<string,string>, routes:Array<object>}}
 */
function loadPolicy(policyPath, keysDir) {
  const raw = fs.readFileSync(policyPath, 'utf8');
  let document;
  try {
    document = JSON.parse(raw);
  } catch (err) {
    throw new Error(`policy file is not valid JSON: ${policyPath}`);
  }

  const keys = {};
  const keyFiles = document.keys || {};
  for (const [kid, file] of Object.entries(keyFiles)) {
    keys[kid] = fs.readFileSync(path.join(keysDir, file), 'utf8');
  }

  const routes = (document.routes || []).map((route) => {
    const compiled = compileRoute({
      id: route.id,
      prefix: route.prefix,
      method: route.method,
      scopes: route.scopes || [],
      audience: route.audience,
      deny: route.deny || [],
    });
    return {
      id: compiled.id,
      prefix: compiled.prefix,
      method: compiled.method,
      segments: compiled.segments,
      boundary: compiled.boundary,
      scopes: compiled.scopes,
      audience: compiled.audience,
      deny: compiled.deny,
    };
  });

  return {
    version: Number(document.version) || 1,
    keys,
    routes,
  };
}

module.exports = { loadPolicy };
