// api.yml のスキーマ（docs/backend/api.yml）。W1 で使うものだけ。画面を足すときに増やす。
import type { ReceptionStatus, SessionDiv } from '../catalog/codes'

export type Role = 'student' | 'teacher'

export interface Me {
  userId: string
  name: string
  role: Role
}

export interface StudentClassSummary {
  classId: string
  subjectName: string
  absenceHours: number
  absenceLimitHours: number
  remainingHours: number
}

export interface ClassInfo {
  classId: string
  subjectName: string
  roomName: string
  sessionHours: number
  absenceLimitHours: number
}

export interface TodaySession {
  sessionId: string
  classId: string
  subjectName: string
  roomName: string
  startDatetime: string
  endDatetime: string
  sessionDiv: SessionDiv
  receptionStatus: ReceptionStatus
  touchedCount: number
  enrolledCount: number
  notConducted: boolean
}

export interface StudentAttendance {
  date: string
  attendanceStatus: number | null
  touchDatetime?: string | null
}

export interface SessionAttendance {
  studentId: string
  studentCd: string
  studentName: string
  attendanceStatus?: number | null
  touchDatetime?: string | null
  version: number
}

export interface SessionAttendanceList {
  sessionId: string
  subjectName: string
  roomName: string
  startDatetime: string
  receptionStatus: ReceptionStatus
  touchedCount: number
  enrolledCount: number
  attendances: SessionAttendance[]
}

export interface AbsenceRow {
  studentId: string
  studentCd: string
  studentName: string
  absentCount: number
  lateCount: number
  absenceHours: number
  remainingHours: number
}

export interface AbsenceSummary {
  classId: string
  sessionHours: number
  absenceLimitHours: number
  rows: AbsenceRow[]
}

export interface AttendanceHistory {
  updateDatetime: string
  beforeStatus?: number | null
  afterStatus: number
  reason: string
  teacherName: string
}

export interface Student {
  studentId: string
  studentCd: string
  studentName: string
  email: string
  cardRegistered: boolean
}

export interface Period {
  periodSeq: number
  startTm: string
  endTm: string
}

export interface ClassBody {
  subjectName: string
  roomName: string
  sessionHours: number
  absenceLimitHours: number
}

export interface ClassCreateBody extends ClassBody {
  schedule: { dayDiv: number; periodSeq: number; startDt: string; endDt: string }
}

export interface Session {
  sessionId: string
  classId: string
  startDatetime: string
  endDatetime: string
  sessionDiv: SessionDiv
  receptionStatus: ReceptionStatus
}

export interface RosterRow {
  row: number
  studentCd?: string
  studentName?: string
  result: 'existing' | 'new' | 'error'
  messageId?: string
  message?: string
}

export interface RosterResult {
  canCommit: boolean
  rows: RosterRow[]
  registeredCount?: number
  invitedCount?: number
}
