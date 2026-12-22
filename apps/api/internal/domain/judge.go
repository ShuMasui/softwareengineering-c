package domain

import "time"

// JudgeAttendance は申告時刻から出欠区分を判定する。時刻は必ずサーバ時刻を渡す。
//
//	開始時刻ちょうどまで   出席
//	開始超〜15分ちょうど   遅刻
//	15分超                 欠課
func JudgeAttendance(start, touch time.Time) AttendanceStatus {
	switch {
	case !touch.After(start):
		return AttendancePresent
	case !touch.After(start.Add(LateWindowMinutes * time.Minute)):
		return AttendanceLate
	default:
		return AttendanceAbsent
	}
}
