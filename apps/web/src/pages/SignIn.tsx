// A_A0001_SD0001 サインイン。学生用・教員用の2つの入口（N-05）。Cognito の Hosted UI は最終フェーズ（ENG-005）。
// 今は開発用の仮サインイン（N-07）。開発ビルドのときだけ、固定の利用者を選べる。
import { useState } from 'react'
import { Navigate, useLocation } from 'react-router'
import { errorText } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import { homeOf } from '../components/RequireRole'
import { ScreenFrame } from '../components/ScreenFrame'

/** backend の internal/seed と同じ固定ID。 */
const DEV_USERS = [
  { id: '00000000-0000-4000-8000-000000000001', label: '学生A', pool: 'student' },
  { id: '00000000-0000-4000-8000-000000000002', label: '学生B', pool: 'student' },
  { id: '00000000-0000-4000-8000-0000000000a1', label: '教員A（データベースの担当）', pool: 'teacher' },
  { id: '00000000-0000-4000-8000-0000000000a2', label: '教員B（データベースの担当）', pool: 'teacher' },
  { id: '00000000-0000-4000-8000-0000000000a3', label: '教員C（担当授業なし）', pool: 'teacher' },
] as const

export function SignIn() {
  const { state, signInDev } = useAuth()
  const location = useLocation()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  if (state.status === 'authenticated') {
    // 戻り先は、サインインした人の役割で見られる画面のときだけ使う（別の役割の画面なら、権限エラーを出さずホームへ）。
    const from = (location.state as { from?: string } | null)?.from
    const home = homeOf(state.me.role)
    return <Navigate to={from && (from === home || from.startsWith(home + '/')) ? from : home} replace />
  }

  async function dev(id: string) {
    setBusy(true)
    setError(undefined)
    try {
      await signInDev(id)
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <ScreenFrame id="A_A0001_SD0001" title="サインイン">
      <p className="mb-4 text-sm text-gray-700">学生と教員で、サインインの入口が分かれています。</p>
      <div className="flex flex-wrap gap-3">
        <button disabled className="rounded border border-gray-400 bg-white px-4 py-2 text-sm opacity-50" title="Cognito は最終フェーズでつなぎます">
          学生としてサインイン
        </button>
        <button disabled className="rounded border border-gray-400 bg-white px-4 py-2 text-sm opacity-50" title="Cognito は最終フェーズでつなぎます">
          教員としてサインイン
        </button>
      </div>
      {import.meta.env.DEV && (
        <section className="mt-6 rounded border border-dashed border-gray-400 bg-white p-4" aria-label="開発用の仮サインイン">
          <h3 className="mb-2 text-sm font-bold">開発用の仮サインイン（本番では出ません）</h3>
          <ul className="flex flex-col gap-2">
            {DEV_USERS.map((u) => (
              <li key={u.id}>
                <button disabled={busy} className="rounded border border-blue-600 px-3 py-1 text-sm text-blue-800 hover:bg-blue-50 disabled:opacity-50" onClick={() => dev(u.id)}>
                  {u.label}
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}
      {error && <div role="alert" className="mt-4 rounded border border-red-500 bg-red-50 px-3 py-2 text-sm text-red-900">{error}</div>}
    </ScreenFrame>
  )
}
