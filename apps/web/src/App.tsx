import { Navigate, Route, Routes } from 'react-router'
import { useAuth } from './auth/AuthContext'
import { Layout } from './components/Layout'
import { RequireRole, homeOf } from './components/RequireRole'
import { SignIn } from './pages/SignIn'
import { StudentHome } from './pages/StudentHome'
import { TeacherHome } from './pages/TeacherHome'

/** URL は docs/web/design.md のとおり。 */
export function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="/" element={<Root />} />
        <Route path="/signin" element={<SignIn />} />

        <Route element={<RequireRole role="student" />}>
          <Route path="/student" element={<StudentHome />} />
        </Route>

        <Route element={<RequireRole role="teacher" />}>
          <Route path="/teacher" element={<TeacherHome />} />
        </Route>

        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  )
}

/** 入口。サインイン済みなら役割のホームへ、そうでなければサインインへ。 */
function Root() {
  const { state } = useAuth()
  if (state.status === 'loading') return <p className="p-6 text-sm text-gray-600" role="status">読み込み中…</p>
  if (state.status === 'anonymous') return <Navigate to="/signin" replace />
  return <Navigate to={homeOf(state.me.role)} replace />
}

function NotFound() {
  const { state } = useAuth()
  return (
    <div className="mx-auto max-w-3xl p-6">
      <h2 className="text-xl font-bold">ページが見つかりません</h2>
      <p className="my-2 text-sm">
        <a className="text-blue-700 underline" href={state.status === 'authenticated' ? homeOf(state.me.role) : '/signin'}>ホームへ戻る</a>
      </p>
    </div>
  )
}

