package handler_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
)

// b4Env は Class1（1回2時間、上限8時間。教員A・B担当）に、学生A・Bが受講し、授業回が5つある状態。
// 時計は 2026-12-01 12:00。授業回1〜4は過去、5は今日 09:00-10:30 で受付未開始（未実施）。
type b4Env struct {
	h        http.Handler
	st       *dynamo.Store
	sessions []string
}

func newB4Env(t *testing.T) *b4Env {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, clock.JST)
	h, st := newServerAt(t, clock.Fixed{T: now})
	for _, id := range []string{seed.StudentA, seed.StudentB} {
		if err := st.Enroll(ctx(), seed.Class1, id); err != nil {
			t.Fatal(err)
		}
	}
	if r := do(h, seed.TeacherA, "PUT", "/api/v1/classes/"+seed.Class1,
		`{"subjectName":"データベース","roomName":"3-201","sessionHours":2,"absenceLimitHours":8}`); r.Code != 200 {
		t.Fatal(r.Body)
	}
	e := &b4Env{h: h, st: st}
	for i, day := range []string{"2026-11-02", "2026-11-09", "2026-11-16", "2026-11-23", "2026-12-01"} {
		id := fmt.Sprintf("sess-%d", i+1)
		start := day + "T09:00:00+09:00"
		if err := st.CreateSession(ctx(), domain.Session{ID: id, ClassID: seed.Class1, Start: start, End: day + "T10:30:00+09:00",
			Div: domain.SessionRegular}); err != nil {
			t.Fatal(err)
		}
		e.sessions = append(e.sessions, id)
	}
	return e
}

func (e *b4Env) fix(user string, session int, student string, status int, version int, reason string) resp {
	return do(e.h, user, "PUT", fmt.Sprintf("/api/v1/sessions/%s/attendances/%s", e.sessions[session], student),
		fmt.Sprintf(`{"attendanceStatus":%d,"reason":%q,"version":%d}`, status, reason, version))
}

func (e *b4Env) studentHours(t *testing.T, user string) (hours, remaining float64) {
	r := do(e.h, user, "GET", "/api/v1/student/classes", "")
	list := r.json(t)["classes"].([]any)
	if r.Code != 200 || len(list) != 1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	c := list[0].(map[string]any)
	return c["absenceHours"].(float64), c["remainingHours"].(float64)
}

func (e *b4Env) teacherRow(t *testing.T, student string) map[string]any {
	r := do(e.h, seed.TeacherA, "GET", "/api/v1/classes/"+seed.Class1+"/absence-summary", "")
	for _, x := range r.json(t)["rows"].([]any) {
		if row := x.(map[string]any); row["studentId"] == student {
			return row
		}
	}
	t.Fatalf("学生がいない: %s", r.Body)
	return nil
}

// 結合試験の例: 遅刻3回＋欠課1回で欠課3時間・残り5。公欠に変えると1時間・残り7。学生・教員で値が一致する。
func TestIntegrationScenario(t *testing.T) {
	e := newB4Env(t)
	for i := 0; i < 3; i++ {
		if r := e.fix(seed.TeacherA, i, seed.StudentA, 20, 0, "遅刻"); r.Code != 200 {
			t.Fatalf("%d %s", r.Code, r.Body)
		}
	}
	if r := e.fix(seed.TeacherA, 3, seed.StudentA, 40, 0, "欠課"); r.Code != 200 {
		t.Fatal(r.Body)
	}
	// 5回目は未実施（出欠なし）。値は変わらない。
	hours, remaining := e.studentHours(t, seed.StudentA)
	row := e.teacherRow(t, seed.StudentA)
	if hours != 3 || remaining != 5 || row["absenceHours"] != hours || row["remainingHours"] != remaining ||
		row["absentCount"].(float64) != 1 || row["lateCount"].(float64) != 3 {
		t.Fatalf("学生 %v/%v 教員 %v", hours, remaining, row)
	}
	// 別の学生Bの集計は0時間（出欠がなくても出る）。他人の値は混ざらない。
	if h, rem := e.studentHours(t, seed.StudentB); h != 0 || rem != 8 {
		t.Fatalf("学生B %v/%v", h, rem)
	}
	if row := e.teacherRow(t, seed.StudentB); row["absenceHours"].(float64) != 0 {
		t.Fatalf("%v", row)
	}

	// 欠課を公欠に変更 → 欠課時数は 遅刻3回÷3 = 1。残り7。
	r := e.fix(seed.TeacherA, 3, seed.StudentA, 50, 1, "公欠届を確認")
	if r.Code != 200 || r.json(t)["version"].(float64) != 2 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if hours, remaining = e.studentHours(t, seed.StudentA); hours != 1 || remaining != 7 {
		t.Fatalf("%v/%v", hours, remaining)
	}
	// 別の教員が古い版（1）で修正 → 409（A_S0004_E000002）。履歴は増えない。
	r = e.fix(seed.TeacherB, 3, seed.StudentA, 10, 1, "古い画面から")
	if m := r.json(t); r.Code != 409 || m["messageId"] != "A_S0004_E000002" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	hr := do(e.h, seed.TeacherB, "GET", fmt.Sprintf("/api/v1/sessions/%s/attendances/%s/history", e.sessions[3], seed.StudentA), "")
	hist := hr.json(t)["histories"].([]any)
	if hr.Code != 200 || len(hist) != 2 {
		t.Fatalf("履歴は成功した2件だけ: %s", hr.Body)
	}
	first, second := hist[0].(map[string]any), hist[1].(map[string]any)
	if first["beforeStatus"] != nil || first["afterStatus"].(float64) != 40 || second["beforeStatus"].(float64) != 40 ||
		second["afterStatus"].(float64) != 50 || second["reason"] != "公欠届を確認" || second["teacherName"] != "教員A" {
		t.Fatalf("%s", hr.Body)
	}
}

