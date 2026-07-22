package upload

import (
	"context"
	"io"
)

const FileField = "file"

type File struct {
	Filename    string
	ContentType string
	Reader      io.Reader
}

type Application func(context.Context, File) error
