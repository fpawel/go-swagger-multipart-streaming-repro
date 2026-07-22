package main

import (
	"context"
	"flag"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/timeline"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/internal/upload/streaming"
)

func main() {
	address := flag.String("address", ":8082", "HTTP listen address")
	flag.Parse()

	log.SetFlags(log.Ltime | log.Lmicroseconds)
	events := timeline.New(os.Stdout)
	app := func(_ context.Context, file upload.File) error {
		log.Printf("application handler received %q", file.Filename)

		written, err := io.Copy(io.Discard, file.Reader)
		if err != nil {
			log.Printf(
				"application handler failed after %d bytes: %v",
				written,
				err,
			)
			return err
		}

		log.Printf("application handler finished: %d bytes", written)
		return nil
	}

	handler := streaming.NewHandler(streaming.Config{
		MaxBodyBytes: 72 << 20,
		MaxFileBytes: 64 << 20,
	}, events, app)

	log.Printf("streaming proof-of-concept server listening on %s", *address)
	log.Fatal(http.ListenAndServe(*address, handler))
}
