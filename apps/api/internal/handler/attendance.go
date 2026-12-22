package handler

import (
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

// statusOrNil は未申告（0）のとき null にする。
func statusOrNil(s domain.AttendanceStatus) any {
	if s == 0 {
		return nil
	}
	return int(s)
}

func strOrNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

type classSummaryResponse struct {
	ClassID           string `json:"classId"`
	SubjectName       string `json:"subjectName"`
	AbsenceHours      int    `json:"absenceHours"`
	AbsenceLimitHours int    `json:"absenceLimitHours"`
	RemainingHours    int    `json:"remainingHours"`
}

func toSummary(c service.ClassSummary) classSummaryResponse {
	return classSummaryResponse{c.Class.ID, c.Class.SubjectName, c.Hours, c.Class.AbsenceLimitHours, c.Remaining}
}

// listStudentClasses は listStudentClasses（A_S0002_SL0001）。本人は認証から決め、IDは受け取らない。
func (h *Handler) listStudentClasses(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	list, err := h.Attendances.StudentClasses(r.Context(), p)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]classSummaryResponse, len(list))
	for i, c := range list {
		out[i] = toSummary(c)
	}
	writeJSON(w, http.StatusOK, map[string]any{"classes": out})
}

// listStudentAttendances は listStudentAttendances（A_S0002_SL0002）。
func (h *Handler) listStudentAttendances(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	sum, rows, err := h.Attendances.StudentClassAttendances(r.Context(), p, r.PathValue("classId"))
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]map[string]any, len(rows))
	for i, a := range rows {
		out[i] = map[string]any{"date": a.Date, "attendanceStatus": statusOrNil(a.Status), "touchDatetime": strOrNil(a.TouchDatetime)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": toSummary(sum), "attendances": out})
}

func (h *Handler) listTeacherClasses(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	list, err := h.Attendances.TeacherClasses(r.Context(), p)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]classResponse, len(list))
	for i, c := range list {
		out[i] = toClass(c)
	}
	writeJSON(w, http.StatusOK, map[string]any{"classes": out})
}

func (h *Handler) listTodaySessions(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	list, err := h.Attendances.Today(r.Context(), p)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]todaySession, len(list))
	for i, x := range list {
		out[i] = toTodaySession(x.ReceptionSession, x.NotConducted)
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func attendanceRow(a service.AttendanceRow) map[string]any {
	return map[string]any{"studentId": a.StudentID, "studentCd": a.StudentCd, "studentName": a.StudentName,
		"attendanceStatus": statusOrNil(a.Status), "touchDatetime": strOrNil(a.TouchDatetime), "version": a.Version}
}

func (h *Handler) listSessionAttendances(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	l, err := h.Attendances.SessionAttendances(r.Context(), p, r.PathValue("sessionId"))
	if err != nil {
		writeError(w, err)
		return
	}
	rows := make([]map[string]any, len(l.Rows))
	for i, a := range l.Rows {
		rows[i] = attendanceRow(a)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sessionId": l.Session.ID, "subjectName": l.Class.SubjectName, "roomName": l.Class.RoomName,
		"startDatetime": l.Session.Start, "receptionStatus": int(l.Session.ReceptionStatus),
		"touchedCount": l.TouchedCount, "enrolledCount": l.EnrolledCount, "attendances": rows,
	})
}

func (h *Handler) getAbsenceSummary(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	sum, err := h.Attendances.AbsenceSummary(r.Context(), p, r.PathValue("classId"))
	if err != nil {
		writeError(w, err)
		return
	}
	rows := make([]map[string]any, len(sum.Rows))
	for i, a := range sum.Rows {
		rows[i] = map[string]any{"studentId": a.StudentID, "studentCd": a.StudentCd, "studentName": a.StudentName,
			"absentCount": a.Counts.Absent, "lateCount": a.Counts.Late, "absenceHours": a.Hours, "remainingHours": a.Remaining}
	}
	writeJSON(w, http.StatusOK, map[string]any{"classId": sum.Class.ID, "sessionHours": sum.Class.SessionHours,
		"absenceLimitHours": sum.Class.AbsenceLimitHours, "rows": rows})
}

// fixAttendance は fixAttendance（A_S0004_SD0001）。
func (h *Handler) fixAttendance(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var in struct {
		AttendanceStatus int    `json:"attendanceStatus"`
		Reason           string `json:"reason"`
		Version          int    `json:"version"`
	}
	if !decode(w, r, &in) {
		return
	}
	row, err := h.Attendances.Fix(r.Context(), p, r.PathValue("sessionId"), r.PathValue("studentId"),
		domain.AttendanceStatus(in.AttendanceStatus), in.Reason, in.Version)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, attendanceRow(row))
}

func (h *Handler) listAttendanceHistory(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	rows, err := h.Attendances.History(r.Context(), p, r.PathValue("sessionId"), r.PathValue("studentId"))
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]map[string]any, len(rows))
	for i, x := range rows {
		out[i] = map[string]any{"updateDatetime": x.UpdateDatetime, "beforeStatus": statusOrNil(x.Before),
			"afterStatus": int(x.After), "reason": x.Reason, "teacherName": x.TeacherName}
	}
	writeJSON(w, http.StatusOK, map[string]any{"histories": out})
}
