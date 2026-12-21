// A_S0003_SL0003 学生別欠課時数一覧。getAbsenceSummary。値は API のまま表示し、残りが少ない学生を強調する（R-03-5）。
import { Link, useParams } from 'react-router'
import { getAbsenceSummary } from '../api/endpoints'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

export function AbsenceSummary() {
  const { classId = '' } = useParams()
  const res = useResource((s) => getAbsenceSummary(classId, s), [classId])
  return (
    <ScreenFrame id="A_S0003_SL0003" title="学生別欠課時数一覧">
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/teacher">教員ホームへ戻る</Link></p>
      <ResourceView resource={res} isEmpty={(d) => d.rows.length === 0} emptyText="この授業の受講学生がいません">
        {(d) => (
          <>
            <p className="mb-3 text-sm">1回あたり {d.sessionHours} 時間／欠課上限 {d.absenceLimitHours} 時間</p>
            <table className="w-full border-collapse bg-white text-sm">
              <thead>
                <tr className="bg-gray-100 text-left">
                  <th className="border px-2 py-2">学籍番号</th>
                  <th className="border px-2 py-2">氏名</th>
                  <th className="border px-2 py-2">欠課</th>
                  <th className="border px-2 py-2">遅刻</th>
                  <th className="border px-2 py-2">欠課時数</th>
                  <th className="border px-2 py-2">上限までの残り</th>
                </tr>
              </thead>
              <tbody>
                {d.rows.map((r) => (
                  <tr key={r.studentId} className={r.remainingHours <= 2 ? 'bg-yellow-100' : ''}>
                    <td className="border px-2 py-2">{r.studentCd}</td>
                    <td className="border px-2 py-2">{r.studentName}</td>
                    <td className="border px-2 py-2">{r.absentCount}</td>
                    <td className="border px-2 py-2">{r.lateCount}</td>
                    <td className="border px-2 py-2">{r.absenceHours}</td>
                    <td className="border px-2 py-2">{r.remainingHours} 時間{r.remainingHours <= 2 && <strong className="ml-2">注意</strong>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </ResourceView>
    </ScreenFrame>
  )
}
