package domain_test

import (
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

func d(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, clock.JST)
	if err != nil {
		panic(err)
	}
	return t
}

var period2 = domain.Period{Seq: 2, StartTm: "09:00", EndTm: "10:30"}

func TestGenerateSessionsIncludesBothEnds(t *testing.T) {
	// 2026-11-16 は月曜。月曜を 11-16〜11-30 で作ると 16, 23, 30 の3回（両端を含む）。
	got, err := domain.GenerateSessions(domain.Schedule{DayDiv: 1, Period: period2, StartDt: d("2026-11-16"), EndDt: d("2026-11-30")}, clock.JST)
	if err != nil || len(got) != 3 {
		t.Fatalf("len=%d err=%v", len(got), err)
	}
	if s := got[0][0].Format(domain.DatetimeLayout); s != "2026-11-16T09:00:00+09:00" {
		t.Fatal(s)
	}
	if s := got[2][1].Format(domain.DatetimeLayout); s != "2026-11-30T10:30:00+09:00" {
		t.Fatal(s)
	}
}

func TestGenerateSessionsBoundaries(t *testing.T) {
	// 期間の開始日・終了日が曜日と一致しないときは、その外側を含めない。
	got, _ := domain.GenerateSessions(domain.Schedule{DayDiv: 1, Period: period2, StartDt: d("2026-11-17"), EndDt: d("2026-11-29")}, clock.JST)
	if len(got) != 1 || got[0][0].Day() != 23 {
		t.Fatalf("%v", got)
	}
	// 1日だけの期間。
	got, _ = domain.GenerateSessions(domain.Schedule{DayDiv: 1, Period: period2, StartDt: d("2026-11-16"), EndDt: d("2026-11-16")}, clock.JST)
	if len(got) != 1 {
		t.Fatalf("%v", got)
	}
	// 該当する曜日がない。
	got, _ = domain.GenerateSessions(domain.Schedule{DayDiv: 2, Period: period2, StartDt: d("2026-11-16"), EndDt: d("2026-11-16")}, clock.JST)
	if len(got) != 0 {
		t.Fatalf("%v", got)
	}
}

func TestGenerateSessionsInvalid(t *testing.T) {
	for _, s := range []domain.Schedule{
		{DayDiv: 0, Period: period2, StartDt: d("2026-11-16"), EndDt: d("2026-11-30")},
		{DayDiv: 6, Period: period2, StartDt: d("2026-11-16"), EndDt: d("2026-11-30")},
		{DayDiv: 1, Period: period2, StartDt: d("2026-11-30"), EndDt: d("2026-11-16")},
	} {
		if _, err := domain.GenerateSessions(s, clock.JST); err == nil {
			t.Errorf("誤りのはず: %+v", s)
		}
	}
}
