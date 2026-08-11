package endpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/tajchert/suuntool/internal/api"
)

// UserTag is one entry of the account's tag vocabulary, from /v1/user/tag.
//
// This is the only way to discover a tag id without stumbling across a workout
// that already carries the tag — and an id is what `workouts edit` needs to set
// userTags.
type UserTag struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	LastAddedDate    int64  `json:"lastAddedDate,omitempty"`    // unix ms
	LastModifiedDate int64  `json:"lastModifiedDate,omitempty"` // unix ms
}

// Pretty returns a single formatted line for the tag.
func (t UserTag) Pretty() string {
	return fmt.Sprintf("%s  %s", t.ID, t.Name)
}

// UserTagList wraps the tag slice for list output.
type UserTagList struct {
	Items []UserTag `json:"items"`
}

// Table returns the tag vocabulary as headers + rows, so --format tsv renders
// the same data machine-readably.
func (l UserTagList) Table() ([]string, [][]string) {
	headers := []string{"ID", "Name", "Last used", "Last modified"}
	rows := make([][]string, 0, len(l.Items))
	for _, t := range l.Items {
		rows = append(rows, []string{
			string(t.ID),
			t.Name,
			formatTagDate(t.LastAddedDate),
			formatTagDate(t.LastModifiedDate),
		})
	}
	return headers, rows
}

// formatTagDate renders a unix-ms timestamp as a local date, or "-" when the
// server omitted it.
func formatTagDate(ms int64) string {
	if ms <= 0 {
		return "-"
	}
	return time.Unix(0, ms*int64(time.Millisecond)).Local().Format("2006-01-02")
}

// Pretty renders the tag vocabulary as an aligned table.
func (l UserTagList) Pretty() string {
	headers, rows := l.Table()
	noun := "tags"
	if len(l.Items) == 1 {
		noun = "tag"
	}
	return renderTable(headers, rows) + fmt.Sprintf("\n%d %s", len(l.Items), noun)
}

// ListUserTags fetches the account's tag vocabulary from /v1/user/tag.
func ListUserTags(ctx context.Context, c *api.Client) (*UserTagList, error) {
	body, err := c.Do(ctx, "GET", "user/tag", nil, nil)
	if err != nil {
		return nil, err
	}
	items, err := api.DecodeAsko[[]UserTag](body)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []UserTag{}
	}
	return &UserTagList{Items: items}, nil
}

// CreateUserTag adds a tag to the account's vocabulary via POST /v1/user/tag.
//
// The caller supplies the x-totp header (session.TOTPHeaders) in headers.
// Whether the server actually enforces TOTP on this route is unconfirmed;
// sending it matches every other user-scoped write and costs nothing if it is
// ignored, whereas omitting a required one returns an opaque 403.
//
// Returns the raw response payload — on success Suunto echoes the created tag,
// but the exact shape is unverified, so it is passed through rather than
// forced into UserTag.
func CreateUserTag(ctx context.Context, c *api.Client, name string, headers map[string]string) (json.RawMessage, error) {
	if name == "" {
		return nil, &api.Error{Code: "USAGE", Message: "tag name must not be empty", Exit: 2}
	}
	body, hdr, err := api.JSONBody(map[string]any{"name": name})
	if err != nil {
		return nil, &api.Error{Code: "USAGE", Message: "marshal tag: " + err.Error(), Exit: 2}
	}
	merged := make(map[string]string, len(headers)+len(hdr))
	for k, v := range headers {
		merged[k] = v
	}
	for k, v := range hdr {
		merged[k] = v
	}
	resp, err := c.Do(ctx, "POST", "user/tag", body, merged)
	if err != nil {
		return nil, err
	}
	return api.DecodeAsko[json.RawMessage](resp)
}
