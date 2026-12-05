package itemupdates

import (
	"strconv"
	"strings"

	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Filters struct {
	IDs string `json:"ids"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Required, rule.Max(512)))
}

type Update struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Source      string  `json:"source"`
	PreviewURL  string  `json:"preview_url"`
	Processing  bool    `json:"processing"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	ids := []int64{}
	for _, value := range strings.Split(f.IDs, ",") {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 || len(ids) >= 24 {
			return web.Invalid("ids", "Choose up to 24 items.")
		}
		ids = append(ids, id)
	}
	items, err := model.Query[models.Item]().WhereEq("user_id", models.CurrentUser(r).ID).WhereIn("id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	updates := make([]Update, 0, len(items))
	for _, item := range items {
		preview := ""
		if item.PreviewPath != nil {
			preview = item.PreviewURL()
		}
		updates = append(updates, Update{item.ID, item.Title, item.Description, item.Source(), preview, item.Processing})
	}
	return web.JSON(map[string]any{"items": updates}).WithHeader("Cache-Control", "private, no-store")
}
