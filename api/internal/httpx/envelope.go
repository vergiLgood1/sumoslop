package httpx

import (
	"encoding/json"
	"net/http"
	"time"
)

type envelope struct {
	Success bool              `json:"success"`
	Time    string            `json:"time"`
	Total   *int              `json:"total,omitempty"`
	Data    any               `json:"data,omitempty"`
	Message string            `json:"message,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

func write(w http.ResponseWriter, status int, body envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// OK writes a success envelope carrying a single resource.
func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, envelope{Success: true, Time: now(), Data: data})
}

// Created writes a 201 success envelope.
func Created(w http.ResponseWriter, data any) {
	write(w, http.StatusCreated, envelope{Success: true, Time: now(), Data: data})
}

// List writes a success envelope carrying a page of resources and the total count.
func List(w http.ResponseWriter, data any, total int) {
	write(w, http.StatusOK, envelope{Success: true, Time: now(), Total: &total, Data: data})
}

// Fail writes an error envelope with an explicit status.
func Fail(w http.ResponseWriter, status int, message string, fields map[string]string) {
	write(w, status, envelope{Success: false, Time: now(), Message: message, Errors: fields})
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }
