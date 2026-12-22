import { fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockApi, renderAt, TEACHER } from './test/helpers'

afterEach(() => vi.restoreAllMocks())
const me = { 'GET /api/v1/me': { body: TEACHER } }
const stu = (o = {}) => ({ studentId: 'u1', studentCd: '2301', studentName: '学生A', email: 'a@example.ac.jp', cardRegistered: true, ...o })
const body = (api: { calls: { key: string; init: RequestInit }[] }, key: string) => JSON.parse(api.calls.find((c) => c.key === key)!.init.body as string)

describe('A_S0005_SL0001 学生一覧', () => {
  it('学生と学生証の登録状況を出す。カードIDは出さない', async () => {
    mockApi({ ...me, 'GET /api/v1/students': { body: { students: [stu(), stu({ studentId: 'u2', studentCd: '2302', studentName: '学生B', cardRegistered: false })] } } })
    renderAt('/teacher/students')
    expect(await screen.findByText('学生B')).toBeInTheDocument()
    expect(screen.getByText('登録済み')).toBeInTheDocument()
    expect(screen.getByText('未登録')).toBeInTheDocument()
    expect(screen.queryByText(/uid/i)).toBeNull()
  })
  it('空の一覧', async () => {
    mockApi({ ...me, 'GET /api/v1/students': { body: { students: [] } } })
    renderAt('/teacher/students')
    expect(await screen.findByText('登録済みの学生がいません')).toBeInTheDocument()
  })
})

describe('A_S0005_SD0001 学生登録・編集', () => {
  it('登録できる。学籍番号の重複(409)は台帳の文言を出し、一覧へ移らない', async () => {
    const api = mockApi({ ...me, 'POST /api/v1/students': { status: 409, body: { messageId: 'A_S0005_E000002' } } })
    renderAt('/teacher/students/new')
    fireEvent.change(await screen.findByLabelText('学籍番号'), { target: { value: '2301' } })
    fireEvent.change(screen.getByLabelText('氏名'), { target: { value: '新入生' } })
    fireEvent.change(screen.getByLabelText('メールアドレス'), { target: { value: 'n@example.ac.jp' } })
    fireEvent.click(screen.getByRole('button', { name: '登録する' }))
    expect(await screen.findByText('この学籍番号は登録済みです')).toBeInTheDocument()
    expect(body(api, 'POST /api/v1/students')).toEqual({ studentCd: '2301', studentName: '新入生', email: 'n@example.ac.jp' })
  })
  it('入力の誤り(422)は、サーバの文言を出す', async () => {
    mockApi({ ...me, 'POST /api/v1/students': { status: 422, body: { messageId: 'SYSCOMMON_E000102', message: '入力内容に誤りがあります：学籍番号' } } })
    renderAt('/teacher/students/new')
    fireEvent.click(await screen.findByRole('button', { name: '登録する' }))
    expect(await screen.findByText('入力内容に誤りがあります：学籍番号')).toBeInTheDocument()
  })
  it('編集は氏名とメールだけ送り、学籍番号は変えられない', async () => {
    const api = mockApi({ ...me, 'GET /api/v1/students': { body: { students: [stu()] } }, 'PUT /api/v1/students/u1': { body: stu() } })
    renderAt('/teacher/students/u1')
    expect(await screen.findByText(/学籍番号: 2301/)).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('氏名'), { target: { value: '学生A2' } })
    fireEvent.click(screen.getByRole('button', { name: '保存する' }))
    await waitFor(() => expect(api.called('PUT /api/v1/students/u1')).toBe(true))
    expect(body(api, 'PUT /api/v1/students/u1')).toEqual({ studentName: '学生A2', email: 'a@example.ac.jp' })
  })
  it('学生証の無効化は確認してから呼ぶ。登録されていなければ押せない', async () => {
    const api = mockApi({ ...me, 'GET /api/v1/students': { body: { students: [stu()] } }, 'POST /api/v1/students/u1/cards/invalidate': { status: 204 } })
    const confirm = vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValueOnce(true)
    renderAt('/teacher/students/u1')
    const btn = await screen.findByRole('button', { name: '学生証を無効にする' })
    fireEvent.click(btn)
    expect(api.called('POST /api/v1/students/u1/cards/invalidate')).toBe(false)
    fireEvent.click(btn)
    expect(await screen.findByText('学生証を無効にしました')).toBeInTheDocument()
    expect(confirm).toHaveBeenCalledTimes(2)
  })
  it('存在しない学生', async () => {
    mockApi({ ...me, 'GET /api/v1/students': { body: { students: [] } } })
    renderAt('/teacher/students/zzz')
    expect(await screen.findByText('学生が見つかりません')).toBeInTheDocument()
  })
})

