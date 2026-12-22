package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

// Classes は授業と授業回の登録・編集（A_S0006）。
type Classes struct {
	Classes  repository.ClassRepository
	Sessions repository.SessionRepository
	Periods  repository.PeriodRepository
	Authz    Authz
	IDs      idgen.Generator
}

type ClassInput struct {
	SubjectName       string
	RoomName          string
	SessionHours      int
	AbsenceLimitHours int
}

type ScheduleInput struct {
	DayDiv    int
	PeriodSeq int
	StartDt   string // YYYY-MM-DD
	EndDt     string
}

func (in ClassInput) validate() error {
	if strings.TrimSpace(in.SubjectName) == "" {
		return invalid("科目名を入力してください")
	}
	if strings.TrimSpace(in.RoomName) == "" {
		return invalid("教室を入力してください")
	}
	if in.SessionHours < 1 {
		return invalid("1回あたりの時間数は1以上にしてください")
	}
	if in.AbsenceLimitHours < 0 {
		return invalid("欠課上限は0以上にしてください")
	}
	return nil
}

func (s Classes) ListPeriods(ctx context.Context) ([]domain.Period, error) {
	return s.Periods.ListPeriods(ctx)
}

// Create は授業を作り、期間内の指定曜日ごとに授業回を作る。登録した教員が担当になる（N-14）。
func (s Classes) Create(ctx context.Context, p auth.Principal, in ClassInput, sc ScheduleInput) (domain.Class, int, error) {
	if err := in.validate(); err != nil {
		return domain.Class{}, 0, err
	}
	periods, err := s.Periods.ListPeriods(ctx)
	if err != nil {
		return domain.Class{}, 0, err
	}
	var period *domain.Period
	for i := range periods {
		if periods[i].Seq == sc.PeriodSeq {
			period = &periods[i]
		}
	}
	if period == nil {
		return domain.Class{}, 0, invalid("時限が誤りです")
	}
	startDt, err1 := time.ParseInLocation("2006-01-02", sc.StartDt, clock.JST)
	endDt, err2 := time.ParseInLocation("2006-01-02", sc.EndDt, clock.JST)
	if err1 != nil || err2 != nil {
		return domain.Class{}, 0, invalid("期間は YYYY-MM-DD で指定してください")
	}
	times, err := domain.GenerateSessions(domain.Schedule{DayDiv: sc.DayDiv, Period: *period, StartDt: startDt, EndDt: endDt}, clock.JST)
	if err != nil {
		return domain.Class{}, 0, invalid(err.Error())
	}
	if len(times) == 0 {
		return domain.Class{}, 0, invalid("期間内に該当する曜日がありません")
	}
	if len(times) > domain.MaxSessionsPerClass {
		return domain.Class{}, 0, invalid("授業回が多すぎます（上限は期間内60回）。期間を分けてください")
	}
	c := domain.Class{ID: s.IDs.NewV7(), SubjectName: strings.TrimSpace(in.SubjectName), RoomName: strings.TrimSpace(in.RoomName),
		SessionHours: in.SessionHours, AbsenceLimitHours: in.AbsenceLimitHours}
	sessions := make([]domain.Session, len(times))
	for i, t := range times {
		sessions[i] = domain.Session{ID: s.IDs.NewV7(), ClassID: c.ID, Start: t[0].Format(domain.DatetimeLayout),
			End: t[1].Format(domain.DatetimeLayout), Div: domain.SessionRegular, ReceptionStatus: domain.ReceptionNotStarted}
	}
	if err := s.Classes.CreateClass(ctx, c, p.UserID, sessions); err != nil {
		return domain.Class{}, 0, err
	}
	return c, len(sessions), nil
}

func (s Classes) Get(ctx context.Context, p auth.Principal, classID string) (domain.Class, error) {
	if err := s.Authz.RequireTeacherOfClass(ctx, p, classID); err != nil {
		return domain.Class{}, err
	}
	c, err := s.Classes.GetClass(ctx, classID)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.Class{}, ErrNotFound
	}
	return c, err
}

func (s Classes) Update(ctx context.Context, p auth.Principal, classID string, in ClassInput) (domain.Class, error) {
	if err := s.Authz.RequireTeacherOfClass(ctx, p, classID); err != nil {
		return domain.Class{}, err
	}
	if err := in.validate(); err != nil {
		return domain.Class{}, err
	}
	c := domain.Class{ID: classID, SubjectName: strings.TrimSpace(in.SubjectName), RoomName: strings.TrimSpace(in.RoomName),
		SessionHours: in.SessionHours, AbsenceLimitHours: in.AbsenceLimitHours}
	if err := s.Classes.UpdateClass(ctx, c); errors.Is(err, repository.ErrNotFound) {
		return domain.Class{}, ErrNotFound
	} else if err != nil {
		return domain.Class{}, err
	}
	return c, nil
}

func (s Classes) ListSessions(ctx context.Context, p auth.Principal, classID string) ([]domain.Session, error) {
	if err := s.Authz.RequireTeacherOfClass(ctx, p, classID); err != nil {
		return nil, err
	}
	return s.Sessions.ListSessions(ctx, classID)
}

// parseRange は開始・終了（RFC 3339）を日本時間にそろえて返す。
func parseRange(start, end string) (string, string, error) {
	st, err1 := time.Parse(time.RFC3339, start)
	en, err2 := time.Parse(time.RFC3339, end)
	if err1 != nil || err2 != nil {
		return "", "", invalid("日時の形式が誤りです")
	}
	if !en.After(st) {
		return "", "", invalid("終了は開始より後にしてください")
	}
	return st.In(clock.JST).Format(domain.DatetimeLayout), en.In(clock.JST).Format(domain.DatetimeLayout), nil
}

func (s Classes) CreateMakeup(ctx context.Context, p auth.Principal, classID, start, end string) (domain.Session, error) {
	if err := s.Authz.RequireTeacherOfClass(ctx, p, classID); err != nil {
		return domain.Session{}, err
	}
	st, en, err := parseRange(start, end)
	if err != nil {
		return domain.Session{}, err
	}
	x := domain.Session{ID: s.IDs.NewV7(), ClassID: classID, Start: st, End: en,
		Div: domain.SessionMakeup, ReceptionStatus: domain.ReceptionNotStarted}
	if err := s.Sessions.CreateSession(ctx, x); err != nil {
		return domain.Session{}, err
	}
	return x, nil
}

// UpdateSession は休講・補講・時間変更。受付を開始した回は変えられない（索引の作り直しの方針が未確定）。
func (s Classes) UpdateSession(ctx context.Context, p auth.Principal, sessionID, start, end string, div domain.SessionDiv) (domain.Session, error) {
	cur, err := s.Sessions.GetSession(ctx, sessionID)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.Session{}, ErrNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	if err := s.Authz.RequireTeacherOfClass(ctx, p, cur.ClassID); err != nil {
		return domain.Session{}, err
	}
	if div != domain.SessionRegular && div != domain.SessionMakeup && div != domain.SessionCancelled {
		return domain.Session{}, invalid("授業回区分が誤りです")
	}
	st, en, err := parseRange(start, end)
	if err != nil {
		return domain.Session{}, err
	}
	cur.Start, cur.End, cur.Div = st, en, div
	upd, err := s.Sessions.UpdateSession(ctx, cur)
	switch {
	case errors.Is(err, repository.ErrSessionStarted):
		return domain.Session{}, conflict(domain.MsgSessionStarted)
	case errors.Is(err, repository.ErrNotFound):
		return domain.Session{}, ErrNotFound
	}
	return upd, err
}
