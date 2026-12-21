package domain

// Student は学生。Email はユーザー（User）が持つログインID。
type Student struct {
	ID             string
	Cd             string // 学籍番号
	Name           string
	Email          string
	CardRegistered bool // 有効な学生証があるか。カードIDは持ち出さない
}

// Class は授業。曜日・時限・期間は授業回を作るときの入力で、保存しない。
type Class struct {
	ID                string
	SubjectName       string
	RoomName          string
	SessionHours      int
	AbsenceLimitHours int
}

// Session は授業回。日時は日本時間（例 2026-11-16T09:00:00+09:00）。
type Session struct {
	ID              string
	ClassID         string
	Start           string
	End             string
	Div             SessionDiv
	ReceptionStatus ReceptionStatus
}

// Period は時限。StartTm・EndTm は HH:mm。
type Period struct {
	Seq     int
	StartTm string
	EndTm   string
}

// DefaultPeriods は時限（コマ）の初期データ。ユーザーの指定（2026-12-21）。
// 7限は卒研などの特別枠（3コマ終了後から、4コマの途中45分まで）。
var DefaultPeriods = []Period{
	{1, "09:00", "10:30"},
	{2, "10:40", "12:10"},
	{3, "13:00", "14:30"},
	{4, "14:40", "16:10"},
	{7, "14:40", "15:25"},
}

// Attendance は授業回×学生の出欠1件。
type Attendance struct {
	SessionID     string
	StudentID     string
	ClassID       string
	SessionStart  string // 授業回の開始日時（索引のキーに使う）
	Status        AttendanceStatus
	TouchDatetime string // カードで申告したサーバ時刻。教員入力・自動のときは空
	InputDiv      InputDiv
	Version       int // last_update_version（楽観的排他）
}

// TouchLog は全タッチ（エラー含む）の記録。
type TouchLog struct {
	ID            string
	SessionID     string
	CardUID       string
	ResultDiv     ResultDiv
	TouchDatetime string
}

// AttendanceHistory は出欠修正履歴。Before が 0 のときは、修正前に出欠がなかった（未申告）。
type AttendanceHistory struct {
	SessionID      string
	StudentID      string
	UpdateDatetime string // ミリ秒つき（キーの一部）
	Before         AttendanceStatus
	After          AttendanceStatus
	Reason         string
	TeacherID      string
}

// HistoryDatetimeLayout は修正履歴の日時の形式（同じ学生の短時間の修正でキーが重ならないよう、ミリ秒まで）。
const HistoryDatetimeLayout = "2006-01-02T15:04:05.000-07:00"
