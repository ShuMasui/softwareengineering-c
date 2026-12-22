package service_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo/dynamotest"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/seed"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/token"
)

var ctx = context.Background()

var (
	teacher   = auth.Principal{UserID: seed.TeacherA, Role: domain.RoleTeacher}
	outsider  = auth.Principal{UserID: seed.TeacherC, Role: domain.RoleTeacher}
	classTime = time.Date(2026, 11, 16, 9, 0, 0, 0, clock.JST) // 授業の開始 09:00
)

const sessionID = "session-1"

// env は授業 Class1（学生 s1〜s5 が受講、各自に学生証 uid-sN）と、09:00-10:30 の授業回1つ。
type env struct {
	t     *testing.T
	st    *dynamo.Store
	repo  repository.ReceptionRepository
	token string
}

func newEnv(t *testing.T) *env {
	st := dynamotest.NewStore(t)
	if err := seed.Dev(ctx, st); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("s%d", i)
		must(t, st.CreateStudent(ctx, domain.Student{ID: id, Cd: id, Name: "学生" + id, Email: id + "@example.ac.jp"}))
		must(t, st.RegisterCard(ctx, id, "uid-"+id))
		must(t, st.Enroll(ctx, seed.Class1, id))
	}
	must(t, st.CreateSession(ctx, domain.Session{ID: sessionID, ClassID: seed.Class1,
		Start: classTime.Format(domain.DatetimeLayout), End: classTime.Add(90 * time.Minute).Format(domain.DatetimeLayout),
		Div: domain.SessionRegular}))
	return &env{t: t, st: st, repo: st}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

var signer = token.Signer{Secret: []byte("test")}

// at は、時刻を固定したサービス。repo を差し替えて障害を再現できる。
func (e *env) at(now time.Time) service.Reception {
	return service.Reception{Reception: e.repo, Sessions: e.st, Classes: e.st, Students: e.st,
		Authz: service.Authz{Members: e.st}, Tokens: signer, Clock: clock.Fixed{T: now}, IDs: idgen.UUID{}}
}

// start は開始10分前に受付を開始し、トークンを持つ。
func (e *env) start() {
	res, err := e.at(classTime.Add(-10*time.Minute)).Start(ctx, teacher, sessionID)
	must(e.t, err)
	e.token = res.Token
}

func (e *env) touch(now time.Time, uid string) service.TouchResult {
	e.t.Helper()
	r, err := e.at(now).Touch(ctx, teacher, e.token, sessionID, uid)
	must(e.t, err)
	return r
}

// 開始ちょうど・15分ちょうど・その直後（B3 の完了条件）。
func TestTouchJudgementBoundaries(t *testing.T) {
	e := newEnv(t)
	e.start()
	cases := []struct {
		uid    string
		at     time.Time
		status domain.AttendanceStatus
	}{
		{"uid-s1", classTime, domain.AttendancePresent},
		{"uid-s2", classTime.Add(time.Second), domain.AttendanceLate},
		{"uid-s3", classTime.Add(15 * time.Minute), domain.AttendanceLate},
		{"uid-s4", classTime.Add(15*time.Minute + time.Second), domain.AttendanceAbsent},
	}
	for _, c := range cases {
		r := e.touch(c.at, c.uid)
		if r.ResultDiv != domain.ResultAccepted || r.Status != c.status {
			t.Errorf("%s: %+v", c.uid, r)
		}
	}
	r := e.touch(classTime.Add(20*time.Minute), "uid-s5")
	if r.Message != "学生s5さん　欠課" || r.TouchedCount != 5 || r.EnrolledCount != 5 {
		t.Fatalf("%+v", r)
	}
	atts, _ := e.st.ListAttendances(ctx, sessionID)
	if len(atts) != 5 {
		t.Fatalf("%d", len(atts))
	}
	for _, a := range atts {
		if a.InputDiv != domain.InputCard || a.Version != 1 || a.TouchDatetime == "" {
			t.Fatalf("%+v", a)
		}
	}
}

func TestStartWindow(t *testing.T) {
	e := newEnv(t)
	svc := func(now time.Time) error { _, err := e.at(now).Start(ctx, teacher, sessionID); return err }
	var ae *service.AppError
	for name, now := range map[string]time.Time{
		"30分1秒前": classTime.Add(-30*time.Minute - time.Second),
		"終了ちょうど": classTime.Add(90 * time.Minute),
	} {
		if err := svc(now); !errors.As(err, &ae) || ae.Status != 409 {
			t.Errorf("%s: 409 のはず: %v", name, err)
		}
	}
	if err := svc(classTime.Add(-30 * time.Minute)); err != nil { // 30分前ちょうどは開始できる
		t.Fatalf("30分前ちょうど: %v", err)
	}
	// 受付中の再要求は、トークンを発行し直す（受付アプリの再起動）。
	if err := svc(classTime.Add(time.Minute)); err != nil {
		t.Fatalf("再開始: %v", err)
	}
	// 担当外は 403
	if _, err := e.at(classTime).Start(ctx, outsider, sessionID); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("担当外: %v", err)
	}
}

