import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { STUDENT, TEACHER, forbidden, mockApi, renderAt, unauthorized } from './test/helpers'

afterEach(() => vi.unstubAllGlobals())

const EMPTY_TODAY = { 'GET /api/v1/teacher/sessions/today': { body: { sessions: [] } } }
const EMPTY_CLASSES = { 'GET /api/v1/teacher/classes': { body: { classes: [] } } }

describe('直リンクと未サインイン', () => {
  it('未サインインで保護画面を直接開くと、画面のデータを取らずサインインへ戻る', async () => {
    const api = mockApi({ 'GET /api/v1/me': unauthorized })
    renderAt('/teacher')
    expect(await screen.findByRole('heading', { name: 'サインイン' })).toBeInTheDocument()
    expect(api.called('GET /api/v1/teacher/classes')).toBe(false)
    expect(api.called('GET /api/v1/teacher/sessions/today')).toBe(false)
  })

  it('初期化中は保護画面を描画しない', () => {
    mockApi({ 'GET /api/v1/me': unauthorized })
    renderAt('/teacher')
    expect(screen.queryByText('教員ホーム')).not.toBeInTheDocument()
    expect(screen.getByRole('status')).toHaveTextContent('読み込み中')
  })

  it('/ は役割のホームへ移る', async () => {
    mockApi({ 'GET /api/v1/me': { body: STUDENT }, 'GET /api/v1/student/classes': { body: { classes: [] } } })
    renderAt('/')
    expect(await screen.findByRole('heading', { name: '受講授業' })).toBeInTheDocument()
  })

  it('サインイン済みでサインイン画面を開くと、ホームへ移る', async () => {
    mockApi({ 'GET /api/v1/me': { body: TEACHER }, ...EMPTY_TODAY, ...EMPTY_CLASSES })
    renderAt('/signin')
    expect(await screen.findByRole('heading', { name: '教員ホーム' })).toBeInTheDocument()
  })
})

describe('役割別の遷移（403）', () => {
  it('学生が教員の画面を直接開くと、データを取らずに権限エラーを出す', async () => {
    const api = mockApi({ 'GET /api/v1/me': { body: STUDENT } })
    renderAt('/teacher/classes/c1/summary')
    expect(await screen.findByText(/この画面を表示する権限がありません/)).toBeInTheDocument()
    expect(screen.getByText(/SYSCOMMON_E000101/)).toBeInTheDocument()
    expect(api.calls.map((c) => c.key)).toEqual(['GET /api/v1/me'])
  })

  it('教員が学生の画面を直接開くと、権限エラーを出す', async () => {
    const api = mockApi({ 'GET /api/v1/me': { body: TEACHER } })
    renderAt('/student')
    expect(await screen.findByText(/この画面を表示する権限がありません/)).toBeInTheDocument()
    expect(api.called('GET /api/v1/student/classes')).toBe(false)
    expect(screen.getByRole('link', { name: 'ホームへ戻る' })).toHaveAttribute('href', '/teacher')
  })

  it('API が 403 を返したら、対象のデータを消して権限エラーを出す', async () => {
    mockApi({ 'GET /api/v1/me': { body: STUDENT }, 'GET /api/v1/student/classes': forbidden })
    renderAt('/student')
    expect(await screen.findByText(/この画面を表示する権限がありません/)).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })
})

describe('401（セッション失効）', () => {
  it('画面の取得中に 401 を受けたら、サインインへ戻る', async () => {
    mockApi({ 'GET /api/v1/me': { body: STUDENT }, 'GET /api/v1/student/classes': unauthorized })
    renderAt('/student')
    expect(await screen.findByRole('heading', { name: 'サインイン' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: '受講授業' })).not.toBeInTheDocument()
  })

  it('サインアウトすると、サインインへ戻り、前の利用者の表示は残らない', async () => {
    mockApi({
      'GET /api/v1/me': { body: STUDENT },
      'GET /api/v1/student/classes': { body: { classes: [{ classId: 'c1', subjectName: '秘密の授業', absenceHours: 1, absenceLimitHours: 10, remainingHours: 9 }] } },
    })
    renderAt('/student')
    expect(await screen.findByText('秘密の授業')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'サインアウト' }))
    expect(await screen.findByRole('heading', { name: 'サインイン' })).toBeInTheDocument()
    expect(screen.queryByText('秘密の授業')).not.toBeInTheDocument()
    expect(sessionStorage.getItem('devUser')).toBeNull()
  })
})

