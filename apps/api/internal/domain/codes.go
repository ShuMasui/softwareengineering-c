package domain

// コード値。台帳: docs/engineering/catalog/codes.md

// AttendanceStatus は出欠区分（attendance_status）。
type AttendanceStatus int

const (
	AttendancePresent AttendanceStatus = 10 // 出席
	AttendanceLate    AttendanceStatus = 20 // 遅刻
	AttendanceEarly   AttendanceStatus = 30 // 早退
	AttendanceAbsent  AttendanceStatus = 40 // 欠課
	AttendanceExcused AttendanceStatus = 50 // 公欠
)

// InputDiv は入力区分（input_div）。
type InputDiv int

const (
	InputCard    InputDiv = 1 // カード
	InputTeacher InputDiv = 2 // 教員修正
	InputAuto    InputDiv = 3 // 自動
)

// ReceptionStatus は受付状態（reception_status）。
type ReceptionStatus int

const (
	ReceptionNotStarted ReceptionStatus = 0 // 未開始
	ReceptionOpen       ReceptionStatus = 1 // 受付中
	ReceptionClosed     ReceptionStatus = 2 // 締切済
)

// SessionDiv は授業回区分（session_div）。
type SessionDiv int

const (
	SessionRegular   SessionDiv = 1 // 通常
	SessionMakeup    SessionDiv = 2 // 補講
	SessionCancelled SessionDiv = 9 // 休講
)

// ResultDiv はタッチ結果区分（result_div）。
type ResultDiv int

const (
	ResultAccepted        ResultDiv = 1 // 受付
	ResultAlreadyReported ResultDiv = 2 // 申告済み
	ResultNotEnrolled     ResultDiv = 7 // 受講対象外
	ResultUnregistered    ResultDiv = 8 // 未登録
	ResultClosed          ResultDiv = 9 // 締切後
)

// Role はロール。
type Role string

const (
	RoleStudent Role = "ROLE0001"
	RoleTeacher Role = "ROLE0002"
)

// Name は画面に出す名前（台帳 codes.md）。
func (s AttendanceStatus) Name() string {
	switch s {
	case AttendancePresent:
		return "出席"
	case AttendanceLate:
		return "遅刻"
	case AttendanceEarly:
		return "早退"
	case AttendanceAbsent:
		return "欠課"
	case AttendanceExcused:
		return "公欠"
	}
	return ""
}

// 出欠の判定（設計書6章）。開始時刻ちょうどまで出席、開始超から15分ちょうどまで遅刻、それ以降は欠課。
const LateWindowMinutes = 15
