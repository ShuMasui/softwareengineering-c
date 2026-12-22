import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { forbidden, mockApi, renderAt, STUDENT, TEACHER } from './test/helpers'

afterEach(() => vi.useRealTimers())

const att = (o: object = {}) => ({ studentId: 'u1', studentCd: '2301', studentName: '学生A', attendanceStatus: null, touchDatetime: null, version: 0, ...o })
const sessionList = (o: object = {}) => ({
  sessionId: 's1', subjectName: 'データベース', roomName: '3-201', startDatetime: '2026-12-01T09:00:00+09:00',
  receptionStatus: 2, touchedCount: 1, enrolledCount: 2, attendances: [att({ attendanceStatus: 20, touchDatetime: '2026-12-01T09:05:00+09:00' }), att({ studentId: 'u2', studentCd: '2302', studentName: '学生B' })], ...o,
})

describe('A_S0002_SL0002 授業別出欠記録', () => {
  it('日付ごとの出欠を出す。未申告は欠課にしない', async () => {
    mockApi({
      'GET /api/v1/me': { body: STUDENT },
      'GET /api/v1/student/classes/c1/attendances': { body: {
        summary: { classId: 'c1', subjectName: 'データベース', absenceHours: 3, absenceLimitHours: 8, remainingHours: 5 },
        attendances: [{ date: '2026-12-01', attendanceStatus: 20, touchDatetime: '2026-12-01T09:05:00+09:00' }, { date: '2026-12-08', attendanceStatus: null }],
      } },
    })
    renderAt('/student/classes/c1')
    expect(await screen.findByText('2026-12-01')).toBeInTheDocument()
    expect(screen.getByText(/残り 5 時間/)).toBeInTheDocument()
    const rows = screen.getAllByRole('row')
    expect(within(rows[1]).getByText('遅刻')).toBeInTheDocument()
    expect(within(rows[2]).queryByText('欠課')).toBeNull()
  })

  it('他の授業（404）はエラーを出す', async () => {
    mockApi({ 'GET /api/v1/me': { body: STUDENT } })
    renderAt('/student/classes/zzz')
    expect(await screen.findByRole('alert')).toBeInTheDocument()
  })
})

describe('A_S0003_SL0002 授業回別出欠一覧', () => {
  it('全員の出欠を出す（未申告を含む）', async () => {
    mockApi({ 'GET /api/v1/me': { body: TEACHER }, 'GET /api/v1/sessions/s1/attendances': { body: sessionList() } })
    renderAt('/teacher/sessions/s1')
    expect(await screen.findByText('学生B')).toBeInTheDocument()
    expect(screen.getByText(/申告 1 \/ 2/)).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: '修正' })).toHaveLength(2)
  })

  it('403 ならデータを出さず権限エラー', async () => {
    mockApi({ 'GET /api/v1/me': { body: TEACHER }, 'GET /api/v1/sessions/s1/attendances': forbidden })
    renderAt('/teacher/sessions/s1')
    expect(await screen.findByText(/この画面を表示する権限がありません/)).toBeInTheDocument()
    expect(screen.queryByText('学生B')).toBeNull()
  })

  it('受付中は5秒ごとに取り直し、表示を消さない。受付済みなら自動更新しない', async () => {
    let n = 0
    const api = mockApi({
      'GET /api/v1/me': { body: TEACHER },
      'GET /api/v1/sessions/s1/attendances': () => ({ body: sessionList({ receptionStatus: 1, touchedCount: ++n }) }),
    })
    vi.useFakeTimers({ shouldAdvanceTime: true })
    renderAt('/teacher/sessions/s1')
    expect(await screen.findByText(/申告 1 \/ 2/)).toBeInTheDocument()
    await act(async () => { await vi.advanceTimersByTimeAsync(5000) })
    expect(await screen.findByText(/申告 2 \/ 2/)).toBeInTheDocument()
    expect(screen.queryByText('読み込み中…')).toBeNull()
    expect(api.calls.filter((c) => c.key === 'GET /api/v1/sessions/s1/attendances')).toHaveLength(2)
  })

  it('締切済みは自動更新しない', async () => {
    const api = mockApi({ 'GET /api/v1/me': { body: TEACHER }, 'GET /api/v1/sessions/s1/attendances': { body: sessionList() } })
    vi.useFakeTimers({ shouldAdvanceTime: true })
    renderAt('/teacher/sessions/s1')
    await screen.findByText('学生B')
    await act(async () => { await vi.advanceTimersByTimeAsync(20000) })
    expect(api.calls.filter((c) => c.key === 'GET /api/v1/sessions/s1/attendances')).toHaveLength(1)
  })
})

