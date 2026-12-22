package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

// errorBody は api.yml の Error。未サインインの 401 は messageId なし。
type errorBody struct {
	MessageID string `json:"messageId,omitempty"`
	Message   string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeMessage は台帳のメッセージでエラーを返す。
func writeMessage(w http.ResponseWriter, status int, id domain.MessageID, args ...any) {
	writeJSON(w, status, errorBody{MessageID: string(id), Message: id.Text(args...)})
}

// writeError はエラーを HTTP 応答に変換する。内部のエラー内容は応答に出さない。
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		writeJSON(w, http.StatusUnauthorized, errorBody{})
	case errors.Is(err, service.ErrForbidden):
		writeMessage(w, http.StatusForbidden, domain.MsgForbidden)
	case errors.Is(err, service.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorBody{})
	case isAppError(err):
		e, _ := service.AsAppError(err)
		writeMessage(w, e.Status, e.ID, e.Args...)
	case errors.Is(err, context.Canceled):
		// 利用者が画面を移るなどで接続を切った。障害ではないのでログに出さない（応答は届かない）。
		w.WriteHeader(499)
	default:
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody{})
	}
}

func isAppError(err error) bool { _, ok := service.AsAppError(err); return ok }

// maxBodyBytes はリクエスト本文の上限。
const maxBodyBytes = 1 << 20

// decode は JSON の本文を読む。誤りなら 422 を返して false。
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeMessage(w, http.StatusUnprocessableEntity, domain.MsgInvalidInput, "リクエストの形式が誤りです")
		return false
	}
	return true
}
