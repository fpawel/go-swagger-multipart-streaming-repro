package experiment

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/timeline"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload/current"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload/streaming"
)

type Mode string

const (
	ModeCurrent   Mode = "current"
	ModeStreaming Mode = "streaming-poc"
)

type Result struct {
	Mode                     Mode
	HandlerStartedWhilePause bool
	HTTPStatus               int
	Events                   []timeline.Event
}

func Run(ctx context.Context, mode Mode, out io.Writer) (Result, error) {
	events := timeline.New(out)
	appStarted := make(chan struct{})
	var startOnce sync.Once

	app := func(_ context.Context, file upload.File) error {
		startOnce.Do(func() { close(appStarted) })
		events.Mark("application: copy started")
		_, err := io.Copy(io.Discard, file.Reader)
		if err != nil {
			return err
		}
		events.Mark("application: copy finished")
		return nil
	}

	const max = 2 << 20
	var handler http.Handler
	switch mode {
	case ModeCurrent:
		handler = current.NewHandler(current.Config{MaxBodyBytes: max, MaxParseMemory: max}, events, app)
	case ModeStreaming:
		handler = streaming.NewHandler(streaming.Config{MaxBodyBytes: max, MaxFileBytes: max}, events, app)
	default:
		return Result{}, fmt.Errorf("unknown mode %q", mode)
	}

	server := httptest.NewServer(handler)
	defer server.Close()

	paused := make(chan struct{})
	resume := make(chan struct{})
	response := make(chan responseResult, 1)

	go sendPausedUpload(ctx, server.URL, events, paused, resume, response)

	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case <-paused:
	}

	startedWhilePaused := false
	select {
	case <-appStarted:
		startedWhilePaused = true
	case <-time.After(250 * time.Millisecond):
	}

	close(resume)

	var responseValue responseResult
	select {
	case <-ctx.Done():
		return Result{}, ctx.Err()
	case responseValue = <-response:
	}
	if responseValue.err != nil {
		return Result{}, responseValue.err
	}

	return Result{
		Mode:                     mode,
		HandlerStartedWhilePause: startedWhilePaused,
		HTTPStatus:               responseValue.status,
		Events:                   events.Events(),
	}, nil
}

type responseResult struct {
	status int
	err    error
}

func sendPausedUpload(
	ctx context.Context,
	url string,
	events *timeline.Timeline,
	paused chan<- struct{},
	resume <-chan struct{},
	response chan<- responseResult,
) {
	pipeReader, pipeWriter := io.Pipe()
	writer := multipart.NewWriter(pipeWriter)

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, pipeReader)
	if err != nil {
		response <- responseResult{err: err}
		return
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())

	go func() {
		defer pipeWriter.Close()

		part, err := writer.CreateFormFile(upload.FileField, "payload.bin")
		if err != nil {
			_ = pipeWriter.CloseWithError(err)
			return
		}

		events.Mark("client: upload started")
		if _, err := part.Write(make([]byte, 64<<10)); err != nil {
			_ = pipeWriter.CloseWithError(err)
			return
		}
		events.Mark("client: paused after first chunk")
		close(paused)

		select {
		case <-ctx.Done():
			_ = pipeWriter.CloseWithError(ctx.Err())
			return
		case <-resume:
		}

		if _, err := part.Write(make([]byte, 192<<10)); err != nil {
			_ = pipeWriter.CloseWithError(err)
			return
		}
		if err := writer.Close(); err != nil {
			_ = pipeWriter.CloseWithError(err)
			return
		}
		events.Mark("client: upload body closed")
	}()

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		response <- responseResult{err: err}
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	events.Mark("client: response received")
	response <- responseResult{status: resp.StatusCode}
}
