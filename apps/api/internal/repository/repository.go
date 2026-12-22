// Package repository は永続化の窓口。DynamoDB のキー組み立てはここ（dynamo）に閉じる。
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrDuplicateStudent = errors.New("duplicate student_cd")     // 学籍番号の重複
	ErrCardTaken        = errors.New("card registered to other") // 別の学生に登録済みの学生証
	ErrSessionStarted   = errors.New("session already started")  // 受付開始後の授業回は変えられない
	ErrDuplicate        = errors.New("already exists")           // 受講・担当などの重複
	ErrReceptionClosed  = errors.New("reception not open")       // 受付中でない
	ErrAlreadyReported  = errors.New("already reported")         // 申告済み
	ErrVersionConflict  = errors.New("version conflict")         // 出欠の楽観的排他の競合
)

type UserRepository interface {
	// GetUser は user_id の本人（学生または教員）を返す。いなければ ErrNotFound。
	GetUser(ctx context.Context, userID string) (domain.User, error)
}

type MembershipRepository interface {
	// IsTeacherOfClass は教員が授業の担当かを返す（アクセスパターン #14）。
	IsTeacherOfClass(ctx context.Context, classID, teacherID string) (bool, error)
}

type StudentRepository interface {
	// CreateStudent は User・Student・学籍番号ロックを1回で作る。重複は ErrDuplicateStudent。
	CreateStudent(ctx context.Context, s domain.Student) error
	GetStudent(ctx context.Context, id string) (domain.Student, error)
	// FindStudentByCd は学籍番号で学生を探す。いなければ ErrNotFound。
	FindStudentByCd(ctx context.Context, cd string) (domain.Student, error)
	// UpdateStudent は氏名とメールアドレスを更新する（学籍番号は変えない）。
	UpdateStudent(ctx context.Context, id, name, email string) (domain.Student, error)
	// GetStudentsByIDs は学生の基本情報（学籍番号・氏名・メール）をまとめて取る。学生証の状態は含まない。
	GetStudentsByIDs(ctx context.Context, ids []string) (map[string]domain.Student, error)
	// ListStudents は学籍番号順。onlyNoCard なら有効な学生証がない学生だけ。
	ListStudents(ctx context.Context, onlyNoCard bool) ([]domain.Student, error)
}

type CardRepository interface {
	// RegisterCard は学生証を登録する。別の学生が有効に持っていれば ErrCardTaken。同じ学生なら何もしない。
	RegisterCard(ctx context.Context, studentID, cardUID string) error
	// InvalidateCards は学生の有効な学生証をすべて無効にする。なければ ErrNotFound。
	InvalidateCards(ctx context.Context, studentID string, at time.Time) error
}

type PeriodRepository interface {
	ListPeriods(ctx context.Context) ([]domain.Period, error)
}

type ClassRepository interface {
	// CreateClass は授業・担当・授業回を1回のトランザクションで作る。
	CreateClass(ctx context.Context, c domain.Class, teacherID string, sessions []domain.Session) error
	GetClass(ctx context.Context, id string) (domain.Class, error)
	UpdateClass(ctx context.Context, c domain.Class) error
	AddTeacher(ctx context.Context, classID, teacherID string) error
	// Enroll は受講を登録する。重複は ErrDuplicate。
	Enroll(ctx context.Context, classID, studentID string) error
	IsEnrolled(ctx context.Context, classID, studentID string) (bool, error)
}

type SessionRepository interface {
	GetSession(ctx context.Context, id string) (domain.Session, error)
	// ListSessions は授業の授業回を日時順で返す（全ページ）。
	ListSessions(ctx context.Context, classID string) ([]domain.Session, error)
	CreateSession(ctx context.Context, s domain.Session) error
	// UpdateSession は日時と区分を更新する。受付開始後は ErrSessionStarted。
	UpdateSession(ctx context.Context, s domain.Session) (domain.Session, error)
}

