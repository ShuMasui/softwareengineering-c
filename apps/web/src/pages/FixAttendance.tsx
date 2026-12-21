// A_S0004_SD0001 出欠修正。理由は必須。version（楽観的排他）を一緒に送り、競合（409）は画面を開き直してもらう。
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { ATTENDANCE_STATUS_LABEL, type AttendanceStatus } from '../catalog/codes'
import { ApiError, errorText } from '../api/client'
import { fixAttendance, listAttendanceHistory, listSessionAttendances } from '../api/endpoints'
import type { SessionAttendance } from '../api/types'
import { useResource } from '../auth/useResource'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'
import { StatusBadge } from '../components/StatusBadge'

const STATUSES = [10, 20, 30, 40, 50] as AttendanceStatus[]

export function FixAttendance() {
  const { sessionId = '', studentId = '' } = useParams()
  const list = useResource((s) => listSessionAttendances(sessionId, s), [sessionId])
  const hist = useResource((s) => listAttendanceHistory(sessionId, studentId, s), [sessionId, studentId])
  return (
    <ScreenFrame id="A_S0004_SD0001" title="出欠修正">
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to={`/teacher/sessions/${sessionId}`}>授業回別出欠一覧へ戻る</Link></p>
      <ResourceView resource={list}>
        {(d) => {
          const a = d.attendances.find((x) => x.studentId === studentId)
          if (!a) return <p className="my-4 text-sm">この授業の受講学生ではありません</p>
          return (
            <>
              <Form sessionId={sessionId} a={a} subject={d.subjectName} onConflict={list.reload} />
              <h3 className="mt-6 text-base font-bold">修正履歴</h3>
              <ResourceView resource={hist} isEmpty={(h) => h.histories.length === 0} emptyText="修正の履歴はありません">
                {(h) => (
                  <ul className="divide-y rounded border bg-white text-sm">
                    {h.histories.map((x) => (
                      <li key={x.updateDatetime} className="px-3 py-2">
                        {x.updateDatetime.slice(0, 16).replace('T', ' ')}　{x.teacherName}　
                        <StatusBadge status={x.beforeStatus} /> → <StatusBadge status={x.afterStatus} />　理由: {x.reason}
                      </li>
                    ))}
                  </ul>
                )}
              </ResourceView>
            </>
          )
        }}
      </ResourceView>
    </ScreenFrame>
  )
}

function Form({ sessionId, a, subject, onConflict }: { sessionId: string; a: SessionAttendance; subject: string; onConflict: () => void }) {
  const nav = useNavigate()
  const [status, setStatus] = useState<number>(a.attendanceStatus ?? 10)
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<unknown>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    try {
      await fixAttendance(sessionId, a.studentId, { attendanceStatus: status, reason, version: a.version })
      nav(`/teacher/sessions/${sessionId}`)
    } catch (x) {
      setErr(x)
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} className="rounded border bg-white p-4 text-sm">
      <p className="mb-3">{subject}　{a.studentCd}　{a.studentName}　現在: <StatusBadge status={a.attendanceStatus} /></p>
      <label className="mb-3 block">
        出欠区分
        <select className="ml-2 rounded border px-2 py-1" value={status} onChange={(e) => setStatus(Number(e.target.value))}>
          {STATUSES.map((s) => <option key={s} value={s}>{ATTENDANCE_STATUS_LABEL[s]}</option>)}
        </select>
      </label>
      <label className="mb-3 block">
        修正理由（必須）
        <textarea className="mt-1 block w-full rounded border px-2 py-1" rows={3} value={reason} onChange={(e) => setReason(e.target.value)} />
      </label>
      {err != null && (
        <div role="alert" className="mb-3 rounded border border-red-500 bg-red-50 px-3 py-2 text-red-900">
          {errorText(err)}
          {err instanceof ApiError && err.status === 409 && (
            <button type="button" className="ml-3 rounded border border-gray-500 bg-white px-2 py-0.5" onClick={onConflict}>最新の状態を読み込む</button>
          )}
        </div>
      )}
      <button type="submit" disabled={busy} className="rounded bg-blue-700 px-4 py-1.5 text-white disabled:opacity-50">修正する</button>
    </form>
  )
}
