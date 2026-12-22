package domain

import (
	"fmt"
	"strings"
)

// MessageID はメッセージ台帳のID。台帳: docs/engineering/catalog/messages.md
// ID と文言の本体は catalog_gen.go（tools/catalogen が台帳から作る）。ここの名前は、呼び出し側が読みやすいための別名。
type MessageID string

const (
	MsgTouchAccepted        = MsgA_S0001_I000001
	MsgTouchAlreadyReported = MsgA_S0001_I000002
	MsgTouchReadFailed      = MsgA_S0001_W000001
	MsgTouchUnregistered    = MsgA_S0001_E000001
	MsgTouchNotEnrolled     = MsgA_S0001_E000002
	MsgTouchClosed          = MsgA_S0001_E000003
	MsgFixReasonRequired    = MsgA_S0004_E000001
	MsgFixConflict          = MsgA_S0004_E000002
	MsgCardDuplicate        = MsgA_S0005_E000001
	MsgRosterRowError       = MsgA_F0001_E000001
	MsgExportEmpty          = MsgA_F0002_W000001
	MsgForbidden            = MsgSYSCOMMON_E000101

	// 以下は提出版にない追加（BE-005。台帳 messages.md にも追加済み）。
	MsgInvalidInput   = MsgSYSCOMMON_E000102
	MsgStudentCdTaken = MsgA_S0005_E000002
	MsgEmailTaken     = MsgA_S0005_E000003
	MsgSessionStarted = MsgA_S0006_E000001

	// 受付開始・終了の追加分（BE-008。台帳 messages.md に追加済み）。
	MsgCannotStart  = MsgA_S0001_E000004
	MsgNotReceiving = MsgA_S0001_E000005
)

// Text は {0} {1} を args で置き換えた文言を返す。未登録のIDは ID をそのまま返す。
func (id MessageID) Text(args ...any) string {
	text, ok := messageTexts[id]
	if !ok {
		return string(id)
	}
	for i, a := range args {
		text = strings.ReplaceAll(text, fmt.Sprintf("{%d}", i), fmt.Sprint(a))
	}
	return text
}
