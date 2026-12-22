package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/clock"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

// Attendances は出欠の照会（学生・教員）と修正。欠課時数は保存せず、出欠から毎回計算する。
type Attendances struct {
	Attendances repository.AttendanceRepository
	Reception   repository.ReceptionRepository
	Classes     repository.ClassRepository
	Sessions    repository.SessionRepository
	Students    repository.StudentRepository
	Users       repository.UserRepository
	Authz       Authz
	Clock       clock.Clock
}

// ClassSummary は授業ごとの欠課時数（api.yml の StudentClassSummary）。
type ClassSummary struct {
	Class     domain.Class
	Counts    domain.AbsenceCounts
	Hours     int
	Remaining int
}

func summarize(c domain.Class, counts domain.AbsenceCounts) ClassSummary {
	return ClassSummary{Class: c, Counts: counts, Hours: counts.Hours(c.SessionHours), Remaining: counts.Remaining(c.SessionHours, c.AbsenceLimitHours)}
}

func countOf(atts []domain.Attendance) domain.AbsenceCounts {
	var c domain.AbsenceCounts
	for _, a := range atts {
		c.Count(a.Status)
	}
	return c
}

// StudentClasses は本人の受講授業と欠課時数。学生は認証済みの本人のデータだけを見る。
func (s Attendances) StudentClasses(ctx context.Context, p auth.Principal) ([]ClassSummary, error) {
	me, err := s.Authz.StudentSelf(p)
	if err != nil {
		return nil, err
	}
	ids, err := s.Attendances.ListStudentClassIDs(ctx, me)
	if err != nil {
		return nil, err
	}
	out := make([]ClassSummary, 0, len(ids))
	for _, cid := range ids {
		c, err := s.Classes.GetClass(ctx, cid)
		if err != nil {
			return nil, err
		}
		atts, err := s.Attendances.ListStudentAttendances(ctx, me, cid)
		if err != nil {
			return nil, err
		}
		out = append(out, summarize(c, countOf(atts)))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Class.SubjectName < out[j].Class.SubjectName })
	return out, nil
}

// StudentAttendanceRow は授業の日付ごとの出欠。未申告は Status が 0。
type StudentAttendanceRow struct {
	Date          string // YYYY-MM-DD
	Status        domain.AttendanceStatus
	TouchDatetime string
}

// StudentClassAttendances は本人の、1つの授業の日付ごとの出欠。受講していない授業は 404。
// 開始時刻を過ぎた授業回だけを、休講を除いて日付順に返す。
func (s Attendances) StudentClassAttendances(ctx context.Context, p auth.Principal, classID string) (ClassSummary, []StudentAttendanceRow, error) {
	me, err := s.Authz.StudentSelf(p)
	if err != nil {
		return ClassSummary{}, nil, err
	}
	enrolled, err := s.Classes.IsEnrolled(ctx, classID, me)
	if err != nil {
		return ClassSummary{}, nil, err
	}
	if !enrolled {
		return ClassSummary{}, nil, ErrNotFound
	}
	c, err := s.Classes.GetClass(ctx, classID)
	if err != nil {
		return ClassSummary{}, nil, err
	}
	atts, err := s.Attendances.ListStudentAttendances(ctx, me, classID)
	if err != nil {
		return ClassSummary{}, nil, err
	}
	bySession := map[string]domain.Attendance{}
	for _, a := range atts {
		bySession[a.SessionID] = a
	}
	sessions, err := s.Sessions.ListSessions(ctx, classID)
	if err != nil {
		return ClassSummary{}, nil, err
	}
	now := s.Clock.Now().In(clock.JST).Format(domain.DatetimeLayout)
	var rows []StudentAttendanceRow
	for _, x := range sessions {
		if x.Div == domain.SessionCancelled || x.Start > now { // 日時は同じ形式なので文字列で比べられる
			continue
		}
		a := bySession[x.ID]
		rows = append(rows, StudentAttendanceRow{Date: x.Start[:10], Status: a.Status, TouchDatetime: a.TouchDatetime})
	}
	return summarize(c, countOf(atts)), rows, nil
}

// TeacherClasses は担当授業。
func (s Attendances) TeacherClasses(ctx context.Context, p auth.Principal) ([]domain.Class, error) {
	if err := s.Authz.RequireTeacher(p); err != nil {
		return nil, err
	}
	ids, err := s.Reception.ListTeacherClassIDs(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Class, 0, len(ids))
	for _, id := range ids {
		c, err := s.Classes.GetClass(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SubjectName < out[j].SubjectName })
	return out, nil
}

// TodaySession は教員ホームの今日の授業回。NotConducted は、受付を開始しないまま終了時刻を過ぎた回（未実施）。
type TodaySession struct {
	ReceptionSession
	NotConducted bool
}

