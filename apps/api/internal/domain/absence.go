package domain

// AbsenceCounts は授業ごとの学生の欠課・遅刻の回数。
type AbsenceCounts struct {
	Absent int // 出欠区分が欠課（40）の回数
	Late   int // 遅刻（20）の回数
}

// Count は出欠区分を数える。公欠（50）・早退（30）・出席（10）は数えない（設計書6.1）。
func (c *AbsenceCounts) Count(s AttendanceStatus) {
	switch s {
	case AttendanceAbsent:
		c.Absent++
	case AttendanceLate:
		c.Late++
	}
}

// Hours は欠課時数。欠課回数 × 1回あたりの時間数 ＋ 遅刻回数を3で割った商。保存せず毎回計算する。
func (c AbsenceCounts) Hours(sessionHours int) int {
	return c.Absent*sessionHours + c.Late/3
}

// Remaining は上限までの残り。上限を超えたときは負の値のまま返す。
func (c AbsenceCounts) Remaining(sessionHours, limitHours int) int {
	return limitHours - c.Hours(sessionHours)
}
