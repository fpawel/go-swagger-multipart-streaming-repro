# go-swagger multipart streaming reproducer

A minimal single-module project that demonstrates the difference between:

1. the current go-swagger multipart binding order; and
2. a deliberately restricted streaming multipart proof of concept.

The Swagger 2.0 contract contains one `formData` parameter with `type: file`.
The client writes one chunk, pauses, and only then finishes the multipart body.
The experiment checks whether the application handler starts during that pause.

## Result

| Mode | Application starts while client is paused |
|---|---:|
| Current binding order (`ParseMultipartForm` / `runtime.BindForm`) | No |
| Streaming proof of concept (`multipart.Reader`) | Yes |

## Project layout

The repository contains exactly one Go module and one Makefile:

```text
.
├── Makefile
├── go.mod
├── api/swagger.yaml
├── cmd/
│   ├── demo/
│   ├── generated-server/
│   ├── slow-client/
│   └── streaming-server/
├── generated/gen/          # committed generated snapshot
└── internal/
```

`go-swagger v0.35.3` is tracked as a Go tool dependency in the root `go.mod`.
The generated server and its small handwritten launcher belong to the same module.
The generated snapshot is committed so a clean checkout can run the reproducer
without regenerating the API.

## Fast deterministic demonstration

Requires Go 1.24 or newer. A clean checkout supports dependency normalization before generation:

```bash
go mod tidy
make test
make demo
```

Expected summary:

```text
=== current ===
application started while client was paused: false

=== streaming-poc ===
application started while client was paused: true
```

The `current` in-process adapter intentionally mirrors the relevant ordering of
the generated binder: the whole multipart form is parsed before the application
is called.

## Reproduce with an actual generated go-swagger server

Generate the server with the tool version pinned in the root `go.mod`:

```bash
make generate-current
```

Start it:

```bash
make run-current
```

In another terminal, run a client that pauses after its first 64 KiB:

```bash
make client-current
```

The client logs that it is paused. The generated server does not log
`application handler started` until the client resumes and closes the multipart
body.

The generated go-swagger server snapshot is committed intentionally so the
reported behavior can be reproduced without regenerating the API.

Run `make generate-current` to regenerate the snapshot with the go-swagger
version pinned in `go.mod`.

## Run the streaming proof of concept as a server

```bash
make run-streaming
```

Then, in another terminal:

```bash
make client-streaming
```

The streaming server logs that the application handler starts before the client
finishes its configured pause.

## Scope of the proof of concept

The streaming implementation is intentionally narrow:

- one multipart part;
- the first part must be the `file` field;
- body and file limits are enforced;
- the application must consume the file reader before returning;
- it is not a drop-in replacement for `go-openapi/runtime.BindForm`.

It exists to validate the execution model before proposing a public runtime and
generator API.

## Upstream proposal draft

See [`docs/upstream-issue.md`](docs/upstream-issue.md).
