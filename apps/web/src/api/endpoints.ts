// operationId ごとの呼び出し（docs/backend/api.yml）。
import { ApiError, get, post, put, request } from './client'
import type {
  AbsenceSummary, RosterResult, AttendanceHistory, ClassBody, ClassCreateBody, ClassInfo, Period, Session, Student, Me, SessionAttendance, SessionAttendanceList,
  StudentAttendance, StudentClassSummary, TodaySession,
} from './types'

/** getMe。起動時は未サインインが普通なので、401 でサインイン画面へ飛ばさない（呼び出し側が分岐する）。 */
export const getMe = (signal?: AbortSignal) => get<Me>('/api/v1/me', { signal, quiet401: true })

export const listStudentClasses = (signal?: AbortSignal) =>
  get<{ classes: StudentClassSummary[] }>('/api/v1/student/classes', { signal })

export const listTeacherClasses = (signal?: AbortSignal) =>
  get<{ classes: ClassInfo[] }>('/api/v1/teacher/classes', { signal })

export const listTodaySessions = (signal?: AbortSignal) =>
  get<{ sessions: TodaySession[] }>('/api/v1/teacher/sessions/today', { signal })

export const listStudentAttendances = (classId: string, signal?: AbortSignal) =>
  get<{ summary: StudentClassSummary; attendances: StudentAttendance[] }>(`/api/v1/student/classes/${classId}/attendances`, { signal })

export const listSessionAttendances = (sessionId: string, signal?: AbortSignal) =>
  get<SessionAttendanceList>(`/api/v1/sessions/${sessionId}/attendances`, { signal })

export const getAbsenceSummary = (classId: string, signal?: AbortSignal) =>
  get<AbsenceSummary>(`/api/v1/classes/${classId}/absence-summary`, { signal })

export const listAttendanceHistory = (sessionId: string, studentId: string, signal?: AbortSignal) =>
  get<{ histories: AttendanceHistory[] }>(`/api/v1/sessions/${sessionId}/attendances/${studentId}/history`, { signal })

export const fixAttendance = (sessionId: string, studentId: string, body: { attendanceStatus: number; reason: string; version: number }) =>
  put<SessionAttendance>(`/api/v1/sessions/${sessionId}/attendances/${studentId}`, body)

export const listStudents = (signal?: AbortSignal) => get<{ students: Student[] }>('/api/v1/students', { signal })
export const createStudent = (body: { studentCd: string; studentName: string; email: string }) => post<Student>('/api/v1/students', body)
export const updateStudent = (id: string, body: { studentName: string; email: string }) => put<Student>(`/api/v1/students/${id}`, body)
export const resendInvitation = (id: string) => post<void>(`/api/v1/students/${id}/invitation`)
export const invalidateCard = (id: string) => post<void>(`/api/v1/students/${id}/cards/invalidate`)

export const listPeriods = (signal?: AbortSignal) => get<{ periods: Period[] }>('/api/v1/periods', { signal })
export const getClass = (id: string, signal?: AbortSignal) => get<ClassInfo>(`/api/v1/classes/${id}`, { signal })
export const createClass = (body: ClassCreateBody) => post<{ class: ClassInfo; sessionsCreated: number }>('/api/v1/classes', body)
export const updateClass = (id: string, body: ClassBody) => put<ClassInfo>(`/api/v1/classes/${id}`, body)
export const listClassSessions = (id: string, signal?: AbortSignal) => get<{ sessions: Session[] }>(`/api/v1/classes/${id}/sessions`, { signal })
export const createMakeupSession = (id: string, body: { startDatetime: string; endDatetime: string }) =>
  post<Session>(`/api/v1/classes/${id}/sessions`, body)
export const updateSession = (id: string, body: { startDatetime: string; endDatetime: string; sessionDiv: number }) =>
  put<Session>(`/api/v1/sessions/${id}`, body)

/**
 * 名簿の取込。誤りがある名簿の 422 は、行ごとの結果つきで「正常な戻り値」として返す（画面が一覧にする）。
 * それ以外のエラーは例外のまま。
 */
export async function importEnrollments(classId: string, file: File, mode: 'preview' | 'commit'): Promise<RosterResult> {
  const form = new FormData()
  form.append('file', file)
  try {
    return await request<RosterResult>('POST', `/api/v1/classes/${classId}/enrollments/import?mode=${mode}`, { form })
  } catch (e) {
    const b = e instanceof ApiError ? (e.body as Partial<RosterResult> | undefined) : undefined
    if (e instanceof ApiError && e.status === 422 && b && Array.isArray(b.rows)) return { canCommit: false, rows: b.rows }
    throw e
  }
}
