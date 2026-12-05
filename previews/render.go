package previews

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func Render(ctx context.Context, reader io.Reader, mime string) ([]byte, error) {
	if !strings.HasPrefix(mime, "image/") && !strings.HasPrefix(mime, "video/") && mime != "application/pdf" {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	directory, err := os.MkdirTemp("", "later-preview-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(directory)
	source := filepath.Join(directory, "source")
	file, err := os.Create(source)
	if err != nil {
		return nil, err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	target := filepath.Join(directory, "preview.jpg")
	var command *exec.Cmd
	if mime == "application/pdf" {
		command = exec.CommandContext(ctx, "pdftoppm", "-f", "1", "-singlefile", "-scale-to", "640", "-jpeg", source, filepath.Join(directory, "preview"))
	} else {
		args := []string{"-nostdin", "-v", "error", "-max_alloc", "67108864", "-threads", "1", "-filter_threads", "1", "-protocol_whitelist", "file,pipe", "-i", source, "-frames:v", "1", "-vf", "scale=640:640:force_original_aspect_ratio=decrease", "-q:v", "3", "-y", target}
		command = exec.CommandContext(ctx, "ffmpeg", args...)
	}
	command.WaitDelay = time.Second
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("render preview: %w", err)
	}
	result, err := os.Open(target)
	if err != nil {
		return nil, err
	}
	defer result.Close()
	data, err := io.ReadAll(io.LimitReader(result, (1<<20)+1))
	if len(data) > 1<<20 {
		return nil, fmt.Errorf("preview exceeds size limit")
	}
	return data, err
}
