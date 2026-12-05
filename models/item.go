package models

import (
	"context"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/str"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

type Item struct {
	AIOrganised  bool              `json:"-" db:"ai_organised,default"`
	LabelsEdited bool              `json:"-" db:",default"`
	AIError      *string           `json:"ai_error" db:"ai_error"`
	Category     *string           `json:"category"`
	CategoryKey  *string           `json:"-"`
	Tags         db.JSON[[]string] `json:"tags" db:",default"`
	PreviewError *string           `json:"preview_error"`
	SiteName     *string           `json:"site_name"`
	ArticleText  *string           `json:"-"`
	URLKey       *string           `json:"-"`
	ContentHash  *string           `json:"-"`
	TitleCustom  bool              `json:"-"`
	Processing   bool              `json:"processing"`
	Description  *string           `json:"description"`
	PreviewPath  *string           `json:"-"`
	PreviewMime  *string           `json:"-"`
	ID           int64             `json:"id"`
	PublicID     string            `json:"public_id"`
	UserID       int64             `json:"user_id"`
	Title        string            `json:"title"`
	URL          *string           `json:"url"`
	Notes        *string           `json:"notes"`
	Type         string            `json:"type"`
	Path         *string           `json:"-"`
	Mime         *string           `json:"mime"`
	OriginalName *string           `json:"original_name"`
	Size         *int64            `json:"size"`
	Favorite     bool              `json:"favorite"`
	Archived     bool              `json:"archived"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (i *Item) Creating(ctx context.Context) error {
	i.PublicID = str.Random(12)
	return nil
}

func (Item) RouteKeyName() string { return "public_id" }

func (i Item) Domain() string {
	if i.URL != nil {
		if u, err := url.Parse(*i.URL); err == nil {
			return strings.TrimPrefix(u.Hostname(), "www.")
		}
	}
	return "Your upload"
}
func (i Item) Initial() string {
	for _, c := range i.Domain() {
		return strings.ToUpper(string(c))
	}
	return "L"
}
func (i Item) ReadableSize() string {
	if i.Size == nil {
		return ""
	}
	if *i.Size >= 1048576 {
		return fmt.Sprintf("%.1f MB", float64(*i.Size)/1048576)
	}
	return fmt.Sprintf("%d KB", max(1, (*i.Size+1023)/1024))
}
func (i Item) Previewable() bool {
	if i.Mime == nil {
		return false
	}
	switch *i.Mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "video/mp4", "video/webm", "video/ogg":
		return true
	}
	return false
}
func (i Item) Extension() string {
	if i.OriginalName == nil {
		return "FILE"
	}
	return strings.ToUpper(strings.TrimPrefix(filepath.Ext(*i.OriginalName), "."))
}
func (i Item) Href() string    { return "/items/" + i.PublicID }
func (i Item) FileURL() string { return i.Href() + "/file" }

func (i Item) PreviewURL() string { return i.Href() + "/preview" }

func (i Item) Source() string {
	if i.SiteName != nil && *i.SiteName != "" {
		return *i.SiteName
	}
	return i.Domain()
}

func (i Item) ReaderURL() string { return i.Href() + "/read" }