func TestStartRejectsCancelledSession(t *testing.T) {
	e := newEnv(t)
	_, err := e.st.UpdateSession(ctx, domain.Session{ID: sessionID, Start: classTime.Format(domain.DatetimeLayout),
		End: classTime.Add(90 * time.Minute).Format(domain.DatetimeLayout), Div: domain.SessionCancelled})
	must(t, err)
	var ae *service.AppError
	if _, err := e.at(classTime).Start(ctx, teacher, sessionID); !errors.As(err, &ae) || ae.Status != 409 {
		t.Fatalf("休講は開始できない: %v", err)
	}
}

// 受付状態 → 学生証 → 受講 → 申告済み の順に、結果区分 9・8・7・2 を返し、すべてログに残す。
func TestTouchErrorsAreLogged(t *testing.T) {
	e := newEnv(t)
	// 受付を開始する前は 9（トークンは別途発行）
	tok := signer.Issue(sessionID, classTime.Add(2*time.Hour))
	r, err := e.at(classTime).Touch(ctx, teacher, tok, sessionID, "uid-s1")
	must(t, err)
	if r.ResultDiv != domain.ResultClosed || r.MessageID != domain.MsgTouchClosed {
		t.Fatalf("%+v", r)
	}

	e.start()
	must(t, e.st.RegisterCard(ctx, "other", "uid-other")) // 受講していない学生の学生証
	_ = e.st.CreateStudent(ctx, domain.Student{ID: "other", Cd: "x", Name: "他科", Email: "o@example.ac.jp"})
	must(t, e.st.RegisterCard(ctx, "other", "uid-other"))

	for name, c := range map[string]struct {
		uid  string
		want domain.ResultDiv
		id   domain.MessageID
	}{
		"未登録":   {"uid-unknown", domain.ResultUnregistered, domain.MsgTouchUnregistered},
		"受講対象外": {"uid-other", domain.ResultNotEnrolled, domain.MsgTouchNotEnrolled},
	} {
		if r := e.touch(classTime, c.uid); r.ResultDiv != c.want || r.MessageID != c.id {
			t.Errorf("%s: %+v", name, r)
		}
	}
	if r := e.touch(classTime, "uid-s1"); r.ResultDiv != domain.ResultAccepted {
		t.Fatalf("%+v", r)
	}
	r = e.touch(classTime.Add(time.Minute), "uid-s1")
	if r.ResultDiv != domain.ResultAlreadyReported || r.Message != "学生s1さんは申告済みです" {
		t.Fatalf("%+v", r)
	}
	// 申告済みの2回目で出欠が増えたり、最初の申告が書き換わったりしない
	atts, _ := e.st.ListAttendances(ctx, sessionID)
	if len(atts) != 1 || atts[0].Status != domain.AttendanceLate && atts[0].Status != domain.AttendancePresent {
		t.Fatalf("%+v", atts)
	}
	// タッチログは全件（9 未開始, 8, 7, 1, 2）。
	logs, _ := e.st.ListTouchLogs(ctx, sessionID)
	counts := map[domain.ResultDiv]int{}
	for _, l := range logs {
		counts[l.ResultDiv]++
	}
	if len(logs) != 5 || counts[9] != 1 || counts[8] != 1 || counts[7] != 1 || counts[1] != 1 || counts[2] != 1 {
		t.Fatalf("%d件 %v", len(logs), counts)
	}
}

func TestTouchRejectsBadTokenAndOutsider(t *testing.T) {
	e := newEnv(t)
	e.start()
	svc := e.at(classTime)
	if _, err := svc.Touch(ctx, teacher, "bad", sessionID, "uid-s1"); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("不正なトークン: %v", err)
	}
	other := signer.Issue("another-session", classTime.Add(time.Hour))
	if _, err := svc.Touch(ctx, teacher, other, sessionID, "uid-s1"); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("別の授業回のトークン: %v", err)
	}
	if _, err := svc.Touch(ctx, outsider, e.token, sessionID, "uid-s1"); !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("担当外: %v", err)
	}
	if _, err := svc.Touch(ctx, teacher, e.token, sessionID, ""); err == nil {
		t.Fatal("学生証なしは 422 のはず")
	}
	if logs, _ := e.st.ListTouchLogs(ctx, sessionID); len(logs) != 0 {
		t.Fatalf("拒否したリクエストはログに残さない: %d", len(logs))
	}
}

