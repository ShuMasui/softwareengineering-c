package service

import (
	"errors"
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

// AppError は業務上のエラー。HTTP の状態とメッセージ台帳のIDを持つ。
type AppError struct {
	Status int
	ID     domain.MessageID
	Args   []any
}

func (e *AppError) Error() string { return string(e.ID) + ": " + e.ID.Text(e.Args...) }

func invalid(detail string) error {
	return &AppError{Status: http.StatusUnprocessableEntity, ID: domain.MsgInvalidInput, Args: []any{detail}}
}

func conflict(id domain.MessageID) error { return &AppError{Status: http.StatusConflict, ID: id} }

// ErrNotFound は対象がない（HTTP 404）。
var ErrNotFound = errors.New("not found")

// AsAppError は err が AppError ならそれを返す。
func AsAppError(err error) (*AppError, bool) {
	var e *AppError
	return e, errors.As(err, &e)
}
