package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo/dynamotest"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

func principal(id string, role domain.Role) auth.Principal {
	return auth.Principal{UserID: id, Role: role}
}

func newAuthz(t *testing.T) service.Authz {
	st := dynamotest.NewStore(t)
	if err := seed.Dev(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	return service.Authz{Members: st}
}

func TestStudentCannotReadOtherStudent(t *testing.T) {
	a := service.Authz{} // 学生の確認は DB を使わない
	student := principal(seed.StudentA, domain.RoleStudent)

	if err := a.RequireStudentIs(student, seed.StudentA); err != nil {
		t.Fatalf("本人は通るはず: %v", err)
	}
	if err := a.RequireStudentIs(student, seed.StudentB); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("他の学生は拒否のはず: %v", err)
	}
	if err := a.RequireStudentIs(principal(seed.TeacherA, domain.RoleTeacher), seed.StudentA); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("教員は学生本人として通らないはず: %v", err)
	}
}

func TestStudentSelfUsesAuthenticatedID(t *testing.T) {
	a := service.Authz{}
	id, err := a.StudentSelf(principal(seed.StudentA, domain.RoleStudent))
	if err != nil || id != seed.StudentA {
		t.Fatalf("got %q, %v", id, err)
	}
	if _, err := a.StudentSelf(principal(seed.TeacherA, domain.RoleTeacher)); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("教員は拒否のはず: %v", err)
	}
}

func TestTeacherOfClass(t *testing.T) {
	a := newAuthz(t)
	ctx := context.Background()
	cases := []struct {
		name string
		p    auth.Principal
		ok   bool
	}{
		{"担当教員A", principal(seed.TeacherA, domain.RoleTeacher), true},
		{"担当教員B（複数担当は同権限）", principal(seed.TeacherB, domain.RoleTeacher), true},
		{"担当外の教員C", principal(seed.TeacherC, domain.RoleTeacher), false},
		{"学生", principal(seed.StudentA, domain.RoleStudent), false},
	}
	for _, c := range cases {
		err := a.RequireTeacherOfClass(ctx, c.p, seed.Class1)
		if c.ok && err != nil {
			t.Errorf("%s: 通るはず: %v", c.name, err)
		}
		if !c.ok && !errors.Is(err, service.ErrForbidden) {
			t.Errorf("%s: 拒否のはず: %v", c.name, err)
		}
	}
}
