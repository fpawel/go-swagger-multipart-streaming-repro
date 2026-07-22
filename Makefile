GO ?= go
SWAGGER ?= $(GO) tool swagger

GENERATED_DIR := generated/gen

.PHONY: test demo generate-current run-current run-streaming client-current client-streaming clean

test:
	$(GO) test ./...

demo:
	$(GO) run ./cmd/demo

generate-current:
	rm -rf $(GENERATED_DIR)
	mkdir -p $(GENERATED_DIR)
	$(SWAGGER) generate server \
		--name MultipartUpload \
		--target $(GENERATED_DIR) \
		--spec ./api/swagger.yaml \
		--exclude-main
	$(GO) fmt ./$(GENERATED_DIR)/...
	$(GO) mod tidy

run-current:
	@test -d $(GENERATED_DIR) || { echo "generated code is missing; run 'make generate-current' first" >&2; exit 1; }
	$(GO) run ./cmd/generated-server

run-streaming:
	$(GO) run ./cmd/streaming-server

client-current:
	$(GO) run ./cmd/slow-client --url http://localhost:8081/api/upload

client-streaming:
	$(GO) run ./cmd/slow-client --url http://localhost:8082

clean:
	rm -rf $(GENERATED_DIR)
