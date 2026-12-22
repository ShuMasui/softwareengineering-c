package handler_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
	"github.com/xuri/excelize/v2"
)

func upload(h http.Handler, user, classID, mode string, file []byte) resp {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "roster")
	fw.Write(file)
	mw.Close()
	req := httptest.NewRequest("POST", "/api/v1/classes/"+classID+"/enrollments/import?mode="+mode, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set(auth.DevHeader, user)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return resp{rec.Code, rec.Body.String()}
}

func hasStudent(t *testing.T, h http.Handler, cd string) bool {
	return strings.Contains(do(h, seed.TeacherA, "GET", "/api/v1/students", "").Body, `"studentCd":"`+cd+`"`)
}

const rosterOK = "学籍番号,氏名,メールアドレス\n2301,,\n2302\n2501,新入生,new501@example.ac.jp\n\n"

func TestRosterPreviewThenCommit(t *testing.T) {
	h := newServer(t)
	classID, _ := createClass(t, h, seed.TeacherC, "2026-11-16", "2026-11-30")

	// preview は保存しない
	r := upload(h, seed.TeacherC, classID, "preview", []byte(rosterOK))
	m := r.json(t)
	rows := m["rows"].([]any)
	if r.Code != 200 || m["canCommit"] != true || len(rows) != 3 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	for i, want := range []string{"existing", "existing", "new"} {
		if rows[i].(map[string]any)["result"] != want {
			t.Fatalf("行%d: %s", i, r.Body)
		}
	}
	if rows[0].(map[string]any)["studentName"] != "学生A" || rows[0].(map[string]any)["row"].(float64) != 2 {
		t.Fatalf("登録済みは学生の氏名を返し、行番号はファイル上の番号: %s", r.Body)
	}
	if hasStudent(t, h, "2501") {
		t.Fatal("preview で学生を作ってはいけない")
	}

	// commit: 受講3人、新規1人（招待）
	r = upload(h, seed.TeacherC, classID, "commit", []byte("\xef\xbb\xbf"+rosterOK)) // BOM つき
	m = r.json(t)
	if r.Code != 200 || m["registeredCount"].(float64) != 3 || m["invitedCount"].(float64) != 1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	if !hasStudent(t, h, "2501") {
		t.Fatal("新規の学生が作られていない")
	}
	if r := do(h, seed.StudentA, "GET", "/api/v1/student/classes", ""); !strings.Contains(r.Body, classID) {
		t.Fatalf("受講に登録されている: %s", r.Body)
	}

	// もう一度取り込んでも、増えない
	m = upload(h, seed.TeacherC, classID, "commit", []byte(rosterOK)).json(t)
	if m["registeredCount"].(float64) != 0 || m["invitedCount"].(float64) != 0 {
		t.Fatalf("再取込は何も増やさない: %v", m)
	}
}

