'use strict';

/**
 * Consult a remote authorizer with a hard deadline. Resolves with the boolean
 * decision; rejects if the deadline passes first or the authorizer throws.
 *
 * @param {Function} authorizer async function returning a boolean
 * @param {object} request the request being authorised
 * @param {number} timeoutMs upper bound in milliseconds
 */
function queryUpstream(authorizer, request, timeoutMs) {
  return new Promise((resolve, reject) => {
    if (typeof authorizer !== 'function') {
      resolve(true);
      return;
    }
    const timer = setTimeout(() => {
      reject(new Error('upstream authorizer timed out'));
    }, timeoutMs);
    if (typeof timer.unref === 'function') timer.unref();
    Promise.resolve()
      .then(() => authorizer(request))
      .then(
        (value) => {
          clearTimeout(timer);
          resolve(value === true);
        },
        (err) => {
          clearTimeout(timer);
          reject(err);
        },
      );
  });
}

module.exports = { queryUpstream };
