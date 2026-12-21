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
	// UpdateStudent は氏名とメールアドレスを更新する（学籍番号は変えない）。
	UpdateStudent(ctx context.Context, id, name, email string) (domain.Student, error)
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
