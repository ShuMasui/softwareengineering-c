package domain

import (
	"fmt"
	"strings"
)

// MessageID はメッセージ台帳のID。台帳: docs/engineering/catalog/messages.md
type MessageID string

const (
	MsgTouchAccepted        MessageID = "A_S0001_I000001"
	MsgTouchAlreadyReported MessageID = "A_S0001_I000002"
	MsgTouchReadFailed      MessageID = "A_S0001_W000001"
	MsgTouchUnregistered    MessageID = "A_S0001_E000001"
	MsgTouchNotEnrolled     MessageID = "A_S0001_E000002"
	MsgTouchClosed          MessageID = "A_S0001_E000003"
	MsgFixReasonRequired    MessageID = "A_S0004_E000001"
	MsgFixConflict          MessageID = "A_S0004_E000002"
	MsgCardDuplicate        MessageID = "A_S0005_E000001"
	MsgRosterRowError       MessageID = "A_F0001_E000001"
	MsgExportEmpty          MessageID = "A_F0002_W000001"
	MsgForbidden            MessageID = "SYSCOMMON_E000101"

	// 以下は提出版にない追加（BE-005。台帳 messages.md にも追加済み）。
	MsgInvalidInput   MessageID = "SYSCOMMON_E000102"
	MsgStudentCdTaken MessageID = "A_S0005_E000002"
	MsgEmailTaken     MessageID = "A_S0005_E000003"
	MsgSessionStarted MessageID = "A_S0006_E000001"

	// 台帳に未登録の仮のメッセージ（BE-008。承認後に台帳へ足す）。
	MsgCannotStart  MessageID = "A_S0001_E000004"
	MsgNotReceiving MessageID = "A_S0001_E000005"
)

var messageTexts = map[MessageID]string{
	MsgTouchAccepted:        "{0}さん　{1}",
	MsgTouchAlreadyReported: "{0}さんは申告済みです",
	MsgTouchReadFailed:      "読み取れませんでした。もう一度かざしてください",
	MsgTouchUnregistered:    "登録されていない学生証です。担当の先生に申し出てください",
	MsgTouchNotEnrolled:     "この授業の受講学生ではありません",
	MsgTouchClosed:          "受付が終了しています",
	MsgFixReasonRequired:    "修正理由を入力してください",
	MsgFixConflict:          "他の人が先に更新しました。画面を開き直してください",
	MsgCardDuplicate:        "この学生証は別の学生に登録済みです",
	MsgRosterRowError:       "名簿の{0}行目：{1}",
	MsgExportEmpty:          "書き出す出欠記録がありません",
	MsgForbidden:            "この画面を表示する権限がありません",
	MsgInvalidInput:         "入力内容に誤りがあります：{0}",
	MsgStudentCdTaken:       "この学籍番号は登録済みです",
	MsgEmailTaken:           "このメールアドレスは別の利用者が使っています",
	MsgSessionStarted:       "受付を開始した授業回は変更できません",
	MsgCannotStart:          "受付を開始できません。開始30分前から終了前までの、休講でない授業回だけ開始できます",
	MsgNotReceiving:         "受付中の授業回ではありません",
}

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
