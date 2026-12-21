package domain_test

import (
	"testing"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

func count(statuses ...domain.AttendanceStatus) domain.AbsenceCounts {
	var c domain.AbsenceCounts
	for _, s := range statuses {
		c.Count(s)
	}
	return c
}

func repeat(s domain.AttendanceStatus, n int) []domain.AttendanceStatus {
	out := make([]domain.AttendanceStatus, n)
	for i := range out {
		out[i] = s
	}
	return out
}

// 遅刻2・3・6回で、加算は0・1・2時間（3回で1時間、商）。
func TestLateConversion(t *testing.T) {
	for late, want := range map[int]int{0: 0, 2: 0, 3: 1, 5: 1, 6: 2} {
		if got := count(repeat(domain.AttendanceLate, late)...).Hours(2); got != want {
			t.Errorf("遅刻%d回: got %d want %d", late, got, want)
		}
	}
}

// 設計書の例: 2時間授業で欠課2回、遅刻5回、公欠1回 → 2×2＋1＝5時間。
func TestAbsenceHoursExample(t *testing.T) {
	all := append(append(repeat(domain.AttendanceAbsent, 2), repeat(domain.AttendanceLate, 5)...), domain.AttendanceExcused)
	c := count(all...)
	if c.Hours(2) != 5 || c.Remaining(2, 10) != 5 {
		t.Fatalf("%d %d", c.Hours(2), c.Remaining(2, 10))
	}
}

func TestExcusedEarlyPresentAreNotCounted(t *testing.T) {
	c := count(domain.AttendanceExcused, domain.AttendanceEarly, domain.AttendancePresent)
	if c.Hours(2) != 0 {
		t.Fatal(c.Hours(2))
	}
}

func TestRemainingKeepsNegative(t *testing.T) {
	if got := count(repeat(domain.AttendanceAbsent, 6)...).Remaining(2, 10); got != -2 {
		t.Fatal(got)
	}
}
