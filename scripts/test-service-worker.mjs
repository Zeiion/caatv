// Exercise fetch/activate event handlers, including offline and non-cacheable responses.
import { readFileSync } from 'node:fs';
import vm from 'node:vm';
import assert from 'node:assert/strict';

const handlers = {}, entries = new Map(), deleted = [];
let network = () => Promise.resolve(new Response('shell'));
let cacheOpenFails = false, cacheReadFails = false;
const cache = {
  match: async key => { if (cacheReadFails) throw new Error('cache read failed'); return entries.get(key)?.clone(); },
  put: async (key, response) => entries.set(key, response.clone()),
};
vm.runInNewContext(readFileSync(new URL('../ui/static/sw.js', import.meta.url), 'utf8'), {
  URL, Set, Response,
  self: { location: { origin: 'http://localhost' }, addEventListener: (name, fn) => handlers[name] = fn, clients: { claim: async () => {} } },
  caches: { open: async () => { if (cacheOpenFails) throw new Error('storage unavailable'); return cache; }, keys: async () => ['caatv-shell-old', 'unrelated-app'], delete: async key => deleted.push(key) },
  fetch: request => network(request),
});
async function request(path, options = {}) {
  let response;
  handlers.fetch({ request: { url: `http://localhost${path}`, method: 'GET', mode: 'cors', ...options }, respondWith: value => response = value });
  return response;
}
for (const path of ['/api/bootstrap', '/api/files/media?id=private', '/dlna/description.xml', '/unknown', '/assets/missing.js']) {
  assert.equal(await request(path), undefined, `${path} must bypass offline storage`);
}
assert.equal(await request('/remote', { method: 'POST', mode: 'navigate' }), undefined);
await request('/remote?panel=more', { mode: 'navigate' });
assert.equal(entries.has('/remote'), true);
assert.equal(entries.has('/remote?panel=more'), false);
network = async () => { throw new Error('offline'); };
assert.equal(await (await request('/remote?panel=home', { mode: 'navigate' })).text(), 'shell');
assert.equal((await request('/host', { mode: 'navigate' })).status, 503);
entries.clear();
network = async () => new Response('failure', { status: 503 });
assert.equal((await request('/remote', { mode: 'navigate' })).status, 503);
assert.equal(entries.size, 0, 'HTTP errors must not poison the offline shell');
network = async () => new Response('image');
await request('/assets/icon.png?v=126');
network = async () => { throw new Error('offline'); };
assert.equal(await (await request('/assets/icon.png?v=126')).text(), 'image');
for (const failAt of ['open', 'match']) {
  cacheOpenFails = failAt === 'open'; cacheReadFails = failAt === 'match';
  network = async () => new Response('live');
  assert.equal(await (await request('/remote', { mode: 'navigate' })).text(), 'live');
  assert.equal(await (await request('/assets/icon.png?v=126')).text(), 'live');
  network = async () => { throw new Error('offline'); };
  assert.equal((await request('/remote', { mode: 'navigate' })).status, 503);
}
cacheOpenFails = false; cacheReadFails = false;
let activation;
handlers.activate({ waitUntil: value => activation = value });
await activation;
assert.deepEqual(deleted, ['caatv-shell-old']);
console.log('PASS Service Worker: request boundaries, canonical navigation, offline fallback, HTTP errors, storage failures, asset cache and owned-cache cleanup');
