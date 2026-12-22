// コード台帳（docs/engineering/catalog/codes.md）。値と名前の本体は catalog.gen.ts（tools/catalogen が台帳から作る）。
import {
  ATTENDANCE_STATUS_NAMES,
  DAY_DIV_NAMES,
  RECEPTION_STATUS_NAMES,
  SESSION_DIV_NAMES,
  type AttendanceStatusCode,
  type InputDivCode,
  type ReceptionStatusCode,
  type SessionDivCode,
} from './catalog.gen'

/** 出欠区分（attendance_status） */
export const ATTENDANCE_STATUS = {
  present: 10,
  late: 20,
  early: 30,
  absent: 40,
  excused: 50,
} as const
export type AttendanceStatus = AttendanceStatusCode

/** 受付状態（reception_status） */
export type ReceptionStatus = ReceptionStatusCode
/** 授業回区分（session_div） */
export type SessionDiv = SessionDivCode
/** 入力区分（input_div） */
export type InputDiv = InputDivCode

export const ATTENDANCE_STATUS_LABEL: Record<AttendanceStatus, string> = ATTENDANCE_STATUS_NAMES

/** 色だけに頼らず、日本語を併記する（色覚の違いに配慮）。Tailwind のクラスで返す。 */
export const ATTENDANCE_STATUS_STYLE: Record<AttendanceStatus, string> = {
  10: 'bg-green-100 text-green-900 border-green-600',
  20: 'bg-yellow-100 text-yellow-900 border-yellow-600',
  30: 'bg-orange-100 text-orange-900 border-orange-600',
  40: 'bg-red-100 text-red-900 border-red-600',
  50: 'bg-blue-100 text-blue-900 border-blue-600',
}

export const RECEPTION_STATUS_LABEL: Record<ReceptionStatus, string> = RECEPTION_STATUS_NAMES

export const SESSION_DIV_LABEL: Record<SessionDiv, string> = SESSION_DIV_NAMES

export const DAY_DIV_LABEL: Record<number, string> = DAY_DIV_NAMES

export function attendanceStatusLabel(s: number | null | undefined): string {
  if (s == null) return '未申告'
  return ATTENDANCE_STATUS_LABEL[s as AttendanceStatus] ?? `区分${s}`
}