describe('一覧の状態', () => {
  it('学生ホーム: 空一覧', async () => {
    mockApi({ 'GET /api/v1/me': { body: STUDENT }, 'GET /api/v1/student/classes': { body: { classes: [] } } })
    renderAt('/student')
    expect(await screen.findByText('受講している授業がありません')).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('学生ホーム: APIの欠課時数をそのまま表示し、残りが少ない授業は強調する', async () => {
    mockApi({
      'GET /api/v1/me': { body: STUDENT },
      'GET /api/v1/student/classes': {
        body: {
          classes: [
            { classId: 'c1', subjectName: 'データベース', absenceHours: 3, absenceLimitHours: 10, remainingHours: 7 },
            { classId: 'c2', subjectName: '情報ネットワーク', absenceHours: 9, absenceLimitHours: 10, remainingHours: 1 },
          ],
        },
      },
    })
    renderAt('/student')
    const row = (await screen.findByText('情報ネットワーク')).closest('tr')!
    expect(within(row).getByText('9')).toBeInTheDocument()
    expect(within(row).getByText(/1 時間/)).toBeInTheDocument()
    expect(within(row).getByText('注意')).toBeInTheDocument() // 色だけに頼らない
    expect(within(screen.getByText('データベース').closest('tr')!).queryByText('注意')).not.toBeInTheDocument()
  })

  it('教員ホーム: 今日の授業回も担当授業も空', async () => {
    mockApi({ 'GET /api/v1/me': { body: TEACHER }, ...EMPTY_TODAY, ...EMPTY_CLASSES })
    renderAt('/teacher')
    expect(await screen.findByText('今日の授業回はありません')).toBeInTheDocument()
    expect(screen.getByText('担当している授業がありません')).toBeInTheDocument()
  })

  it('教員ホーム: 2つの一覧は別々に読み、片方が失敗してももう片方を隠さない', async () => {
    mockApi({
      'GET /api/v1/me': { body: TEACHER },
      'GET /api/v1/teacher/sessions/today': { status: 500, body: {} },
      'GET /api/v1/teacher/classes': { body: { classes: [{ classId: 'c1', subjectName: 'データベース', roomName: '3-201', sessionHours: 2, absenceLimitHours: 10 }] } },
    })
    renderAt('/teacher')
    expect(await screen.findByText(/データベース（3-201）/)).toBeInTheDocument()
    expect(await screen.findByRole('alert')).toHaveTextContent('通信に失敗しました')
    expect(screen.getByRole('button', { name: '再読み込み' })).toBeInTheDocument()
  })

  it('教員ホーム: 受付中の人数と、受付を開始しなかった回の「未実施」', async () => {
    mockApi({
      'GET /api/v1/me': { body: TEACHER },
      ...EMPTY_CLASSES,
      'GET /api/v1/teacher/sessions/today': {
        body: {
          sessions: [
            { sessionId: 'x1', classId: 'c1', subjectName: 'データベース', roomName: '3-201', startDatetime: '2026-12-01T09:00:00+09:00', endDatetime: '2026-12-01T10:30:00+09:00', sessionDiv: 1, receptionStatus: 1, touchedCount: 32, enrolledCount: 40, notConducted: false },
            { sessionId: 'x2', classId: 'c2', subjectName: '情報ネットワーク', roomName: '3-105', startDatetime: '2026-12-01T10:40:00+09:00', endDatetime: '2026-12-01T12:10:00+09:00', sessionDiv: 1, receptionStatus: 0, touchedCount: 0, enrolledCount: 40, notConducted: true },
          ],
        },
      },
    })
    renderAt('/teacher')
    expect(await screen.findByText(/受付中（32 \/ 40）/)).toBeInTheDocument()
    expect(screen.getByText('09:00-10:30')).toBeInTheDocument()
    expect(within(screen.getByText('情報ネットワーク').closest('tr')!).getByText('未実施')).toBeInTheDocument()
  })
})

describe('開発用の仮サインイン', () => {
  it('学生Aを選ぶと、X-Dev-User を付けて本人を取得し、学生ホームへ移る', async () => {
    let signedIn = false
    const api = mockApi({
      'GET /api/v1/me': (init) => {
        const dev = (init.headers as Record<string, string>)['X-Dev-User']
        signedIn = Boolean(dev)
        return signedIn ? { body: STUDENT } : unauthorized
      },
      'GET /api/v1/student/classes': { body: { classes: [] } },
    })
    renderAt('/signin')
    await userEvent.click(await screen.findByRole('button', { name: '学生A' }))
    expect(await screen.findByRole('heading', { name: '受講授業' })).toBeInTheDocument()
    await waitFor(() => expect(signedIn).toBe(true))
    expect(api.calls.at(-1)!.init.headers).toMatchObject({ 'X-Dev-User': '00000000-0000-4000-8000-000000000001' })
  })

  it('保護画面から送り返されたときは、サインイン後に元の画面へ戻る', async () => {
    mockApi({
      'GET /api/v1/me': (init) => ((init.headers as Record<string, string>)['X-Dev-User'] ? { body: TEACHER } : unauthorized),
      ...EMPTY_TODAY,
      ...EMPTY_CLASSES,
    })
    renderAt('/teacher/students')
    await userEvent.click(await screen.findByRole('button', { name: /教員A/ }))
    expect(await screen.findByRole('heading', { name: '学生一覧' })).toBeInTheDocument()
  })
})

describe('役割をまたぐサインイン', () => {
  it('学生でサインアウトして教員でサインインし直しても、権限エラーを出さず教員ホームへ移る', async () => {
    mockApi({
      'GET /api/v1/me': (init) => {
        const dev = (init.headers as Record<string, string>)['X-Dev-User']
        return dev === '00000000-0000-4000-8000-0000000000a1' ? { body: TEACHER } : dev ? { body: STUDENT } : unauthorized
      },
      'GET /api/v1/student/classes': { body: { classes: [] } },
      ...EMPTY_TODAY,
      ...EMPTY_CLASSES,
    })
    renderAt('/student', '00000000-0000-4000-8000-000000000001')
    await screen.findByRole('heading', { name: '受講授業' })
    await userEvent.click(screen.getByRole('button', { name: 'サインアウト' }))
    await userEvent.click(await screen.findByRole('button', { name: /教員A/ }))
    expect(await screen.findByRole('heading', { name: '教員ホーム' })).toBeInTheDocument()
    expect(screen.queryByText(/権限がありません/)).not.toBeInTheDocument()
  })
})

describe('存在しないURL', () => {
  it('存在しないURLは「見つかりません」', async () => {
    mockApi({ 'GET /api/v1/me': { body: STUDENT } })
    renderAt('/nothing')
    expect(await screen.findByRole('heading', { name: 'ページが見つかりません' })).toBeInTheDocument()
  })
})
