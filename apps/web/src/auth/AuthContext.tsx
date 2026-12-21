// 本人・役割・認証状態（アプリ全体で共有するのはこれだけ）。初期化中は保護画面を描画しない。
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { ApiError, DEV_USER_KEY, onUnauthorized } from '../api/client'
import { getMe } from '../api/endpoints'
import type { Me } from '../api/types'

export type AuthState =
  | { status: 'loading' }
  | { status: 'anonymous' }
  | { status: 'authenticated'; me: Me }

interface AuthApi {
  state: AuthState
  /** 開発用の仮サインイン（本番のビルドでは使えない。N-07）。 */
  signInDev: (userId: string) => Promise<void>
  /** サインアウト。取得済みのデータは、保護画面が外れるので破棄される。 */
  signOut: () => void
}

const AuthContext = createContext<AuthApi | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({ status: 'loading' })

  // 直リンクでも getMe を通して、本人と役割を確かめる。
  useEffect(() => {
    const ctl = new AbortController()
    getMe(ctl.signal)
      .then((me) => setState({ status: 'authenticated', me }))
      .catch((e) => {
        if (ctl.signal.aborted) return
        // 401 は未サインイン。それ以外の失敗も、保護画面は見せずサインイン画面へ戻す。
        if (!(e instanceof ApiError)) console.error(e)
        setState({ status: 'anonymous' })
      })
    return () => ctl.abort()
  }, [])

  // どの API でも 401 を受けたら、サインインへ戻す（セッション失効）。
  useEffect(() => onUnauthorized(() => setState({ status: 'anonymous' })), [])

  const signInDev = useCallback(async (userId: string) => {
    sessionStorage.setItem(DEV_USER_KEY, userId)
    try {
      const me = await getMe()
      setState({ status: 'authenticated', me })
    } catch (e) {
      sessionStorage.removeItem(DEV_USER_KEY)
      throw e
    }
  }, [])

  const signOut = useCallback(() => {
    sessionStorage.removeItem(DEV_USER_KEY)
    setState({ status: 'anonymous' })
  }, [])

  const value = useMemo(() => ({ state, signInDev, signOut }), [state, signInDev, signOut])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthApi {
  const v = useContext(AuthContext)
  if (!v) throw new Error('AuthProvider の外です')
  return v
}
