import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { vi } from 'vitest'
import { App } from '../App'
import { AuthProvider } from '../auth/AuthContext'
import { DEV_USER_KEY } from '../api/client'

export interface Reply {
  status?: number
  body?: unknown
}
type Handler = Reply | ((init: RequestInit) => Reply)

/**
 * fetch を差し替える。キーは「メソッド パス」。登録のない要求は 404 を返す。
 * 呼ばれた要求の一覧（calls）も返す。
 */
export function mockApi(routes: Record<string, Handler>) {
  const calls: { key: string; init: RequestInit }[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (path: string, init: RequestInit = {}) => {
      const key = `${init.method ?? 'GET'} ${path}`
      calls.push({ key, init })
      const h = routes[key]
      const r = h === undefined ? { status: 404, body: {} } : typeof h === 'function' ? h(init) : h
      const status = r.status ?? 200
      return new Response(status === 204 ? null : JSON.stringify(r.body ?? {}), { status, headers: { 'Content-Type': 'application/json' } })
    }),
  )
  return {
    calls,
    called: (key: string) => calls.some((c) => c.key === key),
  }
}

export const unauthorized: Reply = { status: 401, body: {} }
export const forbidden: Reply = { status: 403, body: { messageId: 'SYSCOMMON_E000101', message: 'この画面を表示する権限がありません' } }

export const STUDENT = { userId: 's1', name: '学生A', role: 'student' }
export const TEACHER = { userId: 't1', name: '教員A', role: 'teacher' }

/** 指定のURLを直接開いた状態で、アプリ全体を描画する。 */
export function renderAt(path: string, devUser?: string) {
  if (devUser) sessionStorage.setItem(DEV_USER_KEY, devUser)
  return render(
    <MemoryRouter initialEntries={[path]}>
      <AuthProvider>
        <App />
      </AuthProvider>
    </MemoryRouter>,
  )
}
