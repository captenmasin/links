package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"io"
	"strings"

	"app/models"
	"github.com/gabriel-vasile/mimetype"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
)

func PrepareFile(ctx context.Context, userID int64, name string, size int64, reader io.Reader) (models.Item, error) {
	if !models.AcceptsUpload(name) || size < 1 || size > models.MaxUploadSize {
		return models.Item{}, fmt.Errorf("unsupported file or file exceeds 150 MB")
	}
	disk := storage.From(ctx).Disk("local")
	path := fmt.Sprintf("items/%d/%s", userID, str.Random(40))
	hash := sha256.New()
	counter := &countReader{reader: io.TeeReader(io.LimitReader(reader, size+1), hash)}
	if err := disk.WriteStream(ctx, path, counter); err != nil {
		_ = disk.Delete(context.WithoutCancel(ctx), path)
		return models.Item{}, err
	}
	discard := true
	defer func() {
		if discard {
			_ = disk.Delete(context.WithoutCancel(ctx), path)
		}
	}()
	if counter.size != size {
		return models.Item{}, fmt.Errorf("uploaded size does not match the file")
	}
	file, err := disk.ReadStream(ctx, path)
	if err != nil {
		return models.Item{}, err
	}
	detected, err := mimetype.DetectReader(file)
	file.Close()
	if err != nil {
		return models.Item{}, err
	}
	mime, _, _ := strings.Cut(detected.String(), ";")
	kind := "file"
	if strings.HasPrefix(mime, "image/") {
		kind = "image"
	} else if strings.HasPrefix(mime, "video/") {
		kind = "video"
	}
	sum := hex.EncodeToString(hash.Sum(nil))
	discard = false
	return models.Item{UserID: userID, Title: name, Type: kind, Path: &path, Mime: &mime, OriginalName: &name, Size: &size, ContentHash: &sum, Processing: true}, nil
}

func CreateFile(ctx context.Context, item *models.Item) (bool, error) {
	existing, err := model.Query[models.Item]().WhereEq("user_id", item.UserID).WhereEq("content_hash", *item.ContentHash).First(ctx)
	if err == nil {
		_ = storage.From(ctx).Disk("local").Delete(ctx, *item.Path)
		*item = existing
		return false, nil
	}
	if !db.IsNotFound(err) {
		return false, err
	}
	if err := model.Create(ctx, item); err != nil {
		return false, err
	}
	return true, nil
}

type countReader struct {
	reader io.Reader
	size   int64
}

func (r *countReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.size += int64(n)
	return n, err
}

type JoinedFiles struct {
	ctx   context.Context
	paths []string
	file  *storage.File
}

func JoinFiles(ctx context.Context, encoded string) (*JoinedFiles, error) {
	var paths []string
	if err := json.Unmarshal([]byte(encoded), &paths); err != nil {
		return nil, err
	}
	return &JoinedFiles{ctx: ctx, paths: paths}, nil
}
func (r *JoinedFiles) Read(p []byte) (int, error) {
	for {
		if err := r.ctx.Err(); err != nil {
			return 0, err
		}
		if r.file == nil {
			if len(r.paths) == 0 {
				return 0, io.EOF
			}
			file, err := storage.From(r.ctx).Disk("local").ReadStream(r.ctx, r.paths[0])
			if err != nil {
				return 0, err
			}
			r.file = file
			r.paths = r.paths[1:]
		}
		n, err := r.file.Read(p)
		if err == io.EOF {
			r.file.Close()
			r.file = nil
			if n > 0 {
				return n, nil
			}
			continue
		}
		return n, err
	}
}
func (r *JoinedFiles) Close() error {
	if r.file != nil {
		return r.file.Close()
	}
	return nil
}
func DeleteChunks(ctx context.Context, encoded string) {
	var paths []string
	if json.Unmarshal([]byte(encoded), &paths) != nil {
		return
	}
	for _, path := range paths {
		_ = storage.From(ctx).Disk("local").Delete(ctx, path)
	}
}
