// A_S0005_SL0001 学生一覧。学生証の登録状況だけ出す（カードIDは出さない）。
import { Link } from 'react-router'
import { listStudents } from '../api/endpoints'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

export function StudentList() {
  const res = useResource((s) => listStudents(s), [])
  return (
    <ScreenFrame id="A_S0005_SL0001" title="学生一覧">
      <p className="mb-3 text-sm">
        <Link className="rounded bg-blue-700 px-3 py-1 text-white" to="/teacher/students/new">学生を登録する</Link>
      </p>
      <ResourceView resource={res} isEmpty={(d) => d.students.length === 0} emptyText="登録済みの学生がいません">
        {(d) => (
          <table className="w-full border-collapse bg-white text-sm">
            <thead>
              <tr className="bg-gray-100 text-left">
                <th className="border px-2 py-2">学籍番号</th>
                <th className="border px-2 py-2">氏名</th>
                <th className="border px-2 py-2">メールアドレス</th>
                <th className="border px-2 py-2">学生証</th>
                <th className="border px-2 py-2" />
              </tr>
            </thead>
            <tbody>
              {d.students.map((s) => (
                <tr key={s.studentId}>
                  <td className="border px-2 py-2">{s.studentCd}</td>
                  <td className="border px-2 py-2">{s.studentName}</td>
                  <td className="border px-2 py-2">{s.email}</td>
                  <td className="border px-2 py-2">{s.cardRegistered ? '登録済み' : '未登録'}</td>
                  <td className="border px-2 py-2"><Link className="text-blue-700 underline" to={`/teacher/students/${s.studentId}`}>編集</Link></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </ResourceView>
    </ScreenFrame>
  )
}
