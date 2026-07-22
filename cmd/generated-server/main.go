package main

import (
	"io"
	"log"

	"github.com/fpawel/go-swagger-multipart-streaming-repro/generated/gen/restapi"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/generated/gen/restapi/operations"
	"github.com/fpawel/go-swagger-multipart-streaming-repro/generated/gen/restapi/operations/upload"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"
)

func main() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	spec, err := loads.Embedded(restapi.SwaggerJSON, restapi.FlatSwaggerJSON)
	if err != nil {
		log.Fatalf("load embedded Swagger specification: %v", err)
	}

	// Leave room for multipart framing around the 64 MiB file limit.
	upload.UploadFileMaxBodySize = 72 << 20

	api := operations.NewMultipartUploadAPI(spec)
	api.UploadUploadFileHandler = upload.UploadFileHandlerFunc(func(params upload.UploadFileParams) middleware.Responder {
		log.Printf("application handler started")
		defer params.File.Close()

		bytesRead, err := io.Copy(io.Discard, params.File)
		if err != nil {
			log.Printf("read upload: %v", err)
			return middleware.Error(500, err)
		}
		log.Printf("application handler finished: %d bytes", bytesRead)
		return upload.NewUploadFileNoContent()
	})

	server := restapi.NewServer(api)
	server.Port = 8081
	server.ConfigureAPI()
	log.Printf("generated go-swagger server listening on :8081")
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
}
