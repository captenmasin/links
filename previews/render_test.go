package previews

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestImageThumbnailIsResized(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	canvas := image.NewRGBA(image.Rect(0, 0, 1200, 600))
	canvas.Set(0, 0, color.White)
	var source bytes.Buffer
	if err := png.Encode(&source, canvas); err != nil {
		t.Fatal(err)
	}
	data, err := Render(t.Context(), &source, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	thumbnail, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || thumbnail.Width != 640 || thumbnail.Height != 320 {
		t.Fatalf("bad thumbnail: %+v %v", thumbnail, err)
	}
}

func TestPDFAndVideoPreviews(t *testing.T) {
	for _, kind := range []string{"pdf", "video"} {
		t.Run(kind, func(t *testing.T) {
			tool := "ffmpeg"
			if kind == "pdf" {
				tool = "pdftoppm"
			}
			if _, err := exec.LookPath(tool); err != nil {
				t.Skip(tool + " is not installed")
			}
			var source []byte
			mime := "application/pdf"
			if kind == "pdf" {
				source = testPDF()
			} else {
				var err error
				source, err = os.ReadFile("testdata/clip.mp4")
				if err != nil {
					t.Fatal(err)
				}
				mime = "video/mp4"
			}
			data, err := Render(t.Context(), bytes.NewReader(source), mime)
			if err != nil {
				t.Fatal(err)
			}
			preview, err := jpeg.DecodeConfig(bytes.NewReader(data))
			if err != nil || preview.Width > 640 || preview.Height > 640 || len(data) == 0 {
				t.Fatalf("bad %s preview: %+v %v", kind, preview, err)
			}
		})
	}
}

func TestPreviewCancellationAndUnsupportedFiles(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Render(ctx, strings.NewReader("not a video"), "video/mp4"); err == nil {
		t.Fatal("cancelled render should fail")
	}
	data, err := Render(t.Context(), strings.NewReader("notes"), "text/plain")
	if err != nil || data != nil {
		t.Fatal("text files need no image preview")
	}
}

func testPDF() []byte {
	objects := []string{`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`, `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 400] /Contents 4 0 R >>`, "<< /Length 29 >>\nstream\n0.7 g 20 20 200 300 re f\nendstream"}
	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for i, object := range objects {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return []byte(out.String())
}
