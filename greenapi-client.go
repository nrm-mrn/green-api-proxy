package main

import (
	"fmt"
	"log"
	"net/url"
	"path"
	"strings"

	greenapi "github.com/green-api/whatsapp-api-client-golang-v2"
)

// GreenAPIClient implements the server.Client interface using the official SDK.
type GreenAPIClient struct {
	Log *log.Logger
}

var (
	defaultAPIURL   = "https://api.green-api.com"
	defaultMediaURL = "https://media.green-api.com"
)

func newSDK(id, token string) greenapi.GreenAPI {
	return greenapi.GreenAPI{
		APIURL:           defaultAPIURL,
		MediaURL:         defaultMediaURL,
		IDInstance:       id,
		APITokenInstance: token,
	}
}

func (c *GreenAPIClient) GetSettings(id, token string) (*greenapi.APIResponse, error) {
	sdk := newSDK(id, token)
	resp, err := sdk.Account().GetSettings()
	if resp != nil {
		return resp, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("no response from Green API")
}

func (c *GreenAPIClient) GetStateInstance(id, token string) (*greenapi.APIResponse, error) {
	sdk := newSDK(id, token)
	resp, err := sdk.Account().GetStateInstance()
	if resp != nil {
		return resp, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("no response from Green API")
}

func (c *GreenAPIClient) SendMessage(
	id, token, phone, message string,
) (*greenapi.APIResponse, error) {
	sdk := newSDK(id, token)
	chatID := chatIDFromPhone(phone)
	resp, err := sdk.Sending().SendMessage(chatID, message)
	if resp != nil {
		return resp, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("no response from Green API")
}

func (c *GreenAPIClient) SendFileByUrl(
	id, token, phone, fileURL string,
) (*greenapi.APIResponse, error) {
	sdk := newSDK(id, token)
	chatID := chatIDFromPhone(phone)
	fileName := deriveFileName(fileURL)
	resp, err := sdk.Sending().SendFileByUrl(chatID, fileURL, fileName)
	if resp != nil {
		return resp, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("no response from Green API")
}

// Helpers

func chatIDFromPhone(phone string) string {
	p := strings.TrimSpace(phone)
	p = strings.TrimPrefix(p, "+")
	return p + "@c.us"
}

func deriveFileName(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" {
		return "file"
	}
	base := path.Base(u.Path)
	if base == "" || base == "/" || strings.HasSuffix(base, "/") {
		return "file"
	}
	return base
}
