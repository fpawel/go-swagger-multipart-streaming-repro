package streaming

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/timeline"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload"
)

func TestFileLimitReturnsUnprocessableEntity(t *testing.T) {
	handler := NewHandler(Config{MaxBodyBytes: 1 << 20, MaxFileBytes: 4}, timeline.New(nil), copyApplication)
	request := multipartRequest(t, []byte("12345"))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected %d, got %d: %s", http.StatusUnprocessableEntity, response.Code, response.Body.String())
	}
}

func TestBodyLimitReturnsRequestEntityTooLarge(t *testing.T) {
	handler := NewHandler(Config{MaxBodyBytes: 32, MaxFileBytes: 1 << 20}, timeline.New(nil), copyApplication)
	request := multipartRequest(t, bytes.Repeat([]byte("x"), 128))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected %d, got %d: %s", http.StatusRequestEntityTooLarge, response.Code, response.Body.String())
	}
}

func copyApplication(_ context.Context, file upload.File) error {
	_, err := io.Copy(io.Discard, file.Reader)
	return err
}

func multipartRequest(t *testing.T, content []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(upload.FileField, "payload.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}
