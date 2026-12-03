import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

const backend = process.env.API_PROXY_TARGET ?? 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    strictPort: true,
    watch: process.env.DEV_USE_POLLING === '1' ? { usePolling: true } : undefined,
    proxy: {
      '/api': { target: backend },
      '/ws': { target: backend, ws: true },
      '/health': { target: backend },
    },
  },
  test: {
    include: ['src/**/*.test.{ts,tsx}'],
  },
})
