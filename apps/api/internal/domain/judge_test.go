package domain_test

import (
	"testing"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

func TestJudgeAttendanceBoundaries(t *testing.T) {
	start := time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		touch time.Time
		want  domain.AttendanceStatus
	}{
		{"開始の前", start.Add(-time.Hour), domain.AttendancePresent},
		{"開始ちょうど", start, domain.AttendancePresent},
		{"開始の1ナノ秒後", start.Add(1), domain.AttendanceLate},
		{"開始の1秒後", start.Add(time.Second), domain.AttendanceLate},
		{"15分ちょうど", start.Add(15 * time.Minute), domain.AttendanceLate},
		{"15分の1ナノ秒後", start.Add(15*time.Minute + 1), domain.AttendanceAbsent},
		{"15分1秒後", start.Add(15*time.Minute + time.Second), domain.AttendanceAbsent},
	}
	for _, c := range cases {
		if got := domain.JudgeAttendance(start, c.touch); got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}
