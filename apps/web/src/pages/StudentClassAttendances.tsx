// A_S0002_SL0002 授業別出欠記録。listStudentAttendances。未申告（null）を欠課として表示しない。
import { Link, useParams } from 'react-router'
import { listStudentAttendances } from '../api/endpoints'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'
import { StatusBadge } from '../components/StatusBadge'

export function StudentClassAttendances() {
  const { classId = '' } = useParams()
  const res = useResource((s) => listStudentAttendances(classId, s), [classId])
  return (
    <ScreenFrame id="A_S0002_SL0002" title="授業別出欠記録">
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/student">受講授業へ戻る</Link></p>
      <ResourceView resource={res} isEmpty={(d) => d.attendances.length === 0} emptyText="出欠の記録はまだありません">
        {(d) => (
          <>
            <p className="mb-3 rounded border bg-white px-3 py-2 text-sm">
              {d.summary.subjectName}　欠課時数 {d.summary.absenceHours} / 上限 {d.summary.absenceLimitHours}（残り {d.summary.remainingHours} 時間）
            </p>
            <table className="w-full border-collapse bg-white text-sm">
              <thead>
                <tr className="bg-gray-100 text-left">
                  <th className="border px-2 py-2">日付</th>
                  <th className="border px-2 py-2">出欠</th>
                  <th className="border px-2 py-2">申告時刻</th>
                </tr>
              </thead>
              <tbody>
                {d.attendances.map((a) => (
                  <tr key={a.date}>
                    <td className="border px-2 py-2">{a.date}</td>
                    <td className="border px-2 py-2"><StatusBadge status={a.attendanceStatus} /></td>
                    <td className="border px-2 py-2">{a.touchDatetime ? a.touchDatetime.slice(11, 19) : '―'}</td>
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
