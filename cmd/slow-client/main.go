package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

func main() {
	url := flag.String("url", "http://localhost:8081/api/upload", "upload endpoint")
	size := flag.Int64("size", 8<<20, "file size in bytes")
	chunkSize := flag.Int("chunk-size", 64<<10, "chunk size in bytes")
	pauseAfter := flag.Int64("pause-after", 64<<10, "pause after this many file bytes")
	pause := flag.Duration("pause", 3*time.Second, "pause duration")
	flag.Parse()

	if *size <= 0 || *chunkSize <= 0 || *pauseAfter < 0 {
		log.Fatal("size and chunk-size must be positive; pause-after must be non-negative")
	}

	log.SetFlags(log.Ltime | log.Lmicroseconds)
	pipeReader, pipeWriter := io.Pipe()
	writer := multipart.NewWriter(pipeWriter)

	request, err := http.NewRequest(http.MethodPost, *url, pipeReader)
	if err != nil {
		log.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())

	go writeBody(pipeWriter, writer, *size, *chunkSize, *pauseAfter, *pause)

	log.Printf("request started: %s", *url)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(os.Stdout, response.Body)
	log.Printf("response received: %s", response.Status)
}

func writeBody(
	pipeWriter *io.PipeWriter,
	writer *multipart.Writer,
	size int64,
	chunkSize int,
	pauseAfter int64,
	pause time.Duration,
) {
	defer pipeWriter.Close()

	part, err := writer.CreateFormFile("file", "payload.bin")
	if err != nil {
		_ = pipeWriter.CloseWithError(err)
		return
	}

	buffer := make([]byte, chunkSize)
	var written int64
	paused := false
	for written < size {
		remaining := size - written
		toWrite := len(buffer)
		if int64(toWrite) > remaining {
			toWrite = int(remaining)
		}
		if _, err := part.Write(buffer[:toWrite]); err != nil {
			_ = pipeWriter.CloseWithError(err)
			return
		}

		written += int64(toWrite)

		const logStep int64 = 1 << 20 // 1 MiB

		// Первый чанк нужен для демонстрации паузы.
		// Далее логируем каждый полный MiB и итоговый размер.
		if written == int64(toWrite) || written%logStep == 0 || written == size {
			log.Printf("client wrote %s", byteCount(written))
		}

		if !paused && written >= pauseAfter {
			paused = true
			log.Printf("client paused for %s", pause)
			time.Sleep(pause)
			log.Printf("client resumed")
		}
	}

	if err := writer.Close(); err != nil {
		_ = pipeWriter.CloseWithError(err)
		return
	}
	log.Printf("multipart body closed")
}

func byteCount(value int64) string {
	const mib = 1 << 20
	if value >= mib {
		return fmt.Sprintf("%.2f MiB", float64(value)/mib)
	}
	return fmt.Sprintf("%d bytes", value)
}