describe('A_S0003_SL0003 学生別欠課時数一覧', () => {
  it('APIの値をそのまま出し、残りが少ない学生を強調する', async () => {
    mockApi({
      'GET /api/v1/me': { body: TEACHER },
      'GET /api/v1/classes/c1/absence-summary': { body: { classId: 'c1', sessionHours: 2, absenceLimitHours: 8, rows: [
        { studentId: 'u1', studentCd: '2301', studentName: '学生A', absentCount: 1, lateCount: 3, absenceHours: 3, remainingHours: 5 },
        { studentId: 'u2', studentCd: '2302', studentName: '学生B', absentCount: 4, lateCount: 0, absenceHours: 8, remainingHours: 0 },
      ] } },
    })
    renderAt('/teacher/classes/c1/summary')
    expect(await screen.findByText('学生B')).toBeInTheDocument()
    const rows = screen.getAllByRole('row')
    expect(within(rows[1]).queryByText('注意')).toBeNull()
    expect(within(rows[2]).getByText('注意')).toBeInTheDocument()
  })
})

describe('A_S0004_SD0001 出欠修正', () => {
  const base = {
    'GET /api/v1/me': { body: TEACHER },
    'GET /api/v1/sessions/s1/attendances': { body: sessionList() },
    'GET /api/v1/sessions/s1/attendances/u1/history': { body: { histories: [{ updateDatetime: '2026-12-01T10:00:00+09:00', beforeStatus: 40, afterStatus: 20, reason: '電車の遅延', teacherName: '教員A' }] } },
  }

  it('現在の出欠と履歴を出す', async () => {
    mockApi(base)
    renderAt('/teacher/sessions/s1/students/u1')
    expect(await screen.findByText(/電車の遅延/)).toBeInTheDocument()
    expect(screen.getByLabelText('出欠区分')).toHaveValue('20')
  })

  it('理由が空なら、APIの422（A_S0004_E000001）の文言を出す', async () => {
    mockApi({ ...base, 'PUT /api/v1/sessions/s1/attendances/u1': { status: 422, body: { messageId: 'A_S0004_E000001' } } })
    renderAt('/teacher/sessions/s1/students/u1')
    fireEvent.click(await screen.findByRole('button', { name: '修正する' }))
    expect(await screen.findByText('修正理由を入力してください')).toBeInTheDocument()
  })

  it('成功すると、区分・理由・versionを送り、授業回別出欠一覧へ戻る', async () => {
    const api = mockApi({ ...base, 'PUT /api/v1/sessions/s1/attendances/u1': { body: att({ attendanceStatus: 50, version: 1 }) } })
    renderAt('/teacher/sessions/s1/students/u1')
    await screen.findByRole('button', { name: '修正する' })
    fireEvent.change(screen.getByLabelText('出欠区分'), { target: { value: '50' } })
    fireEvent.change(screen.getByLabelText(/修正理由/), { target: { value: '公欠届あり' } })
    fireEvent.click(screen.getByRole('button', { name: '修正する' }))
    await waitFor(() => expect(screen.getByRole('heading', { name: '授業回別出欠一覧' })).toBeInTheDocument())
    const put = api.calls.find((c) => c.key === 'PUT /api/v1/sessions/s1/attendances/u1')!
    expect(JSON.parse(put.init.body as string)).toEqual({ attendanceStatus: 50, reason: '公欠届あり', version: 0 })
  })

  it('他の人が先に更新（409）したら、文言と読み込み直しを出し、読み直すと新しいversionで送る', async () => {
    let v = 0
    const api = mockApi({
      ...base,
      'GET /api/v1/sessions/s1/attendances': () => ({ body: sessionList({ attendances: [att({ attendanceStatus: 20, version: v })] }) }),
      'PUT /api/v1/sessions/s1/attendances/u1': () => (v === 0 ? { status: 409, body: { messageId: 'A_S0004_E000002' } } : { body: att() }),
    })
    renderAt('/teacher/sessions/s1/students/u1')
    fireEvent.click(await screen.findByRole('button', { name: '修正する' }))
    expect(await screen.findByText('他の人が先に更新しました。画面を開き直してください')).toBeInTheDocument()
    v = 1
    fireEvent.click(screen.getByRole('button', { name: '最新の状態を読み込む' }))
    fireEvent.click(await screen.findByRole('button', { name: '修正する' }))
    await waitFor(() => expect(api.calls.filter((c) => c.key.startsWith('PUT')).length).toBe(2))
    expect(JSON.parse(api.calls.filter((c) => c.key.startsWith('PUT'))[1].init.body as string).version).toBe(1)
  })

  it('受講学生でない学生IDは、その旨を出す', async () => {
    mockApi(base)
    renderAt('/teacher/sessions/s1/students/zzz')
    expect(await screen.findByText('この授業の受講学生ではありません')).toBeInTheDocument()
  })
})
