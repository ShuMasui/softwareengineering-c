// A_S0003_SL0002 授業回別出欠一覧。受付中は5秒ごとに自動更新する（FE-001）。自動更新はセッションの延長に数えない（FE-002）。
import { useEffect } from 'react'
import { Link, useParams } from 'react-router'
import { RECEPTION_STATUS_LABEL } from '../catalog/codes'
import { listSessionAttendances } from '../api/endpoints'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'
import { StatusBadge } from '../components/StatusBadge'

export const REFRESH_MS = 5000

export function SessionAttendances() {
  const { sessionId = '' } = useParams()
  const res = useResource((s) => listSessionAttendances(sessionId, s), [sessionId])
  const receiving = res.state === 'ready' && res.data.receptionStatus === 1
  const { refresh } = res
  useEffect(() => {
    if (!receiving) return
    const t = setInterval(refresh, REFRESH_MS)
    return () => clearInterval(t)
  }, [receiving, refresh])

  return (
    <ScreenFrame id="A_S0003_SL0002" title="授業回別出欠一覧">
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/teacher">教員ホームへ戻る</Link></p>
      <ResourceView resource={res} isEmpty={(d) => d.attendances.length === 0} emptyText="この授業の受講学生がいません">
        {(d) => (
          <>
            <p className="mb-3 rounded border bg-white px-3 py-2 text-sm">
              {d.subjectName}（{d.roomName}）{d.startDatetime.slice(0, 10)} {d.startDatetime.slice(11, 16)}～　
              {RECEPTION_STATUS_LABEL[d.receptionStatus]}　申告 {d.touchedCount} / {d.enrolledCount}
              {receiving && <span className="ml-2 text-xs text-gray-600">（自動更新中）</span>}
            </p>
            <table className="w-full border-collapse bg-white text-sm">
              <thead>
                <tr className="bg-gray-100 text-left">
                  <th className="border px-2 py-2">学籍番号</th>
                  <th className="border px-2 py-2">氏名</th>
                  <th className="border px-2 py-2">出欠</th>
                  <th className="border px-2 py-2">申告時刻</th>
                  <th className="border px-2 py-2" />
                </tr>
              </thead>
              <tbody>
                {d.attendances.map((a) => (
                  <tr key={a.studentId}>
                    <td className="border px-2 py-2">{a.studentCd}</td>
                    <td className="border px-2 py-2">{a.studentName}</td>
                    <td className="border px-2 py-2"><StatusBadge status={a.attendanceStatus} /></td>
                    <td className="border px-2 py-2">{a.touchDatetime ? a.touchDatetime.slice(11, 19) : '―'}</td>
                    <td className="border px-2 py-2">
                      <Link className="text-blue-700 underline" to={`/teacher/sessions/${sessionId}/students/${a.studentId}`}>修正</Link>
                    </td>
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
