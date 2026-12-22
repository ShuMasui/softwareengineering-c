package service

import "context"

// AccountProvisioner はログインアカウント（Cognito）の作成。本番は Cognito、開発中は仮実装（ENG-009）。
type AccountProvisioner interface {
	// CreateStudentAccount はアカウントを作って招待を送り、user_id を返す。
	CreateStudentAccount(ctx context.Context, email string) (string, error)
	DeleteAccount(ctx context.Context, userID string) error
	UpdateEmail(ctx context.Context, userID, email string) error
	ResendInvitation(ctx context.Context, userID string) error
}
