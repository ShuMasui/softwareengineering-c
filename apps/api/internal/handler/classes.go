package handler

import (
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

type classResponse struct {
	ClassID           string `json:"classId"`
	SubjectName       string `json:"subjectName"`
	RoomName          string `json:"roomName"`
	SessionHours      int    `json:"sessionHours"`
	AbsenceLimitHours int    `json:"absenceLimitHours"`
}

func toClass(c domain.Class) classResponse {
	return classResponse{c.ID, c.SubjectName, c.RoomName, c.SessionHours, c.AbsenceLimitHours}
}

type sessionResponse struct {
	SessionID       string `json:"sessionId"`
	ClassID         string `json:"classId"`
	StartDatetime   string `json:"startDatetime"`
	EndDatetime     string `json:"endDatetime"`
	SessionDiv      int    `json:"sessionDiv"`
	ReceptionStatus int    `json:"receptionStatus"`
}

func toSession(s domain.Session) sessionResponse {
	return sessionResponse{s.ID, s.ClassID, s.Start, s.End, int(s.Div), int(s.ReceptionStatus)}
}

type classBody struct {
	SubjectName       string `json:"subjectName"`
	RoomName          string `json:"roomName"`
	SessionHours      int    `json:"sessionHours"`
	AbsenceLimitHours int    `json:"absenceLimitHours"`
}

func (b classBody) input() service.ClassInput {
	return service.ClassInput{SubjectName: b.SubjectName, RoomName: b.RoomName, SessionHours: b.SessionHours, AbsenceLimitHours: b.AbsenceLimitHours}
}

func (h *Handler) listPeriods(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	list, err := h.Classes.ListPeriods(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	type period struct {
		PeriodSeq int    `json:"periodSeq"`
		StartTm   string `json:"startTm"`
		EndTm     string `json:"endTm"`
	}
	out := make([]period, len(list))
	for i, p := range list {
		out[i] = period{p.Seq, p.StartTm, p.EndTm}
	}
	writeJSON(w, http.StatusOK, map[string]any{"periods": out})
}

// createClass は createClass（A_S0006_SD0001）。
func (h *Handler) createClass(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var in struct {
		classBody
		Schedule struct {
			DayDiv    int    `json:"dayDiv"`
			PeriodSeq int    `json:"periodSeq"`
			StartDt   string `json:"startDt"`
			EndDt     string `json:"endDt"`
		} `json:"schedule"`
	}
	if !decode(w, r, &in) {
		return
	}
	sc := in.Schedule
	c, n, err := h.Classes.Create(r.Context(), p, in.input(), service.ScheduleInput{DayDiv: sc.DayDiv, PeriodSeq: sc.PeriodSeq, StartDt: sc.StartDt, EndDt: sc.EndDt})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"class": toClass(c), "sessionsCreated": n})
}

func (h *Handler) getClass(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	c, err := h.Classes.Get(r.Context(), p, r.PathValue("classId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toClass(c))
}

func (h *Handler) updateClass(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var in classBody
	if !decode(w, r, &in) {
		return
	}
	c, err := h.Classes.Update(r.Context(), p, r.PathValue("classId"), in.input())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toClass(c))
}

func (h *Handler) listClassSessions(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	list, err := h.Classes.ListSessions(r.Context(), p, r.PathValue("classId"))
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]sessionResponse, len(list))
	for i, s := range list {
		out[i] = toSession(s)
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (h *Handler) createMakeupSession(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var in struct {
		StartDatetime string `json:"startDatetime"`
		EndDatetime   string `json:"endDatetime"`
	}
	if !decode(w, r, &in) {
		return
	}
	s, err := h.Classes.CreateMakeup(r.Context(), p, r.PathValue("classId"), in.StartDatetime, in.EndDatetime)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSession(s))
}

func (h *Handler) updateSession(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var in struct {
		StartDatetime string `json:"startDatetime"`
		EndDatetime   string `json:"endDatetime"`
		SessionDiv    int    `json:"sessionDiv"`
	}
	if !decode(w, r, &in) {
		return
	}
	s, err := h.Classes.UpdateSession(r.Context(), p, r.PathValue("sessionId"), in.StartDatetime, in.EndDatetime, domain.SessionDiv(in.SessionDiv))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toSession(s))
}
