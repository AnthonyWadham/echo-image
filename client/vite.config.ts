/// <reference types="vitest/config" />
import { defineConfig } from 'vite'

// The shard's player address: world dev's --listen, which reads WORLD_LISTEN too.
const listen = process.env.WORLD_LISTEN ?? '127.0.0.1:5000'
const shard = `http://${listen.startsWith(':') ? `127.0.0.1${listen}` : listen}`

export default defineConfig({
  server: {
    // The SDK opens its session on the page's origin, so Vite passes it to the shard.
    proxy: {
      '/worldengine.world.v2.SessionService/': {
        target: shard,
        configure(proxy) {
          // A Subscribe the shard cut must end the browser's response too, or fetch waits and the
          // SDK never reconnects (world-engine's examples/tools/proxy.ts).
          proxy.on('proxyRes', (upstream, _, downstream) => {
            upstream.on('aborted', () => downstream.destroy())
            downstream.on('close', () => upstream.destroy())
          })
        },
      },
    },
  },
  // Builds the predictor from the current Go code, so its tests never run a stale one.
  test: { globalSetup: ['scripts/predictor.mjs'] },
})
