package token_test

import (
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/token"
)

func TestVerify(t *testing.T) {
	s := token.Signer{Secret: []byte("k")}
	now := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	tok := s.Issue("sess-1", now.Add(time.Hour))
	if err := s.Verify(tok, "sess-1", now); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		tok, sess string
		at        time.Time
	}{
		"別の授業回": {tok, "sess-2", now},
		"期限切れ":  {tok, "sess-1", now.Add(time.Hour)},
		"改ざん":   {tok + "x", "sess-1", now},
		"別の鍵":   {token.Signer{Secret: []byte("other")}.Issue("sess-1", now.Add(time.Hour)), "sess-1", now},
		"空":     {"", "sess-1", now},
		"区切りなし": {"abc", "sess-1", now},
	} {
		if err := s.Verify(c.tok, c.sess, c.at); err == nil {
			t.Errorf("%s: 拒否のはず", name)
		}
	}
}
