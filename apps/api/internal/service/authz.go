package service

import (
	"context"
	"errors"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

// ErrForbidden は権限なし・担当外（HTTP 403、SYSCOMMON_E000101）。
var ErrForbidden = errors.New("forbidden")

// Authz は「誰のデータを見せるか」の認可を行う。IDは画面ではなく認証済みの本人から決める。
type Authz struct {
	Members repository.MembershipRepository
}

// StudentSelf は学生本人であることを確認し、その学生IDを返す。
// 学生のデータは必ずこの返り値で引く（リクエストのIDは使わない）。
func (a Authz) StudentSelf(p auth.Principal) (string, error) {
	if p.Role != domain.RoleStudent {
		return "", ErrForbidden
	}
	return p.UserID, nil
}

// RequireStudentIs は学生本人が target のときだけ通す。他人の参照は拒否する。
func (a Authz) RequireStudentIs(p auth.Principal, targetStudentID string) error {
	if p.Role != domain.RoleStudent || p.UserID != targetStudentID {
		return ErrForbidden
	}
	return nil
}

// RequireTeacher は教員であることを確認する（学生マスタ操作など）。
func (a Authz) RequireTeacher(p auth.Principal) error {
	if p.Role != domain.RoleTeacher {
		return ErrForbidden
	}
	return nil
}

// RequireTeacherOfClass は教員がその授業の担当であることを確認する。担当が複数なら同権限。
func (a Authz) RequireTeacherOfClass(ctx context.Context, p auth.Principal, classID string) error {
	if err := a.RequireTeacher(p); err != nil {
		return err
	}
	ok, err := a.Members.IsTeacherOfClass(ctx, classID, p.UserID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrForbidden
	}
	return nil
}
