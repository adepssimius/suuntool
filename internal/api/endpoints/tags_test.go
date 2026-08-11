package endpoints_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tajchert/suuntool/internal/api"
	"github.com/tajchert/suuntool/internal/api/endpoints"
)

func TestListUserTags_DecodesVocabulary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/user/tag", r.URL.Path)
		assert.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":[
			{"id":"t1","name":"with-company","lastAddedDate":1700000000000,"lastModifiedDate":1700000000000},
			{"id":"t2","name":"long-run"}
		]}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	list, err := endpoints.ListUserTags(context.Background(), client)
	require.NoError(t, err)
	require.Len(t, list.Items, 2)
	assert.Equal(t, endpoints.TagID("t1"), list.Items[0].ID)
	assert.Equal(t, "with-company", list.Items[0].Name)
	assert.Equal(t, int64(1700000000000), list.Items[0].LastAddedDate)
	assert.Zero(t, list.Items[1].LastAddedDate)
}

// The wire type of a tag id is unconfirmed, so the decoder has to survive
// either shape rather than breaking the only route to a tag id.
func TestListUserTags_AcceptsNumericIDs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":[{"id":42,"name":"hiking"}]}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	list, err := endpoints.ListUserTags(context.Background(), client)
	require.NoError(t, err)
	require.Len(t, list.Items, 1)
	assert.Equal(t, endpoints.TagID("42"), list.Items[0].ID)
}

func TestListUserTags_EmptyVocabulary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":null}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	list, err := endpoints.ListUserTags(context.Background(), client)
	require.NoError(t, err)
	assert.NotNil(t, list.Items)
	assert.Empty(t, list.Items)
}

func TestUserTagList_PrettyAndTable(t *testing.T) {
	list := endpoints.UserTagList{Items: []endpoints.UserTag{
		{ID: "t1", Name: "with-company", LastAddedDate: 1700000000000},
		{ID: "t2", Name: "long-run"},
	}}

	headers, rows := list.Table()
	assert.Equal(t, []string{"ID", "Name", "Last used", "Last modified"}, headers)
	require.Len(t, rows, 2)
	assert.Equal(t, "with-company", rows[0][1])
	assert.Equal(t, "-", rows[1][2], "missing timestamps render as a dash, not the unix epoch")

	out := list.Pretty()
	assert.Contains(t, out, "with-company")
	assert.Contains(t, out, "2 tags")
}

func TestCreateUserTag_PostsNameWithTOTP(t *testing.T) {
	var gotBody, gotTOTP, gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/user/tag", r.URL.Path)
		assert.Equal(t, http.MethodPost, r.Method)
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotTOTP = r.Header.Get("x-totp")
		gotContentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":{"id":"t9","name":"with-company"}}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	raw, err := endpoints.CreateUserTag(context.Background(), client, "with-company", map[string]string{"x-totp": "123456"})
	require.NoError(t, err)

	assert.JSONEq(t, `{"name":"with-company"}`, gotBody)
	assert.Equal(t, "123456", gotTOTP)
	assert.Equal(t, "application/json;charset=UTF-8", gotContentType)

	var created map[string]any
	require.NoError(t, json.Unmarshal(raw, &created))
	assert.Equal(t, "t9", created["id"])
}

func TestCreateUserTag_RejectsEmptyName(t *testing.T) {
	client := api.NewClient("http://127.0.0.1:1/v1/", "SK", 0)
	_, err := endpoints.CreateUserTag(context.Background(), client, "", nil)
	require.Error(t, err)

	var apiErr *api.Error
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "USAGE", apiErr.Code)
	assert.Equal(t, 2, apiErr.Exit)
}
