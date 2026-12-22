// Package token は受付トークン。授業回IDと期限を HMAC で署名し、保存せず検証だけで確かめる。
package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

var ErrInvalid = errors.New("invalid reception token")

type Signer struct{ Secret []byte }

var enc = base64.RawURLEncoding

func (s Signer) sign(payload string) []byte {
	m := hmac.New(sha256.New, s.Secret)
	m.Write([]byte(payload))
	return m.Sum(nil)
}

// Issue は授業回IDと期限（exp）を入れたトークンを返す。
func (s Signer) Issue(sessionID string, exp time.Time) string {
	payload := sessionID + "|" + strconv.FormatInt(exp.Unix(), 10)
	return enc.EncodeToString([]byte(payload)) + "." + enc.EncodeToString(s.sign(payload))
}

// Verify は署名・授業回ID・期限を確かめる。
func (s Signer) Verify(tok, sessionID string, now time.Time) error {
	p, sig, ok := strings.Cut(tok, ".")
	if !ok {
		return ErrInvalid
	}
	raw, err1 := enc.DecodeString(p)
	got, err2 := enc.DecodeString(sig)
	if err1 != nil || err2 != nil || !hmac.Equal(got, s.sign(string(raw))) {
		return ErrInvalid
	}
	id, expStr, ok := strings.Cut(string(raw), "|")
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if !ok || err != nil || id != sessionID || !now.Before(time.Unix(exp, 0)) {
		return ErrInvalid
	}
	return nil
}
