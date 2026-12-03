import { defineConfig, devices } from '@playwright/test'
import { fileURLToPath } from 'node:url'

const origin = 'http://127.0.0.1:4173'
const backend = 'http://127.0.0.1:18080'
const root = fileURLToPath(new URL('..', import.meta.url))

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 2,
  use: { baseURL: origin, screenshot: 'only-on-failure' },
  projects: [
    {
      name: 'chromium',
      use: {
        ...devices['Desktop Chrome'],
        launchOptions: { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE },
      },
    },
    { name: 'webkit', use: { ...devices['Desktop Safari'] } },
  ],
  webServer: [
    {
      command: 'go run ./server/cmd/server',
      cwd: root,
      url: `${backend}/health`,
      env: { PORT: '18080', APP_ENV: 'development', PUBLIC_ORIGIN: origin },
      timeout: 120000,
    },
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 4173',
      url: origin,
      env: { API_PROXY_TARGET: backend },
    },
  ],
})
