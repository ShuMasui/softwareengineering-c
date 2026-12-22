// Package auth は認証を1か所に隔離する（ENG-005）。最終フェーズで Cognito 版に差し替える。
package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

var ErrUnauthenticated = errors.New("unauthenticated")

// Principal はサーバが認証情報から決めた本人。リクエストのIDは信用しない。
type Principal struct {
	UserID string
	Role   domain.Role
	Name   string
}

type Provider interface {
	// Authenticate は本人を返す。認証できなければ ErrUnauthenticated。
	Authenticate(r *http.Request) (Principal, error)
}

// DevHeader は AUTH_MODE=dev のときだけ使うヘッダ（N-07）。
const DevHeader = "X-Dev-User"

// Dev は X-Dev-User の user_id で本人になる開発用の認証。本番では使わない。
type Dev struct{ Users repository.UserRepository }

func (d Dev) Authenticate(r *http.Request) (Principal, error) {
	id := r.Header.Get(DevHeader)
	if id == "" {
		return Principal{}, ErrUnauthenticated
	}
	u, err := d.Users.GetUser(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, err
	}
	return Principal{UserID: u.ID, Role: u.Role, Name: u.Name}, nil
}

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
