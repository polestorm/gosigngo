'use strict';
// Independent check of the data formats: verifies an export of gosigngo following the six steps of
// docs/formats.md, with nothing but Node.js (JSON, SHA-2, Ed25519). No code of gosigngo is used. Run as a black
// box by the tests of tools/compare.
//
//   node verify.js <export.json> <identifier of the root key>
//
// Exit status 0 when every signature, chain and key verifies, 1 otherwise.
const crypto = require('crypto');
const fs = require('fs');

// RFC 8785: members sorted by UTF-16 code units (the default order of Array.prototype.sort for strings),
// primitives as JSON.stringify writes them.
function canonical(value) {
  if (value === null || typeof value !== 'object') return JSON.stringify(value);
  if (Array.isArray(value)) return '[' + value.map(canonical).join(',') + ']';
  return '{' + Object.keys(value).sort().map((k) => JSON.stringify(k) + ':' + canonical(value[k])).join(',') + '}';
}

const sha = (alg, data) => crypto.createHash(alg.replace('-', '')).update(data).digest('hex');

function ed25519Verify(publicKeyBase64, message, signatureBase64) {
  // SubjectPublicKeyInfo of an Ed25519 key: a fixed 12-byte prefix and the 32-byte key (RFC 8410).
  const der = Buffer.concat([Buffer.from('302a300506032b6570032100', 'hex'), Buffer.from(publicKeyBase64, 'base64')]);
  const key = crypto.createPublicKey({ key: der, format: 'der', type: 'spki' });
  return crypto.verify(null, message, key, Buffer.from(signatureBase64, 'base64'));
}

const sealMessage = (purpose, payload) =>
  Buffer.concat([Buffer.from('gosigngo-seal-v1\0' + purpose + '\0', 'utf8'), Buffer.from(payload, 'utf8')]);

function fail(message) {
  console.log('NOT VALID: ' + message);
  process.exit(1);
}

const [file, root] = process.argv.slice(2);
const doc = JSON.parse(fs.readFileSync(file, 'utf8'));
if (doc.format !== 'gosigngo-export/v1' || doc.keys.format !== 'gosigngo-keys/v1') fail('unknown format');

// Key registry: identifiers derived from the public keys, every key introduced by its predecessor, the root key by itself.
const keys = new Map();
for (const k of doc.keys.keys) {
  if (sha('sha-256', Buffer.from(k.public_key, 'base64')) !== k.id) fail('key ' + k.id + ' has another public key');
  if (keys.has(k.id)) fail('key ' + k.id + ' is in the registry twice');
  keys.set(k.id, k);
}
const usable = (key, time) =>
  time >= key.not_before && (!key.not_after || time <= key.not_after) && (!key.revoked_at || time < key.revoked_at);
if (!keys.has(root) || keys.get(root).previous !== root) fail('root key missing');
for (const k of keys.values()) {
  if (k.id !== root && k.previous === k.id) fail('key ' + k.id + ' introduces itself and is not the root key');
  const prev = keys.get(k.previous);
  const payload = canonical({ id: k.id, not_before: k.not_before, previous: k.previous, public_key: k.public_key });
  if (!prev || !usable(prev, k.not_before) || !ed25519Verify(prev.public_key, sealMessage('gosigngo.key.v1', payload), k.introduction)) {
    fail('key ' + k.id + ' is not introduced by its predecessor');
  }
}
// Every key leads to the root key through its predecessors: a group of keys that introduce one another, apart
// from the root, is not part of the chain.
for (const k of keys.values()) {
  let cur = k;
  for (let steps = 0; cur.id !== root; steps++) {
    if (steps > keys.size) fail('key ' + k.id + ' does not lead to the root key');
    cur = keys.get(cur.previous);
  }
}

let count = 0;
for (const r of doc.records) {
  let previous = '';
  for (const s of r.signatures) {
    const { id, seal, ...sealed } = s;
    const body = canonical(sealed); // step 1
    if (sha('sha-256', Buffer.from(body, 'utf8')) !== id) fail('id of ' + id); // step 2
    const key = keys.get(seal.key); // step 3
    if (!key || !usable(key, s.time)) fail('key of ' + id);
    if (seal.alg !== 'ed25519' || !ed25519Verify(key.public_key, sealMessage('gosigngo.signature.v1', body), seal.value)) fail('seal of ' + id); // step 4
    if (canonical(s.record) !== canonical(r.record)) fail('record of ' + id); // step 5
    if (sha(s.content.alg, Buffer.from(canonical(r.content), 'utf8')) !== s.content.digest) fail('content of ' + id);
    if (s.previous !== previous) fail('chain at ' + id); // step 6
    previous = id;
    count++;
  }
  if (r.head !== '' && r.head !== previous) fail('head of ' + r.record.id);
}
console.log('VALID: ' + count + ' signatures in ' + doc.records.length + ' record versions, ' + keys.size + ' keys');
