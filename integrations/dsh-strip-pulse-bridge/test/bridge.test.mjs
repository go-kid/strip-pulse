import test from 'node:test'
import assert from 'node:assert/strict'
import http from 'node:http'
import { mkdtemp, writeFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { apply } from '../index.js'

async function freePort() {
  const server = http.createServer()
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  const port = server.address().port
  await new Promise((resolve) => server.close(resolve))
  return port
}

async function waitForHealth(base) {
  for (let i = 0; i < 100; i++) {
    try { const response = await fetch(base + '/health'); if (response.ok) return await response.json() } catch {}
    await new Promise((resolve) => setTimeout(resolve, 20))
  }
  throw new Error('bridge did not start')
}

test('voice-wake ingest, auth and active snapshot', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'strip-pulse-bridge-'))
  const token = 'a'.repeat(64)
  const tokenFile = join(dir, 'token')
  await writeFile(tokenFile, token)
  const port = await freePort()
  const base = 'http://127.0.0.1:' + port
  const disposers = []
  const events = new Map()
  const ctx = {
    on(name, fn) { events.set(name, fn) },
    effect(fn) { const disposer = fn(); if (typeof disposer === 'function') disposers.push(disposer) },
    logger: { info() {}, warn() {}, error() {} },
    sessionController: { async list() { return { items: [] } } },
  }
  t.after(async () => {
    for (const dispose of disposers.reverse()) await dispose()
    await rm(dir, { recursive: true, force: true })
  })
  apply(ctx, { host: '127.0.0.1', port, tokenFile })
  const health = await waitForHealth(base)
  assert.equal(health.version, '0.2.0')

  const auth = { authorization: 'Bearer ' + token, 'content-type': 'application/json' }
  const post = (body) => fetch(base + '/client/voice-wake', { method: 'POST', headers: { 'content-type': 'application/json', origin: 'dsh-app://app' }, body: JSON.stringify(body) })
  assert.equal((await fetch(base + '/voice-wake')).status, 401)
  let response = await fetch(base + '/voice-wake', { headers: auth })
  assert.equal(response.status, 200)
  assert.deepEqual(await response.json(), { ok: true, voiceWake: null })

  response = await post({ state: 'listening', level: 0.42, awakeUntil: 0 })
  assert.equal(response.status, 202)
  assert.equal(response.headers.get('access-control-allow-origin'), 'dsh-app://app')
  assert.equal(response.headers.get('access-control-allow-methods'), 'GET, POST, OPTIONS')
  response = await fetch(base + '/voice-wake', { headers: auth })
  let payload = await response.json()
  assert.equal(payload.voiceWake.state, 'listening')
  assert.equal(payload.voiceWake.level, 0.42)
  const awakeUntil = Date.now() + 5000
  response = await post({ state: 'awake', level: 0.9, awakeUntil })
  assert.equal(response.status, 202)
  payload = await (await fetch(base + '/active', { headers: auth })).json()
  assert.equal(payload.voiceWake.state, 'awake')
  assert.equal(payload.voiceWake.level, 0.9)
  assert.equal(payload.voiceWake.awakeUntil, awakeUntil)
  assert.ok(Array.isArray(payload.sessions))

  response = await post({ state: 'bogus', level: 1 })
  assert.equal(response.status, 400)
  payload = await (await fetch(base + '/voice-wake', { headers: auth })).json()
  assert.equal(payload.voiceWake.state, 'awake')

  // The snapshot has a short TTL so a dead DSH client cannot leave a stuck bubble or glow.
  const realNow = Date.now
  Date.now = () => realNow() + 4000
  try {
    payload = await (await fetch(base + '/voice-wake', { headers: auth })).json()
    assert.equal(payload.voiceWake, null)
  } finally {
    Date.now = realNow
  }

  response = await post({ state: 'idle', level: 0 })
  assert.equal(response.status, 202)
  payload = await (await fetch(base + '/voice-wake', { headers: auth })).json()
  assert.equal(payload.voiceWake, null)
})