// ReceptionRepository は受付・申告・締切（A_S0001、A_B0001）。締切の手順は docs/backend/reception-close.md。
type ReceptionRepository interface {
	// StartReception は未開始（0）で休講でない授業回を受付中（1）にし、締切の検索用の索引を付ける。
	// 条件に外れたら ErrSessionStarted。
	StartReception(ctx context.Context, sessionID string) error
	// ValidCardStudent は有効な学生証の持ち主を返す。なければ ErrNotFound。
	ValidCardStudent(ctx context.Context, cardUID string) (string, error)
	// RecordTouch は出欠とタッチログを同じトランザクションで書く。受付中でなければ ErrReceptionClosed、
	// 出欠がすでにあれば ErrAlreadyReported（どちらも何も書かない）。
	RecordTouch(ctx context.Context, a domain.Attendance, log domain.TouchLog) error
	// PutTouchLog は失敗したタッチなど、出欠を作らないタッチを記録する。
	PutTouchLog(ctx context.Context, log domain.TouchLog) error
	ListTouchLogs(ctx context.Context, sessionID string) ([]domain.TouchLog, error)
	ListAttendances(ctx context.Context, sessionID string) ([]domain.Attendance, error)
	// CountTouched は授業回でカードにより申告した人数、CountEnrolled は授業の受講者数。
	CountTouched(ctx context.Context, sessionID string) (int, error)
	CountEnrolled(ctx context.Context, classID string) (int, error)
	// ListEnrolledStudentIDs は授業の受講学生全員（全ページ）。
	ListEnrolledStudentIDs(ctx context.Context, classID string) ([]string, error)
	ListTeacherClassIDs(ctx context.Context, teacherID string) ([]string, error)

	// CloseReception は受付中（1）→ 締切済（2）にする。索引は残す。すでに締切済なら成功。未開始なら ErrReceptionClosed。
	CloseReception(ctx context.Context, sessionID string) error
	// CreateAutoAbsence は出欠がない学生にだけ欠課（自動）を作る。作ったら true、すでにあれば false。
	CreateAutoAbsence(ctx context.Context, a domain.Attendance) (bool, error)
	// FinishClose は補完が済んだ授業回の索引を消す（締切済であることが条件）。
	FinishClose(ctx context.Context, sessionID string) error
	// ListReceivingDue は索引から終了時刻が now 以前の授業回を返す（受付中・締切途中のもの）。
	ListReceivingDue(ctx context.Context, now string) ([]domain.Session, error)
}

// AttendanceRepository は出欠の照会と修正（A_S0002、A_S0003、A_S0004）。
type AttendanceRepository interface {
	// GetAttendance は授業回×学生の出欠。なければ found=false。
	GetAttendance(ctx context.Context, sessionID, studentID string) (domain.Attendance, bool, error)
	// FixAttendance は出欠を修正し、同じトランザクションで履歴を書く。
	// expectedVersion が 0 なら新規作成（すでにあれば ErrVersionConflict）、1以上なら last_update_version が一致するときだけ更新する。
	// a には修正後の区分と入力区分（教員修正）を入れる。版は a.Version を書く。履歴の上書きは禁止。
	FixAttendance(ctx context.Context, a domain.Attendance, expectedVersion int, h domain.AttendanceHistory) error
	ListHistory(ctx context.Context, sessionID, studentID string) ([]domain.AttendanceHistory, error)
	// ListStudentAttendances は学生の授業の出欠（GSI1）。ListClassAttendances は授業全体の出欠（GSI2）。どちらも全ページ。
	ListStudentAttendances(ctx context.Context, studentID, classID string) ([]domain.Attendance, error)
	ListClassAttendances(ctx context.Context, classID string) ([]domain.Attendance, error)
	// ListStudentClassIDs は学生が受講している授業ID。
	ListStudentClassIDs(ctx context.Context, studentID string) ([]string, error)
}
