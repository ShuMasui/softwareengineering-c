package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/idgen"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/token"
)

const (
	// receptionLeadTime は授業開始の何分前から受付を開始できるか。
	receptionLeadTime = 30 * time.Minute
	// tokenGrace は受付トークンの期限を、終了時刻のどれだけ後にするか。
	// 終了後のタッチを「受付が終了しています（結果区分9）」で返すため、少し余裕を持たせる。
	tokenGrace = time.Hour
)

// Reception は受付（A_S0001）と受付自動締切（A_B0001）。
type Reception struct {
	Reception repository.ReceptionRepository
	Sessions  repository.SessionRepository
	Classes   repository.ClassRepository
	Students  repository.StudentRepository
	Authz     Authz
	Tokens    token.Signer
	Clock     clock.Clock
	IDs       idgen.Generator
}

// ReceptionSession は受付アプリに出す授業回（TodaySession）。
type ReceptionSession struct {
	Session       domain.Session
	SubjectName   string
	RoomName      string
	TouchedCount  int
	EnrolledCount int
}

// List は担当授業のうち、開始30分前から終了までの授業回を開始順に返す。
func (s Reception) List(ctx context.Context, p auth.Principal) ([]ReceptionSession, time.Time, error) {
	now := s.Clock.Now()
	if err := s.Authz.RequireTeacher(p); err != nil {
		return nil, now, err
	}
	classIDs, err := s.Reception.ListTeacherClassIDs(ctx, p.UserID)
	if err != nil {
		return nil, now, err
	}
	var out []ReceptionSession
	for _, cid := range classIDs {
		class, err := s.Classes.GetClass(ctx, cid)
		if err != nil {
			return nil, now, err
		}
		sessions, err := s.Sessions.ListSessions(ctx, cid)
		if err != nil {
			return nil, now, err
		}
		for _, x := range sessions {
			start, end, err := parseSession(x)
			if err != nil {
				return nil, now, err
			}
			open := x.ReceptionStatus == domain.ReceptionOpen
			if !open && (now.Before(start.Add(-receptionLeadTime)) || !now.Before(end)) {
				continue
			}
			touched, err := s.Reception.CountTouched(ctx, x.ID)
			if err != nil {
				return nil, now, err
			}
			enrolled, err := s.Reception.CountEnrolled(ctx, cid)
			if err != nil {
				return nil, now, err
			}
			out = append(out, ReceptionSession{x, class.SubjectName, class.RoomName, touched, enrolled})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Session.Start < out[j].Session.Start })
	return out, now, nil
}

func parseSession(x domain.Session) (start, end time.Time, err error) {
	if start, err = time.Parse(domain.DatetimeLayout, x.Start); err != nil {
		return
	}
	end, err = time.Parse(domain.DatetimeLayout, x.End)
	return
}

// loadAuthorized は授業回を読み、呼んだ教員が担当であることを確かめる。
func (s Reception) loadAuthorized(ctx context.Context, p auth.Principal, sessionID string) (domain.Session, error) {
	x, err := s.Sessions.GetSession(ctx, sessionID)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.Session{}, ErrNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	if err := s.Authz.RequireTeacherOfClass(ctx, p, x.ClassID); err != nil {
		return domain.Session{}, err
	}
	return x, nil
}

type StartResult struct {
	Token      string
	ServerTime time.Time
}

// Start は受付を開始して受付トークンを返す。開始30分前以降、終了前、休講以外、未開始だけ開始できる。
// すでに受付中なら（受付アプリの再起動など）トークンを発行し直す。
func (s Reception) Start(ctx context.Context, p auth.Principal, sessionID string) (StartResult, error) {
	x, err := s.loadAuthorized(ctx, p, sessionID)
	if err != nil {
		return StartResult{}, err
	}
	now := s.Clock.Now()
	start, end, err := parseSession(x)
	if err != nil {
		return StartResult{}, err
	}
	inWindow := !now.Before(start.Add(-receptionLeadTime)) && now.Before(end)
	issue := func() StartResult {
		return StartResult{Token: s.Tokens.Issue(sessionID, end.Add(tokenGrace)), ServerTime: now}
	}
	if x.ReceptionStatus == domain.ReceptionOpen && now.Before(end) && x.Div != domain.SessionCancelled {
		return issue(), nil
	}
	if x.ReceptionStatus != domain.ReceptionNotStarted || x.Div == domain.SessionCancelled || !inWindow {
		return StartResult{}, conflict(domain.MsgCannotStart)
	}
	if err := s.Reception.StartReception(ctx, sessionID); errors.Is(err, repository.ErrSessionStarted) {
		return StartResult{}, conflict(domain.MsgCannotStart)
	} else if err != nil {
		return StartResult{}, err
	}
	return issue(), nil
}

