/** Loopback HTTP bridge for Strip Pulse: DSH running/recent sessions + open-session requests. */
import { timingSafeEqual, randomUUID } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { homedir } from 'node:os'
import { join } from 'node:path'

export const name = 'strip-pulse-bridge'
export const inject = ['sessionController']

const VERSION = '0.2.0'
const MAX_JSON_BYTES = 16 * 1024
const OPEN_REQUEST_TTL_MS = 30_000
const SESSION_ID_RE = /^[A-Za-z0-9._:-]{1,200}$/
const VOICE_WAKE_TTL_MS = 3_000
const VOICE_WAKE_STATES = new Set(['idle', 'listening', 'awake'])

function send(res, status, value, extra = {}) {
  const body = JSON.stringify(value)
  res.writeHead(status, {
    'content-type': 'application/json; charset=utf-8',
    'content-length': Buffer.byteLength(body),
    'cache-control': 'no-store',
    ...extra,
  })
  res.end(body)
}

function corsHeaders(req) {
  const origin = req.headers.origin
  return {
    'access-control-allow-origin': origin ?? '*',
    'access-control-allow-methods': 'GET, POST, OPTIONS',
    'access-control-allow-headers': 'content-type',
    vary: 'Origin',
  }
}

function readBody(req, limit = MAX_JSON_BYTES) {
  return new Promise((resolve, reject) => {
    const chunks = []
    let size = 0
    req.on('data', chunk => {
      size += chunk.length
      if (size > limit) {
        reject(Object.assign(new Error('request body is too large'), { status: 413 }))
        req.destroy()
        return
      }
      chunks.push(chunk)
    })
    req.on('end', () => resolve(Buffer.concat(chunks).toString('utf8')))
    req.on('error', reject)
  })
}

function readJson(text) {
  try { return JSON.parse(text) } catch { throw Object.assign(new Error('body must be JSON'), { status: 400 }) }
}

function sameToken(supplied, expected) {
  const a = Buffer.from(String(supplied ?? ''))
  const b = Buffer.from(expected)
  return a.length === b.length && timingSafeEqual(a, b)
}

function authorized(req, token) {
  const header = req.headers.authorization ?? ''
  return header.startsWith('Bearer ') && sameToken(header.slice(7), token)
}

function defaultTokenFile() {
  return join(process.env.DSH_HOME ?? join(homedir(), '.dsh'), 'strip-pulse-bridge.token')
}

function displayTitle(item) {
  const title = item?.projections?.values?.title
  return typeof title === 'string' && title.trim() ? title.trim() : '未命名会话'
}

/**
 * @param {object} ctx - Cordis context with sessionController.
 * @param {object} config - Loopback host, port, tokenFile, recentSeconds.
 */
