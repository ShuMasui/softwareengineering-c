package handler

import (
	"io"
	"net/http"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/auth"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
)

// maxRosterBytes は名簿ファイルの大きさの上限。
const maxRosterBytes = 5 << 20

type rosterRowResponse struct {
	Row         int    `json:"row"`
	StudentCd   string `json:"studentCd,omitempty"`
	StudentName string `json:"studentName,omitempty"`
	Result      string `json:"result"`
	MessageID   string `json:"messageId,omitempty"`
	Message     string `json:"message,omitempty"`
}

// importEnrollments は importEnrollments（A_S0006_SD0003）。誤りが1行でもあれば 422（保存しない）。
func (h *Handler) importEnrollments(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	mode := r.URL.Query().Get("mode")
	if mode != "preview" && mode != "commit" {
		writeMessage(w, http.StatusUnprocessableEntity, domain.MsgInvalidInput, "mode は preview か commit です")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRosterBytes+1<<16)
	if err := r.ParseMultipartForm(maxRosterBytes); err != nil {
		writeMessage(w, http.StatusUnprocessableEntity, domain.MsgInvalidInput, "名簿ファイルを読み込めませんでした")
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		writeMessage(w, http.StatusUnprocessableEntity, domain.MsgInvalidInput, "名簿ファイルを選んでください")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRosterBytes+1))
	if err != nil || len(data) > maxRosterBytes {
		writeMessage(w, http.StatusUnprocessableEntity, domain.MsgInvalidInput, "名簿ファイルが大きすぎます")
		return
	}
	res, err := h.Roster.Import(r.Context(), p, r.PathValue("classId"), data, mode == "commit")
	if err != nil {
		writeError(w, err)
		return
	}
	rows := make([]rosterRowResponse, len(res.Rows))
	for i, x := range res.Rows {
		rows[i] = rosterRowResponse{x.Row, x.Cd, x.Name, x.Result, string(x.MessageID), x.Message}
	}
	body := map[string]any{"canCommit": res.CanCommit, "rows": rows}
	status := http.StatusOK
	if !res.CanCommit {
		status = http.StatusUnprocessableEntity
	} else if mode == "commit" {
		body["registeredCount"], body["invitedCount"] = res.RegisteredCount, res.InvitedCount
	}
	writeJSON(w, status, body)
}
