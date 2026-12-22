import { Navigate, Route, Routes } from 'react-router'
import { useAuth } from './auth/AuthContext'
import { Layout } from './components/Layout'
import { RequireRole, homeOf } from './components/RequireRole'
import { AbsenceSummary } from './pages/AbsenceSummary'
import { ClassEdit } from './pages/ClassEdit'
import { ClassSessions } from './pages/ClassSessions'
import { Enrollments } from './pages/Enrollments'
import { FixAttendance } from './pages/FixAttendance'
import { SessionAttendances } from './pages/SessionAttendances'
import { StudentClassAttendances } from './pages/StudentClassAttendances'
import { StudentEdit } from './pages/StudentEdit'
import { StudentList } from './pages/StudentList'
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
          <Route path="/student/classes/:classId" element={<StudentClassAttendances />} />
        </Route>

        <Route element={<RequireRole role="teacher" />}>
          <Route path="/teacher" element={<TeacherHome />} />
          <Route path="/teacher/sessions/:sessionId" element={<SessionAttendances />} />
          <Route path="/teacher/classes/:classId/summary" element={<AbsenceSummary />} />
          <Route path="/teacher/sessions/:sessionId/students/:studentId" element={<FixAttendance />} />
          <Route path="/teacher/students" element={<StudentList />} />
          <Route path="/teacher/students/new" element={<StudentEdit />} />
          <Route path="/teacher/students/:studentId" element={<StudentEdit />} />
          <Route path="/teacher/classes/new" element={<ClassEdit />} />
          <Route path="/teacher/classes/:classId" element={<ClassEdit />} />
          <Route path="/teacher/classes/:classId/sessions" element={<ClassSessions />} />
          <Route path="/teacher/classes/:classId/enrollments" element={<Enrollments />} />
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

