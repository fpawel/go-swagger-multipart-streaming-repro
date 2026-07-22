package streaming

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/timeline"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload"
)

var ErrFileTooLarge = errors.New("uploaded file exceeds the configured limit")

type Config struct {
	MaxBodyBytes int64
	MaxFileBytes int64
}

// NewHandler is a deliberately small proof of concept, not a production-ready
// replacement for go-openapi/runtime.BindForm. It supports exactly one file
// part named "file" and invokes the application while that part is still being
// received from the client.
func NewHandler(cfg Config, events *timeline.Timeline, app upload.Application) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		events.Mark("server: request received")
		r.Body = http.MaxBytesReader(w, r.Body, cfg.MaxBodyBytes)

		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			http.Error(w, "expected multipart/form-data", http.StatusBadRequest)
			return
		}
		boundary := params["boundary"]
		if boundary == "" {
			http.Error(w, "multipart boundary is missing", http.StatusBadRequest)
			return
		}

		reader := multipart.NewReader(r.Body, boundary)
		part, err := reader.NextPart()
		if err != nil {
			writeMultipartError(w, err)
			return
		}
		defer part.Close()

		if part.FormName() != upload.FileField || part.FileName() == "" {
			http.Error(w, fmt.Sprintf("first part must be file field %q", upload.FileField), http.StatusBadRequest)
			return
		}

		events.Mark("application handler started")
		limited := &maxFileReader{reader: part, remaining: cfg.MaxFileBytes}
		if err := app(r.Context(), upload.File{
			Filename:    part.FileName(),
			ContentType: part.Header.Get("Content-Type"),
			Reader:      limited,
		}); err != nil {
			if errors.Is(err, ErrFileTooLarge) {
				http.Error(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if _, err := reader.NextPart(); !errors.Is(err, io.EOF) {
			if err == nil {
				http.Error(w, "only one multipart part is supported by this proof of concept", http.StatusBadRequest)
				return
			}
			writeMultipartError(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})
}

func writeMultipartError(w http.ResponseWriter, err error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, err.Error(), http.StatusBadRequest)
}

type maxFileReader struct {
	reader    io.Reader
	remaining int64
	exceeded  bool
}

func (r *maxFileReader) Read(p []byte) (int, error) {
	if r.exceeded {
		return 0, ErrFileTooLarge
	}

	maxRead := r.remaining + 1
	if maxRead < int64(len(p)) {
		p = p[:maxRead]
	}

	n, err := r.reader.Read(p)
	if int64(n) <= r.remaining {
		r.remaining -= int64(n)
		return n, err
	}

	allowed := int(r.remaining)
	r.remaining = 0
	r.exceeded = true
	if allowed > 0 {
		return allowed, nil
	}
	return 0, ErrFileTooLarge
}
