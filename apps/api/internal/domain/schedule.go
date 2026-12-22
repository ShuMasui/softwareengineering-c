package domain

import (
	"fmt"
	"time"
)

// DatetimeLayout は保存・応答で使う日時の形式（ISO 8601、日本時間）。
const DatetimeLayout = "2006-01-02T15:04:05-07:00"

// MaxSessionsPerClass は授業の登録時に作れる授業回の上限（仮。BE-004）。
// 授業・担当・授業回を1回のトランザクション（100件まで）で書くための上限。
const MaxSessionsPerClass = 60

// Schedule は授業回の生成条件。DayDiv は 1 月〜5 金。
type Schedule struct {
	DayDiv  int
	Period  Period
	StartDt time.Time // 日付（時刻は無視）
	EndDt   time.Time
}

// GenerateSessions は、期間内（両端を含む）の指定した曜日ごとに、時限の開始・終了時刻の授業回を返す。
// 返す日時は loc の時刻。
func GenerateSessions(s Schedule, loc *time.Location) ([][2]time.Time, error) {
	if s.DayDiv < 1 || s.DayDiv > 5 {
		return nil, fmt.Errorf("曜日は1〜5で指定してください")
	}
	if s.EndDt.Before(s.StartDt) {
		return nil, fmt.Errorf("期間の終了日が開始日より前です")
	}
	startH, startM, err := parseHM(s.Period.StartTm)
	if err != nil {
		return nil, err
	}
	endH, endM, err := parseHM(s.Period.EndTm)
	if err != nil {
		return nil, err
	}
	want := time.Weekday(s.DayDiv) // 1=月 は time.Monday と一致
	var out [][2]time.Time
	y, m, d := s.StartDt.Date()
	last := dateOnly(s.EndDt)
	for day := time.Date(y, m, d, 0, 0, 0, 0, loc); !day.After(last.In(loc)) && len(out) <= MaxSessionsPerClass; day = day.AddDate(0, 0, 1) {
		if day.Weekday() != want {
			continue
		}
		dy, dm, dd := day.Date()
		out = append(out, [2]time.Time{
			time.Date(dy, dm, dd, startH, startM, 0, 0, loc),
			time.Date(dy, dm, dd, endH, endM, 0, 0, loc),
		})
	}
	return out, nil
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func parseHM(s string) (int, int, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, 0, fmt.Errorf("時刻の形式が誤りです: %q", s)
	}
	return t.Hour(), t.Minute(), nil
}