type StopResult struct {
	TouchedCount    int
	EnrolledCount   int
	AutoAbsentCount int
}

// Stop は手動の締切。自動締切と同じ処理を呼ぶ。
func (s Reception) Stop(ctx context.Context, p auth.Principal, sessionID string) (StopResult, error) {
	if _, err := s.loadAuthorized(ctx, p, sessionID); err != nil {
		return StopResult{}, err
	}
	res, err := s.closeSession(ctx, sessionID)
	if errors.Is(err, repository.ErrReceptionClosed) {
		return StopResult{}, conflict(domain.MsgNotReceiving)
	}
	return res, err
}

// closeSession は締切の手順（docs/backend/reception-close.md）。何度呼んでも、続きから同じ結果になる。
//  1. 受付中→締切済（索引は残す） 2. 受講者全員を取得 3. 出欠がない学生にだけ欠課（自動）を条件付きで作る
//  4. 最後に索引を消す
func (s Reception) closeSession(ctx context.Context, sessionID string) (StopResult, error) {
	x, err := s.Sessions.GetSession(ctx, sessionID)
	if err != nil {
		return StopResult{}, err
	}
	if err := s.Reception.CloseReception(ctx, sessionID); err != nil {
		return StopResult{}, err
	}
	ids, err := s.Reception.ListEnrolledStudentIDs(ctx, x.ClassID)
	if err != nil {
		return StopResult{}, err
	}
	created := 0
	for _, sid := range ids {
		ok, err := s.Reception.CreateAutoAbsence(ctx, domain.Attendance{
			SessionID: sessionID, StudentID: sid, ClassID: x.ClassID, SessionStart: x.Start,
			Status: domain.AttendanceAbsent, InputDiv: domain.InputAuto, Version: 1,
		})
		if err != nil {
			return StopResult{}, err // 索引を残したまま中断する。次の毎分で再開される
		}
		if ok {
			created++
		}
	}
	if err := s.Reception.FinishClose(ctx, sessionID); err != nil {
		return StopResult{}, err
	}
	touched, err := s.Reception.CountTouched(ctx, sessionID)
	if err != nil {
		return StopResult{}, err
	}
	return StopResult{TouchedCount: touched, EnrolledCount: len(ids), AutoAbsentCount: created}, nil
}

// CloseDue は受付自動締切（A_B0001）。索引から終了時刻を過ぎた授業回を取り、基本表で確かめて締める。
// 1つの授業回が失敗しても、ほかの授業回は続ける。締めた授業回の数と、失敗をまとめたエラーを返す。
func (s Reception) CloseDue(ctx context.Context) (int, error) {
	now := s.Clock.Now().Format(domain.DatetimeLayout)
	due, err := s.Reception.ListReceivingDue(ctx, now)
	if err != nil {
		return 0, err
	}
	var errs []error
	closed := 0
	for _, x := range due {
		if _, err := s.closeSession(ctx, x.ID); err != nil {
			if !errors.Is(err, repository.ErrReceptionClosed) { // 手動締切と競合したものは問題にしない
				errs = append(errs, err)
			}
			continue
		}
		closed++
	}
	return closed, errors.Join(errs...)
}

type TouchResult struct {
	ResultDiv     domain.ResultDiv
	MessageID     domain.MessageID
	Message       string
	Status        domain.AttendanceStatus // 登録できたときだけ
	TouchedCount  int
	EnrolledCount int
	ServerTime    time.Time
}

