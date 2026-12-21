// A_S0002_SL0001 学生ホーム（受講授業一覧）。listStudentClasses。欠課時数は API の値をそのまま表示する。
import { Link } from 'react-router'
import { listStudentClasses } from '../api/endpoints'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

export function StudentHome() {
  const res = useResource((s) => listStudentClasses(s), [])
  return (
    <ScreenFrame id="A_S0002_SL0001" title="受講授業">
      <ResourceView resource={res} isEmpty={(d) => d.classes.length === 0} emptyText="受講している授業がありません">
        {(d) => (
          <table className="w-full border-collapse bg-white text-sm">
            <thead>
              <tr className="bg-gray-100 text-left">
                <th className="border px-2 py-2">授業</th>
                <th className="border px-2 py-2">欠課時数</th>
                <th className="border px-2 py-2">上限</th>
                <th className="border px-2 py-2">上限までの残り</th>
              </tr>
            </thead>
            <tbody>
              {d.classes.map((c) => (
                <tr key={c.classId} className={c.remainingHours <= 2 ? 'bg-yellow-100' : ''}>
                  <td className="border px-2 py-2">
                    <Link className="text-blue-700 underline" to={`/student/classes/${c.classId}`}>{c.subjectName}</Link>
                  </td>
                  <td className="border px-2 py-2">{c.absenceHours}</td>
                  <td className="border px-2 py-2">{c.absenceLimitHours}</td>
                  <td className="border px-2 py-2">{c.remainingHours} 時間{c.remainingHours <= 2 && <strong className="ml-2">注意</strong>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </ResourceView>
    </ScreenFrame>
  )
}
