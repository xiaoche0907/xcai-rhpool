package httpapi

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/trae/runninghub2api/internal/browserlogin"
	"github.com/trae/runninghub2api/internal/store"
)

// POST /admin/accounts/browser-login  {"mode":"sms"|"wechat"|"window"}
func (s *Server) handleBrowserLoginStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Mode string `json:"mode"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	sess, err := s.browserLogin.Start(body.Mode)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

// GET  /admin/accounts/browser-login/{id}
// POST /admin/accounts/browser-login/{id}/sms          {"phone":"138..."}
// POST /admin/accounts/browser-login/{id}/sms/verify   {"code":"123456"}
// GET  /admin/accounts/browser-login/{id}/qrcode
// POST /admin/accounts/browser-login/{id}/qrcode/refresh
// POST /admin/accounts/browser-login/{id}/cancel
func (s *Server) handleBrowserLoginByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/admin/accounts/browser-login/"), "/")
	if rest == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	parts := strings.Split(rest, "/")
	id := parts[0]
	action := strings.Join(parts[1:], "/")

	switch action {
	case "cancel":
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		s.browserLogin.Cancel(id)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return

	case "sms":
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Phone string `json:"phone"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "参数错误"})
			return
		}
		sess, err := s.browserLogin.SendSMS(id, body.Phone)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, sess)
		return

	case "sms/verify":
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "参数错误"})
			return
		}
		sess, err := s.browserLogin.SubmitSMS(id, body.Code)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, sess)
		return

	case "qrcode", "qrcode/refresh":
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var (
			b64 string
			err error
		)
		if action == "qrcode/refresh" {
			b64, err = s.browserLogin.RefreshQR(id)
		} else {
			b64, err = s.browserLogin.QRCode(id)
		}
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"qr_base64": b64})
		return

	case "":
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		sess, ok := s.browserLogin.Get(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "登录会话不存在或已过期"})
			return
		}
		out := map[string]any{
			"id":         sess.ID,
			"mode":       sess.Mode,
			"status":     sess.Status,
			"step":       sess.Step,
			"message":    sess.Message,
			"phone":      sess.Phone,
			"email":      sess.Email,
			"nick_name":  sess.NickName,
			"qr_base64":  sess.QRBase64,
			"account_id": sess.AccountID,
		}
		if sess.Status == browserlogin.StatusSuccess && sess.AccountID == 0 {
			a, _ := actorFromRequest(r)
			acc, err := s.createAccountFromBrowserLogin(a, id)
			if err != nil {
				out["status"] = browserlogin.StatusFailed
				out["message"] = "登录成功但写入号池失败: " + err.Error()
				writeJSON(w, http.StatusOK, out)
				return
			}
			out["account_id"] = acc.ID
			out["account"] = acc
		}
		writeJSON(w, http.StatusOK, out)
		return
	}

	w.WriteHeader(http.StatusNotFound)
}

// createAccountFromBrowserLogin 把捕获到的 token + 指纹写成号池账号（按 email 幂等）。
func (s *Server) createAccountFromBrowserLogin(a Actor, sid string) (store.Account, error) {
	res, ok := s.browserLogin.Result(sid)
	if !ok {
		return store.Account{}, fmt.Errorf("登录结果不存在")
	}
	email := strings.TrimSpace(res.Email)
	if email == "" {
		key := strings.TrimSpace(res.UserID)
		if key == "" {
			key = sid
		}
		email = "rh-" + key + "@browser-login.local"
	}
	source := "browser"
	if res.Site != "" && strings.Contains(res.Site, "runninghub.cn") {
		source = "browser-wechat"
	}
	body := store.Account{
		UserID:          a.UserID,
		Email:           email,
		AccessToken:     strings.TrimSpace(res.AccessToken),
		RefreshToken:    strings.TrimSpace(res.RefreshToken),
		Identify:        strings.TrimSpace(res.Identify),
		RHUserID:        strings.TrimSpace(res.UserID),
		NickName:        strings.TrimSpace(res.NickName),
		AnonymousID:     strings.TrimSpace(res.AnonymousID),
		FingerprintJSON: res.FingerprintJSON,
		Source:          source,
		Status:          "active",
	}
	acc, err := s.store.UpsertAccount(body)
	if err != nil {
		return store.Account{}, err
	}
	s.browserLogin.BindAccount(sid, acc.ID)
	if tid := s.autoBindDefaultTeam(acc); tid != "" {
		acc.TeamID = tid
	}
	return acc, nil
}

// autoBindDefaultTeam 在扫码/验证码登录入库后，自动把账号绑到上游的「当前团队」。
// 个人空间余额通常为 0，不绑团队会直接报积分不足，所以这里默认走团队。
func (s *Server) autoBindDefaultTeam(acc store.Account) string {
	if acc.TeamID != "" || acc.AccessToken == "" {
		return ""
	}
	sess, err := s.egress.NewClientForAccount(acc, s.cfg.BaseURL)
	if err != nil {
		log.Printf("[browser-login] account=%d 自动绑团队失败（建会话）: %v", acc.ID, err)
		return ""
	}
	if at := strings.TrimSpace(acc.AccessToken); at != "" {
		sess.Client.SetAccessToken(at)
	}
	raw, err := sess.Client.MyTeams()
	if err != nil {
		log.Printf("[browser-login] account=%d 自动绑团队失败（查团队）: %v", acc.ID, err)
		return ""
	}
	pick := pickCurrentTeam(raw)
	if pick == "" {
		log.Printf("[browser-login] account=%d 不属于任何团队，保持个人空间", acc.ID)
		return ""
	}
	if err := s.store.UpdateAccountTeamID(acc.ID, pick); err != nil {
		log.Printf("[browser-login] account=%d 写入团队失败: %v", acc.ID, err)
		return ""
	}
	log.Printf("[browser-login] account=%d 已自动绑定团队 %s", acc.ID, pick)
	return pick
}