// コード台帳（docs/engineering/catalog/codes.md）。画面に出す名前は、ここだけで決める。

/** 出欠区分（attendance_status） */
export const ATTENDANCE_STATUS = {
  present: 10,
  late: 20,
  early: 30,
  absent: 40,
  excused: 50,
} as const
export type AttendanceStatus = (typeof ATTENDANCE_STATUS)[keyof typeof ATTENDANCE_STATUS]

/** 受付状態（reception_status） */
export type ReceptionStatus = 0 | 1 | 2
/** 授業回区分（session_div） */
export type SessionDiv = 1 | 2 | 9
/** 入力区分（input_div） */
export type InputDiv = 1 | 2 | 3

export const ATTENDANCE_STATUS_LABEL: Record<AttendanceStatus, string> = {
  10: '出席',
  20: '遅刻',
  30: '早退',
  40: '欠課',
  50: '公欠',
}

/** 色だけに頼らず、日本語を併記する（色覚の違いに配慮）。Tailwind のクラスで返す。 */
export const ATTENDANCE_STATUS_STYLE: Record<AttendanceStatus, string> = {
  10: 'bg-green-100 text-green-900 border-green-600',
  20: 'bg-yellow-100 text-yellow-900 border-yellow-600',
  30: 'bg-orange-100 text-orange-900 border-orange-600',
  40: 'bg-red-100 text-red-900 border-red-600',
  50: 'bg-blue-100 text-blue-900 border-blue-600',
}

export const RECEPTION_STATUS_LABEL: Record<ReceptionStatus, string> = {
  0: '未開始',
  1: '受付中',
  2: '締切済',
}

export const SESSION_DIV_LABEL: Record<SessionDiv, string> = {
  1: '通常',
  2: '補講',
  9: '休講',
}

export const DAY_DIV_LABEL: Record<number, string> = { 1: '月', 2: '火', 3: '水', 4: '木', 5: '金' }

export function attendanceStatusLabel(s: number | null | undefined): string {
  if (s == null) return '未申告'
  return ATTENDANCE_STATUS_LABEL[s as AttendanceStatus] ?? `区分${s}`
}
