package libraryevents

import (
	"app/models"
	"fmt"
	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"time"
)

type Changed struct{ UserID int64 }

func (e Changed) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("library.%d", e.UserID))}
}
func (Changed) BroadcastAs() string { return "library.changed" }

func Index(r *web.Request) *web.Response {
	// No channel/user identifier is accepted from the browser.
	userID := models.CurrentUser(r).ID
	return web.EventStream{
		WithoutEndEvent: true,
		Stream: func(send func(web.Event) error) error {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			// Reauthorize regularly through a fresh HTTP request on reconnect.
			lifetime := time.NewTimer(50 * time.Second)
			defer lifetime.Stop()
			previous := int64(-1)
			for {
				revision, err := db.Table("users").WhereEq("id", userID).Value[int64](r, "library_revision")
				if db.IsNotFound(err) {
					return nil
				}
				if err != nil {
					return err
				}
				if revision != previous {
					if err := send(web.Event{Name: "library.changed", Data: revision}); err != nil {
						return err
					}
					previous = revision
				}
				select {
				case <-r.Done():
					return nil
				case <-lifetime.C:
					return nil
				case <-ticker.C:
				}
			}
		},
	}.Response().WithHeader("Cache-Control", "no-store").WithHeader("X-Accel-Buffering", "no")
}