// 同時タッチ2件で、出欠は1件・ログは2件（B3 の完了条件）。
func TestConcurrentTouchesOneAttendanceTwoLogs(t *testing.T) {
	e := newEnv(t)
	e.start()
	var wg sync.WaitGroup
	results := make([]service.TouchResult, 2)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := e.at(classTime).Touch(ctx, teacher, e.token, sessionID, "uid-s1")
			if err != nil {
				t.Error(err)
			}
			results[i] = r
		}()
	}
	wg.Wait()
	ok, dup := 0, 0
	for _, r := range results {
		switch r.ResultDiv {
		case domain.ResultAccepted:
			ok++
		case domain.ResultAlreadyReported:
			dup++
		}
	}
	if ok != 1 || dup != 1 {
		t.Fatalf("受付1件・申告済み1件のはず: %+v", results)
	}
	atts, _ := e.st.ListAttendances(ctx, sessionID)
	logs, _ := e.st.ListTouchLogs(ctx, sessionID)
	if len(atts) != 1 || len(logs) != 2 {
		t.Fatalf("出欠%d件 ログ%d件", len(atts), len(logs))
	}
}

// 手動の締切: 記録のない受講学生を欠課（自動）にする。既存の出欠は変えない。索引は最後に消える。
func TestStopCreatesAutoAbsences(t *testing.T) {
	e := newEnv(t)
	e.start()
	e.touch(classTime, "uid-s1")
	e.touch(classTime.Add(5*time.Minute), "uid-s2")

	res, err := e.at(classTime.Add(30*time.Minute)).Stop(ctx, teacher, sessionID)
	must(t, err)
	if res.TouchedCount != 2 || res.EnrolledCount != 5 || res.AutoAbsentCount != 3 {
		t.Fatalf("%+v", res)
	}
	atts, _ := e.st.ListAttendances(ctx, sessionID)
	by := map[string]domain.Attendance{}
	for _, a := range atts {
		by[a.StudentID] = a
	}
	if len(atts) != 5 || by["s1"].Status != domain.AttendancePresent || by["s2"].Status != domain.AttendanceLate {
		t.Fatalf("%+v", atts)
	}
	if a := by["s3"]; a.Status != domain.AttendanceAbsent || a.InputDiv != domain.InputAuto || a.TouchDatetime != "" {
		t.Fatalf("%+v", a)
	}
	sess, _ := e.st.GetSession(ctx, sessionID)
	if sess.ReceptionStatus != domain.ReceptionClosed {
		t.Fatalf("%+v", sess)
	}
	if due, _ := e.st.ListReceivingDue(ctx, "2099-01-01T00:00:00+09:00"); len(due) != 0 {
		t.Fatalf("完了したら索引が消えるはず: %+v", due)
	}
	// 締切後のタッチは 9。再度の手動締切は再開用に成功するが、欠課は増えない。
	if r := e.touch(classTime.Add(31*time.Minute), "uid-s3"); r.ResultDiv != domain.ResultClosed {
		t.Fatalf("%+v", r)
	}
	again, err := e.at(classTime.Add(32*time.Minute)).Stop(ctx, teacher, sessionID)
	if err != nil || again.AutoAbsentCount != 0 || again.EnrolledCount != 5 {
		t.Fatalf("%+v %v", again, err)
	}
	if atts, _ := e.st.ListAttendances(ctx, sessionID); len(atts) != 5 {
		t.Fatalf("欠課は増えない: %d", len(atts))
	}
}

// failAfter は、欠課の補完を n 件作ったあとで失敗する（Lambda の途中停止の再現）。
type failAfter struct {
	repository.ReceptionRepository
	mu    sync.Mutex
	left  int
	armed bool
}

func (f *failAfter) CreateAutoAbsence(c context.Context, a domain.Attendance) (bool, error) {
	f.mu.Lock()
	if f.armed && f.left == 0 {
		f.mu.Unlock()
		return false, errors.New("lambda stopped")
	}
	if f.armed {
		f.left--
	}
	f.mu.Unlock()
	return f.ReceptionRepository.CreateAutoAbsence(c, a)
}

