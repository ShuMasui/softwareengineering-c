package auth

import (
	"context"
	"log"
	"sync"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
)

// DevAccounts は Cognito をつなぐ前の仮のアカウント作成（ENG-005）。メールは送らない。
type DevAccounts struct {
	IDs idgen.Generator

	mu     sync.Mutex
	emails map[string]string // email -> user_id
}

func NewDevAccounts(ids idgen.Generator) *DevAccounts {
	return &DevAccounts{IDs: ids, emails: map[string]string{}}
}

func (d *DevAccounts) CreateStudentAccount(_ context.Context, email string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.emails[email]; ok {
		return "", domain.ErrEmailTaken
	}
	id := d.IDs.NewV7()
	d.emails[email] = id
	log.Printf("[dev] アカウントを作成（招待メールは送りません）: %s", id)
	return id, nil
}

func (d *DevAccounts) DeleteAccount(_ context.Context, userID string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for e, id := range d.emails {
		if id == userID {
			delete(d.emails, e)
		}
	}
	return nil
}

func (d *DevAccounts) UpdateEmail(_ context.Context, userID, email string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if id, ok := d.emails[email]; ok && id != userID {
		return domain.ErrEmailTaken
	}
	for e, id := range d.emails {
		if id == userID {
			delete(d.emails, e)
		}
	}
	d.emails[email] = userID
	return nil
}

func (d *DevAccounts) ResendInvitation(_ context.Context, userID string) error {
	log.Printf("[dev] 招待メールを再送（実際には送りません）: %s", userID)
	return nil
}
