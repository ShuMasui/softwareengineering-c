// A_S0003_SL0001 教員ホーム。listTeacherClasses と listTodaySessions を別々に読む（片方の失敗でもう片方を隠さない）。
import { Link } from 'react-router'
import { RECEPTION_STATUS_LABEL, SESSION_DIV_LABEL } from '../catalog/codes'
import { listTeacherClasses, listTodaySessions } from '../api/endpoints'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

const time = (iso: string) => iso.slice(11, 16)

export function TeacherHome() {
  const today = useResource((s) => listTodaySessions(s), [])
  const classes = useResource((s) => listTeacherClasses(s), [])
  return (
    <ScreenFrame id="A_S0003_SL0001" title="教員ホーム">
      <h3 className="mt-4 text-base font-bold">今日の授業回</h3>
      <ResourceView resource={today} isEmpty={(d) => d.sessions.length === 0} emptyText="今日の授業回はありません">
        {(d) => (
          <table className="w-full border-collapse bg-white text-sm">
            <thead>
              <tr className="bg-gray-100 text-left">
                <th className="border px-2 py-2">時間</th>
                <th className="border px-2 py-2">授業</th>
                <th className="border px-2 py-2">教室</th>
                <th className="border px-2 py-2">状態</th>
                <th className="border px-2 py-2" />
              </tr>
            </thead>
            <tbody>
              {d.sessions.map((s) => (
                <tr key={s.sessionId}>
                  <td className="border px-2 py-2">{time(s.startDatetime)}-{time(s.endDatetime)}</td>
                  <td className="border px-2 py-2">{s.subjectName}{s.sessionDiv !== 1 && <span className="ml-1 text-xs">（{SESSION_DIV_LABEL[s.sessionDiv]}）</span>}</td>
                  <td className="border px-2 py-2">{s.roomName}</td>
                  <td className="border px-2 py-2">
                    {s.notConducted ? (
                      <span className="rounded border border-gray-500 bg-gray-100 px-2 py-0.5 text-xs">未実施</span>
                    ) : (
                      <>
                        {RECEPTION_STATUS_LABEL[s.receptionStatus]}
                        {s.receptionStatus === 1 && `（${s.touchedCount} / ${s.enrolledCount}）`}
                      </>
                    )}
                  </td>
                  <td className="border px-2 py-2">
                    <Link className="text-blue-700 underline" to={`/teacher/sessions/${s.sessionId}`}>出欠一覧</Link>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </ResourceView>

      <h3 className="mt-6 text-base font-bold">担当授業</h3>
      <ResourceView resource={classes} isEmpty={(d) => d.classes.length === 0} emptyText="担当している授業がありません">
        {(d) => (
          <ul className="divide-y rounded border bg-white text-sm">
            {d.classes.map((c) => (
              <li key={c.classId} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
                <span>{c.subjectName}（{c.roomName}）上限 {c.absenceLimitHours} 時間</span>
                <span className="flex gap-3">
                  <Link className="text-blue-700 underline" to={`/teacher/classes/${c.classId}/summary`}>欠課時数</Link>
                  <Link className="text-blue-700 underline" to={`/teacher/classes/${c.classId}`}>授業の編集</Link>
                  <Link className="text-blue-700 underline" to={`/teacher/classes/${c.classId}/sessions`}>授業回</Link>
                  <Link className="text-blue-700 underline" to={`/teacher/classes/${c.classId}/enrollments`}>受講学生</Link>
                </span>
              </li>
            ))}
          </ul>
        )}
      </ResourceView>
    </ScreenFrame>
  )
}
