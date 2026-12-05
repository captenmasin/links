package libraryarchive

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

const MaxArchiveSize int64 = 1510 << 20
const maxExpandedSize uint64 = 1600 << 20
const maxManifestSize uint64 = 64 << 20
const maxItems = 10000

type Header struct {
	Format  string `json:"format"`
	Version int    `json:"version"`
}
type Record struct {
	Category     *string   `json:"category,omitempty"`
	Tags         []string  `json:"tags,omitempty"`
	Title        string    `json:"title"`
	URL          *string   `json:"url,omitempty"`
	Notes        *string   `json:"notes,omitempty"`
	Description  *string   `json:"description,omitempty"`
	SiteName     *string   `json:"site_name,omitempty"`
	ArticleText  *string   `json:"article_text,omitempty"`
	TitleCustom  bool      `json:"title_custom"`
	Type         string    `json:"type"`
	File         string    `json:"file,omitempty"`
	OriginalName string    `json:"original_name,omitempty"`
	Size         int64     `json:"size,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func Write(ctx context.Context, userID int64, out io.Writer) error {
	manifest, err := os.CreateTemp("", "stash-export-*.jsonl")
	if err != nil {
		return err
	}
	defer os.Remove(manifest.Name())
	defer manifest.Close()
	if err := writeLine(manifest, Header{"stash", 1}); err != nil {
		return err
	}
	archive := zip.NewWriter(out)
	for item, err := range model.Query[models.Item]().WhereEq("user_id", userID).LazyByID(ctx, 100) {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		record := Record{Category: item.Category, Tags: models.CleanTags(item.Tags.V), Title: item.Title, URL: item.URL, Notes: item.Notes, Description: item.Description, SiteName: item.SiteName, ArticleText: item.ArticleText, TitleCustom: item.TitleCustom, Type: item.Type, CreatedAt: item.CreatedAt}
		if item.Path != nil {
			file, err := storage.From(ctx).Disk("local").ReadStream(ctx, *item.Path)
			if err != nil {
				return fmt.Errorf("open exported file: %w", err)
			}
			record.File = fmt.Sprintf("files/%d", item.ID)
			record.Size = file.Size
			if item.OriginalName != nil {
				record.OriginalName = *item.OriginalName
			}
			entry, err := archive.CreateHeader(&zip.FileHeader{Name: record.File, Method: zip.Store})
			if err == nil {
				_, err = io.Copy(entry, file)
			}
			file.Close()
			if err != nil {
				return err
			}
		}
		if err := writeLine(manifest, record); err != nil {
			return err
		}
	}
	if _, err := manifest.Seek(0, io.SeekStart); err != nil {
		return err
	}
	entry, err := archive.Create("library.jsonl")
	if err != nil {
		return err
	}
	if _, err := io.Copy(entry, manifest); err != nil {
		return err
	}
	return archive.Close()
}
func writeLine(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}

type Archive struct {
	Records []Record
	Files   map[string]*zip.File
}

var fileName = regexp.MustCompile(`^files/[1-9][0-9]*$`)

func Read(file *storage.File) (Archive, error) {
	reader, err := zip.NewReader(&seekerAt{reader: file}, file.Size)
	if err != nil {
		return Archive{}, fmt.Errorf("choose a valid Stash export ZIP")
	}
	if len(reader.File) > maxItems+1 {
		return Archive{}, fmt.Errorf("archive contains too many entries")
	}
	files := map[string]*zip.File{}
	var manifest *zip.File
	var total uint64
	for _, entry := range reader.File {
		if entry.Mode()&os.ModeSymlink != 0 || entry.FileInfo().IsDir() {
			return Archive{}, fmt.Errorf("unsupported archive entry")
		}
		if _, exists := files[entry.Name]; exists {
			return Archive{}, fmt.Errorf("duplicate archive entry")
		}
		if entry.UncompressedSize64 > maxExpandedSize-total {
			return Archive{}, fmt.Errorf("expanded archive exceeds 1.5 GB")
		}
		total += entry.UncompressedSize64
		if entry.Name == "library.jsonl" {
			if manifest != nil || entry.UncompressedSize64 > maxManifestSize {
				return Archive{}, fmt.Errorf("invalid archive manifest")
			}
			manifest = entry
		} else {
			if !fileName.MatchString(entry.Name) || entry.UncompressedSize64 > uint64(models.MaxUploadSize) {
				return Archive{}, fmt.Errorf("unsupported archive file")
			}
			files[entry.Name] = entry
		}
	}
	if manifest == nil {
		return Archive{}, fmt.Errorf("this ZIP is not a Stash export")
	}
	source, err := manifest.Open()
	if err != nil {
		return Archive{}, err
	}
	defer source.Close()
	scanner := bufio.NewScanner(io.LimitReader(source, int64(maxManifestSize)+1))
	scanner.Buffer(make([]byte, 4096), 2<<20)
	if !scanner.Scan() {
		return Archive{}, fmt.Errorf("archive manifest is empty")
	}
	var header Header
	if json.Unmarshal(scanner.Bytes(), &header) != nil || (header.Format != "stash" && header.Format != "later") || header.Version != 1 {
		return Archive{}, fmt.Errorf("unsupported Stash export version")
	}
	records := []Record{}
	referenced := map[string]bool{}
	for scanner.Scan() {
		if len(records) >= maxItems {
			return Archive{}, fmt.Errorf("archive contains too many items")
		}
		var record Record
		if json.Unmarshal(scanner.Bytes(), &record) != nil {
			return Archive{}, fmt.Errorf("invalid item in archive")
		}
		if err := validate(record); err != nil {
			return Archive{}, err
		}
		if record.File != "" {
			entry, ok := files[record.File]
			if !ok || referenced[record.File] || uint64(record.Size) != entry.UncompressedSize64 {
				return Archive{}, fmt.Errorf("archive file does not match its item")
			}
			referenced[record.File] = true
		}
		record.Category = models.CleanCategory(record.Category)
		record.Tags = models.CleanTags(record.Tags)
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		return Archive{}, fmt.Errorf("could not read archive manifest: %w", err)
	}
	if len(referenced) != len(files) {
		return Archive{}, fmt.Errorf("archive has unreferenced files")
	}
	return Archive{records, files}, nil
}
func validate(r Record) error {
	if r.Category != nil && len([]rune(*r.Category)) > models.MaxCategoryLength {
		return fmt.Errorf("archive category is too long")
	}
	if len(r.Tags) > models.MaxTags {
		return fmt.Errorf("archive has too many tags")
	}
	for _, tag := range r.Tags {
		if len([]rune(tag)) > models.MaxTagLength {
			return fmt.Errorf("archive tag is too long")
		}
	}
	if strings.TrimSpace(r.Title) == "" || len([]rune(r.Title)) > 255 {
		return fmt.Errorf("archive contains an invalid title")
	}
	for _, field := range []struct {
		value *string
		max   int
	}{{r.Notes, 10000}, {r.Description, 2000}, {r.SiteName, 255}, {r.ArticleText, 1 << 20}} {
		if field.value != nil && len([]rune(*field.value)) > field.max {
			return fmt.Errorf("archive contains oversized text")
		}
	}
	if r.URL != nil {
		u, err := url.Parse(*r.URL)
		if err != nil || len(*r.URL) > 8192 || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || r.File != "" || (r.Type != "link" && r.Type != "video") {
			return fmt.Errorf("archive contains an invalid link")
		}
	} else if !fileName.MatchString(r.File) || !models.AcceptsUpload(r.OriginalName) || len([]rune(r.OriginalName)) > 255 || r.Size < 1 || r.Size > models.MaxUploadSize {
		return fmt.Errorf("archive contains an invalid file")
	}
	return nil
}

type seekerAt struct {
	reader io.ReadSeeker
	mu     sync.Mutex
}

func (s *seekerAt) ReadAt(p []byte, offset int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.reader.Seek(offset, io.SeekStart); err != nil {
		return 0, err
	}
	n, err := io.ReadFull(s.reader, p)
	if err == io.ErrUnexpectedEOF {
		err = io.EOF
	}
	return n, err
}
