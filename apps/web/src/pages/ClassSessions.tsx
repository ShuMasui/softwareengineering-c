// A_S0006_SD0002 授業回編集。休講・補講・時間変更（R-06-2）。受付を開始した授業回は変更できない（A_S0006_E000001）。
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { SESSION_DIV_LABEL, type SessionDiv } from '../catalog/codes'
import { createMakeupSession, listClassSessions, updateSession } from '../api/endpoints'
import type { Session } from '../api/types'
import { useResource } from '../auth/useResource'
import { Field, FormError, inputCls, primaryBtn, subBtn } from '../components/Form'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

const date = (iso: string) => iso.slice(0, 10)
const hm = (iso: string) => iso.slice(11, 16)
const at = (d: string, t: string) => `${d}T${t}:00+09:00`

export function ClassSessions() {
  const { classId = '' } = useParams()
  const res = useResource((s) => listClassSessions(classId, s), [classId])
  return (
    <ScreenFrame id="A_S0006_SD0002" title="授業回編集">
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/teacher">教員ホームへ戻る</Link></p>
      <ResourceView resource={res} isEmpty={(d) => d.sessions.length === 0} emptyText="授業回がありません">
        {(d) => (
          <table className="w-full border-collapse bg-white text-sm">
            <thead>
              <tr className="bg-gray-100 text-left">
                <th className="border px-2 py-2">日付</th>
                <th className="border px-2 py-2">時間</th>
                <th className="border px-2 py-2">区分</th>
                <th className="border px-2 py-2" />
              </tr>
            </thead>
            <tbody>
              {d.sessions.map((s) => <Row key={`${s.sessionId}${s.startDatetime}${s.sessionDiv}`} s={s} onSaved={res.reload} />)}
            </tbody>
          </table>
        )}
      </ResourceView>
      <Makeup classId={classId} onSaved={res.reload} />
    </ScreenFrame>
  )
}

function Row({ s, onSaved }: { s: Session; onSaved: () => void }) {
  const [edit, setEdit] = useState(false)
  const [d, setD] = useState(date(s.startDatetime))
  const [from, setFrom] = useState(hm(s.startDatetime))
  const [to, setTo] = useState(hm(s.endDatetime))
  const [div, setDiv] = useState<number>(s.sessionDiv)
  const [err, setErr] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)

  async function save() {
    setBusy(true)
    setErr(null)
    try {
      await updateSession(s.sessionId, { startDatetime: at(d, from), endDatetime: at(d, to), sessionDiv: div })
      onSaved()
    } catch (x) {
      setErr(x)
      setBusy(false)
    }
  }
  return (
    <tr className={s.sessionDiv === 9 ? 'bg-gray-100 text-gray-600' : ''}>
      <td className="border px-2 py-2">{edit ? <input aria-label="日付" type="date" value={d} onChange={(e) => setD(e.target.value)} /> : date(s.startDatetime)}</td>
      <td className="border px-2 py-2">
        {edit ? (
          <>
            <input aria-label="開始時刻" type="time" value={from} onChange={(e) => setFrom(e.target.value)} />～
            <input aria-label="終了時刻" type="time" value={to} onChange={(e) => setTo(e.target.value)} />
          </>
        ) : `${hm(s.startDatetime)}-${hm(s.endDatetime)}`}
      </td>
      <td className="border px-2 py-2">
        {edit ? (
          <select aria-label="区分" value={div} onChange={(e) => setDiv(Number(e.target.value))}>
            {([1, 2, 9] as SessionDiv[]).map((k) => <option key={k} value={k}>{SESSION_DIV_LABEL[k]}</option>)}
          </select>
        ) : SESSION_DIV_LABEL[s.sessionDiv]}
        {s.receptionStatus !== 0 && <span className="ml-2 text-xs text-gray-600">（受付済み）</span>}
      </td>
      <td className="border px-2 py-2">
        {edit ? (
          <>
            <button className={primaryBtn} disabled={busy} onClick={save}>保存</button>
            <button className={`${subBtn} ml-1`} onClick={() => setEdit(false)}>やめる</button>
            <FormError error={err} />
          </>
        ) : (
          <button className={subBtn} disabled={s.receptionStatus !== 0} onClick={() => setEdit(true)}>編集</button>
        )}
      </td>
    </tr>
  )
}

function Makeup({ classId, onSaved }: { classId: string; onSaved: () => void }) {
  const [d, setD] = useState('')
  const [from, setFrom] = useState('09:00')
  const [to, setTo] = useState('10:30')
  const [err, setErr] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  async function add() {
    setBusy(true)
    setErr(null)
    try {
      await createMakeupSession(classId, { startDatetime: at(d, from), endDatetime: at(d, to) })
      setD('')
      onSaved()
    } catch (x) {
      setErr(x)
    }
    setBusy(false)
  }
  return (
    <section className="mt-6 rounded border bg-white p-4">
      <h3 className="mb-2 text-base font-bold">補講を追加する</h3>
      <Field label="日付"><input className={inputCls} type="date" value={d} onChange={(e) => setD(e.target.value)} /></Field>
      <Field label="開始時刻"><input className={inputCls} type="time" value={from} onChange={(e) => setFrom(e.target.value)} /></Field>
      <Field label="終了時刻"><input className={inputCls} type="time" value={to} onChange={(e) => setTo(e.target.value)} /></Field>
      <FormError error={err} />
      <button className={primaryBtn} disabled={busy} onClick={add}>補講を追加</button>
    </section>
  )
}
