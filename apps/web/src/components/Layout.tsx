import { Link, Outlet } from 'react-router'
import { useAuth } from '../auth/AuthContext'

/** サインイン後の共通の枠。本人・役割と、役割に応じたナビを出す。 */
export function Layout() {
  const { state, signOut } = useAuth()
  const me = state.status === 'authenticated' ? state.me : undefined
  const isTeacher = me?.role === 'teacher'
  // 認証の状態が変わっても、Outlet の位置（木の形）を変えない。変えると子の画面が作り直される。
  return (
    <div className="min-h-screen bg-gray-50 text-gray-900">
      {me && (
        <header className="flex flex-wrap items-center justify-between gap-2 bg-gray-800 px-4 py-2 text-sm text-white">
          <div className="flex flex-wrap items-center gap-4">
            <Link to={isTeacher ? '/teacher' : '/student'} className="font-bold">出欠管理</Link>
            {isTeacher && (
              <nav aria-label="教員メニュー" className="flex gap-3 text-blue-200">
                <Link to="/teacher">ホーム</Link>
                <Link to="/teacher/students">学生</Link>
                <Link to="/teacher/classes/new">授業登録</Link>
              </nav>
            )}
          </div>
          <div className="flex items-center gap-3">
            <span>
              {me.name}（{isTeacher ? '教員' : '学生'}）
            </span>
            <button className="rounded border border-gray-400 px-2 py-0.5 hover:bg-gray-700" onClick={signOut}>
              サインアウト
            </button>
          </div>
        </header>
      )}
      <main>
        <Outlet />
      </main>
    </div>
  )
}
