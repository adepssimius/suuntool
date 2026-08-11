package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagsList_EmitsVocabulary(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":null,"payload":[{"id":"t1","name":"with-company"}]}`))
	}))
	defer srv.Close()

	tmp := t.TempDir()
	sessionFile := tmp + "/session.json"
	require.NoError(t, os.WriteFile(sessionFile, []byte(
		`{"sessionkey":"SK","username":"alice","email":"you@example.com","userKey":"k1"}`), 0600))
	t.Setenv("SUUNTOOL_SESSION_FILE", sessionFile)
	t.Setenv("SUUNTOOL_BASE_URL", srv.URL+"/")

	out := tmp + "/tags.json"
	rootCmd.SetArgs([]string{"tags", "list", "--format", "json", "-o", out})
	require.NoError(t, rootCmd.Execute())

	assert.Equal(t, "/user/tag", gotPath)

	data, err := os.ReadFile(out)
	require.NoError(t, err)
	var got struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(data, &got))
	require.Len(t, got.Items, 1)
	assert.Equal(t, "t1", got.Items[0].ID)
	assert.Equal(t, "with-company", got.Items[0].Name)
}