func (s Attendances) Today(ctx context.Context, p auth.Principal) ([]TodaySession, error) {
	if err := s.Authz.RequireTeacher(p); err != nil {
		return nil, err
	}
	now := s.Clock.Now().In(clock.JST)
	today := now.Format("2006-01-02")
	classIDs, err := s.Reception.ListTeacherClassIDs(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	var out []TodaySession
	for _, cid := range classIDs {
		class, err := s.Classes.GetClass(ctx, cid)
		if err != nil {
			return nil, err
		}
		sessions, err := s.Sessions.ListSessions(ctx, cid)
		if err != nil {
			return nil, err
		}
		for _, x := range sessions {
			if x.Start[:10] != today {
				continue
			}
			touched, err := s.Reception.CountTouched(ctx, x.ID)
			if err != nil {
				return nil, err
			}
			enrolled, err := s.Reception.CountEnrolled(ctx, cid)
			if err != nil {
				return nil, err
			}
			notConducted := x.ReceptionStatus == domain.ReceptionNotStarted && x.Div != domain.SessionCancelled && x.End <= now.Format(domain.DatetimeLayout)
			out = append(out, TodaySession{ReceptionSession{x, class.SubjectName, class.RoomName, touched, enrolled}, notConducted})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Session.Start < out[j].Session.Start })
	return out, nil
}

// AttendanceRow は授業回の1人分。未申告は Status が 0、Version も 0。
type AttendanceRow struct {
	StudentID, StudentCd, StudentName string
	Status                            domain.AttendanceStatus
	TouchDatetime                     string
	Version                           int
}

type SessionAttendanceList struct {
	Session       domain.Session
	Class         domain.Class
	TouchedCount  int
	EnrolledCount int
	Rows          []AttendanceRow
}

// loadSession は授業回を読み、呼んだ教員がその授業の担当であることを確かめる。
func (s Attendances) loadSession(ctx context.Context, p auth.Principal, sessionID string) (domain.Session, error) {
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

func (s Attendances) studentRows(ctx context.Context, ids []string) (map[string]domain.Student, error) {
	return s.Students.GetStudentsByIDs(ctx, ids)
}

// SessionAttendances は受講学生全員の出欠（出欠がない学生も含む）。学籍番号順。
func (s Attendances) SessionAttendances(ctx context.Context, p auth.Principal, sessionID string) (SessionAttendanceList, error) {
	x, err := s.loadSession(ctx, p, sessionID)
	if err != nil {
		return SessionAttendanceList{}, err
	}
	class, err := s.Classes.GetClass(ctx, x.ClassID)
	if err != nil {
		return SessionAttendanceList{}, err
	}
	ids, err := s.Reception.ListEnrolledStudentIDs(ctx, x.ClassID)
	if err != nil {
		return SessionAttendanceList{}, err
	}
	atts, err := s.Reception.ListAttendances(ctx, sessionID)
	if err != nil {
		return SessionAttendanceList{}, err
	}
	students, err := s.studentRows(ctx, ids)
	if err != nil {
		return SessionAttendanceList{}, err
	}
	byStudent := map[string]domain.Attendance{}
	touched := 0
	for _, a := range atts {
		byStudent[a.StudentID] = a
		if a.InputDiv == domain.InputCard {
			touched++
		}
	}
	rows := make([]AttendanceRow, 0, len(ids))
	for _, id := range ids {
		a := byStudent[id] // なければゼロ値（未申告・版0）
		st := students[id]
		rows = append(rows, AttendanceRow{id, st.Cd, st.Name, a.Status, a.TouchDatetime, a.Version})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].StudentCd < rows[j].StudentCd })
	return SessionAttendanceList{x, class, touched, len(ids), rows}, nil
}

// AbsenceRow は学生ごとの欠課時数。
type AbsenceRow struct {
	StudentID, StudentCd, StudentName string
	Counts                            domain.AbsenceCounts
	Hours, Remaining                  int
}

type AbsenceSummary struct {
	Class domain.Class
	Rows  []AbsenceRow
}

// AbsenceSummary は授業の学生別の欠課時数。受講学生を起点にするので、出欠がない学生も0時間で出る。
func (s Attendances) AbsenceSummary(ctx context.Context, p auth.Principal, classID string) (AbsenceSummary, error) {
	if err := s.Authz.RequireTeacherOfClass(ctx, p, classID); err != nil {
		return AbsenceSummary{}, err
	}
	class, err := s.Classes.GetClass(ctx, classID)
	if errors.Is(err, repository.ErrNotFound) {
		return AbsenceSummary{}, ErrNotFound
	}
	if err != nil {
		return AbsenceSummary{}, err
	}
	ids, err := s.Reception.ListEnrolledStudentIDs(ctx, classID)
	if err != nil {
		return AbsenceSummary{}, err
	}
	atts, err := s.Attendances.ListClassAttendances(ctx, classID)
	if err != nil {
		return AbsenceSummary{}, err
	}
	students, err := s.studentRows(ctx, ids)
	if err != nil {
		return AbsenceSummary{}, err
	}
	counts := map[string]*domain.AbsenceCounts{}
	for _, a := range atts {
		if counts[a.StudentID] == nil {
			counts[a.StudentID] = &domain.AbsenceCounts{}
		}
		counts[a.StudentID].Count(a.Status)
	}
	rows := make([]AbsenceRow, 0, len(ids))
	for _, id := range ids {
		var c domain.AbsenceCounts
		if p := counts[id]; p != nil {
			c = *p
		}
		st := students[id]
		rows = append(rows, AbsenceRow{id, st.Cd, st.Name, c, c.Hours(class.SessionHours), c.Remaining(class.SessionHours, class.AbsenceLimitHours)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].StudentCd < rows[j].StudentCd })
	return AbsenceSummary{class, rows}, nil
}

