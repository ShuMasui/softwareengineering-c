package handler_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
)

func TestStudentsAreTeacherOnly(t *testing.T) {
	h := newServer(t)
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/v1/students", ""},
		{"POST", "/api/v1/students", `{"studentCd":"1","studentName":"x","email":"x@example.ac.jp"}`},
		{"PUT", "/api/v1/students/" + seed.StudentA, `{"studentName":"x","email":"x@example.ac.jp"}`},
		{"POST", "/api/v1/students/" + seed.StudentA + "/cards", `{"cardUid":"u"}`},
		{"GET", "/api/v1/periods", ""},
		{"POST", "/api/v1/classes", `{}`},
	} {
		r := do(h, seed.StudentA, c.method, c.path, c.body)
		if r.Code != 403 || r.json(t)["messageId"] != "SYSCOMMON_E000101" {
			t.Errorf("%s %s: 403 のはず: %d %s", c.method, c.path, r.Code, r.Body)
		}
	}
}

func TestCreateStudentAndCards(t *testing.T) {
	h := newServer(t)
	r := do(h, seed.TeacherA, "POST", "/api/v1/students", `{"studentCd":"2401","studentName":"新入生","email":"new@example.ac.jp"}`)
	if r.Code != 201 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	id := r.json(t)["studentId"].(string)

	// 学籍番号の重複・メールの重複は 409
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students", `{"studentCd":"2401","studentName":"別","email":"other@example.ac.jp"}`); r.Code != 409 {
		t.Fatalf("学籍番号の重複: %d %s", r.Code, r.Body)
	}
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students", `{"studentCd":"2402","studentName":"別","email":"new@example.ac.jp"}`); r.Code != 409 {
		t.Fatalf("メールの重複: %d %s", r.Code, r.Body)
	}
	// 入力の誤りは 422
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students", `{"studentCd":"","studentName":"別","email":"z@example.ac.jp"}`); r.Code != 422 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}

	// 氏名とメールの編集。学籍番号は変わらない。
	r = do(h, seed.TeacherA, "PUT", "/api/v1/students/"+id, `{"studentName":"新入生2","email":"new2@example.ac.jp"}`)
	if m := r.json(t); r.Code != 200 || m["studentName"] != "新入生2" || m["studentCd"] != "2401" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := do(h, seed.TeacherA, "PUT", "/api/v1/students/none", `{"studentName":"x","email":"x@example.ac.jp"}`); r.Code != 404 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}

	// 学生証: 登録 → 別の学生は 409（A_S0005_E000001）→ 無効化 → 登録できる。応答にカードIDは出ない。
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students/"+id+"/cards", `{"cardUid":"SECRET-UID"}`); r.Code != 201 || strings.Contains(r.Body, "SECRET") {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	r = do(h, seed.TeacherA, "POST", "/api/v1/students/"+seed.StudentA+"/cards", `{"cardUid":"SECRET-UID"}`)
	if m := r.json(t); r.Code != 409 || m["messageId"] != "A_S0005_E000001" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := do(h, seed.TeacherA, "GET", "/api/v1/students?card=none", ""); strings.Contains(r.Body, id) || strings.Contains(r.Body, "SECRET") {
		t.Fatalf("カード登録済みは出ないはず: %s", r.Body)
	}
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students/"+id+"/cards/invalidate", ""); r.Code != 204 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students/"+seed.StudentA+"/cards", `{"cardUid":"SECRET-UID"}`); r.Code != 201 {
		t.Fatalf("無効化後は登録できるはず: %d %s", r.Code, r.Body)
	}
	if r := do(h, seed.TeacherA, "POST", "/api/v1/students/"+id+"/cards/invalidate", ""); r.Code != 404 {
		t.Fatalf("有効なカードなし: %d", r.Code)
	}
}

