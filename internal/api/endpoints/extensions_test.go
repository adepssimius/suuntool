package endpoints

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tajchert/suuntool/internal/api"
)

func TestFetchExtensions_PostsTypesArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "POST", r.Method)
		require.Equal(t, "/workout/extensions/wk1", r.URL.Path)
		require.Contains(t, r.Header.Get("Content-Type"), "application/json")
		body, _ := io.ReadAll(r.Body)
		var got []string
		require.NoError(t, json.Unmarshal(body, &got))
		require.Equal(t, []string{"FitnessExtension", "IntensityExtension"}, got)
		_, _ = w.Write([]byte(`{"error":null,"payload":{"FitnessExtension":{}}}`))
	}))
	defer srv.Close()
	c := api.NewClient(srv.URL+"/", "SK", time.Second)
	raw, err := FetchExtensions(context.Background(), c, "wk1", []string{"FitnessExtension", "IntensityExtension"})
	require.NoError(t, err)
	require.Contains(t, string(raw), "FitnessExtension")
}

func TestFetchExtensions_UsesDefaultsWhenEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var got []string
		require.NoError(t, json.Unmarshal(body, &got))
		require.ElementsMatch(t, DefaultExtensionTypes, got)
		_, _ = w.Write([]byte(`{"error":null,"payload":{}}`))
	}))
	defer srv.Close()
	c := api.NewClient(srv.URL+"/", "SK", time.Second)
	_, err := FetchExtensions(context.Background(), c, "wk1", nil)
	require.NoError(t, err)
}

// A 500 from this endpoint is not a malformed request — the app gates the call
// on a workout-header check rather than firing it blindly — so the error should
// say that instead of leaving the caller to re-derive it.
func TestFetchExtensions_HintsOnServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"500"}}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	_, err := FetchExtensions(context.Background(), client, "wk1", nil)
	require.Error(t, err)

	var apiErr *api.Error
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "SERVER", apiErr.Code)
	assert.Equal(t, 500, apiErr.HTTP)
	assert.Contains(t, apiErr.Message, "asko error 500", "the opaque body should be decoded")
	assert.Contains(t, apiErr.Hint, "retrying it unchanged won't help")
}

func TestFetchExtensions_NoHintOnNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":404,"description":"no such workout"}}`))
	}))
	defer srv.Close()

	client := api.NewClient(srv.URL+"/v1/", "SK", 0)
	_, err := FetchExtensions(context.Background(), client, "wk1", nil)
	require.Error(t, err)

	var apiErr *api.Error
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, "NOT_FOUND", apiErr.Code)
	assert.Empty(t, apiErr.Hint, "the extensions hint is specific to 5xx")
	assert.Contains(t, apiErr.Message, "no such workout")
}
