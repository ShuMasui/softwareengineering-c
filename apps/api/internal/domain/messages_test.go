package domain_test

import (
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

func TestMessageText(t *testing.T) {
	if got := domain.MsgTouchAccepted.Text("青木 一郎", "出席"); got != "青木 一郎さん　出席" {
		t.Fatal(got)
	}
	if got := domain.MsgRosterRowError.Text(3, "学籍番号がありません"); got != "名簿の3行目：学籍番号がありません" {
		t.Fatal(got)
	}
	if got := domain.MsgForbidden.Text(); got != "この画面を表示する権限がありません" {
		t.Fatal(got)
	}
}
