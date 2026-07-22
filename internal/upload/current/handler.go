package current

import (
	"errors"
	"net/http"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/timeline"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload"
)

type Config struct {
	MaxBodyBytes   int64
	MaxParseMemory int64
}

// NewHandler mirrors the relevant ordering of the current go-swagger binder:
// first parse the complete multipart form, then invoke the application handler.
func NewHandler(cfg Config, events *timeline.Timeline, app upload.Application) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		events.Mark("server: request received")
		r.Body = http.MaxBytesReader(w, r.Body, cfg.MaxBodyBytes)

		if err := r.ParseMultipartForm(cfg.MaxParseMemory); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}

		file, header, err := r.FormFile(upload.FileField)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		events.Mark("application handler started")
		if err := app(r.Context(), upload.File{
			Filename:    header.Filename,
			ContentType: header.Header.Get("Content-Type"),
			Reader:      file,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})
}
