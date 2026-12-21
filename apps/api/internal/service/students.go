package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

// Students は学生と学生証の登録（A_S0005）。呼ぶ前に教員であることを確認する。
type Students struct {
	Students repository.StudentRepository
	Cards    repository.CardRepository
	Accounts AccountProvisioner
	Clock    clock.Clock
}

func validateStudent(cd string, name, email string, needCd bool) error {
	if needCd && strings.TrimSpace(cd) == "" {
		return invalid("学籍番号を入力してください")
	}
	if strings.TrimSpace(name) == "" {
		return invalid("氏名を入力してください")
	}
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email {
		return invalid("メールアドレスの形式が誤りです")
	}
	return nil
}

func (s Students) List(ctx context.Context, onlyNoCard bool) ([]domain.Student, error) {
	return s.Students.ListStudents(ctx, onlyNoCard)
}

// Create は Cognito（のアカウント）を先に作り、続けて DB に書く。DB が失敗したらアカウントを消す（N-04）。
func (s Students) Create(ctx context.Context, cd, name, email string) (domain.Student, error) {
	cd, name = strings.TrimSpace(cd), strings.TrimSpace(name)
	if err := validateStudent(cd, name, email, true); err != nil {
		return domain.Student{}, err
	}
	id, err := s.Accounts.CreateStudentAccount(ctx, email)
	if errors.Is(err, domain.ErrEmailTaken) {
		return domain.Student{}, conflict(domain.MsgEmailTaken)
	}
	if err != nil {
		return domain.Student{}, err
	}
	st := domain.Student{ID: id, Cd: cd, Name: name, Email: email}
	if err := s.Students.CreateStudent(ctx, st); err != nil {
		if delErr := s.Accounts.DeleteAccount(ctx, id); delErr != nil {
			// 補償に失敗。運用者への通知は B6 で足す。ここでは元のエラーを返す。
			err = errors.Join(err, delErr)
		}
		if errors.Is(err, repository.ErrDuplicateStudent) {
			return domain.Student{}, conflict(domain.MsgStudentCdTaken)
		}
		return domain.Student{}, err
	}
	return st, nil
}

// Update は氏名とメールアドレスを更新する。メールは先に Cognito、続けて DB。DB が失敗したら戻す（BE-001）。
func (s Students) Update(ctx context.Context, id, name, email string) (domain.Student, error) {
	name = strings.TrimSpace(name)
	if err := validateStudent("", name, email, false); err != nil {
		return domain.Student{}, err
	}
	cur, err := s.Students.GetStudent(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.Student{}, ErrNotFound
	}
	if err != nil {
		return domain.Student{}, err
	}
	changed := cur.Email != email
	if changed {
		if err := s.Accounts.UpdateEmail(ctx, id, email); errors.Is(err, domain.ErrEmailTaken) {
			return domain.Student{}, conflict(domain.MsgEmailTaken)
		} else if err != nil {
			return domain.Student{}, err
		}
	}
	upd, err := s.Students.UpdateStudent(ctx, id, name, email)
	if err != nil {
		if changed {
			err = errors.Join(err, s.Accounts.UpdateEmail(ctx, id, cur.Email))
		}
		return domain.Student{}, err
	}
	return upd, nil
}

func (s Students) ResendInvitation(ctx context.Context, id string) error {
	if _, err := s.Students.GetStudent(ctx, id); errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return s.Accounts.ResendInvitation(ctx, id)
}

func (s Students) RegisterCard(ctx context.Context, studentID, cardUID string) error {
	cardUID = strings.TrimSpace(cardUID)
	if cardUID == "" {
		return invalid("学生証を読み取ってください")
	}
	if _, err := s.Students.GetStudent(ctx, studentID); errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if err := s.Cards.RegisterCard(ctx, studentID, cardUID); errors.Is(err, repository.ErrCardTaken) {
		return conflict(domain.MsgCardDuplicate)
	} else if err != nil {
		return err
	}
	return nil
}

func (s Students) InvalidateCard(ctx context.Context, studentID string) error {
	if _, err := s.Students.GetStudent(ctx, studentID); errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if err := s.Cards.InvalidateCards(ctx, studentID, s.Clock.Now()); errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return nil
}
