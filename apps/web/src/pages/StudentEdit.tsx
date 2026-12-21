// A_S0005_SD0001 学生登録・編集。登録は学籍番号・氏名・メール。編集は氏名・メールだけ（学籍番号は変えない）。
// 学生証の無効化（再発行時）と招待メールの再送もここで行う。登録（かざす操作）は受付アプリ。
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { createStudent, invalidateCard, listStudents, resendInvitation, updateStudent } from '../api/endpoints'
import type { Student } from '../api/types'
import { useResource } from '../auth/useResource'
import { Field, FormError, inputCls, primaryBtn, subBtn } from '../components/Form'
import { ResourceView } from '../components/ResourceView'
import { ScreenFrame } from '../components/ScreenFrame'

export function StudentEdit() {
  const { studentId } = useParams()
  return (
    <ScreenFrame id="A_S0005_SD0001" title={studentId ? '学生編集' : '学生登録'}>
      <p className="mb-3 text-sm"><Link className="text-blue-700 underline" to="/teacher/students">学生一覧へ戻る</Link></p>
      {studentId ? <Edit studentId={studentId} /> : <Form />}
    </ScreenFrame>
  )
}

function Edit({ studentId }: { studentId: string }) {
  const res = useResource((s) => listStudents(s), [])
  return (
    <ResourceView resource={res}>
      {(d) => {
        const st = d.students.find((x) => x.studentId === studentId)
        return st ? <Form student={st} onChanged={res.reload} /> : <p className="my-4 text-sm">学生が見つかりません</p>
      }}
    </ResourceView>
  )
}

function Form({ student, onChanged }: { student?: Student; onChanged?: () => void }) {
  const nav = useNavigate()
  const [cd, setCd] = useState('')
  const [name, setName] = useState(student?.studentName ?? '')
  const [email, setEmail] = useState(student?.email ?? '')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<unknown>(null)
  const [note, setNote] = useState('')

  async function run(fn: () => Promise<unknown>, after: () => void) {
    setBusy(true)
    setErr(null)
    setNote('')
    try {
      await fn()
      after()
    } catch (x) {
      setErr(x)
    }
    setBusy(false)
  }
  const submit = (e: FormEvent) => {
    e.preventDefault()
    return run(
      () => (student ? updateStudent(student.studentId, { studentName: name, email }) : createStudent({ studentCd: cd, studentName: name, email })),
      () => nav('/teacher/students'),
    )
  }

  return (
    <>
      <form onSubmit={submit} className="rounded border bg-white p-4">
        {student ? (
          <p className="mb-3 text-sm">学籍番号: {student.studentCd}（変更できません）</p>
        ) : (
          <Field label="学籍番号"><input className={inputCls} value={cd} onChange={(e) => setCd(e.target.value)} /></Field>
        )}
        <Field label="氏名"><input className={inputCls} value={name} onChange={(e) => setName(e.target.value)} /></Field>
        <Field label="メールアドレス"><input className={inputCls} type="email" value={email} onChange={(e) => setEmail(e.target.value)} /></Field>
        <FormError error={err} />
        <button type="submit" disabled={busy} className={primaryBtn}>{student ? '保存する' : '登録する'}</button>
      </form>

      {student && (
        <section className="mt-4 rounded border bg-white p-4 text-sm">
          <h3 className="mb-2 font-bold">学生証</h3>
          <p className="mb-2">状態: {student.cardRegistered ? '登録済み' : '未登録'}（登録は受付アプリの学生証登録モードで行います）</p>
          <button
            className={subBtn}
            disabled={busy || !student.cardRegistered}
            onClick={() => {
              if (window.confirm('この学生の有効な学生証を無効にします。よろしいですか？')) {
                void run(() => invalidateCard(student.studentId), () => { setNote('学生証を無効にしました'); onChanged?.() })
              }
            }}
          >
            学生証を無効にする
          </button>
          <button className={`${subBtn} ml-2`} disabled={busy} onClick={() => void run(() => resendInvitation(student.studentId), () => setNote('招待メールを再送しました'))}>
            招待メールを再送する
          </button>
          {note && <p role="status" className="mt-2 text-green-800">{note}</p>}
        </section>
      )}
    </>
  )
}
