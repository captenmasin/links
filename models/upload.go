package models

import (
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const MaxUploadSize int64 = 150 << 20
const UploadChunkSize int64 = 4 << 20

var UploadExtensions = []string{"jpg", "jpeg", "png", "gif", "webp", "avif", "heic", "mp4", "mov", "webm", "m4v", "ogv", "mp3", "m4a", "wav", "ogg", "pdf", "txt", "md", "csv", "json", "zip", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "epub"}

func AcceptsUpload(name string) bool {
	return name == filepath.Base(name) && !strings.ContainsAny(name, "\\\x00\r\n") && slices.Contains(UploadExtensions, strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")))
}

type Upload struct {
	ID        int64     `json:"-"`
	UserID    int64     `json:"-"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	Offset    int64     `json:"offset"`
	Chunks    string    `json:"-"`
	ItemID    *int64    `json:"item_id"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

type LibraryImport struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Path      string    `json:"-"`
	Status    string    `json:"status"`
	Error     *string   `json:"error"`
	Imported  int       `json:"imported"`
	Skipped   int       `json:"skipped"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}
