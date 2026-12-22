package handler_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
)

// 受付の一連の流れ: 一覧 → 開始 → タッチ（成功・申告済み・未登録）→ 締切。結果は常に HTTP 200。
func TestReceptionFlowOverHTTP(t *testing.T) {
	// 2026-11-16（月）08:50。1コマ 09:00-10:30 の授業回を作る。
	now := time.Date(2026, 11, 16, 8, 50, 0, 0, clock.JST)
	h, st := newServerAt(t, clock.Fixed{T: now})
	classID, r := createClass(t, h, seed.TeacherC, "2026-11-16", "2026-11-16")
	if classID == "" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	for _, id := range []string{seed.StudentA, seed.StudentB} {
		if err := st.Enroll(ctx(), classID, id); err != nil {
			t.Fatal(err)
		}
	}
	do(h, seed.TeacherA, "POST", "/api/v1/students/"+seed.StudentA+"/cards", `{"cardUid":"UID-A"}`)

	// 一覧: 開始30分前から出る。担当外の教員には出ない。
	r = do(h, seed.TeacherC, "GET", "/api/v1/reception/sessions", "")
	list := r.json(t)["sessions"].([]any)
	if r.Code != 200 || len(list) != 1 || r.json(t)["serverTime"] != "2026-11-16T08:50:00+09:00" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	sid := list[0].(map[string]any)["sessionId"].(string)
	if r := do(h, seed.TeacherA, "GET", "/api/v1/reception/sessions", ""); len(r.json(t)["sessions"].([]any)) != 0 {
		t.Fatalf("担当外には出ない: %s", r.Body)
	}
	if r := do(h, seed.StudentA, "GET", "/api/v1/reception/sessions", ""); r.Code != 403 {
		t.Fatalf("学生は 403: %d", r.Code)
	}

	// 担当外は開始できない。担当は開始してトークンを得る。
	if r := do(h, seed.TeacherA, "POST", "/api/v1/reception/sessions/"+sid+"/start", ""); r.Code != 403 {
		t.Fatalf("%d", r.Code)
	}
	r = do(h, seed.TeacherC, "POST", "/api/v1/reception/sessions/"+sid+"/start", "")
	tok, _ := r.json(t)["receptionToken"].(string)
	if r.Code != 200 || tok == "" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}

	touch := func(user, token, uid string) resp {
		return doWith(h, user, "POST", "/api/v1/reception/touches", fmt.Sprintf(`{"sessionId":%q,"cardUid":%q}`, sid, uid),
			map[string]string{"X-Reception-Token": token})
	}
	// トークンがなければ 403。
	if r := touch(seed.TeacherC, "", "UID-A"); r.Code != 403 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	r = touch(seed.TeacherC, tok, "UID-A")
	m := r.json(t)
	if r.Code != 200 || m["resultDiv"].(float64) != 1 || m["messageId"] != "A_S0001_I000001" || m["attendanceStatus"].(float64) != 10 ||
		m["message"] != "学生Aさん　出席" || m["touchedCount"].(float64) != 1 || m["enrolledCount"].(float64) != 2 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// 申告済み・未登録も HTTP 200。カードIDは応答に出ない。
	r = touch(seed.TeacherC, tok, "UID-A")
	if m := r.json(t); r.Code != 200 || m["resultDiv"].(float64) != 2 || m["messageId"] != "A_S0001_I000002" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	r = touch(seed.TeacherC, tok, "UID-NOBODY")
	if m := r.json(t); r.Code != 200 || m["resultDiv"].(float64) != 8 || m["messageId"] != "A_S0001_E000001" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if strings.Contains(r.Body, "UID-") {
		t.Fatalf("カードIDを返さない: %s", r.Body)
	}

	// 締切: 記録のない学生B が欠課（自動）になる。
	r = do(h, seed.TeacherC, "POST", "/api/v1/reception/sessions/"+sid+"/stop", "")
	if m := r.json(t); r.Code != 200 || m["touchedCount"].(float64) != 1 || m["enrolledCount"].(float64) != 2 || m["autoAbsentCount"].(float64) != 1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	r = touch(seed.TeacherC, tok, "UID-A")
	if m := r.json(t); r.Code != 200 || m["resultDiv"].(float64) != 9 || m["messageId"] != "A_S0001_E000003" {
		t.Fatalf("締切後は 9: %d %s", r.Code, r.Body)
	}
}
