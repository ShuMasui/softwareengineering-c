package domain

// コード値。台帳: docs/engineering/catalog/codes.md

// 呼び出し側が読みやすい名前。値と型は catalog_gen.go（台帳 codes.md から生成）。
const (
	AttendancePresent = AttendanceStatus10 // 出席
	AttendanceLate    = AttendanceStatus20 // 遅刻
	AttendanceEarly   = AttendanceStatus30 // 早退
	AttendanceAbsent  = AttendanceStatus40 // 欠課
	AttendanceExcused = AttendanceStatus50 // 公欠

	InputCard    = InputDiv1 // カード
	InputTeacher = InputDiv2 // 教員修正
	InputAuto    = InputDiv3 // 自動

	ReceptionNotStarted = ReceptionStatus0 // 未開始
	ReceptionOpen       = ReceptionStatus1 // 受付中
	ReceptionClosed     = ReceptionStatus2 // 締切済

	SessionRegular   = SessionDiv1 // 通常
	SessionMakeup    = SessionDiv2 // 補講
	SessionCancelled = SessionDiv9 // 休講

	ResultAccepted        = ResultDiv1 // 受付
	ResultAlreadyReported = ResultDiv2 // 申告済み
	ResultNotEnrolled     = ResultDiv7 // 受講対象外
	ResultUnregistered    = ResultDiv8 // 未登録
	ResultClosed          = ResultDiv9 // 締切後

	RoleStudent = Role0001
	RoleTeacher = Role0002
)

// 出欠の判定（設計書6章）。開始時刻ちょうどまで出席、開始超から15分ちょうどまで遅刻、それ以降は欠課。
const LateWindowMinutes = 15
