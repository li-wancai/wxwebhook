package wechatsend

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendTextMessage(t *testing.T) {
	// Setup test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	client := &Client{
		webhookURL: ts.URL,
		httpClient: &http.Client{},
	}

	msg := TextMessage{
		Content: "test message",
	}

	if err := client.Send(msg); err != nil {
		t.Errorf("Send() error = %v", err)
	}
}

func TestSendMarkdownMessage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer ts.Close()

	client := &Client{
		webhookURL: ts.URL,
		httpClient: &http.Client{},
	}

	msg := MarkdownMessage{
		Content: "# Test",
	}

	if err := client.Send(msg); err != nil {
		t.Errorf("Send() error = %v", err)
	}
}

func TestSendErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	client := &Client{
		webhookURL: ts.URL,
		httpClient: &http.Client{},
	}

	msg := TextMessage{
		Content: "test message",
	}

	if err := client.Send(msg); err == nil {
		t.Error("Expected error for non-200 status code")
	}
}

func TestUploadMedia(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"errcode":0,"errmsg":"ok","media_id":"test_media_id"}`))
	}))
	defer ts.Close()

	client := &Client{
		webhookURL: ts.URL,
		httpClient: &http.Client{},
	}

	// In real test, you should create a temporary file
	// For test purpose, we'll just test the error case
	_, err := client.UploadMedia("key", "nonexistent_file", "file")
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}
