package main

import (
	"encoding/json"
	"time"

	greenapi "github.com/green-api/whatsapp-api-client-golang-v2"
)

// mockClient acts as a temporary client mock that returns canned responses.
type MockClient struct{}

func (m *MockClient) GetSettings(id, token string) (*greenapi.APIResponse, error) {
	body := map[string]any{
		"wid":               "110000000000@c.us",
		"countryInstance":   "US",
		"webhookUrl":        "https://example.com/webhook",
		"delaySendMessages": 0,
	}
	raw, _ := json.Marshal(body)
	return &greenapi.APIResponse{
		StatusCode:    200,
		StatusMessage: []byte("OK"),
		Body:          json.RawMessage(raw),
		Timestamp:     time.Now(),
	}, nil
}

func (m *MockClient) GetStateInstance(id, token string) (*greenapi.APIResponse, error) {
	body := map[string]any{
		"stateInstance": "authorized",
	}
	raw, _ := json.Marshal(body)
	return &greenapi.APIResponse{
		StatusCode:    200,
		StatusMessage: []byte("OK"),
		Body:          json.RawMessage(raw),
		Timestamp:     time.Now(),
	}, nil
}

func (m *MockClient) SendMessage(id, token, phone, message string) (*greenapi.APIResponse, error) {
	body := map[string]any{
		"idMessage": "ABCD1234",
	}
	raw, _ := json.Marshal(body)
	return &greenapi.APIResponse{
		StatusCode:    200,
		StatusMessage: []byte("OK"),
		Body:          json.RawMessage(raw),
		Timestamp:     time.Now(),
	}, nil
}

func (m *MockClient) SendFileByUrl(id, token, phone, url string) (*greenapi.APIResponse, error) {
	body := map[string]any{
		"idMessage": "EFGH5678",
	}
	raw, _ := json.Marshal(body)
	return &greenapi.APIResponse{
		StatusCode:    200,
		StatusMessage: []byte("OK"),
		Body:          json.RawMessage(raw),
		Timestamp:     time.Now(),
	}, nil
}
