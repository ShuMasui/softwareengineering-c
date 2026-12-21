import { ATTENDANCE_STATUS_STYLE, attendanceStatusLabel, type AttendanceStatus } from '../catalog/codes'

/** 出欠区分。色と日本語を併記する。未申告（null）を欠課に置き換えない。 */
export function StatusBadge({ status }: { status: number | null | undefined }) {
  const style = status == null ? 'bg-gray-100 text-gray-700 border-gray-400' : (ATTENDANCE_STATUS_STYLE[status as AttendanceStatus] ?? 'bg-gray-100 border-gray-400')
  return <span className={`inline-block rounded border px-2 py-0.5 text-xs font-medium ${style}`}>{attendanceStatusLabel(status)}</span>
}
