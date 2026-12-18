/** DSH Client half: polls the loopback bridge and selects the requested Session. */
window.__ModuleLoader__.load({
  id: '@local/dsh-strip-pulse-bridge',
  factory() {
    return {
      inject: ['uiWorkspace'],
      apply(ctx) {
        const base = 'http://127.0.0.1:47320'
        let stopped = false
        let busy = false
        const handled = new Set()

        async function poll() {
          if (stopped || busy) return
          busy = true
          try {
            const response = await fetch(base + '/client/open-request', { cache: 'no-store' })
            if (!response.ok) return
            const body = await response.json()
            const request = body?.request
            if (!request || typeof request.id !== 'string' || typeof request.sessionId !== 'string' || handled.has(request.id)) return
            handled.add(request.id)
            ctx.uiWorkspace.openSession(request.sessionId)
            await fetch(base + '/client/open-request/ack', {
              method: 'POST',
              headers: { 'content-type': 'text/plain;charset=UTF-8' },
              body: request.id,
            }).catch(() => {})
          } catch {
            // DSH may start before the Host bridge or its port may be down; try again.
          } finally {
            busy = false
          }
        }

        const timer = setInterval(() => { void poll() }, 700)
        void poll()
        ctx.effect(() => () => {
          stopped = true
          clearInterval(timer)
        })
      },
    }
  },
})