var validStatuses = map[domain.AttendanceStatus]bool{
	domain.AttendancePresent: true, domain.AttendanceLate: true, domain.AttendanceEarly: true,
	domain.AttendanceAbsent: true, domain.AttendanceExcused: true,
}

// Fix は出欠の修正。理由は必須。version は画面で見ていた版（出欠がまだないときは 0）。
// 版が違えば 409。成功したら、変更前後・理由・教員・日時を同じトランザクションで履歴に残す。
func (s Attendances) Fix(ctx context.Context, p auth.Principal, sessionID, studentID string, status domain.AttendanceStatus, reason string, version int) (AttendanceRow, error) {
	x, err := s.loadSession(ctx, p, sessionID)
	if err != nil {
		return AttendanceRow{}, err
	}
	if strings.TrimSpace(reason) == "" {
		return AttendanceRow{}, &AppError{Status: 422, ID: domain.MsgFixReasonRequired}
	}
	if !validStatuses[status] {
		return AttendanceRow{}, invalid("出欠区分が誤りです")
	}
	if version < 0 {
		return AttendanceRow{}, invalid("版が誤りです")
	}
	if x.Div == domain.SessionCancelled {
		return AttendanceRow{}, invalid("休講の授業回には出欠を記録できません")
	}
	enrolled, err := s.Classes.IsEnrolled(ctx, x.ClassID, studentID)
	if err != nil {
		return AttendanceRow{}, err
	}
	if !enrolled {
		return AttendanceRow{}, ErrNotFound
	}
	cur, found, err := s.Attendances.GetAttendance(ctx, sessionID, studentID)
	if err != nil {
		return AttendanceRow{}, err
	}
	if (found && cur.Version != version) || (!found && version != 0) {
		return AttendanceRow{}, conflict(domain.MsgFixConflict)
	}
	next := domain.Attendance{SessionID: sessionID, StudentID: studentID, ClassID: x.ClassID, SessionStart: x.Start,
		Status: status, TouchDatetime: cur.TouchDatetime, InputDiv: domain.InputTeacher, Version: version + 1}
	at := s.Clock.Now().In(clock.JST)
	h := domain.AttendanceHistory{SessionID: sessionID, StudentID: studentID, Before: cur.Status, After: status,
		Reason: strings.TrimSpace(reason), TeacherID: p.UserID}
	// 履歴のキーは日時（ミリ秒）。同じミリ秒に重なったら、1ミリ秒ずらして書き直す（履歴は上書きしない）。
	for try := 0; ; try++ {
		h.UpdateDatetime = at.Add(time.Duration(try) * time.Millisecond).Format(domain.HistoryDatetimeLayout)
		err := s.Attendances.FixAttendance(ctx, next, version, h)
		if errors.Is(err, repository.ErrDuplicate) && try < 20 {
			continue
		}
		if errors.Is(err, repository.ErrVersionConflict) {
			return AttendanceRow{}, conflict(domain.MsgFixConflict)
		}
		if err != nil {
			return AttendanceRow{}, err
		}
		break
	}
	stu, err := s.Students.GetStudentsByIDs(ctx, []string{studentID})
	if err != nil {
		return AttendanceRow{}, err
	}
	st := stu[studentID]
	return AttendanceRow{studentID, st.Cd, st.Name, status, next.TouchDatetime, next.Version}, nil
}

// HistoryRow は修正履歴1件。Before が 0 のときは、修正前に出欠がなかった。
type HistoryRow struct {
	UpdateDatetime string
	Before, After  domain.AttendanceStatus
	Reason         string
	TeacherName    string
}

// History は1人分の修正履歴を、古い順に返す。
func (s Attendances) History(ctx context.Context, p auth.Principal, sessionID, studentID string) ([]HistoryRow, error) {
	x, err := s.loadSession(ctx, p, sessionID)
	if err != nil {
		return nil, err
	}
	enrolled, err := s.Classes.IsEnrolled(ctx, x.ClassID, studentID)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, ErrNotFound
	}
	hs, err := s.Attendances.ListHistory(ctx, sessionID, studentID)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	out := make([]HistoryRow, len(hs))
	for i, h := range hs {
		name, ok := names[h.TeacherID]
		if !ok {
			if u, err := s.Users.GetUser(ctx, h.TeacherID); err == nil {
				name = u.Name
			} else if !errors.Is(err, repository.ErrNotFound) {
				return nil, err
			}
			names[h.TeacherID] = name
		}
		out[i] = HistoryRow{h.UpdateDatetime, h.Before, h.After, h.Reason, name}
	}
	return out, nil
}