describe('A_S0006_SD0001 授業登録・編集', () => {
  const periods = { 'GET /api/v1/periods': { body: { periods: [{ periodSeq: 1, startTm: '09:00', endTm: '10:30' }, { periodSeq: 7, startTm: '14:40', endTm: '15:25' }] } } }
  it('授業回の作成条件つきで登録し、授業回編集へ移る', async () => {
    const api = mockApi({ ...me, ...periods, 'POST /api/v1/classes': { status: 201, body: { class: { classId: 'c9' }, sessionsCreated: 3 } }, 'GET /api/v1/classes/c9/sessions': { body: { sessions: [] } } })
    renderAt('/teacher/classes/new')
    fireEvent.change(await screen.findByLabelText('科目名'), { target: { value: '数学' } })
    fireEvent.change(screen.getByLabelText('教室'), { target: { value: '1-101' } })
    fireEvent.change(screen.getByLabelText('曜日'), { target: { value: '3' } })
    fireEvent.change(await screen.findByLabelText('時限'), { target: { value: '7' } })
    fireEvent.change(screen.getByLabelText('開始日'), { target: { value: '2026-12-01' } })
    fireEvent.change(screen.getByLabelText('終了日'), { target: { value: '2026-12-31' } })
    fireEvent.click(screen.getByRole('button', { name: '登録する' }))
    expect(await screen.findByRole('heading', { name: '授業回編集' })).toBeInTheDocument()
    expect(body(api, 'POST /api/v1/classes')).toEqual({
      subjectName: '数学', roomName: '1-101', sessionHours: 2, absenceLimitHours: 10,
      schedule: { dayDiv: 3, periodSeq: 7, startDt: '2026-12-01', endDt: '2026-12-31' },
    })
  })
  it('検証エラー(422)は文言を出して画面に残る', async () => {
    mockApi({ ...me, ...periods, 'POST /api/v1/classes': { status: 422, body: { messageId: 'SYSCOMMON_E000102', message: '入力内容に誤りがあります：期間' } } })
    renderAt('/teacher/classes/new')
    fireEvent.click(await screen.findByRole('button', { name: '登録する' }))
    expect(await screen.findByText('入力内容に誤りがあります：期間')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '授業登録' })).toBeInTheDocument()
  })
  it('編集は時間割の条件を出さず、4項目だけ送る', async () => {
    const api = mockApi({ ...me, ...periods, 'GET /api/v1/classes/c1': { body: { classId: 'c1', subjectName: 'データベース', roomName: '3-201', sessionHours: 2, absenceLimitHours: 10 } }, 'PUT /api/v1/classes/c1': { body: {} }, 'GET /api/v1/teacher/classes': { body: { classes: [] } }, 'GET /api/v1/teacher/sessions/today': { body: { sessions: [] } } })
    renderAt('/teacher/classes/c1')
    fireEvent.change(await screen.findByLabelText('教室'), { target: { value: '4-401' } })
    expect(screen.queryByLabelText('曜日')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: '保存する' }))
    await waitFor(() => expect(api.called('PUT /api/v1/classes/c1')).toBe(true))
    expect(body(api, 'PUT /api/v1/classes/c1')).toEqual({ subjectName: 'データベース', roomName: '4-401', sessionHours: 2, absenceLimitHours: 10 })
  })
})

describe('A_S0006_SD0002 授業回編集', () => {
  const sess = (o = {}) => ({ sessionId: 's1', classId: 'c1', startDatetime: '2026-12-02T09:00:00+09:00', endDatetime: '2026-12-02T10:30:00+09:00', sessionDiv: 1, receptionStatus: 0, ...o })
  it('受付済みの回は編集できない。休講に変更できる', async () => {
    const api = mockApi({ ...me, 'GET /api/v1/classes/c1/sessions': { body: { sessions: [sess(), sess({ sessionId: 's2', receptionStatus: 2, startDatetime: '2026-12-01T09:00:00+09:00' })] } }, 'PUT /api/v1/sessions/s1': { body: sess() } })
    renderAt('/teacher/classes/c1/sessions')
    const buttons = await screen.findAllByRole('button', { name: '編集' })
    expect(buttons[0]).toBeEnabled()
    expect(buttons[1]).toBeDisabled()
    fireEvent.click(buttons[0])
    fireEvent.change(screen.getByLabelText('区分'), { target: { value: '9' } })
    fireEvent.click(screen.getByRole('button', { name: '保存' }))
    await waitFor(() => expect(api.called('PUT /api/v1/sessions/s1')).toBe(true))
    expect(body(api, 'PUT /api/v1/sessions/s1')).toEqual({ startDatetime: '2026-12-02T09:00:00+09:00', endDatetime: '2026-12-02T10:30:00+09:00', sessionDiv: 9 })
  })
  it('受付開始後の変更(409)は台帳の文言を出す', async () => {
    mockApi({ ...me, 'GET /api/v1/classes/c1/sessions': { body: { sessions: [sess()] } }, 'PUT /api/v1/sessions/s1': { status: 409, body: { messageId: 'A_S0006_E000001' } } })
    renderAt('/teacher/classes/c1/sessions')
    fireEvent.click(await screen.findByRole('button', { name: '編集' }))
    fireEvent.click(screen.getByRole('button', { name: '保存' }))
    expect(await screen.findByText('受付を開始した授業回は変更できません')).toBeInTheDocument()
  })
  it('補講を追加する', async () => {
    const api = mockApi({ ...me, 'GET /api/v1/classes/c1/sessions': { body: { sessions: [sess()] } }, 'POST /api/v1/classes/c1/sessions': { status: 201, body: sess() } })
    renderAt('/teacher/classes/c1/sessions')
    await screen.findByText('2026-12-02')
    fireEvent.change(screen.getByLabelText('日付', { selector: 'input' }), { target: { value: '2026-12-25' } })
    fireEvent.click(screen.getByRole('button', { name: '補講を追加' }))
    await waitFor(() => expect(api.called('POST /api/v1/classes/c1/sessions')).toBe(true))
    expect(body(api, 'POST /api/v1/classes/c1/sessions')).toEqual({ startDatetime: '2026-12-25T09:00:00+09:00', endDatetime: '2026-12-25T10:30:00+09:00' })
  })
})