func TestFixValidation(t *testing.T) {
	e := newB4Env(t)
	for name, c := range map[string]struct {
		user    string
		session int
		student string
		status  int
		version int
		reason  string
		code    int
		msgID   string
	}{
		"理由が空":      {seed.TeacherA, 0, seed.StudentA, 10, 0, "", 422, "A_S0004_E000001"},
		"空白だけの理由":   {seed.TeacherA, 0, seed.StudentA, 10, 0, "  　", 422, "A_S0004_E000001"},
		"区分が誤り":     {seed.TeacherA, 0, seed.StudentA, 99, 0, "x", 422, "SYSCOMMON_E000102"},
		"出欠なしで版が1":  {seed.TeacherA, 0, seed.StudentA, 10, 1, "x", 409, "A_S0004_E000002"},
		"担当外":       {seed.TeacherC, 0, seed.StudentA, 10, 0, "x", 403, "SYSCOMMON_E000101"},
		"学生":        {seed.StudentA, 0, seed.StudentA, 10, 0, "x", 403, "SYSCOMMON_E000101"},
		"受講していない学生": {seed.TeacherA, 0, "unknown-student", 10, 0, "x", 404, ""},
	} {
		r := e.fix(c.user, c.session, c.student, c.status, c.version, c.reason)
		if r.Code != c.code || (c.msgID != "" && r.json(t)["messageId"] != c.msgID) {
			t.Errorf("%s: %d %s", name, r.Code, r.Body)
		}
	}
	// 休講の回には出欠を作れない
	if _, err := e.st.UpdateSession(ctx(), domain.Session{ID: e.sessions[0], Start: "2026-11-02T09:00:00+09:00", End: "2026-11-02T10:30:00+09:00", Div: domain.SessionCancelled}); err != nil {
		t.Fatal(err)
	}
	if r := e.fix(seed.TeacherA, 0, seed.StudentA, 10, 0, "x"); r.Code != 422 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// 失敗したリクエストは出欠も履歴も作らない
	if atts, _ := e.st.ListAttendances(ctx(), e.sessions[0]); len(atts) != 0 {
		t.Fatalf("出欠が作られた: %+v", atts)
	}
}

// 教員2人が同じ版を同時に修正すると、片方だけ成功し、履歴は成功分の1件だけ。
func TestConcurrentFixOnlyOneWins(t *testing.T) {
	e := newB4Env(t)
	if r := e.fix(seed.TeacherA, 0, seed.StudentA, 10, 0, "出席"); r.Code != 200 {
		t.Fatal(r.Body)
	}
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, user := range []string{seed.TeacherA, seed.TeacherB} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = e.fix(user, 0, seed.StudentA, 20+10*i, 1, "同時修正").Code
		}()
	}
	wg.Wait()
	if !(codes[0] == 200 && codes[1] == 409 || codes[0] == 409 && codes[1] == 200) {
		t.Fatalf("片方だけ成功のはず: %v", codes)
	}
	// 初回の作成（履歴1件）と、成功した1件の修正で、履歴は合計2件。
	r := do(e.h, seed.TeacherA, "GET", fmt.Sprintf("/api/v1/sessions/%s/attendances/%s/history", e.sessions[0], seed.StudentA), "")
	if n := len(r.json(t)["histories"].([]any)); n != 2 {
		t.Fatalf("履歴 %d件: %s", n, r.Body)
	}
}

