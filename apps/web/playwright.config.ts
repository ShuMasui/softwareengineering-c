import { defineConfig, devices } from '@playwright/test'

// 画面の結合テスト（フロントとバックをつないで、実ブラウザで操作する）。
// 前提: DynamoDB Local が動いていること（apps/api で `docker compose up -d`）。
// backend と Vite は、このファイルが専用のポート・テーブルで起動する（普段の開発と混ざらない）。
const API_PORT = 3100
const WEB_PORT = 5174
// 実行ごとに新しいテーブルを使う（前の実行の出欠が残って結果が変わらないように）。ワーカーにも環境変数で引き継がれる。
process.env.E2E_TABLE ??= `attendance_e2e_${Date.now()}`

export default defineConfig({
  testDir: './e2e',
  outputDir: './e2e-results/artifacts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list'], ['json', { outputFile: 'e2e-results/results.json' }]],
  use: {
    baseURL: `http://127.0.0.1:${WEB_PORT}`,
    screenshot: 'off',
    trace: 'off',
  },
  projects: [
    { name: 'PC（Chromium）', use: { ...devices['Desktop Chrome'] } },
    { name: 'スマホ（Chromium 375px）', use: { ...devices['Pixel 5'] }, testMatch: /mobile\.spec\.ts/ },
  ],
  webServer: [
    {
      command: 'go run ./cmd/local',
      cwd: '../api',
      url: `http://127.0.0.1:${API_PORT}/api/v1/me`,
      // 401 が返れば起動している。
      ignoreHTTPSErrors: true,
      reuseExistingServer: false,
      timeout: 120_000,
      env: {
        AUTH_MODE: 'dev',
        DYNAMODB_ENDPOINT: 'http://127.0.0.1:8000',
        DYNAMODB_TABLE: process.env.E2E_TABLE ?? 'attendance_e2e',
        ADDR: `127.0.0.1:${API_PORT}`,
        PATH: process.env.PATH ?? '',
        SystemRoot: process.env.SystemRoot ?? '',
        USERPROFILE: process.env.USERPROFILE ?? '',
        LOCALAPPDATA: process.env.LOCALAPPDATA ?? '',
        GOCACHE: process.env.GOCACHE ?? '',
        GOPATH: process.env.GOPATH ?? '',
        TEMP: process.env.TEMP ?? '',
      },
    },
    {
      command: `npx vite --port ${WEB_PORT} --host 127.0.0.1 --strictPort`,
      url: `http://127.0.0.1:${WEB_PORT}/`,
      reuseExistingServer: false,
      timeout: 60_000,
      env: { API_ORIGIN: `http://127.0.0.1:${API_PORT}`, PATH: process.env.PATH ?? '' },
    },
  ],
})