// Touch は学生証のタッチ。結果は成功・申告済み・エラーのどれも、エラーではなく TouchResult で返す。
// 返すエラーは、トークン不正・担当外・授業回なし・DB障害だけ。DB障害を「申告済み」に変換しない。
func (s Reception) Touch(ctx context.Context, p auth.Principal, tok, sessionID, cardUID string) (TouchResult, error) {
	now := s.Clock.Now() // 判定はサーバ時刻。クライアントの時刻は使わない
	if cardUID == "" || sessionID == "" {
		return TouchResult{}, invalid("授業回と学生証が必要です")
	}
	if err := s.Tokens.Verify(tok, sessionID, now); err != nil {
		return TouchResult{}, ErrForbidden
	}
	x, err := s.loadAuthorized(ctx, p, sessionID)
	if err != nil {
		return TouchResult{}, err
	}
	start, end, err := parseSession(x)
	if err != nil {
		return TouchResult{}, err
	}
	log := domain.TouchLog{ID: s.IDs.NewV7(), SessionID: sessionID, CardUID: cardUID, TouchDatetime: now.Format(domain.DatetimeLayout)}
	// reject は出欠を作らない結果を、タッチログに残して返す。
	reject := func(div domain.ResultDiv, id domain.MessageID, args ...any) (TouchResult, error) {
		log.ResultDiv = div
		if err := s.Reception.PutTouchLog(ctx, log); err != nil {
			return TouchResult{}, err
		}
		return s.result(ctx, x, now, div, id, 0, args...)
	}

	// 受付状態・期限 → 有効な学生証 → 受講 → 既存の出欠、の順に確かめる。
	if x.ReceptionStatus != domain.ReceptionOpen || !now.Before(end) {
		return reject(domain.ResultClosed, domain.MsgTouchClosed)
	}
	studentID, err := s.Reception.ValidCardStudent(ctx, cardUID)
	if errors.Is(err, repository.ErrNotFound) {
		return reject(domain.ResultUnregistered, domain.MsgTouchUnregistered)
	}
	if err != nil {
		return TouchResult{}, err
	}
	enrolled, err := s.Classes.IsEnrolled(ctx, x.ClassID, studentID)
	if err != nil {
		return TouchResult{}, err
	}
	if !enrolled {
		return reject(domain.ResultNotEnrolled, domain.MsgTouchNotEnrolled)
	}
	stu, err := s.Students.GetStudent(ctx, studentID)
	if err != nil {
		return TouchResult{}, err
	}

	status := domain.JudgeAttendance(start, now)
	log.ResultDiv = domain.ResultAccepted
	err = s.Reception.RecordTouch(ctx, domain.Attendance{
		SessionID: sessionID, StudentID: studentID, ClassID: x.ClassID, SessionStart: x.Start,
		Status: status, TouchDatetime: log.TouchDatetime, InputDiv: domain.InputCard, Version: 1,
	}, log)
	switch {
	case err == nil:
		return s.result(ctx, x, now, domain.ResultAccepted, domain.MsgTouchAccepted, status, stu.Name, status.Name())
	case errors.Is(err, repository.ErrReceptionClosed): // 判定の途中で締め切られた
		return reject(domain.ResultClosed, domain.MsgTouchClosed)
	case errors.Is(err, repository.ErrAlreadyReported):
		return reject(domain.ResultAlreadyReported, domain.MsgTouchAlreadyReported, stu.Name)
	}
	return TouchResult{}, err
}

func (s Reception) result(ctx context.Context, x domain.Session, now time.Time, div domain.ResultDiv, id domain.MessageID, status domain.AttendanceStatus, args ...any) (TouchResult, error) {
	touched, err := s.Reception.CountTouched(ctx, x.ID)
	if err != nil {
		return TouchResult{}, err
	}
	enrolled, err := s.Reception.CountEnrolled(ctx, x.ClassID)
	if err != nil {
		return TouchResult{}, err
	}
	return TouchResult{ResultDiv: div, MessageID: id, Message: id.Text(args...), Status: status,
		TouchedCount: touched, EnrolledCount: enrolled, ServerTime: now}, nil
}