func TestRosterErrorsSaveNothing(t *testing.T) {
	h := newServer(t)
	classID, _ := createClass(t, h, seed.TeacherC, "2026-11-16", "2026-11-30")
	bad := "学籍番号,氏名,メールアドレス\n" +
		"2301,,\n" + // 2行目: 登録済み（正しい）
		",名前だけ,x@example.ac.jp\n" + // 3行目: 学籍番号なし
		"2301,,\n" + // 4行目: 重複
		"2601,氏名なし\n" + // 5行目: メールなし
		"2602,誤り,not-an-email\n" + // 6行目: 形式
		"2603,新規A,dup@example.ac.jp\n" + // 7行目: 正しい
		"2604,新規B,DUP@example.ac.jp\n" // 8行目: メール重複
	for _, mode := range []string{"preview", "commit"} {
		r := upload(h, seed.TeacherC, classID, mode, []byte(bad))
		m := r.json(t)
		if r.Code != 422 || m["canCommit"] != false {
			t.Fatalf("%s: %d %s", mode, r.Code, r.Body)
		}
		var msgs []string
		for _, x := range m["rows"].([]any) {
			row := x.(map[string]any)
			if row["result"] == "error" {
				if row["messageId"] != "A_F0001_E000001" {
					t.Fatalf("台帳のID: %v", row)
				}
				msgs = append(msgs, row["message"].(string))
			}
		}
		if len(msgs) != 5 {
			t.Fatalf("誤りは5行: %v", msgs)
		}
		for i, want := range []string{"名簿の3行目：学籍番号がありません", "名簿の4行目：学籍番号が2行目と重複しています", "名簿の5行目：", "名簿の6行目：メールアドレスの形式", "名簿の8行目：メールアドレスが7行目と重複"} {
			if !strings.HasPrefix(msgs[i], want) {
				t.Errorf("%d: %q", i, msgs[i])
			}
		}
	}
	if hasStudent(t, h, "2603") {
		t.Fatal("誤りがあれば、正しい行も保存しない")
	}
	if r := do(h, seed.StudentA, "GET", "/api/v1/student/classes", ""); strings.Contains(r.Body, classID) {
		t.Fatal("受講も登録しない")
	}
}

func TestRosterXlsx(t *testing.T) {
	h := newServer(t)
	classID, _ := createClass(t, h, seed.TeacherC, "2026-11-16", "2026-11-30")
	f := excelize.NewFile()
	f.SetSheetRow("Sheet1", "A1", &[]any{"学籍番号", "氏名", "メールアドレス"})
	f.SetSheetRow("Sheet1", "A2", &[]any{2301}) // 数値のセル
	f.SetSheetRow("Sheet1", "A3", &[]any{"2701", "xlsx新入生", "x701@example.ac.jp"})
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	r := upload(h, seed.TeacherC, classID, "commit", buf.Bytes())
	m := r.json(t)
	if r.Code != 200 || m["registeredCount"].(float64) != 2 || m["invitedCount"].(float64) != 1 {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	// 壊れたファイル（zip の印だけ）
	if r := upload(h, seed.TeacherC, classID, "preview", []byte("PKxxxx")); r.Code != 422 || !strings.Contains(r.Body, "SYSCOMMON_E000102") {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
}

func TestRosterGuards(t *testing.T) {
	h := newServer(t)
	classID, _ := createClass(t, h, seed.TeacherC, "2026-11-16", "2026-11-30")
	if r := upload(h, seed.TeacherA, classID, "commit", []byte(rosterOK)); r.Code != 403 { // 担当外の教員
		t.Fatalf("担当外: %d %s", r.Code, r.Body)
	}
	if r := upload(h, seed.StudentA, classID, "commit", []byte(rosterOK)); r.Code != 403 {
		t.Fatalf("学生: %d", r.Code)
	}
	if r := upload(h, seed.TeacherC, classID, "later", []byte(rosterOK)); r.Code != 422 {
		t.Fatalf("mode: %d", r.Code)
	}
	for name, body := range map[string]string{"空": "", "見出しだけ": "学籍番号,氏名,メールアドレス\n", "多すぎる": "学籍番号\n" + strings.Repeat("2301\n", 501)} {
		if r := upload(h, seed.TeacherC, classID, "preview", []byte(body)); r.Code != 422 || !strings.Contains(r.Body, "SYSCOMMON_E000102") {
			t.Fatalf("%s: %d %s", name, r.Code, r.Body)
		}
	}
	if do(h, seed.TeacherC, "GET", "/api/v1/students", "").Code != 200 { // 認証済みの教員は通る（念のため）
		t.Fatal("students")
	}
	// ファイルなし
	req := httptest.NewRequest("POST", "/api/v1/classes/"+classID+"/enrollments/import?mode=preview", strings.NewReader("x"))
	req.Header.Set(auth.DevHeader, seed.TeacherC)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 422 {
		t.Fatalf("ファイルなし: %d", rec.Code)
	}
}
