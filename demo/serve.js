'use strict';

// Runs each fixture exchange through the edge twice and reports the cache key
// and hit status for each pass. Useful for eyeballing real header combinations.

const fs = require('node:fs');
const path = require('node:path');
const { handle } = require('../src/edge/proxy');
const { Store } = require('../src/cache/store');

const fixtureDir = path.join(__dirname, '..', 'fixtures');
const exchanges = JSON.parse(fs.readFileSync(path.join(fixtureDir, 'exchanges.json'), 'utf8'));

async function main() {
  const store = new Store();
  const origin = async (req) => {
    for (const ex of Object.values(exchanges)) {
      if (ex.request.method === req.method && ex.request.target === req.target) {
        return ex.response;
      }
    }
    return { status: 404, headers: ['Content-Type: text/plain'], body: 'not found' };
  };

  for (const [name, ex] of Object.entries(exchanges)) {
    const first = await handle(ex.request, origin, store);
    const second = await handle(ex.request, origin, store);
    console.log(
      [
        name.padEnd(22),
        'key=' + first.key,
        'first=' + (first.hit ? 'hit' : 'miss'),
        'second=' + (second.hit ? 'hit' : 'miss'),
        'age=' + ageHeader(second.headers),
      ].join('  ')
    );
  }

  console.log('entries: ' + store.size());
}

function ageHeader(lines) {
  const line = (lines || []).find((l) => /^age:/i.test(l));
  return line ? line.slice(line.indexOf(':') + 1).trim() : '-';
}

main().catch((err) => {
  console.error(err);
  process.exitCode = 1;
});
