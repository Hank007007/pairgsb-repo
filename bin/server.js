#!/usr/bin/env node
import { createServer } from 'node:http';
import { createDekfence } from '../src/index.js';

const PORT = Number(process.env.PORT ?? 8080);
const KEK_ID = process.env.DEK_KEK_ID ?? 'local-dev-kek';

const app = createDekfence();
app.createKek(KEK_ID);

const server = createServer(async (req, res) => {
  const chunks = [];
  for await (const chunk of req) chunks.push(chunk);
  const body = Buffer.concat(chunks).toString('utf8');
  const result = await app.http({ method: req.method, url: req.url, body });
  res.writeHead(result.status, { 'content-type': 'application/json' });
  res.end(JSON.stringify(result.body));
});

server.listen(PORT, () => {
  console.log(`dekfence listening on http://127.0.0.1:${PORT} (kekId=${KEK_ID})`);
});
