// A_S0006_SD0003 受講学生登録。名簿（xlsx / CSV UTF-8）を選び、まず確認（preview）、誤りがなければ保存（commit）。
// 誤りが1行でもあれば、保存できない（API も 422 で保存しない）。
import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { importEnrollments } from '../api/endpoints'
import type { RosterResult } from '../api/types'
import { FormError, primaryBtn, subBtn } from '../components/Form'
import { ScreenFrame } from '../components/ScreenFrame'

const RESULT_LABEL = { existing: '登録済みの学生', new: '新規登録（招待メールを送ります）', error: '誤り' } as const

export function Enrollments() {
  const { classId = '' } = useParams()
  const [file, setFile] = useState<File | null>(null)
  const [preview, setPreview] = useState<RosterResult | null>(null)
  const [saved, setSaved] = useState<RosterResult | null>(null)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<unknown>(null)

  async function run(mode: 'preview' | 'commit') {
    if (!file) return
    setBusy(true)
    setErr(null)
    try {
      const r = await importEnrollments(classId, file, mode)
      if (mode === 'commit' && r.canCommit) {
        setSaved(r)
        setPreview(null)
      } else {
        setPreview(r)
      }
    } catch (x) {
      setErr(x)
    }
    setBusy(false)
  }

  return (
    <ScreenFrame id="A_S0006_SD0003" title="受講学生登録">
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/teacher">教員ホームへ戻る</Link></p>
      <div className="rounded border bg-white p-4 text-sm">
        <p className="mb-2">名簿ファイル（xlsx、またはCSV UTF-8）を選んでください。列は「学籍番号・氏名・メールアドレス」です。未登録の学籍番号は、氏名とメールアドレスがあれば新しい学生として登録し、招待メールを送ります。</p>
        <label className="mb-3 block">
          名簿ファイル
          <input
            className="mt-1 block"
            type="file"
            accept=".xlsx,.csv,text/csv"
            onChange={(e) => {
              setFile(e.target.files?.[0] ?? null)
              setPreview(null)
              setSaved(null)
            }}
          />
        </label>
        <FormError error={err} />
        <button className={primaryBtn} disabled={!file || busy} onClick={() => void run('preview')}>確認する</button>
      </div>

      {saved && (
        <p role="status" className="mt-4 rounded border border-green-600 bg-green-50 px-3 py-2 text-sm text-green-900">
          保存しました。受講学生に {saved.registeredCount ?? 0} 人を登録し、{saved.invitedCount ?? 0} 人に招待メールを送りました。
        </p>
      )}

      {preview && (
        <section className="mt-4">
          <h3 className="mb-2 text-base font-bold">確認結果</h3>
          {!preview.canCommit && (
            <p role="alert" className="mb-2 rounded border border-red-500 bg-red-50 px-3 py-2 text-sm text-red-900">
              誤りがあります。名簿を直してから、もう一度選んでください（保存されていません）。
            </p>
          )}
          <table className="w-full border-collapse bg-white text-sm">
            <thead>
              <tr className="bg-gray-100 text-left">
                <th className="border px-2 py-2">行</th>
                <th className="border px-2 py-2">学籍番号</th>
                <th className="border px-2 py-2">氏名</th>
                <th className="border px-2 py-2">結果</th>
              </tr>
            </thead>
            <tbody>
              {preview.rows.map((r) => (
                <tr key={r.row} className={r.result === 'error' ? 'bg-red-50' : ''}>
                  <td className="border px-2 py-2">{r.row}</td>
                  <td className="border px-2 py-2">{r.studentCd}</td>
                  <td className="border px-2 py-2">{r.studentName}</td>
                  <td className="border px-2 py-2">{r.result === 'error' ? r.message : RESULT_LABEL[r.result]}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {preview.canCommit && (
            <p className="mt-3">
              <button className={primaryBtn} disabled={busy} onClick={() => void run('commit')}>この内容で保存する</button>
              <button className={`${subBtn} ml-2`} onClick={() => setPreview(null)}>やめる</button>
            </p>
          )}
        </section>
      )}
    </ScreenFrame>
  )
}