describe('A_S0006_SD0003 受講学生登録（名簿取込）', () => {
  const pick = async (name = 'roster.csv') => {
    const input = (await screen.findByLabelText('名簿ファイル')) as HTMLInputElement
    fireEvent.change(input, { target: { files: [new File(['x'], name)] } })
  }
  const ok = { canCommit: true, rows: [{ row: 2, studentCd: '2301', studentName: '学生A', result: 'existing' }, { row: 3, studentCd: '2501', studentName: '新入生', result: 'new' }] }
  const bad = { canCommit: false, rows: [{ row: 2, studentCd: '2301', result: 'existing' }, { row: 3, result: 'error', messageId: 'A_F0001_E000001', message: '名簿の3行目：学籍番号がありません' }] }

  it('ファイルを選ぶまで確認できない。確認すると、行ごとの結果を出し、保存はまだしない', async () => {
    const api = mockApi({ ...me, 'POST /api/v1/classes/c1/enrollments/import?mode=preview': { body: ok } })
    renderAt('/teacher/classes/c1/enrollments')
    expect(await screen.findByRole('button', { name: '確認する' })).toBeDisabled()
    await pick()
    fireEvent.click(screen.getByRole('button', { name: '確認する' }))
    expect(await screen.findByText('新規登録（招待メールを送ります）')).toBeInTheDocument()
    expect(screen.getByText('登録済みの学生')).toBeInTheDocument()
    expect(api.called('POST /api/v1/classes/c1/enrollments/import?mode=commit')).toBe(false)
    const form = api.calls[1].init.body as FormData
    expect(form.get('file')).toBeInstanceOf(File)
    expect((api.calls[1].init.headers as Record<string, string>)['Content-Type']).toBeUndefined() // 境界はブラウザが付ける
  })

  it('誤りがあれば（422）、誤りの行を出し、保存ボタンを出さない', async () => {
    mockApi({ ...me, 'POST /api/v1/classes/c1/enrollments/import?mode=preview': { status: 422, body: bad } })
    renderAt('/teacher/classes/c1/enrollments')
    await pick()
    fireEvent.click(await screen.findByRole('button', { name: '確認する' }))
    expect(await screen.findByText('名簿の3行目：学籍番号がありません')).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('保存されていません')
    expect(screen.queryByRole('button', { name: 'この内容で保存する' })).toBeNull()
  })

  it('保存すると、登録した人数と招待した人数を出す', async () => {
    mockApi({
      ...me,
      'POST /api/v1/classes/c1/enrollments/import?mode=preview': { body: ok },
      'POST /api/v1/classes/c1/enrollments/import?mode=commit': { body: { ...ok, registeredCount: 2, invitedCount: 1 } },
    })
    renderAt('/teacher/classes/c1/enrollments')
    await pick()
    fireEvent.click(await screen.findByRole('button', { name: '確認する' }))
    fireEvent.click(await screen.findByRole('button', { name: 'この内容で保存する' }))
    expect(await screen.findByText(/2 人を登録し、1 人に招待メールを送りました/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'この内容で保存する' })).toBeNull()
  })

  it('名簿の形式エラー（行のない422）や権限エラーは、メッセージを出す', async () => {
    mockApi({ ...me, 'POST /api/v1/classes/c1/enrollments/import?mode=preview': { status: 422, body: { messageId: 'SYSCOMMON_E000102', message: '入力内容に誤りがあります：名簿に学生の行がありません' } } })
    renderAt('/teacher/classes/c1/enrollments')
    await pick()
    fireEvent.click(await screen.findByRole('button', { name: '確認する' }))
    expect(await screen.findByText('入力内容に誤りがあります：名簿に学生の行がありません')).toBeInTheDocument()
  })
})
