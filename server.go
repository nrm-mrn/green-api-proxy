package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	greenapi "github.com/green-api/whatsapp-api-client-golang-v2"
)

type Client interface {
	GetSettings(id, token string) (*greenapi.APIResponse, error)
	GetStateInstance(id, token string) (*greenapi.APIResponse, error)
	SendMessage(id, token, phone, message string) (*greenapi.APIResponse, error)
	SendFileByUrl(id, token, phone, url string) (*greenapi.APIResponse, error)
}

type API struct {
	Log     *log.Logger
	Client  Client
	Timeout time.Duration
}

type envelope struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
	Data    any    `json:"data,omitempty"`
}

func NewMux(l *log.Logger, c Client) *http.ServeMux {
	api := &API{Log: l, Client: c, Timeout: 5 * time.Second}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/getSettings", api.handleGetSettings)
	mux.HandleFunc("/api/getStateInstance", api.handleGetStateInstance)
	mux.HandleFunc("/api/sendMessage", api.handleSendMessage)
	mux.HandleFunc("/api/sendFileByUrl", api.handleSendFileByUrl)

	return mux
}

func replyJSON(w http.ResponseWriter, status int, data any) {
	// Sanitize Green API responses so envelope JSON encoding never fails when body isn't valid JSON: in case of errors green-api sdk may put generic html error templates coming from nginx instead of generating proper JSON values
	var safeData any = data
	if resp, ok := data.(*greenapi.APIResponse); ok && resp != nil {
		// If resp.Body is valid JSON, keep it as raw; otherwise, include it as a string.
		var bodyField any
		if len(resp.Body) == 0 {
			bodyField = nil
		} else if json.Valid(resp.Body) {
			bodyField = json.RawMessage(resp.Body)
		} else {
			bodyField = string(resp.Body)
		}
		safeData = struct {
			StatusCode    int       `json:"status_code"`
			StatusMessage []byte    `json:"status_message"`
			Body          any       `json:"body"`
			Timestamp     time.Time `json:"timestamp"`
		}{
			StatusCode:    resp.StatusCode,
			StatusMessage: resp.StatusMessage,
			Body:          bodyField,
			Timestamp:     resp.Timestamp,
		}
	}

	payload := envelope{
		Success: true,
		Data:    safeData,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		replyErrorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

func replyErrorJSON(w http.ResponseWriter, status int, message string) {
	payload := envelope{
		Success: false,
		Error:   message,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

// requirePOSTJSON ensures POST method and application/json Content-Type.
func requirePOSTJSON(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		replyErrorJSON(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed.Error())
		return false
	}
	ct := r.Header.Get("Content-Type")
	// Allow application/json with optional charset parameters
	if ct == "" || !strings.HasPrefix(strings.ToLower(ct), "application/json") {
		replyErrorJSON(w, http.StatusUnsupportedMediaType, "content type must be application/json")
		return false
	}
	return true
}
