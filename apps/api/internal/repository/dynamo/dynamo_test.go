package dynamo_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository/dynamo/dynamotest"
)

var ctx = context.Background()

func TestStudentLifecycle(t *testing.T) {
	st := dynamotest.NewStore(t)
	if err := st.CreateStudent(ctx, domain.Student{ID: "s1", Cd: "2301", Name: "青木", Email: "a@example.ac.jp"}); err != nil {
		t.Fatal(err)
	}
	// 学籍番号の重複
	err := st.CreateStudent(ctx, domain.Student{ID: "s2", Cd: "2301", Name: "別人", Email: "b@example.ac.jp"})
	if !errors.Is(err, repository.ErrDuplicateStudent) {
		t.Fatalf("重複のはず: %v", err)
	}
	// 重複した登録は何も残さない
	if _, err := st.GetStudent(ctx, "s2"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("s2 は残らないはず: %v", err)
	}
	u, err := st.GetUser(ctx, "s1")
	if err != nil || u.Role != domain.RoleStudent || u.Name != "青木" {
		t.Fatalf("%+v %v", u, err)
	}
	got, err := st.UpdateStudent(ctx, "s1", "青木 一郎", "new@example.ac.jp")
	if err != nil || got.Name != "青木 一郎" || got.Email != "new@example.ac.jp" || got.Cd != "2301" {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := st.UpdateStudent(ctx, "none", "x", "x@example.ac.jp"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("存在しない学生: %v", err)
	}
	_ = st.CreateStudent(ctx, domain.Student{ID: "s0", Cd: "2300", Name: "井上", Email: "c@example.ac.jp"})
	list, err := st.ListStudents(ctx, false)
	if err != nil || len(list) != 2 || list[0].Cd != "2300" {
		t.Fatalf("学籍番号順のはず: %+v %v", list, err)
	}
}

func TestTeacherUser(t *testing.T) {
	st := dynamotest.NewStore(t)
	if err := st.PutTeacher(ctx, "t1", "教員A", "t@example.ac.jp"); err != nil {
		t.Fatal(err)
	}
	u, err := st.GetUser(ctx, "t1")
	if err != nil || u.Role != domain.RoleTeacher {
		t.Fatalf("%+v %v", u, err)
	}
	if _, err := st.GetUser(ctx, "nobody"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestCardRegistration(t *testing.T) {
	st := dynamotest.NewStore(t)
	for _, id := range []string{"s1", "s2"} {
		_ = st.CreateStudent(ctx, domain.Student{ID: id, Cd: id, Name: id, Email: id + "@example.ac.jp"})
	}
	if err := st.RegisterCard(ctx, "s1", "uid-1"); err != nil {
		t.Fatal(err)
	}
	if err := st.RegisterCard(ctx, "s1", "uid-1"); err != nil { // 同じ学生の再登録は成功
		t.Fatal(err)
	}
	if err := st.RegisterCard(ctx, "s2", "uid-1"); !errors.Is(err, repository.ErrCardTaken) {
		t.Fatalf("別の学生は拒否のはず: %v", err)
	}
	s1, _ := st.GetStudent(ctx, "s1")
	if !s1.CardRegistered {
		t.Fatal("登録済みのはず")
	}
	if list, _ := st.ListStudents(ctx, true); len(list) != 1 || list[0].ID != "s2" {
		t.Fatalf("カード未登録は s2 だけ: %+v", list)
	}
	// 無効化すると、別の学生が同じカードを登録できる（再発行）。
	if err := st.InvalidateCards(ctx, "s1", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := st.InvalidateCards(ctx, "s1", time.Now()); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("有効なカードがない: %v", err)
	}
	if err := st.RegisterCard(ctx, "s2", "uid-1"); err != nil {
		t.Fatalf("無効化後は登録できるはず: %v", err)
	}
}

// 同じカードの同時登録は片方だけ成功する。
func TestCardConcurrentRegistration(t *testing.T) {
	st := dynamotest.NewStore(t)
	ids := []string{"s1", "s2", "s3", "s4", "s5"}
	for _, id := range ids {
		_ = st.CreateStudent(ctx, domain.Student{ID: id, Cd: id, Name: id, Email: id + "@example.ac.jp"})
	}
	var wg sync.WaitGroup
	results := make([]error, len(ids))
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = st.RegisterCard(ctx, id, "shared-uid")
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range results {
		if err == nil {
			ok++
		} else if !errors.Is(err, repository.ErrCardTaken) {
			t.Fatalf("予期しないエラー: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("成功は1件のはず: %d", ok)
	}
}

func TestClassSessionsAndMembership(t *testing.T) {
	st := dynamotest.NewStore(t)
	c := domain.Class{ID: "c1", SubjectName: "DB", RoomName: "3-201", SessionHours: 2, AbsenceLimitHours: 10}
	mk := func(id, start string, div domain.SessionDiv) domain.Session {
		return domain.Session{ID: id, ClassID: "c1", Start: start, End: start, Div: div}
	}
	// 日時の逆順に渡しても、授業回は日時順で返る。
	sessions := []domain.Session{
		mk("b", "2026-11-23T09:00:00+09:00", domain.SessionRegular),
		mk("a", "2026-11-16T09:00:00+09:00", domain.SessionRegular),
	}
	if err := st.CreateClass(ctx, c, "t1", sessions); err != nil {
		t.Fatal(err)
	}
	got, err := st.ListSessions(ctx, "c1")
	if err != nil || len(got) != 2 || got[0].ID != "a" {
		t.Fatalf("%+v %v", got, err)
	}
	if ok, _ := st.IsTeacherOfClass(ctx, "c1", "t1"); !ok {
		t.Fatal("担当のはず")
	}
	if ok, _ := st.IsTeacherOfClass(ctx, "c1", "t2"); ok {
		t.Fatal("担当外のはず")
	}
	if err := st.AddTeacher(ctx, "c1", "t2"); err != nil {
		t.Fatal(err)
	}
	if err := st.AddTeacher(ctx, "c1", "t2"); !errors.Is(err, repository.ErrDuplicate) {
		t.Fatalf("重複: %v", err)
	}
	if err := st.Enroll(ctx, "c1", "s1"); err != nil {
		t.Fatal(err)
	}
	if err := st.Enroll(ctx, "c1", "s1"); !errors.Is(err, repository.ErrDuplicate) {
		t.Fatalf("受講の重複: %v", err)
	}
	if ok, _ := st.IsEnrolled(ctx, "c1", "s1"); !ok {
		t.Fatal("受講のはず")
	}

	// 休講にする。日時も変えると並び順（索引）が変わる。
	upd, err := st.UpdateSession(ctx, domain.Session{ID: "a", ClassID: "c1", Start: "2026-11-30T09:00:00+09:00", End: "2026-11-30T10:30:00+09:00", Div: domain.SessionCancelled})
	if err != nil || upd.Div != domain.SessionCancelled {
		t.Fatalf("%+v %v", upd, err)
	}
	got, _ = st.ListSessions(ctx, "c1")
	if got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("並びが更新されるはず: %+v", got)
	}
	if _, err := st.UpdateSession(ctx, domain.Session{ID: "none", Start: "x", End: "y", Div: 1}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("存在しない授業回: %v", err)
	}
}

func TestPeriods(t *testing.T) {
	st := dynamotest.NewStore(t)
	if err := st.SeedPeriods(ctx, domain.DefaultPeriods); err != nil {
		t.Fatal(err)
	}
	if err := st.SeedPeriods(ctx, domain.DefaultPeriods); err != nil { // 2回流しても同じ
		t.Fatal(err)
	}
	got, err := st.ListPeriods(ctx)
	if err != nil || len(got) != 5 || got[1].StartTm != "10:40" || got[4].Seq != 7 || got[4].EndTm != "15:25" {
		t.Fatalf("%+v %v", got, err)
	}
}

// 受付を開始した授業回は日時・区分を変えられない（索引の作り直しの方針が未確定）。
func TestUpdateSessionRejectedAfterReceptionStarted(t *testing.T) {
	st := dynamotest.NewStore(t)
	x := domain.Session{ID: "x", ClassID: "c1", Start: "2026-11-16T09:00:00+09:00", End: "2026-11-16T10:30:00+09:00",
		Div: domain.SessionRegular, ReceptionStatus: domain.ReceptionOpen}
	if err := st.CreateSession(ctx, x); err != nil {
		t.Fatal(err)
	}
	x.Div = domain.SessionCancelled
	if _, err := st.UpdateSession(ctx, x); !errors.Is(err, repository.ErrSessionStarted) {
		t.Fatalf("拒否のはず: %v", err)
	}
	if got, _ := st.GetSession(ctx, "x"); got.Div != domain.SessionRegular {
		t.Fatalf("変わらないはず: %+v", got)
	}
}
