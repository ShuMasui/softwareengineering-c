package handler

import (
	"net/http"
	"time"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/service"
)

func formatTime(t time.Time) string { return t.Format(domain.DatetimeLayout) }

// listReceptionSessions は listReceptionSessions。serverTime で受付アプリが時計のずれを補正する。
func (h *Handler) listReceptionSessions(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	list, now, err := h.Reception.List(r.Context(), p)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]todaySession, len(list))
	for i, x := range list {
		out[i] = toTodaySession(x, false)
	}
	writeJSON(w, http.StatusOK, map[string]any{"serverTime": formatTime(now), "sessions": out})
}

func (h *Handler) startReception(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	id := r.PathValue("sessionId")
	res, err := h.Reception.Start(r.Context(), p, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessionId": id, "receptionToken": res.Token, "serverTime": formatTime(res.ServerTime)})
}

func (h *Handler) stopReception(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	res, err := h.Reception.Stop(r.Context(), p, r.PathValue("sessionId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"touchedCount": res.TouchedCount, "enrolledCount": res.EnrolledCount, "autoAbsentCount": res.AutoAbsentCount})
}

// ReceptionTokenHeader は受付開始で発行したトークンを送るヘッダ。
const ReceptionTokenHeader = "X-Reception-Token"

// touchCard は touchCard。成功・申告済み・エラーのどれも HTTP 200 で、resultDiv に入れて返す。
func (h *Handler) touchCard(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	var in struct {
		SessionID string `json:"sessionId"`
		CardUID   string `json:"cardUid"`
	}
	if !decode(w, r, &in) {
		return
	}
	res, err := h.Reception.Touch(r.Context(), p, r.Header.Get(ReceptionTokenHeader), in.SessionID, in.CardUID)
	if err != nil {
		writeError(w, err)
		return
	}
	body := map[string]any{
		"resultDiv": int(res.ResultDiv), "messageId": string(res.MessageID), "message": res.Message,
		"touchedCount": res.TouchedCount, "enrolledCount": res.EnrolledCount, "serverTime": formatTime(res.ServerTime),
	}
	if res.ResultDiv == domain.ResultAccepted {
		body["attendanceStatus"] = int(res.Status)
	}
	writeJSON(w, http.StatusOK, body)
}

// todaySession は api.yml の TodaySession。
type todaySession struct {
	SessionID       string `json:"sessionId"`
	ClassID         string `json:"classId"`
	SubjectName     string `json:"subjectName"`
	RoomName        string `json:"roomName"`
	StartDatetime   string `json:"startDatetime"`
	EndDatetime     string `json:"endDatetime"`
	SessionDiv      int    `json:"sessionDiv"`
	ReceptionStatus int    `json:"receptionStatus"`
	TouchedCount    int    `json:"touchedCount"`
	EnrolledCount   int    `json:"enrolledCount"`
	NotConducted    bool   `json:"notConducted"`
}

func toTodaySession(x service.ReceptionSession, notConducted bool) todaySession {
	s := x.Session
	return todaySession{s.ID, s.ClassID, x.SubjectName, x.RoomName, s.Start, s.End, int(s.Div), int(s.ReceptionStatus),
		x.TouchedCount, x.EnrolledCount, notConducted}
}
