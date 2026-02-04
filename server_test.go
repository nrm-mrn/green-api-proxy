package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setupAPI(t *testing.T, c Client) (string, func()) {
	t.Helper()
	if c == nil {
		c = &MockClient{}
	}
	ts := httptest.NewServer(NewMux(log.New(io.Discard, "", 0), c))
	return ts.URL, func() { ts.Close() }
}

func TestAPI(t *testing.T) {
	longMsg := strings.Repeat("a", MaxMessageLen+1)

	testCases := []struct {
		name        string
		method      string
		path        string
		body        any
		contentType string
		client      Client
		expCode     int
		expContains string
		wantSuccess *bool
	}{
		{
			name:   "GetSettings_OK",
			path:   "/api/getSettings",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
			},
			expCode:     http.StatusOK,
			wantSuccess: ptrBool(true),
		},
		{
			name:   "GetSettings_MissingID",
			path:   "/api/getSettings",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "",
				"apiTokenInstance": "tok1",
			},
			expCode:     http.StatusBadRequest,
			expContains: "idInstance is required",
			wantSuccess: ptrBool(false),
		},
		{
			name:    "GetSettings_WrongMethod",
			path:    "/api/getSettings",
			method:  http.MethodGet,
			expCode: http.StatusMethodNotAllowed,
		},
		{
			name:        "GetSettings_UnsupportedMediaType",
			path:        "/api/getSettings",
			method:      http.MethodPost,
			body:        map[string]any{},
			contentType: "text/plain",
			expCode:     http.StatusUnsupportedMediaType,
		},
		{
			name:   "GetStateInstance_OK",
			path:   "/api/getStateInstance",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
			},
			expCode:     http.StatusOK,
			wantSuccess: ptrBool(true),
		},
		{
			name:   "GetStateInstance_MissingToken",
			path:   "/api/getStateInstance",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "",
			},
			expCode:     http.StatusBadRequest,
			expContains: "apiTokenInstance is required",
			wantSuccess: ptrBool(false),
		},
		{
			name:   "SendMessage_OK",
			path:   "/api/sendMessage",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "+1234567890",
				"message":          "hello",
			},
			expCode:     http.StatusOK,
			wantSuccess: ptrBool(true),
		},
		{
			name:   "SendMessage_InvalidPhone",
			path:   "/api/sendMessage",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "123",
				"message":          "hello",
			},
			expCode:     http.StatusBadRequest,
			expContains: "E.164",
			wantSuccess: ptrBool(false),
		},
		{
			name:   "SendMessage_EmptyMessage",
			path:   "/api/sendMessage",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "+1234567890",
				"message":          "",
			},
			expCode:     http.StatusBadRequest,
			expContains: "cannot be empty",
			wantSuccess: ptrBool(false),
		},
		{
			name:   "SendMessage_TooLong",
			path:   "/api/sendMessage",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "+1234567890",
				"message":          longMsg,
			},
			expCode:     http.StatusBadRequest,
			expContains: "exceeds",
			wantSuccess: ptrBool(false),
		},
		{
			name:   "SendFileByUrl_OK",
			path:   "/api/sendFileByUrl",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "+1234567890",
				"url":              "https://example.com/file.pdf",
			},
			expCode:     http.StatusOK,
			wantSuccess: ptrBool(true),
		},
		{
			name:   "SendFileByUrl_InvalidURL",
			path:   "/api/sendFileByUrl",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "+1234567890",
				"url":              "ftp://example.com/file.pdf",
			},
			expCode:     http.StatusBadRequest,
			expContains: "http",
			wantSuccess: ptrBool(false),
		},
		{
			name:   "SendFileByUrl_InvalidPhone",
			path:   "/api/sendFileByUrl",
			method: http.MethodPost,
			body: map[string]any{
				"idInstance":       "id1",
				"apiTokenInstance": "tok1",
				"phone":            "123",
				"url":              "https://example.com/file.pdf",
			},
			expCode:     http.StatusBadRequest,
			wantSuccess: ptrBool(false),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			base, cleanup := setupAPI(t, tc.client)
			defer cleanup()

			var reqBody io.Reader
			if tc.body != nil {
				b, _ := json.Marshal(tc.body)
				reqBody = bytes.NewReader(b)
			}

			method := tc.method
			if method == "" {
				method = http.MethodPost
			}
			req, _ := http.NewRequest(method, base+tc.path, reqBody)

			// Content-Type handling
			ct := tc.contentType
			if ct == "" && tc.body != nil && method != http.MethodGet {
				ct = "application/json"
			}
			if ct != "" {
				req.Header.Set("Content-Type", ct)
			}

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("request error: %v", err)
			}
			defer res.Body.Close()

			if res.StatusCode != tc.expCode {
				t.Fatalf("expected %d, got %d", tc.expCode, res.StatusCode)
			}

			data, _ := io.ReadAll(res.Body)
			if tc.expContains != "" && !bytes.Contains(data, []byte(tc.expContains)) {
				t.Fatalf("expected response to contain %q, got %s", tc.expContains, string(data))
			}

			if tc.wantSuccess != nil {
				var m map[string]any
				_ = json.Unmarshal(data, &m)
				got, _ := m["success"].(bool)
				if got != *tc.wantSuccess {
					t.Fatalf(
						"expected success=%v, got %v. body=%s",
						*tc.wantSuccess,
						got,
						string(data),
					)
				}
			}
		})
	}
}

func ptrBool(b bool) *bool { return &b }
