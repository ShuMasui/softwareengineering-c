// A_S0006_SD0001 授業登録・編集。登録時は曜日・時限・期間から授業回を自動で作る（保存するのは授業と授業回）。
// 編集は科目名・教室・1回あたりの時間数・欠課上限だけ。授業回の変更は「授業回編集」で行う。
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { DAY_DIV_LABEL } from '../catalog/codes'
import { createClass, getClass, listPeriods, updateClass } from '../api/endpoints'
import type { ClassInfo } from '../api/types'
import { useResource } from '../auth/useResource'
import { Field, FormError, inputCls, primaryBtn } from '../components/Form'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

export function ClassEdit() {
  const { classId } = useParams()
  return (
    <ScreenFrame id="A_S0006_SD0001" title={classId ? '授業編集' : '授業登録'}>
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/teacher">教員ホームへ戻る</Link></p>
      {classId ? <Edit classId={classId} /> : <Form />}
    </ScreenFrame>
  )
}

function Edit({ classId }: { classId: string }) {
  const res = useResource((s) => getClass(classId, s), [classId])
  return <ResourceView resource={res}>{(c) => <Form cls={c} />}</ResourceView>
}

function Form({ cls }: { cls?: ClassInfo }) {
  const nav = useNavigate()
  const periods = useResource((s) => listPeriods(s), [])
  const [subject, setSubject] = useState(cls?.subjectName ?? '')
  const [room, setRoom] = useState(cls?.roomName ?? '')
  const [hours, setHours] = useState(String(cls?.sessionHours ?? 2))
  const [limit, setLimit] = useState(String(cls?.absenceLimitHours ?? 10))
  const [dayDiv, setDayDiv] = useState('1')
  const [periodSeq, setPeriodSeq] = useState('1')
  const [startDt, setStartDt] = useState('')
  const [endDt, setEndDt] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<unknown>(null)
  const [done, setDone] = useState<string>('')

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setErr(null)
    const body = { subjectName: subject, roomName: room, sessionHours: Number(hours), absenceLimitHours: Number(limit) }
    try {
      if (cls) {
        await updateClass(cls.classId, body)
        nav('/teacher')
      } else {
        const r = await createClass({ ...body, schedule: { dayDiv: Number(dayDiv), periodSeq: Number(periodSeq), startDt, endDt } })
        setDone(`授業を登録しました（授業回 ${r.sessionsCreated} 回を作成）`)
        nav(`/teacher/classes/${r.class.classId}/sessions`)
      }
    } catch (x) {
      setErr(x)
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} className="rounded border bg-white p-4">
      <Field label="科目名"><input className={inputCls} value={subject} onChange={(e) => setSubject(e.target.value)} /></Field>
      <Field label="教室"><input className={inputCls} value={room} onChange={(e) => setRoom(e.target.value)} /></Field>
      <Field label="1回あたりの時間数（時間）"><input className={inputCls} type="number" min={1} value={hours} onChange={(e) => setHours(e.target.value)} /></Field>
      <Field label="欠課上限（時間）"><input className={inputCls} type="number" min={1} value={limit} onChange={(e) => setLimit(e.target.value)} /></Field>
      {!cls && (
        <fieldset className="mb-3 rounded border p-3">
          <legend className="px-1 text-sm font-bold">授業回の作成条件</legend>
          <Field label="曜日">
            <select className={inputCls} value={dayDiv} onChange={(e) => setDayDiv(e.target.value)}>
              {Object.entries(DAY_DIV_LABEL).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
            </select>
          </Field>
          <Field label="時限">
            <select className={inputCls} value={periodSeq} onChange={(e) => setPeriodSeq(e.target.value)}>
              {periods.state === 'ready' ? periods.data.periods.map((p) => (
                <option key={p.periodSeq} value={p.periodSeq}>{p.periodSeq}コマ（{p.startTm}-{p.endTm}）</option>
              )) : <option value="1">1コマ</option>}
            </select>
          </Field>
          <Field label="開始日"><input className={inputCls} type="date" value={startDt} onChange={(e) => setStartDt(e.target.value)} /></Field>
          <Field label="終了日"><input className={inputCls} type="date" value={endDt} onChange={(e) => setEndDt(e.target.value)} /></Field>
        </fieldset>
      )}
      <FormError error={err} />
      {done && <p role="status" className="mb-3 text-sm text-green-800">{done}</p>}
      <button type="submit" disabled={busy} className={primaryBtn}>{cls ? '保存する' : '登録する'}</button>
    </form>
  )
}
