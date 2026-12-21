package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

// failingStudents は DB の書き込み失敗を再現する。
type failingStudents struct{ repository.StudentRepository }

func (failingStudents) CreateStudent(context.Context, domain.Student) error {
	return errors.New("db down")
}

// DB の書き込みに失敗したら、先に作った Cognito のアカウントを消す（N-04）。
func TestCreateStudentCompensatesAccountOnDBFailure(t *testing.T) {
	accounts := auth.NewDevAccounts(idgen.UUID{})
	s := service.Students{Students: failingStudents{}, Accounts: accounts, Clock: clock.System{}}
	if _, err := s.Create(context.Background(), "2301", "青木", "a@example.ac.jp"); err == nil {
		t.Fatal("失敗のはず")
	}
	// アカウントが消えていれば、同じメールで作り直せる。
	if _, err := accounts.CreateStudentAccount(context.Background(), "a@example.ac.jp"); err != nil {
		t.Fatalf("補償で削除されているはず: %v", err)
	}
}

func TestCreateStudentValidation(t *testing.T) {
	s := service.Students{Students: failingStudents{}, Accounts: auth.NewDevAccounts(idgen.UUID{})}
	for _, c := range []struct{ cd, name, email string }{
		{"", "青木", "a@example.ac.jp"},
		{"2301", " ", "a@example.ac.jp"},
		{"2301", "青木", "not-an-email"},
	} {
		_, err := s.Create(context.Background(), c.cd, c.name, c.email)
		if e, ok := service.AsAppError(err); !ok || e.Status != 422 {
			t.Errorf("%+v: 422 のはず: %v", c, err)
		}
	}
}
