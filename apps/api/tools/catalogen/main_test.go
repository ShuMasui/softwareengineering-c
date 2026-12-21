package main

import (
	"strings"
	"testing"
)

const sampleMessages = `| メッセージID | レベル | メッセージ | 場面 | 備考 |
|---|---|---|---|---|
| A_S0001_I000001 | I | {0}さん　{1} | 成功 | |
| SYSCOMMON_E000101 | E | 権限がありません | 権限 | |
| 見出し | x | y | z | |
`

const sampleCodes = `## 出欠区分（attendance_status）

| コード | 名前 | 欠課時数での扱い |
|---|---|---|
| 10 | 出席 | 数えない |
| 40 | 欠課 | 加算 |

## 受付画面の表示

| 結果 | 色 |
|---|---|
| 1 | 無視される |

## ロール（ROLE）

| ロールID | 名前 |
|---|---|
| ROLE0001 | 学生 |
`

func TestParseMessages(t *testing.T) {
	got, err := ParseMessages(sampleMessages)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "A_S0001_I000001" || got[0].Text != "{0}さん　{1}" || got[1].ID != "SYSCOMMON_E000101" {
		t.Fatalf("%+v", got)
	}
}

func TestParseMessagesRejectsDuplicates(t *testing.T) {
	_, err := ParseMessages(sampleMessages + "| A_S0001_I000001 | I | 重複 | x | |\n")
	if err == nil || !strings.Contains(err.Error(), "重複") {
		t.Fatalf("%v", err)
	}
}

func TestParseCodes(t *testing.T) {
	got, err := ParseCodes(sampleCodes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("見出しが（snake_case）の表だけを読む: %+v", got)
	}
	if got[0].Snake != "attendance_status" || len(got[0].Codes) != 2 || got[0].Codes[1].Name != "欠課" {
		t.Fatalf("%+v", got[0])
	}
	if !got[1].IsText || got[1].Codes[0].Value != "ROLE0001" {
		t.Fatalf("%+v", got[1])
	}
}

func TestEmitIsDeterministicAndNamedByID(t *testing.T) {
	msgs, _ := ParseMessages(sampleMessages)
	tables, _ := ParseCodes(sampleCodes)
	a, err := EmitGo(msgs, tables)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := EmitGo(msgs, tables)
	if string(a) != string(b) {
		t.Fatal("同じ入力から違う出力")
	}
	for _, want := range []string{"MsgA_S0001_I000001", "MsgSYSCOMMON_E000101", "AttendanceStatus10", "Role0001"} {
		if !strings.Contains(string(a), want) {
			t.Errorf("Go の出力に %s がない", want)
		}
	}
	if !strings.Contains(string(EmitTS(msgs, tables)), "export type AttendanceStatusCode = 10 | 40") {
		t.Error("TypeScript の型がない")
	}
	if !strings.Contains(string(EmitCS(msgs, tables)), "public const int Code10 = 10;") {
		t.Error("C# の定数がない")
	}
}

func TestPascal(t *testing.T) {
	for in, want := range map[string]string{"attendance_status": "AttendanceStatus", "day_div": "DayDiv", "ROLE": "Role"} {
		if got := Pascal(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}