func TestPeriods(t *testing.T) {
	h := newServer(t)
	r := do(h, seed.TeacherA, "GET", "/api/v1/periods", "")
	if r.Code != 200 || !strings.Contains(r.Body, `"startTm":"09:00"`) {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
}

func createClass(t *testing.T, h http.Handler, user, start, end string) (string, resp) {
	body := fmt.Sprintf(`{"subjectName":"情報ネットワーク","roomName":"3-105","sessionHours":2,"absenceLimitHours":10,
		"schedule":{"dayDiv":1,"periodSeq":1,"startDt":%q,"endDt":%q}}`, start, end)
	r := do(h, user, "POST", "/api/v1/classes", body)
	if r.Code != 201 {
		return "", r
	}
	return r.json(t)["class"].(map[string]any)["classId"].(string), r
}

func TestClassCreationAndSessions(t *testing.T) {
	h := newServer(t)
	// 2026-11-16（月）〜11-30（月）: 両端を含めて3回
	id, r := createClass(t, h, seed.TeacherC, "2026-11-16", "2026-11-30")
	if r.Code != 201 || r.json(t)["sessionsCreated"].(float64) != 3 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// 登録した教員が担当になり、担当外の教員は見られない
	r = do(h, seed.TeacherC, "GET", "/api/v1/classes/"+id+"/sessions", "")
	sessions := r.json(t)["sessions"].([]any)
	if r.Code != 200 || len(sessions) != 3 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	first := sessions[0].(map[string]any)
	if first["startDatetime"] != "2026-11-16T09:00:00+09:00" || first["endDatetime"] != "2026-11-16T10:30:00+09:00" ||
		first["sessionDiv"].(float64) != 1 || first["receptionStatus"].(float64) != 0 {
		t.Fatalf("%v", first)
	}
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/v1/classes/" + id, ""},
		{"PUT", "/api/v1/classes/" + id, `{"subjectName":"x","roomName":"y","sessionHours":2,"absenceLimitHours":10}`},
		{"GET", "/api/v1/classes/" + id + "/sessions", ""},
		{"POST", "/api/v1/classes/" + id + "/sessions", `{"startDatetime":"2026-12-01T09:00:00+09:00","endDatetime":"2026-12-01T10:30:00+09:00"}`},
		{"PUT", "/api/v1/sessions/" + first["sessionId"].(string), `{"startDatetime":"2026-11-16T09:00:00+09:00","endDatetime":"2026-11-16T10:30:00+09:00","sessionDiv":9}`},
	} {
		if r := do(h, seed.TeacherA, c.method, c.path, c.body); r.Code != 403 {
			t.Errorf("担当外の教員 %s %s: 403 のはず: %d", c.method, c.path, r.Code)
		}
	}

	// 休講にする。授業回の一覧に反映される。
	sid := first["sessionId"].(string)
	r = do(h, seed.TeacherC, "PUT", "/api/v1/sessions/"+sid, `{"startDatetime":"2026-11-16T09:00:00+09:00","endDatetime":"2026-11-16T10:30:00+09:00","sessionDiv":9}`)
	if r.Code != 200 || r.json(t)["sessionDiv"].(float64) != 9 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// 補講は別IDの授業回（区分2）。UTC で送っても日本時間にそろう。
	r = do(h, seed.TeacherC, "POST", "/api/v1/classes/"+id+"/sessions", `{"startDatetime":"2026-12-01T00:00:00Z","endDatetime":"2026-12-01T01:30:00Z"}`)
	m := r.json(t)
	if r.Code != 201 || m["sessionDiv"].(float64) != 2 || m["startDatetime"] != "2026-12-01T09:00:00+09:00" || m["sessionId"] == sid {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := do(h, seed.TeacherC, "GET", "/api/v1/classes/"+id+"/sessions", ""); len(r.json(t)["sessions"].([]any)) != 4 {
		t.Fatalf("補講を含め4件のはず: %s", r.Body)
	}
	// 授業の編集
	r = do(h, seed.TeacherC, "PUT", "/api/v1/classes/"+id, `{"subjectName":"改名","roomName":"4-101","sessionHours":2,"absenceLimitHours":12}`)
	if r.Code != 200 || r.json(t)["subjectName"] != "改名" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// 終了が開始以前は 422
	if r := do(h, seed.TeacherC, "POST", "/api/v1/classes/"+id+"/sessions", `{"startDatetime":"2026-12-02T10:00:00+09:00","endDatetime":"2026-12-02T09:00:00+09:00"}`); r.Code != 422 {
		t.Fatalf("%d", r.Code)
	}
}

func TestClassCreationValidation(t *testing.T) {
	h := newServer(t)
	bad := []struct{ name, body string }{
		{"期間が逆", `{"subjectName":"a","roomName":"b","sessionHours":2,"absenceLimitHours":10,"schedule":{"dayDiv":1,"periodSeq":1,"startDt":"2026-12-01","endDt":"2026-11-01"}}`},
		{"該当曜日なし", `{"subjectName":"a","roomName":"b","sessionHours":2,"absenceLimitHours":10,"schedule":{"dayDiv":2,"periodSeq":1,"startDt":"2026-11-16","endDt":"2026-11-16"}}`},
		{"時限なし", `{"subjectName":"a","roomName":"b","sessionHours":2,"absenceLimitHours":10,"schedule":{"dayDiv":1,"periodSeq":9,"startDt":"2026-11-16","endDt":"2026-11-30"}}`},
		{"科目名なし", `{"subjectName":" ","roomName":"b","sessionHours":2,"absenceLimitHours":10,"schedule":{"dayDiv":1,"periodSeq":1,"startDt":"2026-11-16","endDt":"2026-11-30"}}`},
		{"授業回が多すぎる", `{"subjectName":"a","roomName":"b","sessionHours":2,"absenceLimitHours":10,"schedule":{"dayDiv":1,"periodSeq":1,"startDt":"2026-01-05","endDt":"2028-12-31"}}`},
		{"JSONでない", `{`},
	}
	for _, c := range bad {
		if r := do(h, seed.TeacherA, "POST", "/api/v1/classes", c.body); r.Code != 422 {
			t.Errorf("%s: 422 のはず: %d %s", c.name, r.Code, r.Body)
		}
	}
	// 60回ちょうどは作れる（月曜 2026-01-05 から 60週）
	if id, r := createClass(t, h, seed.TeacherA, "2026-01-05", "2027-02-22"); id == "" {
		t.Fatalf("60回は作れるはず: %d %s", r.Code, r.Body)
	}
}