// 途中で止まっても、既存の出欠を上書きせず、次の毎分で再開して全員分が揃う（途中停止への対策）。
func TestCloseResumesAfterInterruption(t *testing.T) {
	e := newEnv(t)
	e.start()
	e.touch(classTime, "uid-s1")
	e.touch(classTime.Add(10*time.Minute), "uid-s2")

	flaky := &failAfter{ReceptionRepository: e.st, left: 1, armed: true}
	e.repo = flaky
	after := classTime.Add(91 * time.Minute) // 終了後の毎分バッチ
	n, err := e.at(after).CloseDue(ctx)
	if err == nil || n != 0 {
		t.Fatalf("途中で失敗するはず: n=%d err=%v", n, err)
	}
	// 止まった時点: 締切済で、索引が残っていて、新規タッチは断られる。
	sess, _ := e.st.GetSession(ctx, sessionID)
	if sess.ReceptionStatus != domain.ReceptionClosed {
		t.Fatalf("%+v", sess)
	}
	due, _ := e.st.ListReceivingDue(ctx, after.Format(domain.DatetimeLayout))
	if len(due) != 1 {
		t.Fatalf("索引が残っているはず: %+v", due)
	}
	if r := e.touch(after, "uid-s5"); r.ResultDiv != domain.ResultClosed {
		t.Fatalf("途中停止中の新規タッチは 9: %+v", r)
	}
	if atts, _ := e.st.ListAttendances(ctx, sessionID); len(atts) >= 5 {
		t.Fatalf("途中までのはず: %d", len(atts))
	}

	// 次の毎分: 再開して完了する。
	flaky.armed = false
	n, err = e.at(after.Add(time.Minute)).CloseDue(ctx)
	if err != nil || n != 1 {
		t.Fatalf("再開して完了するはず: n=%d err=%v", n, err)
	}
	atts, _ := e.st.ListAttendances(ctx, sessionID)
	by := map[string]domain.Attendance{}
	for _, a := range atts {
		by[a.StudentID] = a
	}
	if len(atts) != 5 || by["s1"].Status != domain.AttendancePresent || by["s1"].InputDiv != domain.InputCard ||
		by["s2"].Status != domain.AttendanceLate {
		t.Fatalf("既存の出欠を上書きしてはいけない: %+v", atts)
	}
	if due, _ := e.st.ListReceivingDue(ctx, after.Format(domain.DatetimeLayout)); len(due) != 0 {
		t.Fatalf("完了後は索引が消える: %+v", due)
	}
	// 3回目は何もしない。
	if n, err := e.at(after.Add(2 * time.Minute)).CloseDue(ctx); err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

// 受付を開始しなかった回は、欠課を補わず、バッチの対象にもならない（未実施）。
func TestNotStartedSessionIsLeftAlone(t *testing.T) {
	e := newEnv(t)
	n, err := e.at(classTime.Add(3 * time.Hour)).CloseDue(ctx)
	if err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if atts, _ := e.st.ListAttendances(ctx, sessionID); len(atts) != 0 {
		t.Fatalf("未実施は出欠を作らない: %d", len(atts))
	}
	sess, _ := e.st.GetSession(ctx, sessionID)
	if sess.ReceptionStatus != domain.ReceptionNotStarted {
		t.Fatalf("%+v", sess)
	}
	// 手動の締切は、受付中でないので 409
	var ae *service.AppError
	if _, err := e.at(classTime).Stop(ctx, teacher, sessionID); !errors.As(err, &ae) || ae.Status != 409 {
		t.Fatalf("%v", err)
	}
}

// バッチは終了時刻より前の回を締めない。
func TestCloseDueWaitsForEndTime(t *testing.T) {
	e := newEnv(t)
	e.start()
	if n, _ := e.at(classTime.Add(89 * time.Minute)).CloseDue(ctx); n != 0 {
		t.Fatal("終了前は締めない")
	}
	if n, err := e.at(classTime.Add(90 * time.Minute)).CloseDue(ctx); err != nil || n != 1 {
		t.Fatalf("終了ちょうどで締める: n=%d err=%v", n, err)
	}
}

func TestListReceptionSessions(t *testing.T) {
	e := newEnv(t)
	list, now, err := e.at(classTime.Add(-31*time.Minute)).List(ctx, teacher)
	must(t, err)
	if len(list) != 0 || now.IsZero() {
		t.Fatalf("31分前は出ない: %+v", list)
	}
	list, _, _ = e.at(classTime.Add(-30*time.Minute)).List(ctx, teacher)
	if len(list) != 1 || list[0].SubjectName != "データベース" || list[0].EnrolledCount != 5 {
		t.Fatalf("%+v", list)
	}
	if list, _, _ = e.at(classTime).List(ctx, outsider); len(list) != 0 {
		t.Fatalf("担当外には出ない: %+v", list)
	}
	if list, _, _ = e.at(classTime.Add(2*time.Hour)).List(ctx, teacher); len(list) != 0 {
		t.Fatalf("終了後は出ない: %+v", list)
	}
}
