package main

import (
	"encoding/json"
	"net/http"
)

type credsReq struct {
	ID    string `json:"idInstance"`
	Token string `json:"apiTokenInstance"`
}

type sendMessageReq struct {
	credsReq
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

type sendFileByURLReq struct {
	credsReq
	Phone string `json:"phone"`
	URL   string `json:"url"`
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		replyErrorJSON(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return false
	}
	return true
}

func (a *API) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	if !requirePOSTJSON(w, r) {
		return
	}
	var req credsReq
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validate in order, return first error
	if err := ValidateCredentials(req.ID, req.Token); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := a.Client.GetSettings(req.ID, req.Token)
	if resp != nil {
		replyJSON(w, http.StatusOK, resp)
		return
	}
	if err != nil {
		a.logHandlerErr(r, err)
		status := http.StatusInternalServerError
		replyErrorJSON(w, status, err.Error())
		return
	}
}

func (a *API) handleGetStateInstance(w http.ResponseWriter, r *http.Request) {
	if !requirePOSTJSON(w, r) {
		return
	}
	var req credsReq
	if !decodeJSON(w, r, &req) {
		return
	}

	if err := ValidateCredentials(req.ID, req.Token); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := a.Client.GetStateInstance(req.ID, req.Token)
	if resp != nil {
		replyJSON(w, http.StatusOK, resp)
		return
	}
	if err != nil {
		a.logHandlerErr(r, err)
		status := http.StatusInternalServerError
		replyErrorJSON(w, status, err.Error())
		return
	}
}

func (a *API) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	if !requirePOSTJSON(w, r) {
		return
	}
	var req sendMessageReq
	if !decodeJSON(w, r, &req) {
		return
	}

	// First error encountered only, in order:
	if err := ValidateCredentials(req.ID, req.Token); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ValidatePhone(req.Phone); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ValidateMessage(req.Message); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := a.Client.SendMessage(req.ID, req.Token, req.Phone, req.Message)
	if resp != nil {
		replyJSON(w, http.StatusOK, resp)
		return
	}
	if err != nil {
		a.logHandlerErr(r, err)
		replyErrorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (a *API) handleSendFileByUrl(w http.ResponseWriter, r *http.Request) {
	if !requirePOSTJSON(w, r) {
		return
	}
	var req sendFileByURLReq
	if !decodeJSON(w, r, &req) {
		return
	}

	if err := ValidateCredentials(req.ID, req.Token); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ValidatePhone(req.Phone); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ValidateURL(req.URL); err != nil {
		a.logValidation(r, err)
		replyErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := a.Client.SendFileByUrl(req.ID, req.Token, req.Phone, req.URL)
	if resp != nil {
		replyJSON(w, http.StatusOK, resp)
		return
	}
	if err != nil {
		a.logHandlerErr(r, err)
		replyErrorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (a *API) logValidation(r *http.Request, err error) {
	if a.Log != nil {
		a.Log.Printf("%s %s validation error: %v", r.Method, r.URL.Path, err)
	}
}

func (a *API) logHandlerErr(r *http.Request, err error) {
	if a.Log != nil {
		a.Log.Printf("%s %s handler error: %v", r.Method, r.URL.Path, err)
	}
}
