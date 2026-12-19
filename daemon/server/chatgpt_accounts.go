package server

import (
	"net/http"

	"zbot/daemon/server/apigen"
)

const chatGPTAccountPath = "/api/model-accounts/chatgpt"

// authorizeChatGPTOperator restricts account management to the local daemon
// host, even when ordinary chat and model settings are exposed on the LAN.
func (s *Server) authorizeChatGPTOperator(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	for _, header := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-IP"} {
		if len(r.Header.Values(header)) != 0 {
			writeError(w, http.StatusForbidden, "loopback_required", "ChatGPT account management requires a direct local connection")
			return false
		}
	}
	if !connectorLocalRequest(r) || (r.Header.Get("Origin") != "" && !connectorSameOrigin(r)) {
		writeError(w, http.StatusForbidden, "loopback_required", "ChatGPT account management requires a direct local connection")
		return false
	}
	if s.apiToken != "" && (len(r.Header.Values("Authorization")) != 1 || !s.v1Authorized(r)) {
		w.Header().Set("WWW-Authenticate", `Bearer realm="karta-operator"`)
		writeError(w, http.StatusUnauthorized, "unauthorized", "a current operator token is required")
		return false
	}
	return true
}

// GetChatGPTAccountStatus is a passive readiness read. The account runtime
// remains fenced until registration and inference admission are implemented.
func (s *Server) GetChatGPTAccountStatus(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeChatGPTOperator(w, r) {
		return
	}
	reason := apigen.RuntimeNotReady
	writeJSON(w, http.StatusOK, apigen.ChatGPTAccountStatus{
		Available: false, Reason: &reason, Accounts: []apigen.ChatGPTAccount{},
	})
}

// chatGPTUnavailable returns the documented readiness response before any
// account mutation, callback listener, credential resolution, or network call.
func (s *Server) chatGPTUnavailable(w http.ResponseWriter, r *http.Request) {
	if s.authorizeChatGPTOperator(w, r) {
		writeError(w, http.StatusServiceUnavailable, "chatgpt_provider_not_ready", "ChatGPT account connections are not available yet")
	}
}

// BeginChatGPTAuthorization admits no authorization while the runtime is fenced.
func (s *Server) BeginChatGPTAuthorization(w http.ResponseWriter, r *http.Request) {
	s.chatGPTUnavailable(w, r)
}

// GetChatGPTAuthorization reports unavailable while attempts cannot exist.
func (s *Server) GetChatGPTAuthorization(w http.ResponseWriter, r *http.Request, _ apigen.ChatGPTAttemptID) {
	s.chatGPTUnavailable(w, r)
}

// CancelChatGPTAuthorization reports unavailable while attempts cannot exist.
func (s *Server) CancelChatGPTAuthorization(w http.ResponseWriter, r *http.Request, _ apigen.ChatGPTAttemptID) {
	s.chatGPTUnavailable(w, r)
}

// SetChatGPTAccountEnabled admits no connection changes while fenced.
func (s *Server) SetChatGPTAccountEnabled(w http.ResponseWriter, r *http.Request, _ apigen.ChatGPTAccountID) {
	s.chatGPTUnavailable(w, r)
}

// DisconnectChatGPTAccount admits no connection changes while fenced.
func (s *Server) DisconnectChatGPTAccount(w http.ResponseWriter, r *http.Request, _ apigen.ChatGPTAccountID) {
	s.chatGPTUnavailable(w, r)
}