export function apply(ctx, config = {}) {
  const host = config.host ?? '127.0.0.1'
  const port = Number(config.port ?? 47320)
  const recentSeconds = Number(config.recentSeconds ?? 120)
  const tokenFile = config.tokenFile ?? defaultTokenFile()
  if (host !== '127.0.0.1' && host !== '::1') throw new Error('strip-pulse-bridge only binds a loopback host')
  if (!Number.isInteger(port) || port < 1 || port > 65535) throw new Error('strip-pulse-bridge needs a valid port')
  if (!Number.isFinite(recentSeconds) || recentSeconds < 0 || recentSeconds > 3600) throw new Error('strip-pulse-bridge recentSeconds must be between 0 and 3600')
  if (typeof tokenFile !== 'string' || tokenFile.length === 0) throw new Error('strip-pulse-bridge tokenFile is required')
  const token = readFileSync(tokenFile, 'utf8').trim()
  if (token.length < 32) throw new Error('strip-pulse-bridge token must be at least 32 characters')
  const recentMs = recentSeconds * 1000

  // These timestamps are process-local. A running Session is seen through the
  // Session list (authoritative running), while status events preserve the
  // completion moment needed for the short "recently finished" window.
  const lastActiveAt = new Map()
  let pendingOpen = null
  let voiceWake = null

  function voiceWakeSnapshot(now) {
    if (voiceWake === null || now - voiceWake.updatedAt > VOICE_WAKE_TTL_MS || voiceWake.state === 'idle') return null
    return voiceWake
  }

  ctx.on('api-session/status', (sessionId, running) => {
    const at = Date.now()
    if (running || lastActiveAt.has(sessionId)) lastActiveAt.set(sessionId, at)
  })
  ctx.on('api-session/removed', sessionId => { lastActiveAt.delete(sessionId) })

  async function readSessions() {
    const result = await ctx.sessionController.list({}, AbortSignal.timeout(3000))
    return Array.isArray(result?.items) ? result.items : []
  }

  async function activePayload() {
    const now = Date.now()
    const items = await readSessions()
    const running = new Set()
    for (const item of items) {
      if (item?.running) {
        running.add(item.sessionId)
        lastActiveAt.set(item.sessionId, now)
      }
    }
    const sessions = []
    for (const item of items) {
      const at = lastActiveAt.get(item.sessionId)
      const isRunning = running.has(item.sessionId)
      if (isRunning || at !== undefined && now - at <= recentMs) {
        sessions.push({
          sessionId: item.sessionId,
          title: displayTitle(item),
          state: isRunning ? 'running' : 'recent',
          lastActiveAt: isRunning ? now : at,
          updatedAt: item.updatedAt,
        })
      }
    }
    sessions.sort((a, b) => {
      if (a.state !== b.state) return a.state === 'running' ? -1 : 1
      return (b.lastActiveAt ?? 0) - (a.lastActiveAt ?? 0)
    })
    return { ok: true, version: VERSION, generatedAt: now, recentSeconds, sessions, voiceWake: voiceWakeSnapshot(now) }
  }

  const server = createServer(async (req, res) => {
    try {
      const base = 'http://' + (host === '::1' ? '[::1]' : host) + ':' + port
      const url = new URL(req.url ?? '/', base)
      const pathname = url.pathname
      if (pathname.startsWith('/client/')) {
        const headers = corsHeaders(req)
        if (req.method === 'OPTIONS') {
          res.writeHead(204, headers)
          res.end()
          return
        }
        if (pathname === '/client/voice-wake' && req.method === 'POST') {
          const body = readJson(await readBody(req, 2048))
          const state = typeof body?.state === 'string' ? body.state : ''
          if (!VOICE_WAKE_STATES.has(state)) { send(res, 400, { ok: false, error: 'invalid_voice_wake_state' }, headers); return }
          const rawLevel = typeof body?.level === 'number' && Number.isFinite(body.level) ? body.level : 0
          const rawAwakeUntil = typeof body?.awakeUntil === 'number' && Number.isFinite(body.awakeUntil) ? body.awakeUntil : 0
          voiceWake = {
            state,
            level: Math.min(1, Math.max(0, rawLevel)),
            awakeUntil: state === 'awake' ? Math.max(0, Math.floor(rawAwakeUntil)) : 0,
            updatedAt: Date.now(),
          }
          send(res, 202, { ok: true }, headers)
          return
        }
        if (pathname === '/client/open-request' && req.method === 'GET') {
          if (pendingOpen !== null && Date.now() - pendingOpen.createdAt > OPEN_REQUEST_TTL_MS) pendingOpen = null
          send(res, 200, { ok: true, request: pendingOpen }, headers)
          return
        }
        if (pathname === '/client/open-request/ack' && req.method === 'POST') {
          const id = (await readBody(req, 256)).trim()
          const cleared = pendingOpen !== null && pendingOpen.id === id
          if (cleared) pendingOpen = null
          send(res, 200, { ok: true, cleared }, headers)
          return
        }
        send(res, 404, { ok: false, error: 'not_found' }, headers)
        return
      }

      if (pathname === '/health' && req.method === 'GET') {
        send(res, 200, { ok: true, service: 'strip-pulse-bridge', version: VERSION })
        return
      }
      if (pathname === '/active' && req.method === 'GET') {
        if (!authorized(req, token)) { send(res, 401, { ok: false, error: 'unauthorized' }); return }
        send(res, 200, await activePayload())
        return
      }
      if (pathname === '/voice-wake' && req.method === 'GET') {
        if (!authorized(req, token)) { send(res, 401, { ok: false, error: 'unauthorized' }); return }
        send(res, 200, { ok: true, voiceWake: voiceWakeSnapshot(Date.now()) })
        return
      }
      if (pathname === '/open' && req.method === 'POST') {
        if (!authorized(req, token)) { send(res, 401, { ok: false, error: 'unauthorized' }); return }
        const body = readJson(await readBody(req))
        const sessionId = typeof body?.sessionId === 'string' ? body.sessionId : ''
        if (!SESSION_ID_RE.test(sessionId)) { send(res, 400, { ok: false, error: 'invalid_session_id' }); return }
        const items = await readSessions()
        if (!items.some(item => item?.sessionId === sessionId)) {
          send(res, 404, { ok: false, error: 'session_not_found' })
          return
        }
        pendingOpen = { id: randomUUID(), sessionId, createdAt: Date.now() }
        ctx.logger?.info?.('[strip-pulse-bridge] open requested session=%s', sessionId)
        send(res, 202, { ok: true, requestId: pendingOpen.id })
        return
      }
      send(res, 404, { ok: false, error: 'not_found' })
    } catch (error) {
      const status = Number.isInteger(error?.status) ? error.status : 500
      ctx.logger?.warn?.('[strip-pulse-bridge] request failed: %s', String(error?.message ?? error))
      if (!res.headersSent) send(res, status, { ok: false, error: 'bridge_error', message: String(error?.message ?? error).slice(0, 500) })
      else res.destroy()
    }
  })

  ctx.effect(() => {
    server.on('error', error => ctx.logger?.error?.('[strip-pulse-bridge] listener error: %s', String(error?.message ?? error)))
    server.listen(port, host, () => ctx.logger?.info?.('[strip-pulse-bridge] listening on http://%s:%d recent=%ds', host, port, recentSeconds))
    return () => new Promise(resolve => server.close(() => resolve()))
  })
}