func TestSessionAttendanceListIncludesNotTouched(t *testing.T) {
	e := newB4Env(t)
	e.fix(seed.TeacherA, 0, seed.StudentA, 10, 0, "出席")
	r := do(e.h, seed.TeacherB, "GET", "/api/v1/sessions/"+e.sessions[0]+"/attendances", "")
	m := r.json(t)
	rows := m["attendances"].([]any)
	if r.Code != 200 || len(rows) != 2 || m["enrolledCount"].(float64) != 2 || m["subjectName"] != "データベース" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	a, b := rows[0].(map[string]any), rows[1].(map[string]any) // 学籍番号順: 2301, 2302
	if a["studentCd"] != "2301" || a["attendanceStatus"].(float64) != 10 || a["version"].(float64) != 1 {
		t.Fatalf("%v", a)
	}
	if b["attendanceStatus"] != nil || b["version"].(float64) != 0 || b["touchDatetime"] != nil {
		t.Fatalf("未申告は null・版0: %v", b)
	}
	if r := do(e.h, seed.TeacherC, "GET", "/api/v1/sessions/"+e.sessions[0]+"/attendances", ""); r.Code != 403 {
		t.Fatalf("担当外: %d", r.Code)
	}
	if r := do(e.h, seed.StudentA, "GET", "/api/v1/sessions/"+e.sessions[0]+"/attendances", ""); r.Code != 403 {
		t.Fatalf("学生: %d", r.Code)
	}
}

func TestStudentViews(t *testing.T) {
	e := newB4Env(t)
	e.fix(seed.TeacherA, 0, seed.StudentA, 20, 0, "遅刻")
	// 他の授業は受講していないので 404。学生には教員用の画面を出さない（403）。
	r := do(e.h, seed.StudentA, "GET", "/api/v1/student/classes/"+seed.Class1+"/attendances", "")
	m := r.json(t)
	rows := m["attendances"].([]any)
	// 開始を過ぎた授業回は4つ（12-01 09:00 も過ぎている）。未申告は null。
	if r.Code != 200 || len(rows) != 5 || m["summary"].(map[string]any)["classId"] != seed.Class1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	first := rows[0].(map[string]any)
	if first["date"] != "2026-11-02" || first["attendanceStatus"].(float64) != 20 || rows[1].(map[string]any)["attendanceStatus"] != nil {
		t.Fatalf("%v", rows[:2])
	}
	if r := do(e.h, seed.StudentA, "GET", "/api/v1/student/classes/unknown-class/attendances", ""); r.Code != 404 {
		t.Fatalf("%d", r.Code)
	}
	for _, path := range []string{"/api/v1/teacher/classes", "/api/v1/teacher/sessions/today", "/api/v1/classes/" + seed.Class1 + "/absence-summary"} {
		if r := do(e.h, seed.StudentA, "GET", path, ""); r.Code != 403 {
			t.Errorf("%s: %d", path, r.Code)
		}
	}
	// 教員は学生用の API を使えない。
	if r := do(e.h, seed.TeacherA, "GET", "/api/v1/student/classes", ""); r.Code != 403 {
		t.Fatalf("%d", r.Code)
	}
}

func TestTeacherHomeAndNotConducted(t *testing.T) {
	e := newB4Env(t)
	r := do(e.h, seed.TeacherB, "GET", "/api/v1/teacher/classes", "")
	if cs := r.json(t)["classes"].([]any); r.Code != 200 || len(cs) != 1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if r := do(e.h, seed.TeacherC, "GET", "/api/v1/teacher/classes", ""); len(r.json(t)["classes"].([]any)) != 0 {
		t.Fatalf("担当外には出ない: %s", r.Body)
	}
	// 今日（2026-12-01）の授業回は、受付を開始しないまま終了しているので「未実施」。
	r = do(e.h, seed.TeacherA, "GET", "/api/v1/teacher/sessions/today", "")
	list := r.json(t)["sessions"].([]any)
	if r.Code != 200 || len(list) != 1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if s := list[0].(map[string]any); s["notConducted"] != true || s["enrolledCount"].(float64) != 2 || s["touchedCount"].(float64) != 0 {
		t.Fatalf("%v", s)
	}
	// 未実施でも欠課は補わない。
	if h, _ := e.studentHours(t, seed.StudentA); h != 0 {
		t.Fatalf("未実施は欠課0: %v", h)
	}
}
